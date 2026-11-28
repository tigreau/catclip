package cli

import (
	"fmt"
	"path"
	"strings"
)

func validateDirectPathPatterns(surface string, values []string, exactValues bool) error {
	if exactValues {
		return nil
	}
	for _, value := range values {
		if value != "-" && strings.Contains(value, "**") {
			return UnsupportedDoubleStarError(surface, value)
		}
	}
	return nil
}

func renderUnsupportedDoubleStarValidationFailure(surface, value string) string {
	if surface == "target" {
		return renderUnsupportedTargetDoubleStar(value)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Error: %s patterns do not support '**': %s.\n\n", surface, singleQuoted(value))
	b.WriteString("  In Catclip filters, '*' already matches across folders.\n")

	normalized := strings.ReplaceAll(value, "\\", "/")
	if strings.Trim(normalized, "*") == "" {
		if surface == "--only" {
			b.WriteString("  This pattern would keep every file, so remove the --only stage.")
		} else {
			fmt.Fprintf(&b, "  This pattern would exclude every file. If that is intentional, use:\n    %s %s",
				surface, shellQuoteHint("*"))
		}
		return b.String()
	}

	prefix := literalPrefixBeforeDoubleStar(value)
	rawBase := path.Base(normalized)
	if strings.Trim(rawBase, "*") == "" {
		if prefix == "" {
			prefix = "."
		}
		fmt.Fprintf(&b, "  Use the directory target directly:\n    catclip %s", shellQuoteHint(prefix))
		return b.String()
	}
	base := collapseAdjacentStars(rawBase)
	if base != "" && base != "." && base != "/" && !strings.Contains(base, "**") {
		if prefix == "" {
			prefix = "."
		}
		fmt.Fprintf(&b, "  Use a directory target plus a single-star filter:\n    catclip %s %s %s",
			shellQuoteHint(prefix), surface, shellQuoteHint(base))
		return b.String()
	}
	fmt.Fprintf(&b, "  Use a single '*' instead, for example:\n    catclip src %s %s", surface, shellQuoteHint("*.tsx"))
	return b.String()
}

func renderUnsupportedTargetDoubleStar(value string) string {
	prefix := literalPrefixBeforeDoubleStar(value)
	if prefix == "" {
		prefix = "."
	}
	return TargetDoubleStarMessage(value, prefix, collapseAdjacentStars(path.Base(strings.ReplaceAll(value, "\\", "/"))))
}

// TargetDoubleStarMessage is the error for a target with '**', in plain
// words (user, 2026-11-29; was "Positional target patterns do not support
// '**'" with "directory target ... recursive file matching"). folder is the
// part before the first pattern ("." for none), base the last part with
// repeated stars collapsed. internal/discovery keeps a copy of this text
// (targetDoubleStarMessage): it may not import this package.
func TargetDoubleStarMessage(value, folder, base string) string {
	// Name the target: with several targets the reader must know which one
	// (the same "(got ...)" form as --token-limit).
	head := fmt.Sprintf("Error: A target can't contain '**' (got %s).\n\n", singleQuoted(value))
	in := " in " + singleQuoted(folder)
	if folder == "." {
		in = ""
	}
	if strings.Trim(base, "*") == "" || base == "." || base == "/" {
		return head + fmt.Sprintf("  To copy every file%s:\n    catclip %s", in, shellQuoteHint(folder))
	}
	return head + fmt.Sprintf("  To search every folder%s, name the folder and filter it:\n    catclip %s --only %s",
		in, shellQuoteHint(folder), shellQuoteHint(base))
}

func literalPrefixBeforeDoubleStar(value string) string {
	normalized := strings.ReplaceAll(value, "\\", "/")
	before, _, _ := strings.Cut(normalized, "**")
	before = strings.TrimSuffix(before, "/")
	if before == "" {
		return ""
	}
	for strings.ContainsAny(path.Base(before), "*?[") {
		next := path.Dir(before)
		if next == before || next == "." {
			return ""
		}
		before = next
	}
	return before
}

func collapseAdjacentStars(value string) string {
	for strings.Contains(value, "**") {
		value = strings.ReplaceAll(value, "**", "*")
	}
	return value
}

func shellQuoteHint(value string) string {
	if value == "" {
		return "''"
	}
	if !strings.ContainsAny(value, " \t\n'\"\\$&;|<>*?[](){}!") {
		return value
	}
	return singleQuoted(strings.ReplaceAll(value, "'", `'"'"'`))
}
