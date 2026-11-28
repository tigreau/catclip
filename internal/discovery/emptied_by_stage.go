package discovery

import (
	"fmt"
	"strings"

	"github.com/tigreau/catclip/internal/command"
	"github.com/tigreau/catclip/internal/platform"
	"github.com/tigreau/catclip/internal/search"
)

// When a filter removes the last files of a scope, name that filter and show
// what it searched in, instead of the general "No text files found" guess
// (v0.7.17, user 2026-11-24/27). The filter loop records it as it happens
// (one comparison per filter; finding it afterwards would mean running the
// filters again). The suggestion is the scope cut just before that filter,
// rendered like the Resolved command, so it shows exactly what the filter
// saw. --depth stops with its own error, Git filters keep their message, and
// the binary-only and trailing-slash messages already explain theirs.

// emptiedByStageDiagnostic explains why scope s became empty at stage index
// i, or returns nil for stages that explain themselves elsewhere.
func emptiedByStageDiagnostic(s command.ExecutionScope, i, scopeIndex int, headless bool, colors platform.Palette, input stageInput) *Diagnostic {
	stage := s.Stages[i]
	flag, _ := command.StageFlag(stage.Kind)
	headline, extra := "", ""
	switch stage.Kind {
	case command.StageOnly:
		headline, extra = onlyEmptiedHeadline(s, i, colors, input)
	case command.StageExclude:
		headline = fmt.Sprintf("--exclude %s removed every file.", quotedStageValues(stage))
	case command.StageSize:
		switch len(stage.Nums) {
		case 1:
			headline = fmt.Sprintf("No file of at least %d KiB.", stage.Nums[0])
		case 2:
			headline = fmt.Sprintf("No file between %d and %d KiB.", stage.Nums[0], stage.Nums[1])
		default:
			return nil
		}
	case command.StageContains:
		headline, extra = fmt.Sprintf("No file contains %s.", quotedStageValues(stage)), regexTips(colors)
	case command.StageNotContains:
		headline, extra = fmt.Sprintf("Every file contains %s, so --not-contains left none.", quotedStageValues(stage)), regexTips(colors)
	case command.StageSnippet:
		headline, extra = fmt.Sprintf("No lines matched --snippet %s.", quotedStageValues(stage)), regexTips(colors)
	default:
		return nil
	}
	cut := s
	cut.Stages = append([]command.Stage(nil), s.Stages[:i]...)
	args := strings.Join(scopeCommandArgs(cut), " ")
	var see string
	if headless {
		listArgs := strings.Join(scopeCommandArgs(fileSelectionOnly(cut)), " ")
		// --paths instead of -ot for agents, without repeating --headless:
		// an agent adds it to its commands anyway (user, 2026-11-29).
		see = fmt.Sprintf("  %sTo list what %s searched in:%s\n    %scatclip %s --paths%s",
			colors.Dim, flag, colors.Reset, colors.OK, listArgs, colors.Reset)
	} else {
		see = fmt.Sprintf("  %sTo see what %s searched in, without copying (both do the same):%s\n    %scatclip %s -ot%s\n    %scatclip %s --only-tree%s",
			colors.Dim, flag, colors.Reset, colors.OK, args, colors.Reset, colors.OK, args, colors.Reset)
	}
	diag := scopedDiagnostic(scopeIndex, func(si int) string {
		message := fmt.Sprintf("%sWarning:%s %s%s", colors.Warn, colors.Reset, headline, diagnosticScopeSuffix(si))
		if extra != "" {
			message += "\n\n" + extra
		}
		return message + "\n\n" + see
	})
	diag.ExplainsEmptyResult = true
	return &diag
}

// stageInput is the file list a stage received (what it searched in).
type stageInput struct {
	count   int
	relPath func(int) string
}

// deeperMatchLimit keeps the "Deeper down there is" list short.
const deeperMatchLimit = 3

// onlyEmptiedHeadline words the --only case by the kind of value: a pattern
// matches files; a path with / starts from the folder catclip runs in. For a
// file path, files deeper down that end with it are listed (up to three, then
// "and N more") with the */ form that selects them, so the reader can judge
// whether that is what they meant; catclip never picks one (user
// 2026-11-27). For a literal path, */path means "ends with /path" (* crosses
// folders in --only), so one suffix pass over the filter's own list gives the
// same files (about 1 ms on linux-master's 92k files; only on this empty
// path). A folder value (trailing /) gets only the explanation: a pattern
// ending in / matches nothing.
func onlyEmptiedHeadline(s command.ExecutionScope, i int, colors platform.Palette, input stageInput) (string, string) {
	stage := s.Stages[i]
	if stage.ExactValues {
		return "--only - matched no file (the paths read from stdin).", ""
	}
	allPatterns := true
	for _, v := range stage.Values {
		if !hasGlobChars(v) {
			allPatterns = false
		}
	}
	if allPatterns {
		return fmt.Sprintf("--only %s matched no file.", quotedStageValues(stage)), ""
	}
	headline := fmt.Sprintf("--only %s matched no file or folder.", quotedStageValues(stage))
	if len(stage.Values) != 1 {
		return headline, ""
	}
	value := strings.TrimPrefix(strings.ReplaceAll(stage.Values[0], `\`, "/"), "./")
	if hasGlobChars(value) || !strings.Contains(strings.TrimSuffix(value, "/"), "/") {
		return headline, ""
	}
	explain := fmt.Sprintf("  %sA path with / starts from the folder you run catclip in.%s", colors.Dim, colors.Reset)
	if strings.HasSuffix(value, "/") || input.relPath == nil {
		return headline, explain
	}
	suffix := "/" + value
	var found []string
	total := 0
	for n := 0; n < input.count; n++ {
		if p := input.relPath(n); strings.HasSuffix(p, suffix) {
			total++
			if len(found) < deeperMatchLimit {
				found = append(found, p)
			}
		}
	}
	if total == 0 {
		return headline, explain
	}
	var b strings.Builder
	b.WriteString(explain)
	if total == 1 {
		fmt.Fprintf(&b, "\n  %sDeeper down there is:%s", colors.Dim, colors.Reset)
	} else {
		fmt.Fprintf(&b, "\n  %sDeeper down there are:%s", colors.Dim, colors.Reset)
	}
	for _, p := range found {
		fmt.Fprintf(&b, "\n    %s", p)
	}
	if total > len(found) {
		fmt.Fprintf(&b, "\n    %sand %d more%s", colors.Dim, total-len(found), colors.Reset)
	}
	use := "it"
	if total > 1 {
		use = "them"
	}
	cut := s
	cut.Stages = append(append([]command.Stage(nil), s.Stages[:i]...), command.Stage{Kind: command.StageOnly, Values: []string{"*/" + value}})
	fmt.Fprintf(&b, "\n  %sTo use %s, start the path with */:%s\n    %scatclip %s%s",
		colors.Dim, use, colors.Reset, colors.OK, strings.Join(scopeCommandArgs(cut), " "), colors.Reset)
	return headline, b.String()
}

// scopeCommandArgs renders a scope as command arguments (as the Resolved
// command does), with "." for a scope without targets.
func scopeCommandArgs(s command.ExecutionScope) []string {
	if len(s.Targets) == 0 {
		s.Targets = []string{"."}
	}
	return command.CanonicalScopeArgs(s)
}

func quotedStageValues(stage command.Stage) string {
	quoted := make([]string, len(stage.Values))
	for i, v := range stage.Values {
		quoted[i] = SingleQuoted(v)
	}
	return strings.Join(quoted, ", ")
}

// regexTips are the shared tips for the content searches.
func regexTips(colors platform.Palette) string {
	// No separate \n tip (user, 2026-11-28): a backslash makes every
	// following character special (\n, \t, \d, ...); the examples cover "\"
	// itself, so `\\n` finds the text \n.
	lines := []string{fmt.Sprintf("  %sThe pattern is a regular expression (smart-case: uppercase makes it case-sensitive).%s", colors.Dim, colors.Reset)}
	for _, line := range search.RegexEscapeExamples() {
		indent := line[:len(line)-len(strings.TrimLeft(line, " "))]
		lines = append(lines, indent+colors.Dim+strings.TrimLeft(line, " ")+colors.Reset)
	}
	return strings.Join(lines, "\n")
}

func explainsEmptyResult(diags []Diagnostic) bool {
	for _, d := range diags {
		if d.ExplainsEmptyResult {
			return true
		}
	}
	return false
}

// fileSelectionOnly keeps what selects files and drops the output forms, so
// `--paths` can be added: a diff mode becomes its Git selection
// (--unstaged-diff → --unstaged) and --snippet becomes --contains (it keeps
// the same files). The tree (-ot) accepts output forms, so it needs none of
// this.
func fileSelectionOnly(s command.ExecutionScope) command.ExecutionScope {
	stages := make([]command.Stage, 0, len(s.Stages))
	for _, stage := range s.Stages {
		switch stage.Kind {
		case command.StagePaths, command.StageMetadata, command.StageDiff, command.StageLines:
			continue
		case command.StageChangedDiff:
			stage = command.Stage{Kind: command.StageChanged}
		case command.StageStagedDiff:
			stage = command.Stage{Kind: command.StageStaged}
		case command.StageUnstagedDiff:
			stage = command.Stage{Kind: command.StageUnstaged}
		case command.StageSnippet:
			stage = command.Stage{Kind: command.StageContains, Values: stage.Values}
		}
		stages = append(stages, stage)
	}
	s.Stages = stages
	return s
}

// AppendEmptiedByStage adds the "this filter removed the last files" message
// for step-by-step views (the filter menu) that apply one stage at a time:
// stage i of s took inputCount files to none. Nothing is added when a message
// from this step (diags[from:]) already explains the empty result.
func AppendEmptiedByStage(diags []Diagnostic, from int, s command.ExecutionScope, i, inputCount, scopeIndex int, headless bool, colors platform.Palette, inputRelPath func(int) string) []Diagnostic {
	if inputCount == 0 || i < 0 || i >= len(s.Stages) || explainsEmptyResult(diags[from:]) {
		return diags
	}
	if diag := emptiedByStageDiagnostic(s, i, scopeIndex, headless, colors, stageInput{inputCount, inputRelPath}); diag != nil {
		diags = append(diags, *diag)
	}
	return diags
}
