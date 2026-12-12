package agentconfig

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	catalog "omniproxy/internal/core/modelcatalog"
)

type scopedCodexCatalog struct {
	*changingCatalog
	visible []catalog.Entry
}

func (c *scopedCodexCatalog) CodexCatalog(context.Context) ([]catalog.Entry, error) {
	return c.visible, nil
}

func TestManagedCodexCatalogKeepsSelectionsAcrossModes(t *testing.T) {
	ctx := t.Context()
	for _, provider := range []string{"openai", "existing"} {
		t.Run(provider, func(t *testing.T) {
			s, original := catalogFixture(t)
			s.SetCodexVersion("codex-cli 0.157.1")
			before := []byte("model_provider='" + provider + "'\nmodel='gpt-old(OpenAI)'\n")
			if err := os.MkdirAll(filepath.Dir(s.paths.Codex), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(s.paths.Codex, before, 0600); err != nil {
				t.Fatal(err)
			}
			original.entries = []catalog.Entry{{ID: "gpt-old(OpenAI)"}, {ID: "third"}, {ID: "excluded"}}
			input := Input{Client: "codex", Revision: digest(before, true)}
			if provider == "openai" {
				input.ModelIDs = []string{"gpt-old(OpenAI)", "third"}
			}
			if _, err := s.Apply(ctx, input); err != nil {
				t.Fatal(err)
			}
			all := []catalog.Entry{
				{ID: "gpt-old", Name: "Official Model", ProviderKind: "openai", ProviderID: "builtin_openai"},
				{ID: "third(Provider)", Name: "third(Provider)", LogicalID: "third", ProviderKind: "river"},
				{ID: "excluded", Name: "Other Model", ProviderKind: "openai"},
			}
			source := &scopedCodexCatalog{changingCatalog: original}
			s.catalog = source
			for _, entries := range [][]catalog.Entry{all, all[:1], all} {
				source.visible = entries
				if err := s.RefreshCatalog(ctx); err != nil {
					t.Fatal(err)
				}
				current, err := s.ConfiguredModels(ctx, "codex")
				want := len(entries)
				if provider == "openai" && want == 3 {
					want = 2
				}
				if err != nil || current.DefaultModel != "gpt-old" || len(current.Models) != want {
					t.Fatalf("wrong configured catalog: %+v %v", current, err)
				}
				body, err := os.ReadFile(s.paths.Codex)
				if err != nil || existingModel("codex", body) != "gpt-old" {
					t.Fatal("old suffix remained on disk", err)
				}
				preview, err := s.PreviewPlan(ctx, Input{Client: "codex", Revision: digest(body, true)})
				if err != nil || len(preview.Models) != len(entries) || preview.DefaultModel != "gpt-old" {
					t.Fatal("wrong preview", err)
				}
			}
			if _, err := s.Restore(ctx, "codex"); err != nil {
				t.Fatal(err)
			}
			restored, err := os.ReadFile(s.paths.Codex)
			if err != nil || string(restored) != string(before) {
				t.Fatal("original config changed", err)
			}
		})
	}
}
