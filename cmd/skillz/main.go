package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/tzoght/agentic-skillz/internal/artifacts"
	"github.com/tzoght/agentic-skillz/internal/config"
	"github.com/tzoght/agentic-skillz/internal/doctor"
	"github.com/tzoght/agentic-skillz/internal/install"
	"github.com/tzoght/agentic-skillz/internal/sync"
	"github.com/tzoght/agentic-skillz/internal/tui"
	"github.com/tzoght/agentic-skillz/internal/validate"
)

var (
	flagVault      string
	flagItem       string
	flagDryRun     bool
	flagOnly       string
	flagNoPrune    bool
	flagTool       string
	flagKind       string
	flagManaged    bool
	flagRemote     string
	flagForce      bool
	flagIn         string
	flagIgnoreCase bool
)

func main() {
	cfg := config.Load()
	root := buildRoot(cfg)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func buildRoot(cfg *config.Config) *cobra.Command {
	root := &cobra.Command{
		Use:   "skillz",
		Short: "Manage AI-tool skills, commands, and rules via 1Password",
		Long: `skillz treats a 1Password vault item as the canonical source of truth for
AI-tool-agnostic skills, commands, and rules. It syncs artifacts into
Claude Code (.claude/) and Cursor (.cursor/).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			if isTerminal() {
				arts, err := artifacts.LoadFromDisk(cfg.RepoDir)
				if err != nil {
					fmt.Fprintf(os.Stderr, "warning: %v\n", err)
				}
				return tui.Run(cfg, arts)
			}
			return cmd.Help()
		},
	}

	root.PersistentFlags().StringVar(&flagVault, "vault", "", "1Password vault name (env: OP_VAULT)")
	root.PersistentFlags().StringVar(&flagItem, "item", "", "1Password item name (env: OP_ITEM)")
	root.PersistentFlags().BoolVar(&flagDryRun, "dry-run", false, "show what would change without writing")

	root.AddCommand(
		buildShellCmd(cfg),
		buildSyncCmd(cfg),
		buildInstallCmd(cfg),
		buildInstalledCmd(cfg),
		buildDoctorCmd(cfg),
		buildUpdateCmd(),
		buildAddCmd(cfg),
		buildListCmd(cfg),
		buildValidateCmd(cfg),
		buildEnableCmd(cfg),
		buildDisableCmd(cfg),
		buildSearchCmd(cfg),
	)

	return root
}

func applyGlobalFlags(cfg *config.Config) {
	cfg.WithVault(flagVault).WithItem(flagItem)
	cfg.DryRun = flagDryRun
}

// ── shell ─────────────────────────────────────────────────────────────────────

func buildShellCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "shell",
		Short: "Launch the interactive Bubbletea TUI",
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			arts, _ := artifacts.LoadFromDisk(cfg.RepoDir)
			return tui.Run(cfg, arts)
		},
	}
}

// ── sync ──────────────────────────────────────────────────────────────────────

func buildSyncCmd(cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Fetch from 1Password and render native trees",
		Long: `Fetches artifacts from 1Password and writes them to shared/, then renders
tool-specific native trees (.claude/, .cursor/).

Use --check (or --dry-run) to preview changes without writing.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			dryRun := flagDryRun
			if v, _ := cmd.Flags().GetBool("check"); v {
				dryRun = true
			}
			if flagOnly != "" {
				var err error
				cfg, err = cfg.WithOnlyTool(flagOnly)
				if err != nil {
					return err
				}
			}
			s := sync.New(cfg)
			result, err := s.Sync(dryRun, cfg.Tools)
			if err != nil {
				return err
			}
			printSyncResult(result, dryRun)
			if dryRun && result.HasDrift() {
				os.Exit(1)
			}
			return nil
		},
	}
	cmd.Flags().Bool("check", false, "exit non-zero on drift (implies --dry-run)")
	cmd.Flags().StringVar(&flagOnly, "only", "", "target only this tool (claude|cursor)")
	return cmd
}

func printSyncResult(r *sync.Result, dryRun bool) {
	prefix := ""
	if dryRun {
		prefix = "[dry-run] "
	}
	for _, ch := range r.Changes {
		switch ch.Status {
		case sync.StatusNew:
			fmt.Printf("  %s+ %s\n", prefix, ch.Path)
		case sync.StatusModified:
			fmt.Printf("  %s~ %s\n", prefix, ch.Path)
		case sync.StatusUnchanged:
			// silent for unchanged
		}
	}
	for _, s := range r.Skipped {
		fmt.Printf("  %sskip %s\n", prefix, s)
	}
	if r.DriftCount == 0 {
		fmt.Println("  everything is up to date")
	} else {
		fmt.Printf("  %d file(s) %s\n", r.DriftCount, map[bool]string{true: "would change", false: "changed"}[dryRun])
	}
}

// ── install ───────────────────────────────────────────────────────────────────

func buildInstallCmd(cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Copy in-repo native trees into ~/.<tool>",
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			if flagOnly != "" {
				var err error
				cfg, err = cfg.WithOnlyTool(flagOnly)
				if err != nil {
					return err
				}
			}
			inst := install.New(cfg)
			entries, err := inst.Install(flagDryRun, flagNoPrune, cfg.Tools)
			if err != nil {
				return err
			}
			printInstallEntries(entries, flagDryRun)
			return nil
		},
	}
	cmd.Flags().StringVar(&flagOnly, "only", "", "target only this tool (claude|cursor)")
	cmd.Flags().BoolVar(&flagNoPrune, "no-prune", false, "leave home files absent from repo")
	return cmd
}

func printInstallEntries(entries []install.Entry, dryRun bool) {
	prefix := ""
	if dryRun {
		prefix = "[dry-run] "
	}
	for _, e := range entries {
		switch e.Status {
		case install.InSync:
			// silent
		case install.OnlyInRepo:
			fmt.Printf("  %s+ copy   %s:%s\n", prefix, e.Tool, e.Name)
		case install.Changed:
			fmt.Printf("  %s~ update %s:%s\n", prefix, e.Tool, e.Name)
		case install.OnlyInHome:
			fmt.Printf("  %sx prune  %s:%s\n", prefix, e.Tool, e.Name)
		}
	}
}

// ── installed ─────────────────────────────────────────────────────────────────

func buildInstalledCmd(cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "installed",
		Short: "List artifacts deployed under ~/.<tool> vs in-repo trees",
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			if flagTool != "" {
				var err error
				cfg, err = cfg.WithOnlyTool(flagTool)
				if err != nil {
					return err
				}
			}
			inst := install.New(cfg)
			entries, err := inst.Diff(cfg.Tools)
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "TOOL\tKIND\tNAME\tSTATUS\tEXPECTED\tINSTALLED")
			for _, e := range entries {
				if flagKind != "" && e.Kind != flagKind {
					continue
				}
				if flagManaged && e.Status == install.OnlyInHome {
					continue
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", e.Tool, e.Kind, e.Name, e.Status, shortHash(e.ExpectedHash), shortHash(e.InstalledHash))
			}
			w.Flush()
			return nil
		},
	}
	cmd.Flags().StringVar(&flagTool, "tool", "", "filter by tool")
	cmd.Flags().StringVar(&flagKind, "kind", "", "filter by kind")
	cmd.Flags().BoolVar(&flagManaged, "managed", false, "only repo-managed artifacts")
	return cmd
}

// ── doctor ────────────────────────────────────────────────────────────────────

func buildDoctorCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Print environment readiness and drift status",
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			report, err := doctor.Run(cfg)
			if err != nil {
				return err
			}
			report.Print()
			return nil
		},
	}
}

// ── update ────────────────────────────────────────────────────────────────────

func buildUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Pull the latest changes (fast-forward only)",
		RunE: func(cmd *cobra.Command, args []string) error {
			remote := flagRemote
			if remote == "" {
				remote = "origin"
			}
			out, err := exec.Command("git", "status", "--porcelain").Output()
			if err != nil {
				return fmt.Errorf("git status: %w", err)
			}
			if strings.TrimSpace(string(out)) != "" && !flagForce {
				return fmt.Errorf("working tree is dirty; commit or stash, or use --force")
			}
			if _, err := exec.Command("git", "pull", "--ff-only", remote).Output(); err != nil {
				return fmt.Errorf("git pull: %w", err)
			}
			fmt.Println("Updated successfully.")
			return nil
		},
	}
	cmd.Flags().StringVar(&flagRemote, "remote", "origin", "remote name")
	cmd.Flags().BoolVar(&flagForce, "force", false, "allow pull on dirty tree")
	return cmd
}

// ── add ───────────────────────────────────────────────────────────────────────

func buildAddCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "add <kind> <name>",
		Short: "Scaffold a new artifact under shared/",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			kind := artifacts.Kind(strings.ToLower(args[0]))
			name := strings.ToLower(args[1])

			var valid bool
			for _, k := range artifacts.AllKinds {
				if k == kind {
					valid = true
					break
				}
			}
			if !valid {
				return fmt.Errorf("unknown kind %q (valid: skill, command, rule)", args[0])
			}

			a := artifacts.Artifact{
				Name:    name,
				Kind:    kind,
				Content: fmt.Sprintf("# %s\n\nDescribe this %s here.\n", name, kind),
			}
			path := cfg.RepoDir + "/" + a.SharedPath()
			if err := ensureWrite(path, a.Content); err != nil {
				return err
			}
			fmt.Printf("Created %s\nEdit the file, then run: skillz sync\n", path)
			return nil
		},
	}
}

// ── list ──────────────────────────────────────────────────────────────────────

func buildListCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "list [skill|command|rule]",
		Short: "List artifacts under shared/",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			all, err := artifacts.LoadFromDisk(cfg.RepoDir)
			if err != nil {
				return err
			}
			kindFilter := artifacts.Kind("")
			if len(args) == 1 {
				kindFilter = artifacts.Kind(strings.ToLower(args[0]))
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "KIND\tNAME\tDESCRIPTION")
			for _, a := range all {
				if kindFilter != "" && a.Kind != kindFilter {
					continue
				}
				fmt.Fprintf(w, "%s\t%s\t%s\n", a.Kind, a.Name, headline(a.Content))
			}
			w.Flush()
			return nil
		},
	}
}

// ── validate ──────────────────────────────────────────────────────────────────

func buildValidateCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Lint the artifact corpus under shared/",
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			all, err := artifacts.LoadFromDisk(cfg.RepoDir)
			if err != nil {
				return err
			}
			issues := validate.Validate(all)
			if len(issues) == 0 {
				fmt.Println("All artifacts are valid.")
				return nil
			}
			for _, issue := range issues {
				fmt.Fprintf(os.Stderr, "  ✗ %s: %s\n", issue.Artifact, issue.Message)
			}
			return fmt.Errorf("%d issue(s) found", len(issues))
		},
	}
}

// ── enable / disable ──────────────────────────────────────────────────────────

func buildEnableCmd(cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "enable <name>",
		Short: "Re-enable an artifact for one tool",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			return toggleDisabled(cfg, flagTool, args[0], false)
		},
	}
	cmd.Flags().StringVar(&flagTool, "tool", "", "target tool (claude|cursor)")
	_ = cmd.MarkFlagRequired("tool")
	return cmd
}

func buildDisableCmd(cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "disable <name>",
		Short: "Disable an artifact for one tool",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			return toggleDisabled(cfg, flagTool, args[0], true)
		},
	}
	cmd.Flags().StringVar(&flagTool, "tool", "", "target tool (claude|cursor)")
	_ = cmd.MarkFlagRequired("tool")
	return cmd
}

// ── search ────────────────────────────────────────────────────────────────────

func buildSearchCmd(cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <pattern>",
		Short: "Regex search across shared/ content",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			applyGlobalFlags(cfg)
			all, err := artifacts.LoadFromDisk(cfg.RepoDir)
			if err != nil {
				return err
			}

			pat := args[0]
			if flagIgnoreCase {
				pat = "(?i)" + pat
			}
			re, err := regexp.Compile(pat)
			if err != nil {
				return fmt.Errorf("invalid pattern: %w", err)
			}

			var kindFilter []artifacts.Kind
			if flagIn != "" {
				for _, k := range strings.Split(flagIn, ",") {
					kindFilter = append(kindFilter, artifacts.Kind(strings.TrimSpace(k)))
				}
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "KIND\tNAME")
			matched := 0
			for _, a := range all {
				if len(kindFilter) > 0 && !kindContains(kindFilter, a.Kind) {
					continue
				}
				if re.MatchString(a.Name) || re.MatchString(a.Content) {
					fmt.Fprintf(w, "%s\t%s\n", a.Kind, a.Name)
					matched++
				}
			}
			w.Flush()
			if matched == 0 {
				fmt.Println("No matches found.")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&flagIn, "in", "", "comma-separated kinds (skill,command,rule)")
	cmd.Flags().BoolVarP(&flagIgnoreCase, "ignore-case", "i", false, "case-insensitive search")
	return cmd
}

// ── helpers ───────────────────────────────────────────────────────────────────

func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice) != 0
}

func ensureWrite(path, content string) error {
	dir := path[:strings.LastIndex(path, "/")]
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func headline(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "#"))
		if line != "" {
			if len(line) > 72 {
				return line[:69] + "..."
			}
			return line
		}
	}
	return ""
}

func shortHash(hash string) string {
	if len(hash) <= 12 {
		return hash
	}
	return hash[:12]
}

func toggleDisabled(cfg *config.Config, toolName, name string, disable bool) error {
	tool := config.Tool(toolName)
	path := cfg.RepoDir + "/overrides/" + string(tool) + "/disabled.yaml"

	data, _ := os.ReadFile(path)
	var lines []string
	found := false
	for _, l := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimPrefix(strings.TrimSpace(l), "- ")
		if trimmed == name {
			found = true
			if !disable {
				continue // remove entry when enabling
			}
		}
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	if disable && !found {
		lines = append(lines, "- "+name)
	}

	content := strings.Join(lines, "\n")
	if len(lines) > 0 {
		content += "\n"
	}
	if err := ensureWrite(path, content); err != nil {
		return err
	}
	action := map[bool]string{true: "disabled", false: "enabled"}[disable]
	fmt.Printf("%s %s for %s\n", action, name, tool)
	return nil
}

func kindContains(kinds []artifacts.Kind, k artifacts.Kind) bool {
	for _, kk := range kinds {
		if kk == k {
			return true
		}
	}
	return false
}
