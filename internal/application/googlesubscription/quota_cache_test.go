package googlesubscription

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"omniproxy/internal/application/account"
	"omniproxy/internal/infrastructure/database"
	"omniproxy/internal/provider/antigravity"
)

func cachedQuotaFixture(t *testing.T) (*Service, account.Item, string, antigravity.Quota) {
	t.Helper()
	s, _ := setupService(t)
	item, err := s.accounts.SaveGoogleSubscription(context.Background(), "builtin_google", "", "", quotaCredential())
	if err != nil {
		t.Fatal(err)
	}
	version, err := s.accounts.CatalogVersion(context.Background(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	percent := 76.25
	value := antigravity.Quota{FetchedAt: "2026-10-20T12:00:00Z", Groups: []antigravity.QuotaGroup{{
		Name: "Gemini", Buckets: []antigravity.QuotaBucket{{ID: "gemini-week", Window: "weekly", RemainingPercent: &percent, ResetsAt: "2026-10-25T12:00:00Z"}},
	}}}
	return s, item, version, value
}

func TestGoogleQuotaPersistsAcrossDatabaseReopenAndRetainsMissingFields(t *testing.T) {
	ctx := context.Background()
	s, item, version, value := cachedQuotaFixture(t)
	if _, err := s.quotaCache.Save(ctx, item, version, value); err != nil {
		t.Fatal(err)
	}
	partial := value
	partial.Groups = []antigravity.QuotaGroup{{Name: "Gemini", Buckets: []antigravity.QuotaBucket{{ID: "gemini-week", Window: "weekly"}}}}
	partial.FetchedAt = "2026-10-20T12:01:00Z"
	saved, err := s.quotaCache.Save(ctx, item, version, partial)
	if err != nil || !saved.FromCache || saved.Groups[0].Buckets[0].RemainingPercent == nil || saved.Groups[0].Buckets[0].ResetsAt == "" {
		t.Fatal("partial read erased retained values", saved, err)
	}
	var path string
	if err := s.quotaCache.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.quotaCache.db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(database.Config{Path: filepath.Clean(path)})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err := NewQuotaCache(db).Read(ctx, item, version)
	if err != nil || got == nil || !got.FromCache || *got.Groups[0].Buckets[0].RemainingPercent != 76.25 {
		t.Fatal("reopened database lost quota", got, err)
	}
}

func TestGoogleQuotaSnapshotPersistsGroupDescription(t *testing.T) {
	ctx := context.Background()
	s, item, version, value := cachedQuotaFixture(t)
	value.Groups[0].Name = "Gemini Models"
	value.Groups[0].Description = "Contact your administrator for usage details."
	value.Groups[0].Buckets = []antigravity.QuotaBucket{}
	if _, err := s.quotaCache.Save(ctx, item, version, value); err != nil {
		t.Fatal(err)
	}
	got, err := s.quotaCache.Read(ctx, item, version)
	if err != nil || got == nil || len(got.Groups) != 1 || got.Groups[0].Description != value.Groups[0].Description || len(got.Groups[0].Buckets) != 0 {
		t.Fatal("group description was lost", got, err)
	}
}

func TestGoogleQuotaRetentionRespectsWindowBoundaries(t *testing.T) {
	const fetchedAt = "2026-11-26T12:30:00Z"
	const future = "2026-11-26T17:30:00Z"
	stamp, err := time.Parse(time.RFC3339, fetchedAt)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name            string
		saved, reported string
		missing         string
		wantReset       string
		wantPercent     bool
		wantRetained    bool
	}{
		{name: "at reset without metrics", saved: fetchedAt},
		{name: "explicit expired time stays official", saved: fetchedAt, reported: fetchedAt, wantReset: fetchedAt},
		{name: "future window retained", saved: future, wantReset: future, wantPercent: true, wantRetained: true},
		{name: "new reset cannot anchor old unknown window", reported: future, wantReset: future},
		{name: "missing expired bucket", saved: fetchedAt, missing: "bucket", wantRetained: true},
		{name: "missing expired group", saved: fetchedAt, missing: "group", wantRetained: true},
		{name: "missing future group", saved: future, missing: "group", wantReset: future, wantPercent: true, wantRetained: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := antigravity.Quota{Groups: []antigravity.QuotaGroup{{
				Name: "Claude and GPT models",
				Buckets: []antigravity.QuotaBucket{{
					ID: "third-party-5h", Window: "5h", ResetsAt: tc.saved, RemainingPercent: new(float64),
				}},
			}}}
			next := antigravity.Quota{Groups: []antigravity.QuotaGroup{{
				Name: "Claude and GPT models",
				Buckets: []antigravity.QuotaBucket{{
					ID: "third-party-5h", Window: "5h", ResetsAt: tc.reported,
				}},
			}}}
			switch tc.missing {
			case "bucket":
				next.Groups[0].Buckets = []antigravity.QuotaBucket{}
			case "group":
				next.Groups[0] = antigravity.QuotaGroup{Name: "Gemini Models", Buckets: []antigravity.QuotaBucket{}}
			}
			merged := mergeQuotaSnapshot(old, next, stamp)
			group := merged.Groups[len(merged.Groups)-1]
			if group.Name != old.Groups[0].Name || len(group.Buckets) != 1 {
				t.Fatalf("lost retained quota shape: %+v", merged)
			}
			got := group.Buckets[0]
			if got.ResetsAt != tc.wantReset || (got.RemainingPercent != nil) != tc.wantPercent || merged.FromCache != tc.wantRetained {
				t.Fatalf("unexpected merged window: %+v, retained = %v", got, merged.FromCache)
			}
			if old.Groups[0].Buckets[0].ResetsAt != tc.saved || old.Groups[0].Buckets[0].RemainingPercent == nil {
				t.Fatal("historical snapshot was modified")
			}
		})
	}
}

func TestGoogleQuotaEmptyRefreshKeepsHistoricalSnapshot(t *testing.T) {
	ctx := context.Background()
	s, item, version, previous := cachedQuotaFixture(t)
	previous, err := s.quotaCache.Save(ctx, item, version, previous)
	if err != nil {
		t.Fatal(err)
	}
	next := antigravity.Quota{FetchedAt: "2026-10-25T12:01:00Z", Groups: []antigravity.QuotaGroup{}}
	got, err := s.quotaCache.Save(ctx, item, version, next)
	if err != nil || !got.FromCache || got.FetchedAt != previous.FetchedAt ||
		len(got.Groups) != 1 || len(got.Groups[0].Buckets) != 1 ||
		got.Groups[0].Buckets[0].ResetsAt != previous.Groups[0].Buckets[0].ResetsAt {
		t.Fatalf("empty refresh disguised or cleared historical data: %+v, %v", got, err)
	}
}

func TestGoogleQuotaAuthorizationRotationAndDeletionBoundaries(t *testing.T) {
	for _, change := range []string{"rotate", "relogin", "logout", "email", "delete"} {
		t.Run(change, func(t *testing.T) {
			ctx := context.Background()
			s, item, version, value := cachedQuotaFixture(t)
			if _, err := s.quotaCache.Save(ctx, item, version, value); err != nil {
				t.Fatal(err)
			}
			var err error
			switch change {
			case "rotate":
				_, err = s.accounts.RotateGoogleCredentials(ctx, item, quotaCredential())
			case "relogin":
				_, err = s.accounts.SaveGoogleSubscription(ctx, item.ProviderID, item.ID, "", quotaCredential())
			case "logout":
				_, err = s.accounts.LogoutGoogleSubscription(ctx, item.ID)
			case "email":
				_, err = s.quotaCache.db.Exec(`UPDATE accounts SET auth_email='other@example.invalid' WHERE id=?`, item.ID)
			case "delete":
				_, err = s.quotaCache.db.Exec(`DELETE FROM accounts WHERE id=?`, item.ID)
			}
			if err != nil {
				t.Fatal(err)
			}
			if change == "delete" {
				var count int
				if err := s.quotaCache.db.QueryRow(`SELECT COUNT(*) FROM google_subscription_quota_snapshots`).Scan(&count); err != nil || count != 0 {
					t.Fatal("orphan quota persisted", err)
				}
				return
			}
			got, err := s.CachedQuota(ctx, item.ID)
			if err != nil || (got != nil) != (change == "rotate") {
				t.Fatal("quota crossed authorization or identity boundary", got, err)
			}
		})
	}
}

func TestGoogleQuotaOldInvalidAndChangedWindowCannotOverwrite(t *testing.T) {
	ctx := context.Background()
	s, item, version, value := cachedQuotaFixture(t)
	if _, err := s.quotaCache.Save(ctx, item, version, value); err != nil {
		t.Fatal(err)
	}
	stale := value
	stale.FetchedAt = "2026-10-20T11:59:59.999999999Z"
	got, err := s.quotaCache.Save(ctx, item, version, stale)
	if err != nil || !got.FromCache || got.FetchedAt == stale.FetchedAt {
		t.Fatal("older quota replaced latest", got, err)
	}
	next := value
	next.FetchedAt = "2026-10-20T12:00:00.000000001Z"
	next.Groups = []antigravity.QuotaGroup{{Name: "Gemini", Buckets: []antigravity.QuotaBucket{{ID: "gemini-week", Window: "weekly", ResetsAt: "2026-11-01T12:00:00Z"}}}}
	got, err = s.quotaCache.Save(ctx, item, version, next)
	if err != nil || got.Groups[0].Buckets[0].RemainingPercent != nil {
		t.Fatal("new window inherited old percentage", got, err)
	}
	bad := next
	bad.FetchedAt = time.Now().Format(time.RFC3339Nano)
	percent := 101.0
	bad.Groups[0].Buckets[0].RemainingPercent = &percent
	if _, err := s.quotaCache.Save(ctx, item, version, bad); err == nil {
		t.Fatal("invalid percentage saved")
	}
	if _, err := s.quotaCache.db.Exec(`UPDATE google_subscription_quota_snapshots SET snapshot_json='{"fetchedAt":"bad","token":"private-marker"}'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CachedQuota(ctx, item.ID); antigravity.ErrorCode(err) != "quota_cache_unavailable" {
		t.Fatal("malformed snapshot accepted", err)
	}
}
