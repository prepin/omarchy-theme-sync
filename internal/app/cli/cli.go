package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/prepin/omarchy-theme-sync/internal/app/tui"
	"github.com/prepin/omarchy-theme-sync/internal/engine"
)

type engineAPI interface {
	Detect(ctx context.Context) (engine.Status, error)
	EnableIntegration(id string) error
	DisableIntegration(ctx context.Context, id string, purge bool) error
	Apply(ctx context.Context, themeName string, target string) (engine.ApplySummary, error)
	CleanupAll(ctx context.Context, dryRun bool) (map[string][]string, error)
	MigrateLegacy(apply bool) ([]string, error)
}

func Run(args []string) error {
	eng, err := engine.New()
	if err != nil {
		return err
	}

	return runWithEngine(args, eng, os.Stdout, func() error {
		return tui.Run(eng)
	})
}

func runWithEngine(args []string, eng engineAPI, out io.Writer, tuiRun func() error) error {

	if len(args) == 0 {
		printHelp(out)
		return nil
	}

	ctx := context.Background()

	switch args[0] {
	case "tui":
		return tuiRun()
	case "detect", "status":
		st, err := eng.Detect(ctx)
		if err != nil {
			return err
		}
		printStatus(out, st)
		return nil
	case "enable":
		if len(args) < 2 {
			return fmt.Errorf("usage: omarchy-theme-sync enable <integration>")
		}
		if err := eng.EnableIntegration(args[1]); err != nil {
			return err
		}
		fmt.Fprintf(out, "enabled integration: %s\n", args[1])
		return nil
	case "disable":
		if len(args) < 2 {
			return fmt.Errorf("usage: omarchy-theme-sync disable <integration> [--purge]")
		}
		purge := hasFlag(args[2:], "--purge")
		if err := eng.DisableIntegration(ctx, args[1], purge); err != nil {
			return err
		}
		fmt.Fprintf(out, "disabled integration: %s\n", args[1])
		return nil
	case "apply":
		theme := flagValue(args[1:], "--theme")
		target := flagValue(args[1:], "--integration")
		summary, err := eng.Apply(ctx, theme, target)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "applied theme: %s\n", summary.ThemeName)
		if len(summary.Applied) > 0 {
			sort.Strings(summary.Applied)
			fmt.Fprintf(out, "success: %s\n", strings.Join(summary.Applied, ", "))
		} else {
			fmt.Fprintln(out, "success: none (no enabled integrations matched)")
		}
		if len(summary.Failed) > 0 {
			keys := make([]string, 0, len(summary.Failed))
			for k := range summary.Failed {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, id := range keys {
				fmt.Fprintf(out, "failed: %s -> %s\n", id, summary.Failed[id])
			}
			return fmt.Errorf("one or more integrations failed")
		}
		return nil
	case "hook":
		if len(args) < 3 || args[1] != "theme-set" {
			return fmt.Errorf("usage: omarchy-theme-sync hook theme-set <theme>")
		}
		summary, err := eng.Apply(ctx, args[2], "")
		if err != nil {
			return err
		}
		if len(summary.Failed) > 0 {
			return fmt.Errorf("hook apply completed with failures")
		}
		return nil
	case "cleanup":
		dryRun := hasFlag(args[1:], "--dry-run")
		all := hasFlag(args[1:], "--all")
		if !all {
			return fmt.Errorf("usage: omarchy-theme-sync cleanup --all [--dry-run]")
		}
		results, err := eng.CleanupAll(ctx, dryRun)
		if err != nil {
			return err
		}
		if dryRun {
			fmt.Fprintln(out, "cleanup dry-run:")
		} else {
			fmt.Fprintln(out, "cleanup completed:")
		}
		ids := make([]string, 0, len(results))
		for id := range results {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			fmt.Fprintf(out, "- %s:\n", id)
			for _, path := range results[id] {
				fmt.Fprintf(out, "  %s\n", path)
			}
		}
		return nil
	case "migrate":
		if !hasFlag(args[1:], "--from-legacy") {
			return fmt.Errorf("usage: omarchy-theme-sync migrate --from-legacy [--apply]")
		}
		apply := hasFlag(args[1:], "--apply")
		findings, err := eng.MigrateLegacy(apply)
		if err != nil {
			return err
		}
		for _, line := range findings {
			fmt.Fprintf(out, "- %s\n", line)
		}
		return nil
	case "help", "--help", "-h":
		printHelp(out)
		return nil
	default:
		printHelp(out)
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printStatus(out io.Writer, st engine.Status) {
	fmt.Fprintln(out, "Hook")
	fmt.Fprintf(out, "- file: %s\n", st.Hook.FilePath)
	fmt.Fprintf(out, "- exists: %t\n", st.Hook.FileExists)
	fmt.Fprintf(out, "- installed: %t\n", st.Hook.Installed)
	fmt.Fprintln(out)

	fmt.Fprintln(out, "Integrations")
	for _, integration := range st.Integrations {
		fmt.Fprintf(out, "- %s\n", integration.ID)
		fmt.Fprintf(out, "  enabled: %t\n", integration.Enabled)
		fmt.Fprintf(out, "  installed: %t\n", integration.Detection.Installed)
		fmt.Fprintf(out, "  details: %s\n", integration.Detection.Details)
	}
}

func printHelp(out io.Writer) {
	fmt.Fprint(out, `omarchy-theme-sync

Usage:
  omarchy-theme-sync <command> [options]

Commands:
  tui
  detect
  status
  enable <integration>
  disable <integration> [--purge]
  apply [--theme <name>] [--integration <id>]
  hook theme-set <theme>
  cleanup --all [--dry-run]
  migrate --from-legacy [--apply]
  help

Integrations:
  delta, lazygit, zed
`)
}

func hasFlag(args []string, name string) bool {
	for _, arg := range args {
		if arg == name {
			return true
		}
	}

	return false
}

func flagValue(args []string, name string) string {
	for i := 0; i < len(args); i++ {
		if args[i] == name && i+1 < len(args) {
			return args[i+1]
		}
	}

	return ""
}
