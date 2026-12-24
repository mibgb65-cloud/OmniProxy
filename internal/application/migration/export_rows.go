package migration

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"

	"omniproxy/internal/application/account"
)

func (s *Service) writeGenericTable(ctx context.Context, w *bufio.Writer, table string) error {
	schema, err := loadTableSchema(ctx, s.db, table)
	if err != nil || len(schema.columns) == 0 {
		return ErrUnavailable
	}
	if err := writeFrame(w, frameSection, []byte(table)); err != nil {
		return ErrUnavailable
	}
	rows, err := s.db.QueryContext(ctx, "SELECT * FROM "+quoteIdent(table))
	if err != nil {
		return ErrUnavailable
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return ErrUnavailable
	}
	for rows.Next() {
		row, err := scanExportRow(rows, columns, schema)
		if err != nil {
			return ErrUnavailable
		}
		payload, err := json.Marshal(row)
		if err != nil {
			return ErrUnavailable
		}
		err = writeFrame(w, frameRow, payload)
		clear(payload)
		if err != nil {
			return ErrUnavailable
		}
	}
	if rows.Err() != nil {
		return ErrUnavailable
	}
	return nil
}

func scanExportRow(rows *sql.Rows, columns []string, schema tableSchema) (map[string]any, error) {
	values := make([]any, len(columns))
	pointers := make([]any, len(columns))
	for i := range values {
		pointers[i] = &values[i]
	}
	if err := rows.Scan(pointers...); err != nil {
		return nil, err
	}
	row := make(map[string]any, len(columns))
	for i, name := range columns {
		value := values[i]
		switch typed := value.(type) {
		case []byte:
			copied := append([]byte(nil), typed...)
			if column, ok := schema.byName[name]; ok && !isBlobType(column.Type) {
				row[name] = string(copied)
			} else {
				row[name] = copied
			}
		default:
			row[name] = value
		}
	}
	return row, nil
}

func (s *Service) writeProxySettings(ctx context.Context, w *bufio.Writer) ([]string, error) {
	schema, err := loadTableSchema(ctx, s.db, "proxy_settings")
	if err != nil || len(schema.columns) == 0 {
		return nil, ErrUnavailable
	}
	if err := writeFrame(w, frameSection, []byte("proxy_settings")); err != nil {
		return nil, ErrUnavailable
	}
	refColumn := findRefColumn(schema)
	rows, err := s.db.QueryContext(ctx, "SELECT * FROM "+quoteIdent("proxy_settings"))
	if err != nil {
		return nil, ErrUnavailable
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, ErrUnavailable
	}
	warnings := []string{}
	for rows.Next() {
		row, err := scanExportRow(rows, columns, schema)
		if err != nil {
			return nil, ErrUnavailable
		}
		var credentialData []byte
		if refColumn != "" {
			if ref, ok := row[refColumn].(string); ok && ref != "" {
				data, getErr := s.store.Get(ref)
				if getErr != nil {
					warnings = append(warnings, "proxy_credential_unavailable")
				} else {
					credentialData = data
					row["_credential"] = data
				}
			}
			delete(row, refColumn)
		}
		payload, err := json.Marshal(row)
		clear(credentialData)
		if err != nil {
			return nil, ErrUnavailable
		}
		err = writeFrame(w, frameRow, payload)
		clear(payload)
		if err != nil {
			return nil, ErrUnavailable
		}
	}
	if rows.Err() != nil {
		return nil, ErrUnavailable
	}
	return warnings, nil
}

func (s *Service) writeAgentConnections(ctx context.Context, w *bufio.Writer) (int, []string, error) {
	if err := writeFrame(w, frameSection, []byte(agentConnectionsSection)); err != nil {
		return 0, nil, ErrUnavailable
	}
	rows, err := s.db.QueryContext(ctx, `SELECT client,credential_ref,enabled,updated_at FROM agent_connections ORDER BY client`)
	if err != nil {
		return 0, nil, ErrUnavailable
	}
	defer rows.Close()
	count, warnings := 0, []string{}
	for rows.Next() {
		var client, ref, updatedAt string
		var enabled int64
		if err := rows.Scan(&client, &ref, &enabled, &updatedAt); err != nil {
			return 0, nil, ErrUnavailable
		}
		data, getErr := s.store.Get(ref)
		if getErr != nil {
			warnings = append(warnings, "agent_key_unavailable")
			continue
		}
		row := map[string]any{"client": client, "enabled": enabled != 0, "updatedAt": updatedAt, "_credential": data}
		payload, err := json.Marshal(row)
		clear(data)
		if err != nil {
			return 0, nil, ErrUnavailable
		}
		err = writeFrame(w, frameRow, payload)
		clear(payload)
		if err != nil {
			return 0, nil, ErrUnavailable
		}
		count++
	}
	if rows.Err() != nil {
		return 0, nil, ErrUnavailable
	}
	return count, warnings, nil
}

type pendingAccount struct {
	record accountRecord
	ref    string
}

func (s *Service) writeAccounts(ctx context.Context, w *bufio.Writer) (int, int, []string, error) {
	if err := writeFrame(w, frameSection, []byte(accountsSection)); err != nil {
		return 0, 0, nil, ErrUnavailable
	}
	kinds, names, err := s.providerMaps(ctx)
	if err != nil {
		return 0, 0, nil, err
	}
	// 账号元数据先一次性读出并关闭游标：单连接数据库下，遍历游标期间不能
	// 再调用账号服务读取凭证（它们同样需要数据库连接）。
	pending, err := s.readAccountRows(ctx, names)
	if err != nil {
		return 0, 0, nil, err
	}
	exported, skipped := 0, 0
	warnings := []string{}
	for _, item := range pending {
		rec := item.record
		cred, exportErr := s.exportCredential(ctx, rec, kinds[rec.ProviderID], item.ref)
		if exportErr != nil {
			skipped++
			warnings = append(warnings, "account_credential_unavailable")
			continue
		}
		if cred.Kind == credCodexAuthJSON && rec.AuthMethod == account.AuthSubscription {
			rec.SourceAuthMethod = rec.AuthMethod
			rec.AuthMethod = account.AuthCodexFile
		}
		rec.Credential = cred
		if validateCredential(rec) != nil {
			clear(cred.Data)
			skipped++
			warnings = append(warnings, "account_credential_unavailable")
			continue
		}
		payload, err := json.Marshal(rec)
		clear(cred.Data)
		if err != nil {
			return 0, 0, nil, ErrUnavailable
		}
		err = writeFrame(w, frameRow, payload)
		clear(payload)
		if err != nil {
			return 0, 0, nil, ErrUnavailable
		}
		exported++
	}
	return exported, skipped, warnings, nil
}

func (s *Service) readAccountRows(ctx context.Context, names map[string]string) ([]pendingAccount, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,provider_id,name,credential_ref,priority,enabled,created_at,updated_at,
		auth_method,auth_email,auth_plan,auth_state,auth_account_id FROM accounts ORDER BY created_at,id`)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer rows.Close()
	pending := []pendingAccount{}
	for rows.Next() {
		var item pendingAccount
		var priority, enabled int64
		if err := rows.Scan(&item.record.ID, &item.record.ProviderID, &item.record.Name, &item.ref, &priority, &enabled,
			&item.record.CreatedAt, &item.record.UpdatedAt, &item.record.AuthMethod, &item.record.AuthEmail,
			&item.record.AuthPlan, &item.record.AuthState, &item.record.AuthAccountID); err != nil {
			return nil, ErrUnavailable
		}
		item.record.Priority, item.record.Enabled = int(priority), enabled != 0
		item.record.ProviderName = names[item.record.ProviderID]
		pending = append(pending, item)
	}
	if rows.Err() != nil {
		return nil, ErrUnavailable
	}
	return pending, nil
}

func (s *Service) providerMaps(ctx context.Context) (map[string]string, map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,kind,name FROM providers`)
	if err != nil {
		return nil, nil, ErrUnavailable
	}
	defer rows.Close()
	kinds, names := map[string]string{}, map[string]string{}
	for rows.Next() {
		var id, kind, name string
		if err := rows.Scan(&id, &kind, &name); err != nil {
			return nil, nil, ErrUnavailable
		}
		kinds[id], names[id] = kind, name
	}
	if rows.Err() != nil {
		return nil, nil, ErrUnavailable
	}
	return kinds, names, nil
}
