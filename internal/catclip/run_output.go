package catclip

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/tigreau/catclip/internal/command"
	"github.com/tigreau/catclip/internal/discovery"
	"github.com/tigreau/catclip/internal/git"
	"github.com/tigreau/catclip/internal/output"
	"github.com/tigreau/catclip/internal/platform"
	"github.com/tigreau/catclip/internal/render"
	"github.com/tigreau/catclip/internal/search"
	"github.com/tigreau/catclip/internal/ui"
)

func executeFreshTargetTreePreview(
	stdout io.Writer,
	renderCfg ui.RenderConfig,
	gitCtx git.Context,
	entries []discovery.Entry,
	summary DiagnosticSummary,
) error {
	if summary.HasError {
		return newExitError(1, "")
	}
	err := ui.RenderFreshTargetTreePreview(search.ReloadCancelContext(), stdout, renderCfg, gitCtx, entries)
	if errors.Is(err, ui.ErrTreePayloadEmptyNoTarget) || errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

type outputExecutionContext struct {
	Invocation command.Invocation
	Render     ui.RenderConfig
	Emit       output.EmitConfig
	Git        git.Context
	Stdout     io.Writer
	Stderr     io.Writer
	Colors     platform.Palette
	Started    time.Time
}

type outputExecutionState struct {
	Presentation     *ui.PreparedPresentation
	Scopes           []command.ExecutionScope
	DiscoveredScopes []discovery.Scope
	Plan             output.Plan
	Metadata         *ui.MetadataReport
	Diagnostics      []discovery.Diagnostic
	Summary          DiagnosticSummary
	Notices          []string
}

func executeTreePreview(ctx outputExecutionContext, state outputExecutionState) error {
	finishBench := platform.InternalBenchSpan("output.tree_preview.render",
		"items", platform.InternalBenchInt(state.Plan.Len()),
	)
	if state.Summary.HasError {
		err := newExitError(1, "")
		finishBench("err", "true", "summary_error", "true")
		return err
	}
	err := ui.RenderTreePreviewFromPlan(ctx.Stdout, ctx.Render, ctx.Git, state.Plan, state.Notices, ui.FzfFilterTreeRenderOptions())
	finishBench(
		"err", platform.InternalBenchError(err),
		"empty", platform.InternalBenchBool(errors.Is(err, ui.ErrTreePayloadEmptyNoTarget)),
	)
	if err != nil {
		if errors.Is(err, ui.ErrTreePayloadEmptyNoTarget) {
			return nil
		}
		return err
	}
	return nil
}

func executePlanOutput(ctx outputExecutionContext, state outputExecutionState) error {
	if ctx.Invocation.Headless {
		ctx.Colors = platform.Palette{}
	}

	// An empty plan has no report to precede early discovery errors.
	if state.Plan.IsEmpty() && len(state.Diagnostics) > 0 {
		if err := ctx.Render.WriteBeforeOutcome(); err != nil {
			return err
		}
	}
	diagnostics := state.Diagnostics
	if !ctx.Invocation.Headless {
		ctx.Render, diagnostics = ctx.Render.WithScopeDiagnostics(state.Plan, diagnostics)
	}
	if err := writeDiscoveryDiagnostics(withoutSingleScopeSuffix(diagnostics, len(state.Scopes)), ctx.Stderr, ctx.Colors); err != nil {
		return err
	}
	if err := state.Plan.WriteLineOmissions(ctx.Stderr, ctx.Colors); err != nil {
		return err
	}
	if state.Plan.IsEmpty() {
		return executeEmptyOutput(ctx, state)
	}
	if ctx.Emit.TokenLimit > 0 && ctx.Emit.Raw {
		if err := output.ValidateRawPlan(ctx.Emit, state.Plan); err != nil {
			return err
		}
	}
	if ctx.Emit.TokenLimit > 0 && ctx.Invocation.PayloadKind != command.PayloadMetadata && !state.Plan.HasMetadata() {
		state.Plan = state.Plan.WithTokenLimit(ctx.Emit.TokenLimit)
	}
	reportStarted := time.Now()
	finishReportBench := platform.InternalBenchSpan("output.report", "items", platform.InternalBenchInt(state.Plan.Len()))
	notices := discovery.DedupePreserveOrder(state.Notices)
	lookupNotices := notices
	if ctx.Emit.TokenLimit > 0 {
		if notice := state.Plan.TokenLimitNotice(); notice != "" {
			lookupNotices = append(append([]string(nil), notices...), notice)
		}
	}
	report, reused := state.Presentation.ReportForPlan(ctx.Git, state.Plan, lookupNotices)
	var err error
	if reused {
		ctx.Render = ctx.Render.WithPreparedPresentation(state.Presentation)
	} else {
		report, err = output.BuildReportForPlan(ctx.Git, state.Plan, output.ReportOptions{
			IncludeTreeMetadata: ui.NeedsTreeRender(ctx.Render) || ctx.Invocation.PayloadKind == command.PayloadMetadata || state.Plan.HasMetadata(),
			Notices:             notices,
		})
	}
	finishReportBench("err", platform.InternalBenchError(err), "reused", platform.InternalBenchBool(reused))
	if err != nil {
		return err
	}
	if ctx.Invocation.Verbose {
		fmt.Fprintf(ctx.Stderr, "[verbose] report: %s\n", formatDuration(time.Since(reportStarted)))
	}
	if state.Plan.HasMetadata() && ctx.Invocation.EmissionPolicy != command.EmissionNever {
		state.Plan, report, err = ui.PrepareScopeMetadata(ctx.Invocation.WorkingDir, ctx.Git, state.DiscoveredScopes, state.Plan, report)
		if err != nil {
			return err
		}
		state.Presentation = ui.PreparePresentation(ctx.Git, state.Plan, report)
		ctx.Render = ctx.Render.WithPreparedPresentation(state.Presentation)
	}
	if ctx.Emit.TokenLimit > 0 && ctx.Invocation.PayloadKind != command.PayloadMetadata && state.Plan.HasMetadata() && state.Plan.MetadataPrepared() {
		previous := state.Plan
		state.Plan = state.Plan.WithTokenLimit(ctx.Emit.TokenLimit)
		if !state.Plan.SameInstance(previous) {
			statuses := report.Statuses
			if statuses == nil {
				statuses = map[string]string{}
			}
			report, err = output.BuildReportForPlan(ctx.Git, state.Plan, output.ReportOptions{IncludeTreeMetadata: true, PrecomputedGitStatuses: statuses, Notices: notices})
			if err != nil {
				return err
			}
			state.Presentation = ui.PreparePresentation(ctx.Git, state.Plan, report)
			ctx.Render = ctx.Render.WithPreparedPresentation(state.Presentation)
		}
	}
	if ctx.Invocation.PayloadKind == command.PayloadMetadata {
		return executeMetadata(ctx, state, report)
	}
	return executeNormalOutput(ctx, state, report)
}

func executeEmptyOutput(ctx outputExecutionContext, state outputExecutionState) error {
	if len(discovery.AccessFailuresForScopes(ctx.Invocation.WorkingDir, state.DiscoveredScopes, ctx.Invocation.PayloadKind == command.PayloadMetadata)) > 0 {
		if err := writeAccessSummary(ctx, state); err != nil {
			return err
		}
		return newExitError(1, "No accessible files remain; no output was exported.")
	}
	if err := state.Plan.WriteRefinementNotices(ctx.Stderr, ctx.Colors); err != nil {
		return err
	}
	if !ctx.Invocation.Quiet {
		for _, notice := range discovery.DedupePreserveOrder(state.Notices) {
			fmt.Fprintln(ctx.Stderr, notice)
		}
	}
	if err := ctx.Render.WriteBeforeOutcome(); err != nil {
		return err
	}
	if state.Plan.HasLineOmissions() || len(state.Plan.RefinementNoticeText()) > 0 {
		if _, err := fmt.Fprintf(ctx.Stderr, "%sNo output was emitted.%s\n", ctx.Colors.Warn, ctx.Colors.Reset); err != nil {
			return err
		}
	} else if !state.Summary.AllEmptyScopesExplained(len(state.Scopes)) {
		// A blank line only after an earlier message (a warning or notice
		// above); on its own the fallback starts at the top, like every
		// other message (v0.7.17).
		if len(state.Diagnostics) > 0 || (!ctx.Invocation.Quiet && len(state.Notices) > 0) {
			if _, err := fmt.Fprintln(ctx.Stderr); err != nil {
				return err
			}
		}
		if err := discovery.WriteNoFilesMatchedMessage(state.Scopes, ctx.Invocation.WorkingDir, ctx.Stderr, ctx.Colors, state.Summary.HadSelectionCancel); err != nil {
			return err
		}
	}
	if state.Summary.HasScopeUnsatisfiable {
		return newExitError(2, "")
	}
	return newExitError(1, "")
}

func executeMetadata(ctx outputExecutionContext, state outputExecutionState, report output.Report) error {
	finishBench := platform.InternalBenchSpan("output.metadata", "items", platform.InternalBenchInt(state.Plan.Len()))
	defer finishBench()
	diagStarted := time.Now()
	presentationWriter := ctx.Stderr
	presentationColors := ctx.Colors
	if ctx.Invocation.EmissionPolicy == command.EmissionNever {
		presentationWriter = ctx.Stdout
		if !ctx.Invocation.Headless {
			presentationColors = platform.ActivePaletteForWriter(ctx.Stdout)
		}
		proceed, err := ui.WriteNormalDiagnostics(ctx.Render, ctx.Git, state.Plan, report,
			ctx.Invocation.EmissionPolicy, presentationWriter, ctx.Stderr, presentationColors, ctx.Colors)
		if err != nil {
			return err
		}
		if proceed {
			return fmt.Errorf("internal error: never-emit metadata diagnostics reached payload emission")
		}
		if err := writeAccessSummary(ctx, state); err != nil {
			return err
		}
		if ctx.Invocation.Verbose {
			fmt.Fprintf(ctx.Stderr, "[verbose] diagnostics: %s\n", formatDuration(time.Since(diagStarted)))
			fmt.Fprintf(ctx.Stderr, "[verbose] total: %s\n", formatDuration(time.Since(ctx.Started)))
		}
		if state.Summary.HasScopeUnsatisfiable || state.Summary.HasTargetNotFound {
			return newExitError(1, "")
		}
		return nil
	}

	metadata := state.Metadata
	var err error
	if metadata == nil {
		metadata, err = ui.BuildMetadataReport(ctx.Invocation.WorkingDir, ctx.Git, state.DiscoveredScopes, state.Plan, report, ctx.Invocation.WithBinaries, time.Now())
		if err != nil {
			return err
		}
	}
	if ctx.Emit.TokenLimit > 0 {
		state.Plan, err = state.Plan.WithMetadataPayload(metadata)
		if err != nil {
			return err
		}
		state.Plan = state.Plan.WithTokenLimit(ctx.Emit.TokenLimit)
		if notice := state.Plan.TokenLimitNotice(); notice != "" {
			report.Notices = discovery.DedupePreserveOrder(append(report.Notices, notice))
		}
	}
	proceed, err := ui.WriteMetadataDiagnostics(ctx.Render, ctx.Git, state.Plan, report, metadata,
		ctx.Invocation.EmissionPolicy, presentationWriter, ctx.Stderr, presentationColors, ctx.Colors)
	if err != nil {
		return err
	}
	if ctx.Invocation.Verbose {
		fmt.Fprintf(ctx.Stderr, "[verbose] diagnostics: %s\n", formatDuration(time.Since(diagStarted)))
	}
	if !proceed {
		if err := writeAccessSummary(ctx, state); err != nil {
			return err
		}
		if ctx.Invocation.Verbose {
			fmt.Fprintf(ctx.Stderr, "[verbose] total: %s\n", formatDuration(time.Since(ctx.Started)))
		}
		return nil
	}
	if shouldSeparateStdoutPayload(ctx.Emit, ctx.Invocation, ctx.Stdout, ctx.Stderr) {
		fmt.Fprintln(ctx.Stderr)
	}
	outputStarted := time.Now()
	finishEmitBench := platform.InternalBenchSpan("output.metadata.emit")
	metadataColors := output.TerminalPrintPalette(ctx.Emit, ctx.Invocation.Headless, ctx.Invocation.Quiet, ctx.Stdout)
	var metadataANSIBytes int64
	var emitStats output.EmitStats
	if ctx.Emit.TokenLimit > 0 {
		emitStats, err = output.EmitOutputPlan(ctx.Emit, outputEnvironmentFromInvocation(ctx.Invocation), state.Plan, ctx.Stdout, ctx.Colors,
			output.PrintPresentation{Headless: ctx.Invocation.Headless, Quiet: ctx.Invocation.Quiet, Highlight: render.HighlightPrintSource})
	} else {
		emitStats, err = output.WithTerminalPrintSurface(ctx.Stdout, metadataColors, func(sink io.Writer) (output.EmitStats, error) {
			return output.WithPayloadWriter(ctx.Emit, outputEnvironmentFromInvocation(ctx.Invocation), sink, ctx.Colors, func(w io.Writer) error {
				var writeErr error
				metadataANSIBytes, writeErr = ui.WriteMetadataReportWithPalette(w, metadata, metadataColors)
				return writeErr
			})
		})
	}
	if err == nil {
		emitStats.PayloadBytes -= metadataANSIBytes
	}
	finishEmitBench("err", platform.InternalBenchError(err), "bytes", fmt.Sprintf("%d", emitStats.PayloadBytes))
	if err != nil {
		return err
	}
	if ctx.Invocation.Verbose {
		fmt.Fprintf(ctx.Stderr, "[verbose] metadata output: %s\n", formatDuration(time.Since(outputStarted)))
	}
	if err := writeAccessSummary(ctx, state); err != nil {
		return err
	}
	if ctx.Emit.OutputMode == command.OutputModeClipboard && !ctx.Invocation.Quiet {
		if err := ui.WriteMetadataClipboardSuccess(ctx.Stderr, state.Plan, emitStats, ctx.Colors); err != nil {
			return err
		}
	}
	if state.Summary.HasScopeUnsatisfiable {
		return newExitError(1, "")
	}
	if state.Summary.HasTargetNotFound {
		return newExitError(1, "")
	}
	return nil
}

func executeNormalOutput(ctx outputExecutionContext, state outputExecutionState, report output.Report) error {
	if err := output.ValidateRawPlan(ctx.Emit, state.Plan); err != nil {
		return err
	}
	diagStarted := time.Now()
	presentationWriter := ctx.Stderr
	presentationColors := ctx.Colors
	if ctx.Invocation.EmissionPolicy == command.EmissionNever {
		presentationWriter = ctx.Stdout
		if !ctx.Invocation.Headless {
			presentationColors = platform.ActivePaletteForWriter(ctx.Stdout)
		}
	}
	proceed, err := ui.WriteNormalDiagnostics(
		ctx.Render,
		ctx.Git,
		state.Plan,
		report,
		ctx.Invocation.EmissionPolicy,
		presentationWriter,
		ctx.Stderr,
		presentationColors,
		ctx.Colors,
	)
	if err != nil {
		return err
	}
	if ctx.Invocation.Verbose {
		fmt.Fprintf(ctx.Stderr, "[verbose] diagnostics: %s\n", formatDuration(time.Since(diagStarted)))
	}
	if !proceed {
		if ctx.Invocation.Verbose {
			fmt.Fprintf(ctx.Stderr, "[verbose] total: %s\n", formatDuration(time.Since(ctx.Started)))
		}
		if err := writeAccessSummary(ctx, state); err != nil {
			return err
		}
		if ctx.Invocation.EmissionPolicy == command.EmissionNever &&
			(state.Summary.HasScopeUnsatisfiable || state.Summary.HasTargetNotFound) {
			return newExitError(1, "")
		}
		return nil
	}
	outputMetrics, err := collectVerboseOutputMetrics(ctx.Invocation.Verbose, ctx.Git, state.Plan)
	if err != nil {
		return err
	}
	outputSpinnerStop := func() {}
	if !ctx.Invocation.Quiet && ctx.Emit.OutputMode == command.OutputModeClipboard {
		outputSpinnerStop = platform.StartLoadingSpinner(platform.SpinnerOutputFile(ctx.Stderr), "Copying files...")
	}
	if shouldSeparateStdoutPayload(ctx.Emit, ctx.Invocation, ctx.Stdout, ctx.Stderr) {
		fmt.Fprintln(ctx.Stderr)
	}
	outputStarted := time.Now()
	emitStats, err := output.EmitOutputPlan(ctx.Emit, outputEnvironmentFromInvocation(ctx.Invocation), state.Plan, ctx.Stdout, ctx.Colors,
		output.PrintPresentation{Headless: ctx.Invocation.Headless, Quiet: ctx.Invocation.Quiet, Highlight: render.HighlightPrintSource})
	if err != nil {
		outputSpinnerStop()
		if errors.Is(err, output.ErrNoAccessibleOutput) {
			if summaryErr := writeAccessSummary(ctx, state); summaryErr != nil {
				return summaryErr
			}
			return newExitError(1, err.Error())
		}
		return err
	}
	outputSpinnerStop()
	if emitStats.TokenLimitNotice != "" {
		if _, err := io.WriteString(ctx.Stderr, emitStats.TokenLimitNotice); err != nil {
			return err
		}
	}
	state.Plan = state.Plan.WithoutFiles(emitStats.SkippedPaths)
	outputMetrics.PayloadBytes = emitStats.PayloadBytes
	if ctx.Invocation.Verbose {
		outputDuration := time.Since(outputStarted)
		fmt.Fprintf(ctx.Stderr, "[verbose] output: %s\n", formatDuration(outputDuration))
		writeVerboseOutputMetrics(ctx.Stderr, outputMetrics, emitStats, state.Plan.Len(), outputDuration)
	}
	if err := writeAccessSummary(ctx, state); err != nil {
		return err
	}
	if ctx.Emit.OutputMode == command.OutputModeClipboard && !ctx.Invocation.Quiet {
		if err := ui.WriteClipboardSuccess(ctx.Stderr, state.Plan, emitStats, ctx.Colors); err != nil {
			return err
		}
	}
	if ctx.Invocation.Verbose {
		fmt.Fprintf(ctx.Stderr, "[verbose] total: %s\n", formatDuration(time.Since(ctx.Started)))
	}
	if state.Summary.HasScopeUnsatisfiable {
		return newExitError(1, "")
	}
	if state.Summary.HasTargetNotFound {
		return newExitError(1, "")
	}
	return nil
}
