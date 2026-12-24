package migration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const maxProxySecretBytes = 1 << 20

func decodeRow(payload []byte) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()
	var row map[string]any
	if err := decoder.Decode(&row); err != nil || row == nil {
		return nil, ErrInvalidPackage
	}
	return row, nil
}

func (st *importState) addWarning(code string) {
	st.result.Warnings = append(st.result.Warnings, code)
}

func (st *importState) schema(ctx context.Context, table string) (tableSchema, error) {
	if schema, ok := st.schemas[table]; ok {
		return schema, nil
	}
	schema, err := loadTableSchema(ctx, st.tx, table)
	if err != nil {
		return tableSchema{}, err
	}
	st.schemas[table] = schema
	return schema, nil
}

func (st *importState) importTableRow(ctx context.Context, table string, payload []byte) error {
	if table == "proxy_settings" {
		return st.importProxySettings(ctx, payload)
	}
	row, err := decodeRow(payload)
	if err != nil {
		return err
	}
	switch {
	case table == "account_models":
		if !st.accountAllowed(row) {
			return nil
		}
		accountID, _ := row["account_id"].(string)
		version, err := st.catalogVersion(ctx, accountID)
		if err != nil {
			st.addWarning("catalog_version_unavailable")
			return nil
		}
		row["account_version"] = version
	case accountScopedTables[table]:
		if !st.accountAllowed(row) {
			return nil
		}
	case table == "model_routes":
		if !st.remapRouteAccount(row) {
			return nil
		}
	case table == "request_records" || table == "request_attempts":
		if accountID, ok := row["account_id"].(string); ok && accountID != "" {
			if mapped, exists := st.idMap[accountID]; exists {
				row["account_id"] = mapped
			}
		}
	}
	return st.upsert(ctx, table, row)
}

func (st *importState) accountAllowed(row map[string]any) bool {
	accountID, ok := row["account_id"].(string)
	return ok && accountID != "" && st.importedIDs[accountID]
}

func (st *importState) remapRouteAccount(row map[string]any) bool {
	accountID, ok := row["account_id"].(string)
	if !ok || accountID == "" {
		return true
	}
	mapped, exists := st.idMap[accountID]
	if !exists {
		st.addWarning("route_account_unavailable")
		return false
	}
	row["account_id"] = mapped
	return true
}

func (st *importState) catalogVersion(ctx context.Context, accountID string) (string, error) {
	if version, ok := st.catalogVersions[accountID]; ok {
		return version, nil
	}
	var version string
	if err := st.tx.QueryRowContext(ctx, `SELECT version FROM account_catalog_versions WHERE id=?`, accountID).Scan(&version); err != nil {
		return "", err
	}
	st.catalogVersions[accountID] = version
	return version, nil
}

func (st *importState) importProxySettings(ctx context.Context, payload []byte) error {
	row, err := decodeRow(payload)
	if err != nil {
		return err
	}
	schema, err := st.schema(ctx, "proxy_settings")
	if err != nil || len(schema.columns) == 0 {
		st.unsupportedTables["proxy_settings"] = true
		return nil
	}
	credentialValue, hasCredential := row["_credential"]
	delete(row, "_credential")
	if refColumn := findRefColumn(schema); refColumn != "" {
		oldRef := ""
		if idValue, ok := row["id"]; ok {
			id, convErr := valueForColumn(idValue, "INTEGER")
			if convErr == nil {
				err := st.tx.QueryRowContext(ctx, `SELECT `+quoteIdent(refColumn)+` FROM `+quoteIdent("proxy_settings")+` WHERE id=?`, id).Scan(&oldRef)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return ErrUnavailable
				}
			}
		}
		if hasCredential && credentialValue != nil {
			data, err := credentialBytes(credentialValue)
			if err != nil || len(data) == 0 || len(data) > maxProxySecretBytes {
				clear(data)
				return ErrInvalidPackage
			}
			if oldRef != "" {
				if existing, getErr := st.service.store.Get(oldRef); getErr == nil {
					same := bytes.Equal(existing, data)
					clear(existing)
					if same {
						row[refColumn] = oldRef
						clear(data)
						return st.upsert(ctx, "proxy_settings", row)
					}
				}
			}
			ref, err := st.putCredential(data)
			clear(data)
			if err != nil {
				return err
			}
			row[refColumn] = ref
			if oldRef != "" && oldRef != ref {
				st.obsoleteRefs = append(st.obsoleteRefs, oldRef)
			}
		} else {
			row[refColumn] = ""
			if oldRef != "" {
				st.obsoleteRefs = append(st.obsoleteRefs, oldRef)
			}
		}
	}
	return st.upsert(ctx, "proxy_settings", row)
}

func (st *importState) upsert(ctx context.Context, table string, row map[string]any) error {
	schema, err := st.schema(ctx, table)
	if err != nil {
		return err
	}
	if len(schema.columns) == 0 {
		st.unsupportedTables[table] = true
		return nil
	}
	columns := make([]string, 0, len(schema.columns))
	values := make([]any, 0, len(schema.columns))
	for _, column := range schema.columns {
		value, ok := row[column.Name]
		if !ok {
			continue
		}
		converted, err := valueForColumn(value, column.Type)
		if err != nil {
			return err
		}
		columns = append(columns, column.Name)
		values = append(values, converted)
	}
	if len(columns) == 0 {
		return nil
	}
	for _, key := range schema.pk {
		if _, ok := row[key]; !ok {
			return ErrInvalidPackage
		}
	}
	query := buildUpsertSQL(table, columns, schema.pk)
	if _, err := st.tx.ExecContext(ctx, query, values...); err != nil {
		return ErrUnavailable
	}
	st.tableRows[table]++
	return nil
}

func buildUpsertSQL(table string, columns, pk []string) string {
	quoted := make([]string, len(columns))
	placeholders := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = quoteIdent(column)
		placeholders[i] = "?"
	}
	var builder strings.Builder
	builder.WriteString("INSERT INTO ")
	builder.WriteString(quoteIdent(table))
	builder.WriteString(" (")
	builder.WriteString(strings.Join(quoted, ","))
	builder.WriteString(") VALUES (")
	builder.WriteString(strings.Join(placeholders, ","))
	builder.WriteString(")")
	if len(pk) == 0 {
		return builder.String()
	}
	pkSet := make(map[string]bool, len(pk))
	pkQuoted := make([]string, len(pk))
	for i, key := range pk {
		pkSet[key] = true
		pkQuoted[i] = quoteIdent(key)
	}
	updates := []string{}
	for _, column := range columns {
		if pkSet[column] {
			continue
		}
		updates = append(updates, quoteIdent(column)+"=excluded."+quoteIdent(column))
	}
	builder.WriteString(" ON CONFLICT(")
	builder.WriteString(strings.Join(pkQuoted, ","))
	builder.WriteString(")")
	if len(updates) == 0 {
		builder.WriteString(" DO NOTHING")
	} else {
		builder.WriteString(" DO UPDATE SET ")
		builder.WriteString(strings.Join(updates, ","))
	}
	return builder.String()
}

func valueForColumn(value any, declType string) (any, error) {
	if value == nil {
		return nil, nil
	}
	switch {
	case isIntegerType(declType):
		switch typed := value.(type) {
		case json.Number:
			if number, err := typed.Int64(); err == nil {
				return number, nil
			}
			float, err := typed.Float64()
			if err != nil {
				return nil, ErrInvalidPackage
			}
			return int64(float), nil
		case float64:
			return int64(typed), nil
		case bool:
			return boolInt(typed), nil
		case string:
			number, err := strconv.ParseInt(strings.TrimSpace(typed), 10, 64)
			if err != nil {
				return nil, ErrInvalidPackage
			}
			return number, nil
		case int64:
			return typed, nil
		default:
			return nil, ErrInvalidPackage
		}
	case isRealType(declType):
		switch typed := value.(type) {
		case json.Number:
			float, err := typed.Float64()
			if err != nil {
				return nil, ErrInvalidPackage
			}
			return float, nil
		case float64:
			return typed, nil
		case int64:
			return float64(typed), nil
		case string:
			float, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
			if err != nil {
				return nil, ErrInvalidPackage
			}
			return float, nil
		default:
			return nil, ErrInvalidPackage
		}
	case isBlobType(declType):
		switch typed := value.(type) {
		case string:
			data, err := base64.StdEncoding.DecodeString(typed)
			if err != nil {
				return nil, ErrInvalidPackage
			}
			return data, nil
		case []byte:
			return typed, nil
		default:
			return nil, ErrInvalidPackage
		}
	default:
		switch typed := value.(type) {
		case string:
			return typed, nil
		case json.Number:
			return typed.String(), nil
		case []byte:
			return string(typed), nil
		case bool:
			if typed {
				return "1", nil
			}
			return "0", nil
		default:
			return fmt.Sprint(typed), nil
		}
	}
}
