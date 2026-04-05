package engine

import (
	"context"
	"fmt"
	"sort"

	"github.com/prepin/omarchy-theme-sync/internal/hook"
	"github.com/prepin/omarchy-theme-sync/internal/integrations"
	"github.com/prepin/omarchy-theme-sync/internal/integrations/delta"
	lazygitintegration "github.com/prepin/omarchy-theme-sync/internal/integrations/lazygit"
	"github.com/prepin/omarchy-theme-sync/internal/integrations/zed"
	"github.com/prepin/omarchy-theme-sync/internal/palette"
	"github.com/prepin/omarchy-theme-sync/internal/state"
)

type Engine struct {
	configStore *state.ConfigStore
	ownedStore  *state.OwnedStore
	hookManager *hook.Manager
	adapters    map[string]integrations.Integration
}

type IntegrationStatus struct {
	ID          string
	Description string
	Enabled     bool
	Detection   integrations.Detection
}

type Status struct {
	Hook         hook.Status
	Integrations []IntegrationStatus
}

type ApplySummary struct {
	ThemeName string
	Applied   []string
	Failed    map[string]string
}

func New() (*Engine, error) {
	paths, err := state.DefaultPaths()
	if err != nil {
		return nil, err
	}

	hookManager, err := hook.NewManager()
	if err != nil {
		return nil, err
	}

	return &Engine{
		configStore: state.NewConfigStore(paths),
		ownedStore:  state.NewOwnedStore(paths),
		hookManager: hookManager,
		adapters: map[string]integrations.Integration{
			"delta":   delta.New(),
			"lazygit": lazygitintegration.New(),
			"zed":     zed.New(),
		},
	}, nil
}

func (e *Engine) Detect(ctx context.Context) (Status, error) {
	cfg, err := e.configStore.Load()
	if err != nil {
		return Status{}, err
	}

	hookStatus, err := e.hookManager.CurrentStatus()
	if err != nil {
		return Status{}, err
	}

	integrationsList := make([]IntegrationStatus, 0, len(e.adapters))
	for _, id := range e.sortedIDs() {
		adapter := e.adapters[id]
		icfg := cfg.Integrations[id]
		integrationsList = append(integrationsList, IntegrationStatus{
			ID:          id,
			Description: adapter.Description(),
			Enabled:     icfg.Enabled,
			Detection:   adapter.Detect(ctx),
		})
	}

	return Status{Hook: hookStatus, Integrations: integrationsList}, nil
}

func (e *Engine) EnableIntegration(id string) error {
	if _, ok := e.adapters[id]; !ok {
		return fmt.Errorf("unsupported integration %q", id)
	}

	cfg, err := e.configStore.Load()
	if err != nil {
		return err
	}

	icfg := cfg.Integrations[id]
	icfg.Enabled = true
	if id == "lazygit" && icfg.Mode == "" {
		icfg.Mode = "wrapper"
	}
	cfg.Integrations[id] = icfg

	if err := e.configStore.Save(cfg); err != nil {
		return err
	}

	if err := e.hookManager.EnsureInstalled(); err != nil {
		return err
	}

	return nil
}

func (e *Engine) DisableIntegration(ctx context.Context, id string, purge bool) error {
	adapter, ok := e.adapters[id]
	if !ok {
		return fmt.Errorf("unsupported integration %q", id)
	}

	cfg, err := e.configStore.Load()
	if err != nil {
		return err
	}

	owned, err := e.ownedStore.Load()
	if err != nil {
		return err
	}

	icfg := cfg.Integrations[id]
	icfg.Enabled = false
	cfg.Integrations[id] = icfg
	if err := e.configStore.Save(cfg); err != nil {
		return err
	}

	removed, err := adapter.Cleanup(ctx, owned.Files[id], purge)
	if err != nil {
		return err
	}

	if len(removed) > 0 {
		owned.Files[id] = filterOut(owned.Files[id], removed)
		if err := e.ownedStore.Save(owned); err != nil {
			return err
		}
	}

	if !anyEnabled(cfg) {
		if err := e.hookManager.RemoveBlock(); err != nil {
			return err
		}
	}

	return nil
}

func (e *Engine) Apply(ctx context.Context, themeName string, target string) (ApplySummary, error) {
	cfg, err := e.configStore.Load()
	if err != nil {
		return ApplySummary{}, err
	}

	loadedPalette, err := palette.Load(themeName)
	if err != nil {
		return ApplySummary{}, err
	}

	owned, err := e.ownedStore.Load()
	if err != nil {
		return ApplySummary{}, err
	}

	summary := ApplySummary{
		ThemeName: loadedPalette.ThemeName,
		Applied:   []string{},
		Failed:    map[string]string{},
	}

	for _, id := range e.sortedIDs() {
		if target != "" && target != id {
			continue
		}

		adapter := e.adapters[id]
		icfg := cfg.Integrations[id]
		if !icfg.Enabled {
			continue
		}

		paths, err := adapter.Apply(ctx, loadedPalette, integrations.ApplyOptions{Mode: icfg.Mode})
		if err != nil {
			summary.Failed[id] = err.Error()
			continue
		}

		if len(paths) > 0 {
			owned.Files[id] = uniqueAppend(owned.Files[id], paths)
		}
		summary.Applied = append(summary.Applied, id)
	}

	if err := e.ownedStore.Save(owned); err != nil {
		return ApplySummary{}, err
	}

	return summary, nil
}

func (e *Engine) CleanupAll(ctx context.Context, dryRun bool) (map[string][]string, error) {
	owned, err := e.ownedStore.Load()
	if err != nil {
		return nil, err
	}

	result := map[string][]string{}
	for _, id := range e.sortedIDs() {
		files := owned.Files[id]
		if len(files) == 0 {
			continue
		}

		result[id] = append([]string{}, files...)

		if !dryRun {
			adapter := e.adapters[id]
			removed, cleanupErr := adapter.Cleanup(ctx, files, true)
			if cleanupErr != nil {
				return nil, cleanupErr
			}
			owned.Files[id] = filterOut(files, removed)
		}
	}

	if !dryRun {
		if err := e.ownedStore.Save(owned); err != nil {
			return nil, err
		}

		_ = e.hookManager.RemoveBlock()
	}

	return result, nil
}

func (e *Engine) MigrateLegacy(apply bool) ([]string, error) {
	hookStatus, err := e.hookManager.CurrentStatus()
	if err != nil {
		return nil, err
	}

	findings := []string{}
	if hookStatus.FileExists {
		findings = append(findings, fmt.Sprintf("found Omarchy theme hook file at %s", hookStatus.FilePath))
	} else {
		findings = append(findings, "no Omarchy theme hook file found")
	}

	if apply {
		if err := e.hookManager.EnsureInstalled(); err != nil {
			return findings, err
		}
		findings = append(findings, "installed managed omarchy-theme-sync hook block")
	}

	return findings, nil
}

func (e *Engine) EnsureHook() error {
	return e.hookManager.EnsureInstalled()
}

func (e *Engine) sortedIDs() []string {
	ids := make([]string, 0, len(e.adapters))
	for id := range e.adapters {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	return ids
}

func anyEnabled(cfg state.Config) bool {
	for _, icfg := range cfg.Integrations {
		if icfg.Enabled {
			return true
		}
	}

	return false
}

func uniqueAppend(base []string, extra []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(base)+len(extra))
	for _, value := range base {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}

	for _, value := range extra {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}

	return out
}

func filterOut(base []string, removed []string) []string {
	ban := map[string]struct{}{}
	for _, value := range removed {
		ban[value] = struct{}{}
	}

	out := make([]string, 0, len(base))
	for _, value := range base {
		if _, ok := ban[value]; !ok {
			out = append(out, value)
		}
	}

	return out
}
