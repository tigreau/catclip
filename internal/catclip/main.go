package catclip

// See RULES.md for product rules, layout, execution flow, and performance notes.

import (
	"fmt"
	"io"
	"os"

	"github.com/tigreau/catclip/internal/cli"
	"github.com/tigreau/catclip/internal/discovery"
	"github.com/tigreau/catclip/internal/picker"
	"github.com/tigreau/catclip/internal/platform"
	"github.com/tigreau/catclip/internal/ui"
)

// =============================================================================
// Constants and types
// =============================================================================

type usageError struct {
	message string
}

type exitError struct {
	message string
	code    int
}

func (e usageError) Error() string {
	return e.message
}

func (e usageError) CatclipExitCode() int { return 2 }

func (e exitError) Error() string {
	return e.message
}

func (e exitError) CatclipExitCode() int { return e.code }

func newUsageError(format string, args ...any) error {
	return usageError{message: fmt.Sprintf(format, args...)}
}

func newExitError(code int, message string) error {
	return exitError{message: message, code: code}
}

// =============================================================================
// Main entrypoint
// =============================================================================

// Main parses the CLI and runs the selected action.
func Main() {
	args, contextErr := picker.NormalizeCommandArgs(os.Args[1:])
	if contextErr != nil {
		exitWithError(contextErr, os.Stderr, os.Args[1:])
		return
	}
	args = cli.NormalizeHiddenAliases(args)
	// Only descendants carrying a private live picker owner opt in. Establish
	// their lifetime before tool checks or any other operation can spawn work.
	// This is inert for ordinary invocations and on Unix.
	if err := platform.BeginInternalWork(); err != nil {
		exitWithError(err, os.Stderr, args)
		return
	}
	commandKind := internalBenchCommandKind(args)
	if err := platform.ClaimInternalWork(commandKind); err != nil {
		exitWithError(err, os.Stderr, args)
		return
	}
	// Opt-in diagnostic timeline for interactive Windows slowness. fzf spawns
	// catclip --internal-* helpers repeatedly for --snippet/--lines; normal
	// process profiles miss those child processes. This span is inert unless
	// CATCLIP_INTERNAL_BENCH_LOG is set.
	finishMainBench := platform.InternalBenchSpan("main.total",
		"kind", commandKind,
		"argc", platform.InternalBenchInt(len(args)),
	)
	defer finishMainBench()

	// Wire the binary's embedded version into the cli parser. cli/ cannot import
	// root, so the resolved build identity is provided here at process start.
	cli.SetVersionLoader(loadVersion)
	// Wire the args -> view callback into the discovery resolver. Used
	// by the content-match picker's checkpoint preview path (see
	// resolver.fzfCheckpointContentMatchListCommand). discovery can't
	// import internal/cli or root, so this stitching happens here.
	discovery.SetScopeViewResolver(ui.ScopeViewForDiscoveryArgs)
	// Refuse to run in detected X11 desktop sessions before any other
	// startup work (tool check, argv normalization, picker, parser).
	// The plan's "no X11 testing surface" rationale requires that even
	// --help and --version fail here, so this must come before
	// ensureRequiredTools (a missing rg/fzf must not mask the policy
	// message) and before cli.ParseArgs. See
	// docs/versions/v0.6.0/reports/RESOLVED_PLAN_x11_full_removal.md.
	finishGateBench := platform.InternalBenchSpan("main.phase", "kind", commandKind, "phase", "linux_session_gate")
	if err := linuxSessionGateError(); err != nil {
		finishGateBench("err", platform.InternalBenchError(err))
		exitWithError(err, os.Stderr, args)
		return
	}
	finishGateBench("err", "false")

	// Theme helpers use only compiled-in choices/examples; no tools or discovery.
	if len(args) > 0 && args[0] == "--internal-theme-focus" {
		if err := ui.RunInternalThemeFocus(args[1:], os.Stdout); err != nil {
			exitWithError(err, os.Stderr, args)
		}
		return
	}
	if len(args) > 0 && args[0] == "--internal-theme-preview" {
		if err := runThemePreview(args, os.Stdout); err != nil {
			exitWithError(err, os.Stderr, args)
		}
		return
	}

	// --unpack is a standalone action: no targets, discovery or startup picker.
	// It checks for fzf only when it opens its picker, so --headless --yes
	// works even on an incomplete install.
	if len(args) > 0 && args[0] == "--internal-unpack-preview" {
		if len(args) != 3 && len(args) != 4 {
			exitWithError(usageError{message: "Error: --internal-unpack-preview requires a state folder, an index and an optional selection file."}, os.Stderr, args)
			return
		}
		selection := ""
		if len(args) == 4 {
			selection = args[3]
		}
		if err := ui.RunInternalUnpackPreview(args[1], args[2], selection, os.Stdout); err != nil {
			exitWithError(err, os.Stderr, args)
		}
		return
	}
	if len(args) == 2 && args[0] == "--internal-unpack-toggle" {
		if err := ui.RunInternalUnpackToggle(args[1]); err != nil {
			exitWithError(err, os.Stderr, args)
		}
		return
	}
	// The preview of one row of the interactive unpack menu (row key, and for
	// the [file] input the typed path).
	if len(args) >= 2 && args[0] == "--internal-unpack-menu-preview" {
		if err := runUnpackMenuPreview(args[1:], os.Stdout); err != nil {
			exitWithError(err, os.Stderr, args)
		}
		return
	}
	if cli.IsUnpackRequest(args) {
		opts, err := cli.ParseUnpackArgs(args)
		if err == nil {
			err = runUnpack(opts, os.Stdout, os.Stderr)
		}
		if err != nil {
			exitWithError(err, os.Stderr, args)
		}
		return
	}
	// --unpack-reply-format copies (or with --print shows) the format a chat
	// agent's reply needs for --unpack. A standalone action like --theme.
	if cli.IsUnpackReplyFormatRequest(args) {
		opts, err := cli.ParseUnpackReplyFormatArgs(args)
		if err == nil {
			err = runUnpackReplyFormat(opts, os.Stdout, os.Stderr)
		}
		if err != nil {
			exitWithError(err, os.Stderr, args)
		}
		return
	}

	finishToolsBench := platform.InternalBenchSpan("main.phase", "kind", commandKind, "phase", "ensure_required_tools")
	// --version and --check-update do not need the bundled search or picker
	// tools. Keeping these actions available also helps diagnose incomplete
	// installations. --help stays gated because it documents the runnable tool.
	if commandKind != "version" && commandKind != "check-update" && commandKind != "theme" {
		if err := ensureRequiredTools(os.Stderr); err != nil {
			finishToolsBench("err", platform.InternalBenchError(err))
			os.Exit(1)
			return
		}
	}
	finishToolsBench("err", "false")

	// Full paths inside this folder become relative; outside ones are refused
	// with the cd that works, for every output mode (--headless included).
	if cwd, err := os.Getwd(); err == nil {
		relativized, err := relativizeAbsoluteTargets(args, cwd)
		if err != nil {
			exitWithError(err, os.Stderr, args)
			return
		}
		args = relativized
	}

	// A content pattern that is a flag name (`--snippet --headless`, pattern
	// forgotten) stops here, before any picker or other error.
	if err := flagShapedPatternError(args); err != nil {
		exitWithError(err, os.Stderr, args)
		return
	}

	finishNormalizeBench := platform.InternalBenchSpan("main.phase", "kind", commandKind, "phase", "normalize_positional_globs")
	normResult, err := normalizePositionalGlobArgs(args)
	finishNormalizeBench("err", platform.InternalBenchError(err))
	if err != nil {
		exitWithError(err, os.Stderr, args)
		return
	}
	args = normResult.Args
	startupResult := ui.StartupPickerResult{Args: args}
	handled := false
	finishStartupBench := platform.InternalBenchSpan("main.phase", "kind", commandKind, "phase", "startup_picker")
	startupResult, handled, err = ui.MaybeResolveStartupPickerAndSinkArgs(args)
	finishStartupBench(
		"err", platform.InternalBenchError(err),
		"handled", fmt.Sprint(handled),
	)
	if err != nil {
		// The interactive unpack menu finished its job: no copy follows.
		if ended, writeErr := unpackMenuSessionEnded(err, os.Stderr); ended {
			if writeErr != nil {
				exitWithError(writeErr, os.Stderr, args)
			}
			return
		}
		exitWithError(err, os.Stderr, args)
		return
	} else if handled {
		if startupResult.Args == nil {
			return
		}
		args = startupResult.Args
	}

	finishParseBench := platform.InternalBenchSpan("main.phase", "kind", commandKind, "phase", "parse")
	cfg, err := cli.ParseArgs(args)
	finishParseBench("err", platform.InternalBenchError(err))
	if err != nil {
		if shouldWriteResolvedStartupCommand(startupResult) {
			if writeErr := writeResolvedStartupCommand(os.Stderr, args); writeErr != nil {
				err = writeErr
			}
		}
		exitWithError(err, os.Stderr, args)
		return
	}

	writeCommand := resolvedCommandOnce(os.Stderr, args, shouldWriteResolvedStartupCommand(startupResult))

	finishRunBench := platform.InternalBenchSpan("main.phase", "kind", commandKind, "phase", "run")
	if err := runWithReportFromParsedCommand(cfg, os.Stdout, os.Stderr, startupResult.InitialGit, writeCommand, startupResult.PreparedOutput); err != nil {
		finishRunBench("err", platform.InternalBenchError(err))
		if writeErr := writeCommand(); writeErr != nil {
			err = writeErr
		}
		exitWithError(err, os.Stderr, args)
		return
	}
	finishRunBench("err", "false")
	if err := writeCommand(); err != nil {
		exitWithError(err, os.Stderr, args)
	}
}

func internalBenchCommandKind(args []string) string {
	// Immediate actions and internal flags may also appear as literal values for
	// regex/internal plumbing options. Build the flag view with those consumed
	// values removed so an input such as `--contains --check-update` remains a
	// normal run instead of bypassing the required-tool gate.
	flags := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		flags = append(flags, arg)
		if count := cli.FixedValueCount(arg); count > 0 {
			i += min(count, len(args)-i-1)
		}
	}
	hasArg := func(want string) bool {
		for _, arg := range flags {
			if arg == want {
				return true
			}
		}
		return false
	}
	if hasArg("--internal-tree-preview") {
		switch {
		case hasArg("--internal-prediscovered"):
			return "internal-tree-preview-checkpoint"
		case hasArg("--input-dir"):
			return "internal-tree-preview-payload"
		case hasArg("--internal-tree-target"):
			return "internal-tree-preview-target"
		default:
			return "internal-tree-preview"
		}
	}
	for _, arg := range flags {
		switch arg {
		case "--internal-content-match-list":
			return "internal-content-match-list"
		case "--internal-lines-preview":
			return "internal-lines-preview"
		case "--internal-file-preview":
			return "internal-file-preview"
		case "--internal-snippet-boundary-preview":
			return "internal-snippet-boundary-preview"
		case "--internal-recent-preview":
			return "internal-recent-preview"
		case "--internal-sink-preview":
			return "internal-sink-preview"
		case "--internal-sink-toggle":
			return "internal-sink-toggle"
		case "--help", "-h":
			return "help"
		case "--help-all":
			return "help-all"
		case "--version", "-V":
			return "version"
		case "--check-update":
			return "check-update"
		case "--theme":
			return "theme"
		case "--internal-theme-preview":
			return "internal-theme-preview"
		case "--internal-theme-focus":
			return "internal-theme-focus"
		}
	}
	return "run"
}

// shouldWriteResolvedStartupCommand: whenever a picker was used, the
// Resolved command is printed (RULES.md rule 22). It is not decoration: it is
// the only way to repeat an interactive choice, so -q does not hide it
// (user, 2026-11-27: "-q is quiet, resolved command is not quiet"). It goes
// to stderr, away from the payload.
func shouldWriteResolvedStartupCommand(result ui.StartupPickerResult) bool {
	return result.UsedFzf
}

func writeResolvedStartupCommand(stderr io.Writer, args []string) error {
	if len(args) == 0 {
		return nil
	}
	_, err := fmt.Fprintf(stderr, "\nResolved command:\n  %s\n\n", cli.FormatResolvedStartupCommand(args))
	return err
}

// linuxSessionGateError returns the reliability-focused usage error when
// catclip is invoked inside a detected Linux X11 desktop session. nil for
// every other classification (Wayland, WSL, unknown/displayless, non-Linux),
// so SSH/Docker/TTY/CI runs continue to stdout sinks while desktop X11 is
// blocked at startup. See
// docs/versions/v0.6.0/reports/RESOLVED_PLAN_x11_full_removal.md.
func linuxSessionGateError() error {
	return linuxSessionGateErrorFor(platform.DetectLinuxSession())
}

// linuxSessionGateErrorFor is the testable core of linuxSessionGateError.
// Takes the session kind as input so unit tests don't have to inject env
// state or re-exec a child process.
func linuxSessionGateErrorFor(kind platform.LinuxSessionKind) error {
	if kind != platform.LinuxSessionX11 {
		return nil
	}
	return newUsageError(
		"Error: catclip requires a reliable Linux desktop session.\n\n" +
			"X11 clipboard delivery is not reliable enough for catclip's paste workflow, so\n" +
			"Linux desktop sessions must use Wayland.\n\n" +
			"Log into a Wayland session and rerun catclip.",
	)
}

// One invocation owns this callback. UI emits it between the report and the
// outcome; early failures use the same callback before printing their error.
func resolvedCommandOnce(w io.Writer, args []string, enabled bool) func() error {
	written := !enabled
	return func() error {
		if written {
			return nil
		}
		written = true
		return writeResolvedStartupCommand(w, args)
	}
}
