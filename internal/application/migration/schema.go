package migration

import (
	"context"
	"database/sql"
	"sort"
	"strings"
)

type columnInfo struct {
	Name string
	Type string
	PK   int
}

type tableSchema struct {
	columns []columnInfo
	byName  map[string]columnInfo
	pk      []string
}

func loadTableSchema(ctx context.Context, q querier, table string) (tableSchema, error) {
	rows, err := q.QueryContext(ctx, "PRAGMA table_info("+quoteIdent(table)+")")
	if err != nil {
		return tableSchema{}, ErrUnavailable
	}
	defer rows.Close()
	schema := tableSchema{byName: map[string]columnInfo{}}
	pks := []columnInfo{}
	for rows.Next() {
		var cid, notNull, pk int
		var name, declType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &declType, &notNull, &defaultValue, &pk); err != nil {
			return tableSchema{}, ErrUnavailable
		}
		column := columnInfo{Name: name, Type: declType, PK: pk}
		schema.columns = append(schema.columns, column)
		schema.byName[name] = column
		if pk > 0 {
			pks = append(pks, column)
		}
	}
	if rows.Err() != nil {
		return tableSchema{}, ErrUnavailable
	}
	sort.Slice(pks, func(i, j int) bool { return pks[i].PK < pks[j].PK })
	for _, column := range pks {
		schema.pk = append(schema.pk, column.Name)
	}
	return schema, nil
}

func isBlobType(declType string) bool {
	upper := strings.ToUpper(declType)
	return strings.Contains(upper, "BLOB")
}

func isIntegerType(declType string) bool {
	return strings.Contains(strings.ToUpper(declType), "INT")
}

func isRealType(declType string) bool {
	upper := strings.ToUpper(declType)
	return strings.Contains(upper, "REAL") || strings.Contains(upper, "FLOA") || strings.Contains(upper, "DOUB")
}

func findRefColumn(schema tableSchema) string {
	for _, column := range schema.columns {
		if strings.HasSuffix(column.Name, "_ref") {
			return column.Name
		}
	}
	return ""
}
