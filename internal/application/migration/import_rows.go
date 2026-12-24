package migration

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
)

type importState struct {
	service           *Service
	tx                *sql.Tx
	manifest          manifest
	result            Result
	index             *identityIndex
	idMap             map[string]string
	importedIDs       map[string]bool
	schemas           map[string]tableSchema
	unsupportedTables map[string]bool
	createdRefs       *[]string
	importHistory     bool
	historyReason     string
	importContents    bool
	contentsReason    string
	tableRows         map[string]int
	catalogVersions   map[string]string
	obsoleteRefs      []string
	seenAccounts      bool
}

func newImportState(service *Service, tx *sql.Tx, m manifest, index *identityIndex, createdRefs *[]string) *importState {
	return &importState{
		service: service, tx: tx, manifest: m, index: index, createdRefs: createdRefs,
		idMap: map[string]string{}, importedIDs: map[string]bool{}, schemas: map[string]tableSchema{},
		unsupportedTables: map[string]bool{}, tableRows: map[string]int{}, catalogVersions: map[string]string{},
	}
}

func (st *importState) putCredential(data []byte) (string, error) {
	ref, err := st.service.store.Put(data)
	if err != nil {
		return "", ErrUnavailable
	}
	*st.createdRefs = append(*st.createdRefs, ref)
	return ref, nil
}

func (st *importState) row(ctx context.Context, section string, payload []byte) error {
	switch section {
	case accountsSection:
		return st.importAccount(ctx, payload)
	case agentConnectionsSection:
		return st.importAgentConnection(ctx, payload)
	}
	if !isKnownTable(section) {
		return nil
	}
	if isHistoryTable(section) && !st.importHistory {
		return nil
	}
	if section == requestContentsTable && !st.importContents {
		return nil
	}
	return st.importTableRow(ctx, section, payload)
}

func (st *importState) finish() {
	st.result.HistoryImported = st.importHistory
	st.result.HistorySkippedReason = st.historyReason
	st.result.ContentsImported = st.importContents
	st.result.ContentsSkippedReason = st.contentsReason
	for _, table := range st.manifest.Tables {
		state := "imported"
		switch {
		case table.Name == requestContentsTable && !st.importContents:
			state = "skipped"
		case isHistoryTable(table.Name) && !st.importHistory:
			state = "skipped"
		case st.unsupportedTables[table.Name]:
			state = "unsupported"
		}
		st.result.Tables = append(st.result.Tables, TableCount{Name: table.Name, Rows: st.tableRows[table.Name], State: state})
	}
}

func (st *importState) importAccount(ctx context.Context, payload []byte) error {
	var rec accountRecord
	if json.Unmarshal(payload, &rec) != nil {
		return ErrInvalidPackage
	}
	defer clear(rec.Credential.Data)
	entry := AccountEntry{
		Index: len(st.result.Accounts) + 1, Name: rec.Name, ProviderID: rec.ProviderID,
		ProviderName: rec.ProviderName, AuthMethod: rec.AuthMethod,
		Converted: rec.SourceAuthMethod != "" && rec.SourceAuthMethod != rec.AuthMethod,
	}
	if entry.ProviderName == "" {
		entry.ProviderName = rec.ProviderID
	}
	fail := func(state string) error {
		entry.State = state
		st.result.Accounts = append(st.result.Accounts, entry)
		st.result.Failed++
		return nil
	}
	if !validAccountID(rec.ID) || rec.ProviderID == "" || rec.Name == "" {
		return fail("failed")
	}
	var providerKind string
	if err := st.tx.QueryRowContext(ctx, `SELECT kind FROM providers WHERE id=?`, rec.ProviderID).Scan(&providerKind); err != nil {
		return fail("failed")
	}
	if validateCredential(rec) != nil {
		return fail("unsupported")
	}
	identity, err := accountIdentity(rec)
	if err != nil {
		return fail("unsupported")
	}
	if existingID, duplicate, conflict := st.index.find(rec.ID, identity); duplicate {
		entry.State = "duplicate"
		st.result.Accounts = append(st.result.Accounts, entry)
		st.result.Skipped++
		st.idMap[rec.ID] = existingID
		return nil
	} else if conflict {
		entry.State = "conflict"
		st.result.Accounts = append(st.result.Accounts, entry)
		st.result.Skipped++
		return nil
	}
	ref := ""
	if rec.Credential.Kind != credNone {
		ref, err = st.putCredential(rec.Credential.Data)
		if err != nil {
			return err
		}
	}
	_, err = st.tx.ExecContext(ctx, `INSERT INTO accounts(id,provider_id,name,credential_ref,priority,enabled,created_at,updated_at,
		auth_method,auth_email,auth_plan,auth_state,auth_account_id) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		rec.ID, rec.ProviderID, rec.Name, ref, rec.Priority, boolInt(rec.Enabled), rec.CreatedAt, rec.UpdatedAt,
		rec.AuthMethod, rec.AuthEmail, rec.AuthPlan, rec.AuthState, rec.AuthAccountID)
	if err != nil {
		return ErrUnavailable
	}
	st.index.add(rec.ID, identity)
	st.importedIDs[rec.ID] = true
	st.idMap[rec.ID] = rec.ID
	entry.State = "imported"
	st.result.Accounts = append(st.result.Accounts, entry)
	st.result.Imported++
	return nil
}

func (st *importState) importAgentConnection(ctx context.Context, payload []byte) error {
	var rec struct {
		Client     string `json:"client"`
		Enabled    bool   `json:"enabled"`
		UpdatedAt  string `json:"updatedAt"`
		Credential []byte `json:"_credential"`
	}
	if json.Unmarshal(payload, &rec) != nil {
		return ErrInvalidPackage
	}
	defer clear(rec.Credential)
	if rec.Client == "" || len(rec.Credential) == 0 {
		return ErrInvalidPackage
	}
	var exists int
	if err := st.tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_connections WHERE client=?`, rec.Client).Scan(&exists); err != nil {
		return ErrUnavailable
	}
	if exists > 0 {
		return nil
	}
	ref, err := st.putCredential(rec.Credential)
	if err != nil {
		return err
	}
	if _, err := st.tx.ExecContext(ctx, `INSERT INTO agent_connections(client,credential_ref,enabled,updated_at) VALUES(?,?,?,?)`,
		rec.Client, ref, boolInt(rec.Enabled), rec.UpdatedAt); err != nil {
		return ErrUnavailable
	}
	st.result.AgentConnections++
	return nil
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func credentialBytes(value any) ([]byte, error) {
	switch typed := value.(type) {
	case string:
		data, err := base64.StdEncoding.DecodeString(typed)
		if err != nil {
			return nil, ErrInvalidPackage
		}
		return data, nil
	case []byte:
		return append([]byte(nil), typed...), nil
	default:
		return nil, ErrInvalidPackage
	}
}
