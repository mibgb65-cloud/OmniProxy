package activity

import (
	"context"
	"testing"

	"omniproxy/internal/core/agentendpoint"
	"omniproxy/internal/core/proxy"
)

func TestAntigravityCLIUsageSurvivesRequestRemovalAndDeduplicatesSnapshots(t *testing.T) {
	ctx := context.Background()
	s := fixture(t)
	cli := event(1, "cli@example.invalid", "account")
	cli.Client = agentendpoint.AntigravityCLI
	cache := int64(10)
	cli.Usage = proxy.UsageSnapshot{Input: 30, InputKnown: true, CachedInput: &cache}
	for range 2 {
		if err := s.Begin(ctx, cli); err != nil {
			t.Fatal(err)
		}
		if err := s.Update(ctx, cli); err != nil {
			t.Fatal(err)
		}
	}
	cli.Usage.Output, cli.Usage.OutputKnown, cli.Usage.Complete = 7, true, true
	record(t, s, cli)
	desktop := event(2, "cli@example.invalid", "account")
	desktop.Client, desktop.Usage = "antigravity", cli.Usage
	record(t, s, desktop)
	unknown := event(3, "cli@example.invalid", "account")
	unknown.Client = agentendpoint.AntigravityCLI
	unknown.State, unknown.StatusCode = "failed", 503
	record(t, s, unknown)
	if _, err := s.db.Exec(`DELETE FROM request_records`); err != nil {
		t.Fatal(err)
	}
	usage, err := s.Usage(ctx)
	got := usage.AntigravityCLI
	if err != nil || got == nil || got.Total.Requests != 2 || got.Total.CompleteUsage != 1 ||
		got.Total.TotalTokens != "37" || got.Cache.CachedInputTokens != "10" || got.Cache.KnownRequests != 1 ||
		got.InputKnown != 1 || got.OutputKnown != 1 || usage.AllTime.TotalTokens != "74" {
		t.Fatalf("usage = %+v, err = %v", got, err)
	}
}
