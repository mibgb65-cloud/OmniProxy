package activity

import (
	"context"
	"database/sql"
	"strconv"

	"omniproxy/internal/core/agentendpoint"
)

type ClientUsage struct {
	Total       Summary    `json:"total"`
	InputKnown  int        `json:"inputKnown"`
	OutputKnown int        `json:"outputKnown"`
	Cache       CacheUsage `json:"cache"`
}

// 客户端聚合复用账本的用量差值；目前只发布有独立接入身份的 Antigravity CLI。
func addClientUsage(ctx context.Context, tx *sql.Tx, client string, d accountUsageDelta) error {
	if client != agentendpoint.AntigravityCLI || d == (accountUsageDelta{}) {
		return nil
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO usage_client_totals(client_id,requests,input_tokens,output_tokens,completed_usage,input_known,output_known,cached_tokens,cached_known)
		VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(client_id) DO UPDATE SET
		requests=requests+excluded.requests,input_tokens=input_tokens+excluded.input_tokens,output_tokens=output_tokens+excluded.output_tokens,
		completed_usage=completed_usage+excluded.completed_usage,input_known=input_known+excluded.input_known,output_known=output_known+excluded.output_known,
		cached_tokens=cached_tokens+excluded.cached_tokens,cached_known=cached_known+excluded.cached_known`,
		client, d.requests, d.input, d.output, d.completed, d.inputKnown, d.outputKnown, d.cached, d.cachedKnown)
	return err
}

func (s *Service) antigravityCLIUsage(ctx context.Context) (ClientUsage, error) {
	var result ClientUsage
	var input, output, requests, complete, cached int64
	err := s.db.QueryRowContext(ctx, `SELECT input_tokens,output_tokens,requests,completed_usage,input_known,output_known,cached_tokens,cached_known
		FROM usage_client_totals WHERE client_id=?`, agentendpoint.AntigravityCLI).
		Scan(&input, &output, &requests, &complete, &result.InputKnown, &result.OutputKnown, &cached, &result.Cache.KnownRequests)
	if err != nil && err != sql.ErrNoRows {
		return ClientUsage{}, ErrUnavailable
	}
	result.Total = summary(input, output, requests, complete)
	result.Cache.CachedInputTokens = strconv.FormatInt(cached, 10)
	return result, nil
}
