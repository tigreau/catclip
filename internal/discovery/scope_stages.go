package discovery

import (
	"path"
	"slices"
	"strings"

	"github.com/tigreau/catclip/internal/command"
	"github.com/tigreau/catclip/internal/git"
	"github.com/tigreau/catclip/internal/platform"
)

type stageValueMatchKind string

const (
	stageValueMatchGlob     stageValueMatchKind = "glob"
	stageValueMatchSubtree  stageValueMatchKind = "subtree"
	stageValueMatchAnchored stageValueMatchKind = "anchored"
	stageValueMatchBare     stageValueMatchKind = "bare"
)

type StageValueMatcher struct {
	kind    stageValueMatchKind
	value   string
	glob    compiledGlob
	dirOnly bool
	hasGlob bool
	// A leading star followed only by an ASCII literal admits a suffix check.
	// Keep the regexp as the authority for newline paths and all other globs.
	suffixGlob    bool
	literalSuffix string
}

// stageContext bundles the inputs every per-stage applier needs. The
// pipeline owns it; appliers consume it read-only. Carrying the scope
// and the specific stage (not just stage values) lets appliers see
// scope-wide info — e.g., the no-ignore applier inspects s.Targets — and
// keeps each applier's signature uniform so the dispatch table stays
// flat.
type stageContext struct {
	Resolver *Resolver
	GitCtx   git.Context
	Scope    command.ExecutionScope
	Stage    command.Stage
}

// stageApplier is the per-stage transformer. Each kind of scope stage
// (no-ignore, only, exclude, recent, depth, contains, snippet, the git
// selection family, diff) gets one applier registered in
// stageApplierTable. The pipeline calls them in scope.Stages order;
// returning an empty entry slice short-circuits the rest of the chain.
//
// All appliers must be pure functions of (ctx, entries) — no hidden
// state, no globals, no side effects beyond what's visible in the
// returned slice. This preserves the args-as-state property that future
// undo support depends on.
type stageApplier func(ctx stageContext, entries []Entry) ([]Entry, error)

// stageApplierTable maps each command.StageKind to its applier. The table
// is the only place that knows the kind→applier correspondence;
// applyScopeStages just looks up and dispatches. To add a new stage:
// add the kind to scope_stage.go, add an applier function below, and
// register it here. Tests in scope_stages_test.go enforce coverage.
var stageApplierTable = map[command.StageKind]stageApplier{
	command.StageNoIgnore:     applyNoIgnoreStageCase,
	command.StageWithBinaries: func(_ stageContext, entries []Entry) ([]Entry, error) { return entries, nil },
	command.StageOnly:         applyOnlyStageCase,
	command.StageExclude:      applyExcludeStageCase,
	command.StageRecent:       ApplyRecentStageCase,
	command.StageSize:         ApplySizeStageCase,
	command.StageDepth:        ApplyDepthStageCase,
	command.StageContains:     applyContentStageCase,
	command.StageNotContains:  applyNotContentStageCase,
	command.StageSnippet:      applyContentStageCase,
	command.StageChanged:      applyChangedStageCase,
	command.StageStaged:       applyStagedStageCase,
	command.StageUnstaged:     applyUnstagedStageCase,
	command.StageUntracked:    applyUntrackedStageCase,
	command.StageChangedDiff:  applyChangedStageCase,
	command.StageStagedDiff:   applyStagedStageCase,
	command.StageUnstagedDiff: applyUnstagedStageCase,
	command.StageDiff:         applyDiffStageCase,
	command.StagePaths:        applyPathsStageCase,
	command.StageMetadata:     func(_ stageContext, entries []Entry) ([]Entry, error) { return entries, nil },
	command.StageLines:        applyLinesStageCase,
}

func applyScopeStages(resolver *Resolver, gitCtx git.Context, s command.ExecutionScope, entries []Entry) ([]Entry, error) {
	entries, _, err := applyScopeStagesWithDiagnostics(resolver, gitCtx, s, entries, -1, platform.Palette{})
	return entries, err
}

// ApplyPathOnlyStageIDs applies a stage that depends only on the current
// ordered entry set. The immutable inventory stores Entry values once; each
// interactive history state retains only its ordered IDs. Invalid IDs reject
// the optimized route so a state/inventory mismatch falls back at the session
// boundary instead of silently changing membership or panicking. Keep this
// allowlist small: stages that read metadata, file contents, Git state, or
// ignored inventories must continue through the canonical scope evaluator.
func ApplyPathOnlyStageIDs(scope command.ExecutionScope, stage command.Stage, inventory []Entry, ids []uint32) ([]uint32, bool, error) {
	for _, id := range ids {
		if uint64(id) >= uint64(len(inventory)) {
			return nil, false, nil
		}
	}
	switch stage.Kind {
	case command.StageOnly, command.StageExclude:
		keepMatches := stage.Kind == command.StageOnly
		out := make([]uint32, 0, len(ids))
		if stage.ExactValues {
			wanted := make(map[string]struct{}, len(stage.Values))
			for _, value := range stage.Values {
				normalized := normalizeRelPath(value)
				if normalized != "" {
					wanted[normalized] = struct{}{}
				}
			}
			for _, id := range ids {
				_, matched := wanted[normalizeRelPath(inventory[id].RelPath)]
				if keepMatches == matched {
					out = append(out, id)
				}
			}
			return out, true, nil
		}
		if len(stage.Values) == 0 {
			return append([]uint32(nil), ids...), true, nil
		}
		matchers := make([]StageValueMatcher, 0, len(stage.Values))
		for _, pattern := range stage.Values {
			matcher, err := classifyStageValueAmong(pattern, len(ids), func(i int) string { return inventory[ids[i]].RelPath })
			if err != nil {
				return nil, true, newUsageError("Error: invalid pattern %q.", pattern)
			}
			matchers = append(matchers, matcher)
		}
		for _, id := range ids {
			matched := MatchesStageValues(inventory[id].RelPath, matchers)
			if keepMatches == matched {
				out = append(out, id)
			}
		}
		return out, true, nil

	case command.StageDepth:
		if stage.Limit == nil {
			return append([]uint32(nil), ids...), true, nil
		}
		maxDepth := 0
		minDepth := 0
		for _, id := range ids {
			depth := entryDepth(inventory[id])
			if depth > maxDepth {
				maxDepth = depth
			}
			if depth > 0 && (minDepth == 0 || depth < minDepth) {
				minDepth = depth
			}
		}
		if maxDepth > 0 && *stage.Limit > maxDepth {
			return nil, true, DepthExceedsCurrentScopeError(*stage.Limit, maxDepth)
		}
		out := make([]uint32, 0, len(ids))
		for _, id := range ids {
			if entryDepth(inventory[id]) <= *stage.Limit {
				out = append(out, id)
			}
		}
		if len(out) == 0 && len(ids) > 0 {
			return nil, true, depthNoFilesAtLevelError(*stage.Limit, minDepth, maxDepth)
		}
		return out, true, nil
	case command.StagePaths, command.StageMetadata, command.StageLines:
		// Output-shape stages preserve membership. Return a distinct ID slice
		// so each retained state remains immutable even if a caller reorders
		// its materialization later.
		return append([]uint32(nil), ids...), true, nil
	default:
		return nil, false, nil
	}
}

// PathOnlyStageDiagnostics returns the diagnostics produced by a path-only
// stage when the interactive session applies it to retained file IDs instead
// of replaying the whole scope evaluator. Keeping this beside the canonical
// stage runner prevents the optimized and canonical paths from teaching
// different recovery commands.
func PathOnlyStageDiagnostics(stage command.Stage, scopeIndex int, colors platform.Palette, resultEmpty bool, inputCount int, inputRelPath func(int) string) []Diagnostic {
	deadValues := deadTrailingSlashGlobStageValues(stage, inputCount, inputRelPath)
	if scopeIndex < 0 || len(deadValues) == 0 {
		return nil
	}
	diagnostics := make([]Diagnostic, 0, len(deadValues))
	for _, value := range deadValues {
		diagnostics = append(diagnostics, Diagnostic{
			Message:        trailingSlashGlobStageWarning(stage.Kind, value, scopeIndex, colors),
			GroupedMessage: trailingSlashGlobStageWarning(stage.Kind, value, -1, colors),
			ScopeIndex:     scopeIndex,
		})
	}
	if resultEmpty && stage.Kind == command.StageOnly && len(deadValues) == len(stage.Values) {
		diagnostics[0].ExplainsEmptyResult = true
	}
	return diagnostics
}

func applyScopeStagesWithDiagnostics(resolver *Resolver, gitCtx git.Context, s command.ExecutionScope, entries []Entry, scopeIndex int, colors platform.Palette, refinements ...*EmptyRefinement) ([]Entry, []Diagnostic, error) {
	if len(entries) == 0 {
		return entries, nil, nil
	}
	var diagnostics []Diagnostic
	for stageIndex, stage := range s.Stages {
		applier, ok := stageApplierTable[stage.Kind]
		if !ok {
			// Unknown kind = no-op. Preserves the original switch's
			// default behavior so additions to the kind enum can land
			// without breaking older runs.
			continue
		}
		ctx := stageContext{Resolver: resolver, GitCtx: gitCtx, Scope: s, Stage: stage}
		input := entries
		next, err := applier(ctx, entries)
		if err != nil {
			return nil, nil, err
		}
		if len(refinements) > 0 && refinements[0] != nil && IsRefinementStage(s, stage) {
			refinements[0].Record(entries, next)
		}
		before := len(diagnostics)
		if len(next) == 0 {
			if diagnostic := BinaryOnlyContentDiagnostic(stage, slices.Values(entries), scopeIndex, colors); diagnostic != nil {
				diagnostics = append(diagnostics, *diagnostic)
			}
		}
		entries = next
		diagnostics = append(diagnostics, PathOnlyStageDiagnostics(stage, scopeIndex, colors, len(entries) == 0,
			len(input), func(i int) string { return input[i].RelPath })...)
		if len(entries) == 0 {
			// This filter removed the last files: name it (v0.7.17), unless
			// a message from this step already explains the empty result.
			// Refinement stages (snippet and diff scopes merged with --then)
			// have their own notices ("Scope 2 produced no output"); an empty
			// refinement is not an error there.
			refinementTracked := len(refinements) > 0 && refinements[0] != nil && IsRefinementStage(s, stage)
			if len(input) > 0 && scopeIndex >= 0 && !refinementTracked && !explainsEmptyResult(diagnostics[before:]) {
				headless := resolver != nil && resolver.Cfg.Headless
				if diag := emptiedByStageDiagnostic(s, stageIndex, scopeIndex, headless, colors, stageInput{len(input), func(i int) string { return input[i].RelPath }}); diag != nil {
					diagnostics = append(diagnostics, *diag)
				}
			}
			return entries, diagnostics, nil
		}
	}
	return entries, diagnostics, nil
}

// deadTrailingSlashGlobStageValues lists pattern values ending in "/", which
// can never match a file path. A value that names an existing folder among
// the stage's input (app/product/[handle]/) is that folder, not a pattern
// (classifyStageValueAmong), so it is not dead.
func deadTrailingSlashGlobStageValues(stage command.Stage, inputCount int, inputRelPath func(int) string) []string {
	if stage.ExactValues || (stage.Kind != command.StageOnly && stage.Kind != command.StageExclude) {
		return nil
	}
	var dead []string
	for _, value := range stage.Values {
		normalized := strings.ReplaceAll(value, "\\", "/")
		if !hasGlobChars(normalized) || !strings.HasSuffix(normalized, "/") {
			continue
		}
		if matcher, err := classifyStageValueAmong(value, inputCount, inputRelPath); err == nil && matcher.kind != stageValueMatchGlob {
			continue
		}
		dead = append(dead, value)
	}
	return dead
}

func applyNoIgnoreStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	return applyNoIgnoreStage(ctx.Resolver, ctx.Scope, entries)
}

func applyOnlyStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	if ctx.Stage.ExactValues {
		return FilterEntriesByExactStagePaths(entries, ctx.Stage.Values, true), nil
	}
	return filterEntriesByStagePatterns(entries, ctx.Stage.Values, true)
}

func applyExcludeStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	if ctx.Stage.ExactValues {
		return FilterEntriesByExactStagePaths(entries, ctx.Stage.Values, false), nil
	}
	return filterEntriesByStagePatterns(entries, ctx.Stage.Values, false)
}

func ApplyRecentStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	return ApplyRecentStage(entries, ctx.Resolver.Cfg.WorkingDir, ctx.Stage.Limit)
}

func ApplySizeStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	return ApplySizeStage(entries, ctx.Resolver.Cfg.WorkingDir, ctx.Stage.Nums)
}

func ApplyDepthStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	if ctx.Stage.Limit == nil {
		return entries, nil
	}
	return ApplyDepthStage(entries, *ctx.Stage.Limit)
}

// applyContentStageCase serves both --contains and --snippet. The two
// stages share matching semantics (rg-driven regex over file content);
// the difference between them is downstream — only the emit shape
// changes. Keeping a single applier here removes the bug surface of
// "added logic to --contains but forgot to mirror it on --snippet."
func applyContentStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	if len(ctx.Stage.Values) == 0 {
		return entries, nil
	}
	entries = EnsureEntryAbsPaths(entries, ctx.Resolver.Cfg.WorkingDir)
	if ctx.Resolver.WithBinaries || ctx.Scope.WithBinaries {
		var err error
		entries, err = TextEntries(entries, ctx.Resolver.Cfg.WorkingDir)
		if err != nil {
			return nil, err
		}
	}
	if ctx.Stage.Kind == command.StageSnippet {
		// One-pass membership + line-number pinning; the output build
		// consumes Entry.SnippetMatchLines instead of re-running rg.
		return FilterEntriesBySnippetContent(entries, ctx.Stage.Values[0])
	}
	return FilterEntriesByContent(entries, ctx.Stage.Values[0])
}

// applyNotContentStageCase is the --not-contains prune step: drops
// entries whose contents match the regex. One Stage per --not-contains
// occurrence; applied in argv order alongside --contains stages.
func applyNotContentStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	if len(ctx.Stage.Values) == 0 {
		return entries, nil
	}
	entries = EnsureEntryAbsPaths(entries, ctx.Resolver.Cfg.WorkingDir)
	if ctx.Resolver.WithBinaries || ctx.Scope.WithBinaries {
		var err error
		entries, err = TextEntries(entries, ctx.Resolver.Cfg.WorkingDir)
		if err != nil {
			return nil, err
		}
	}
	return FilterEntriesByNotContent(entries, ctx.Stage.Values[0])
}

// applyChangedStageCase serves command.StageChanged and command.StageChangedDiff;
// the *Diff variant only changes the emit shape downstream, not the
// selected file set.
func applyChangedStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	if !ctx.GitCtx.Enabled {
		return entries, nil
	}
	return FilterChangedEntries(ctx.GitCtx, command.ExecutionScope{Changed: true}, entries)
}

func applyStagedStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	if !ctx.GitCtx.Enabled {
		return entries, nil
	}
	return FilterChangedEntries(ctx.GitCtx, command.ExecutionScope{Changed: true, Staged: true}, entries)
}

func applyUnstagedStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	if !ctx.GitCtx.Enabled {
		return entries, nil
	}
	return FilterChangedEntries(ctx.GitCtx, command.ExecutionScope{Changed: true, Unstaged: true}, entries)
}

func applyUntrackedStageCase(ctx stageContext, entries []Entry) ([]Entry, error) {
	if !ctx.GitCtx.Enabled {
		return entries, nil
	}
	return FilterChangedEntries(ctx.GitCtx, command.ExecutionScope{Changed: true, Untracked: true}, entries)
}

// applyDiffStageCase, applyPathsStageCase, applyLinesStageCase are no-ops:
// these are output-shape modifiers, not file-set filters. They appear in
// scope.Stages for completeness so canonicalScopeArgs round-trips, but
// the file set they "apply to" is whatever the upstream stages produced.
func applyDiffStageCase(_ stageContext, entries []Entry) ([]Entry, error) {
	return entries, nil
}

func applyPathsStageCase(_ stageContext, entries []Entry) ([]Entry, error) {
	return entries, nil
}

func applyLinesStageCase(_ stageContext, entries []Entry) ([]Entry, error) {
	return entries, nil
}

// applyNoIgnoreStage expands the already-resolved scope targets during
// checkpoint replay. Initial discovery sees --no-ignore authorization before it
// resolves targets, but a prediscovered checkpoint contains only the earlier
// visible set and must recover ignored entries when the no-ignore stage is
// replayed. Resolve each target independently so `src --no-ignore` cannot
// widen to ignored files elsewhere in cwd.
func applyNoIgnoreStage(resolver *Resolver, s command.ExecutionScope, entries []Entry) ([]Entry, error) {
	targets := s.Targets
	if len(targets) == 0 {
		targets = []string{"."}
	}
	out := append([]Entry(nil), entries...)
	for _, target := range targets {
		target = normalizeRelPath(target)
		if target == "" {
			target = "."
		}
		if resolver.noIgnoreTargetWalked(target) {
			continue
		}

		var included []Entry
		if resolver.isPatternTarget(target) {
			var err error
			included, _, _, _, err = resolver.resolveGlobTarget(-1, target, platform.Palette{})
			if err != nil {
				return nil, err
			}
		} else {
			var handled bool
			var err error
			included, handled, _, err = resolver.resolveExactTarget(target, false, platform.Palette{})
			if err != nil {
				return nil, err
			}
			if !handled {
				continue
			}
		}
		out = append(out, included...)
	}
	return DedupeEntriesByPathPreserveOrder(out), nil
}

func FilterEntriesByExactStagePaths(entries []Entry, paths []string, keepMatches bool) []Entry {
	wanted := make(map[string]struct{}, len(paths))
	for _, value := range paths {
		normalized := normalizeRelPath(value)
		if normalized == "" {
			continue
		}
		wanted[normalized] = struct{}{}
	}

	out := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		_, matched := wanted[normalizeRelPath(entry.RelPath)]
		if keepMatches == matched {
			out = append(out, entry)
		}
	}
	return out
}

func filterEntriesByStagePatterns(entries []Entry, patterns []string, keepMatches bool) ([]Entry, error) {
	if len(patterns) == 0 {
		return entries, nil
	}

	matchers := make([]StageValueMatcher, 0, len(patterns))
	for _, pattern := range patterns {
		matcher, err := classifyStageValueAmong(pattern, len(entries), func(i int) string { return entries[i].RelPath })
		if err != nil {
			return nil, newUsageError("Error: invalid pattern %q.", pattern)
		}
		matchers = append(matchers, matcher)
	}

	out := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		matched := MatchesStageValues(entry.RelPath, matchers)
		if keepMatches {
			if matched {
				out = append(out, entry)
			}
			continue
		}
		if !matched {
			out = append(out, entry)
		}
	}
	return out, nil
}

func ClassifyStageValue(value string) (StageValueMatcher, error) {
	if hasGlobChars(value) {
		normalized := normalizeGlobStageValue(value)
		re, err := compileGlob(normalized)
		if err != nil {
			return StageValueMatcher{}, err
		}
		return StageValueMatcher{
			kind:          stageValueMatchGlob,
			value:         normalized,
			hasGlob:       true,
			suffixGlob:    isLiteralSuffixGlob(normalized),
			literalSuffix: strings.TrimPrefix(normalized, "*"),
			glob: compiledGlob{
				raw: value,
				re:  re,
			},
		}, nil
	}

	return classifyLiteralStageValue(value), nil
}

// classifyLiteralStageValue reads a value as a name or path, ignoring any
// pattern characters in it.
func classifyLiteralStageValue(value string) StageValueMatcher {
	normalized, dirOnly := normalizeStageValue(value)
	switch {
	case dirOnly:
		return StageValueMatcher{kind: stageValueMatchSubtree, value: normalized, dirOnly: true}
	case strings.Contains(normalized, "/"):
		return StageValueMatcher{kind: stageValueMatchAnchored, value: normalized}
	default:
		return StageValueMatcher{kind: stageValueMatchBare, value: normalized}
	}
}

// classifyStageValueAmong is ClassifyStageValue with "an exact path wins
// first", as in git (v0.7.17, user 2026-11-27): a value with pattern
// characters that names a path in the scope exactly (a file, or a folder of
// one) is that path, not a pattern. Next.js and SvelteKit name folders and
// files [id], [slug] or [...all]; read as a pattern, `app/[id].tsx` selected
// app/d.tsx and `app/[page]/page.tsx` nothing. Real patterns are unchanged:
// `app/[p]age.tsx` names no path, so it stays a pattern. Only values with
// pattern characters pay the one extra pass over the scope.
func classifyStageValueAmong(value string, count int, relPath func(int) string) (StageValueMatcher, error) {
	if hasGlobChars(value) {
		literal := classifyLiteralStageValue(value)
		if literal.value != "" {
			for i := 0; i < count; i++ {
				if MatchesStageValue(relPath(i), literal) {
					return literal, nil
				}
			}
		}
	}
	return ClassifyStageValue(value)
}

func isLiteralSuffixGlob(pattern string) bool {
	if !strings.HasPrefix(pattern, "*") {
		return false
	}
	for i := 1; i < len(pattern); i++ {
		ch := pattern[i]
		if ch >= 0x80 || ch == '*' || ch == '?' || ch == '[' || ch == '/' || ch == '\n' {
			return false
		}
	}
	return true
}

func normalizeStageValue(value string) (string, bool) {
	value = strings.ReplaceAll(value, "\\", "/")
	dirOnly := strings.HasSuffix(value, "/")
	normalized := normalizeRelPath(value)
	if normalized == "" {
		return "", dirOnly
	}
	return normalized, dirOnly
}

func normalizeGlobStageValue(value string) string {
	value = strings.ReplaceAll(value, "\\", "/")
	for strings.HasPrefix(value, "./") {
		value = strings.TrimPrefix(value, "./")
	}
	for strings.Contains(value, "//") {
		value = strings.ReplaceAll(value, "//", "/")
	}
	return value
}

func MatchesStageValues(relPath string, matchers []StageValueMatcher) bool {
	for _, matcher := range matchers {
		if MatchesStageValue(relPath, matcher) {
			return true
		}
	}
	return false
}

func MatchesStageValue(relPath string, matcher StageValueMatcher) bool {
	basename := path.Base(relPath)
	switch matcher.kind {
	case stageValueMatchGlob:
		// Go's regexp dot does not consume newlines. Preserve that behavior
		// rather than broadening matches for unusual but valid filenames.
		if matcher.suffixGlob && !strings.ContainsRune(relPath, '\n') {
			return strings.HasSuffix(basename, matcher.literalSuffix) || strings.HasSuffix(relPath, matcher.literalSuffix)
		}
		if matcher.glob.re.MatchString(basename) || matcher.glob.re.MatchString(relPath) {
			return true
		}
	case stageValueMatchSubtree:
		return matchesStageSubtree(relPath, matcher.value)
	case stageValueMatchAnchored:
		return relPath == matcher.value || strings.HasPrefix(relPath, matcher.value+"/")
	case stageValueMatchBare:
		if basename == matcher.value {
			return true
		}
		return relPathHasDirSegment(relPath, matcher.value)
	}
	return false
}

func matchesStageSubtree(relPath, subtree string) bool {
	if subtree == "." {
		return relPath != "" && relPath != "."
	}
	prefix := subtree + "/"
	if strings.Contains(subtree, "/") {
		return strings.HasPrefix(relPath, prefix)
	}
	return strings.HasPrefix(relPath, prefix) || strings.Contains(relPath, "/"+prefix)
}

func relPathHasDirSegment(relPath, want string) bool {
	if want == "" || want == "." {
		return false
	}

	dir := path.Dir(relPath)
	if dir == "." || dir == "" {
		return false
	}
	for _, segment := range strings.Split(dir, "/") {
		if segment == want {
			return true
		}
	}
	return false
}
