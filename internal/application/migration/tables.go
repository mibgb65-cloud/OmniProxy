package migration

import (
	"strings"
)

const (
	accountsSection         = "accounts"
	agentConnectionsSection = "agent_connections"
)

// configTables are always exported in this order; providers and accounts are
// written separately before them so foreign keys resolve on import.
var configTables = []string{
	"stepfun_account_options",
	"kimi_account_options",
	"minimax_account_options",
	"mimo_account_options",
	"google_project_bindings",
	"account_models",
	"model_routes",
	"model_provider_preferences",
	"model_effort_pins",
	"routing_settings",
	"model_exposure",
	"codex_settings",
	"gateway_failover_settings",
	"proxy_settings",
	"mimo_settings",
	"stepfun_settings",
	"kimi_settings",
	"river_settings",
	"google_settings",
	"request_retention",
}

// historyTables are imported only when the target has no usage history yet.
var historyTables = []string{
	"request_records",
	"request_attempts",
	"usage_buckets",
	"usage_totals",
	"usage_provider_models",
	"usage_accounts",
	"dashboard_buckets",
	"dashboard_meta",
}

const requestContentsTable = "request_contents"

// accountScopedTables hold rows that belong to an account; rows for skipped
// duplicate accounts are not imported and must not overwrite target state.
var accountScopedTables = map[string]bool{
	"stepfun_account_options": true,
	"kimi_account_options":    true,
	"minimax_account_options": true,
	"mimo_account_options":    true,
	"google_project_bindings": true,
	"account_models":          true,
}

func isHistoryTable(name string) bool {
	for _, table := range historyTables {
		if table == name {
			return true
		}
	}
	return false
}

func isKnownTable(name string) bool {
	if name == "providers" || name == requestContentsTable {
		return true
	}
	for _, table := range configTables {
		if table == name {
			return true
		}
	}
	return isHistoryTable(name)
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func dedupeCodes(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}
