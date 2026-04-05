package cli

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/prepin/omarchy-theme-sync/internal/engine"
	"github.com/prepin/omarchy-theme-sync/internal/hook"
	"github.com/prepin/omarchy-theme-sync/internal/integrations"
)

type fakeEngine struct {
	status      engine.Status
	apply       engine.ApplySummary
	detectErr   error
	cleanupErr  error
	applyErr    error
	migrateErr  error
	enableErr   error
	disableErr  error
	migrateOut  []string
	cleanupOut  map[string][]string
	lastEnabled string
}

func (f *fakeEngine) Detect(ctx context.Context) (engine.Status, error) {
	_ = ctx
	if f.detectErr != nil {
		return engine.Status{}, f.detectErr
	}

	return f.status, nil
}

func (f *fakeEngine) EnableIntegration(id string) error {
	f.lastEnabled = id
	return f.enableErr
}

func (f *fakeEngine) DisableIntegration(ctx context.Context, id string, purge bool) error {
	_ = ctx
	_ = id
	_ = purge
	return f.disableErr
}

func (f *fakeEngine) Apply(ctx context.Context, themeName string, target string) (engine.ApplySummary, error) {
	_ = ctx
	_ = themeName
	_ = target
	if f.applyErr != nil {
		return engine.ApplySummary{}, f.applyErr
	}

	return f.apply, nil
}

func (f *fakeEngine) CleanupAll(ctx context.Context, dryRun bool) (map[string][]string, error) {
	_ = ctx
	_ = dryRun
	if f.cleanupErr != nil {
		return nil, f.cleanupErr
	}

	return f.cleanupOut, nil
}

func (f *fakeEngine) MigrateLegacy(apply bool) ([]string, error) {
	_ = apply
	if f.migrateErr != nil {
		return nil, f.migrateErr
	}

	return f.migrateOut, nil
}

func TestHasFlag(t *testing.T) {
	assert.True(t, hasFlag([]string{"--all", "--dry-run"}, "--all"))
	assert.False(t, hasFlag([]string{"--dry-run"}, "--all"))
}

func TestFlagValue(t *testing.T) {
	assert.Equal(t, "zed", flagValue([]string{"--integration", "zed"}, "--integration"))
	assert.Equal(t, "", flagValue([]string{"--integration"}, "--integration"))
	assert.Equal(t, "", flagValue([]string{"--theme", "catppuccin"}, "--integration"))
}

func TestPrintHelpContainsKeyLines(t *testing.T) {
	var out bytes.Buffer

	printHelp(&out)

	content := out.String()
	require.NotEmpty(t, content)
	assert.Contains(t, content, "omarchy-theme-sync")
	assert.Contains(t, content, "cleanup --all")
	assert.Contains(t, content, "delta, lazygit, zed")
}

func TestPrintStatusRendersHookAndIntegrations(t *testing.T) {
	var out bytes.Buffer
	status := engine.Status{
		Hook: hook.Status{FilePath: "/tmp/theme-set", FileExists: true, Installed: true},
		Integrations: []engine.IntegrationStatus{
			{ID: "delta", Enabled: true, Detection: integrations.Detection{Installed: true, Details: "ok"}},
		},
	}

	printStatus(&out, status)

	content := out.String()
	require.NotEmpty(t, content)
	assert.Contains(t, content, "Hook")
	assert.Contains(t, content, "Integrations")
	assert.Contains(t, content, "- delta")
	assert.Contains(t, content, "enabled: true")
}

func TestRunWithEngineUnknownCommandReturnsErrorAndHelp(t *testing.T) {
	fake := &fakeEngine{}
	var out bytes.Buffer

	err := runWithEngine([]string{"nope"}, fake, &out, func() error { return nil })

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown command")
	assert.Contains(t, out.String(), "Usage:")
}

func TestRunWithEngineEnableIntegration(t *testing.T) {
	fake := &fakeEngine{}
	var out bytes.Buffer

	err := runWithEngine([]string{"enable", "zed"}, fake, &out, func() error { return nil })

	require.NoError(t, err)
	assert.Equal(t, "zed", fake.lastEnabled)
	assert.Contains(t, out.String(), "enabled integration: zed")
}

func TestRunWithEngineDetectError(t *testing.T) {
	fake := &fakeEngine{detectErr: errors.New("boom")}
	var out bytes.Buffer

	err := runWithEngine([]string{"detect"}, fake, &out, func() error { return nil })

	require.Error(t, err)
	assert.Contains(t, err.Error(), "boom")
}
