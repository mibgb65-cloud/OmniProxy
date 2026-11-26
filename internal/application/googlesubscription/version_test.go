package googlesubscription

import (
	"context"
	"testing"
	"time"

	"omniproxy/internal/provider/antigravity"
)

func TestUseAtRejectsChangedAccountBeforeRefresh(t *testing.T) {
	manager, refreshes := setupService(t)
	cred := antigravity.Credentials{OAuthConfig: clientConfig(), AccessToken: "placeholder-access", RefreshToken: "placeholder-refresh", ExpiresAt: time.Now().Add(-time.Minute), Subject: "1001", Email: "person@example.test", Project: "test-project", Plan: "test-tier"}
	item, err := manager.accounts.SaveGoogleSubscription(context.Background(), "builtin_google", "", "", cred)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	err = manager.UseAt(context.Background(), item.ID, "stale-version", func(antigravity.Credentials) error { called = true; return nil })
	if err == nil || called || refreshes.Load() != 0 {
		t.Fatal("stale account used or refreshed", err)
	}
}

func TestAccountSwitchBlocksInferenceButKeepsManagementAccess(t *testing.T) {
	manager, refreshes := setupService(t)
	ctx := context.Background()
	cred := antigravity.Credentials{
		OAuthConfig: clientConfig(), AccessToken: "placeholder-access", RefreshToken: "placeholder-refresh",
		ExpiresAt: time.Now().Add(-time.Minute), Subject: "1001", Email: "person@example.test", Project: "test-project", Plan: "test-tier",
	}
	item, err := manager.accounts.SaveGoogleSubscription(ctx, "builtin_google", "", "", cred)
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := manager.accounts.SetEnabled(ctx, item.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	consume := func(antigravity.Credentials) error { called++; return nil }
	for _, version := range []string{"", item.UpdatedAt, disabled.UpdatedAt} {
		if err := manager.UseAt(ctx, item.ID, version, consume); err == nil || called != 0 || refreshes.Load() != 0 {
			t.Fatalf("disabled account was used or refreshed: %v", err)
		}
	}
	updated, err := manager.Refresh(ctx, item.ID)
	if err != nil || updated.Enabled || updated.AuthState != "authenticated" || refreshes.Load() != 1 {
		t.Fatalf("refresh changed the switch or lost authorization: %v", err)
	}
	enabled, err := manager.accounts.SetEnabled(ctx, item.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.UseAt(ctx, item.ID, enabled.UpdatedAt, consume); err != nil || called != 1 {
		t.Fatalf("enabled account was not available: %v", err)
	}
}
