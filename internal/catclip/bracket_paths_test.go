package catclip

import (
	"bytes"
	"strings"
	"testing"
)

// Next.js, SvelteKit and Nuxt name files and folders [id], [slug], [page].
// As in git, an exact path wins first; a value that names no path is still a
// pattern (v0.7.17, user 2026-11-27).
func TestBracketPathsAreExactPathsFirst(t *testing.T) {
	project := setupTestProject(t, map[string]string{
		"app/[page]/page.tsx":        "export default function Page() {}\n",
		"app/[page]/layout.tsx":      "export default function Layout() {}\n",
		"app/[page]-old.tsx":         "old\n",
		"app/[id].tsx":               "id route\n",
		"app/id.tsx":                 "id\n",
		"app/d.tsx":                  "d\n",
		"app/page.tsx":               "home\n",
		"app/product/[handle]/x.tsx": "handle\n",
	})
	for _, tt := range []struct {
		args []string
		want string
	}{
		// targets
		{[]string{"app/[page]/page.tsx"}, "app/[page]/page.tsx"},
		{[]string{"app/[page]"}, "app/[page]/layout.tsx app/[page]/page.tsx"},
		{[]string{"app/[id].tsx"}, "app/[id].tsx"},
		{[]string{"app/[p]age.tsx"}, "app/page.tsx"}, // a real pattern stays one
		// --only / --exclude
		{[]string{".", "--only", "app/[id].tsx"}, "app/[id].tsx"},
		{[]string{".", "--only", "app/[page]"}, "app/[page]/layout.tsx app/[page]/page.tsx"},
		{[]string{".", "--only", "app/product/[handle]/"}, "app/product/[handle]/x.tsx"},
		{[]string{".", "--only", "[page]"}, "app/[page]/layout.tsx app/[page]/page.tsx"},
		{[]string{".", "--only", "app/[p]age.tsx"}, "app/page.tsx"},
		{[]string{"app", "--exclude", "app/[page]", "app/product/[handle]/", "app/[id].tsx", "app/[page]-old.tsx"}, "app/d.tsx app/id.tsx app/page.tsx"},
		// a --contains picker selection replays exactly
		{[]string{".", "--contains", "default", "--only", "app/[page]/page.tsx"}, "app/[page]/page.tsx"},
	} {
		args := append(append([]string(nil), tt.args...), "--paths", "--headless")
		cfg := parseInProject(t, project, args)
		var out, errOut bytes.Buffer
		if err := run(cfg, &out, &errOut); err != nil {
			t.Errorf("%v: %v\n%s", tt.args, err, errOut.String())
			continue
		}
		if got := strings.Join(strings.Fields(strings.ReplaceAll(out.String(), "\\", "/")), " "); got != tt.want {
			t.Errorf("%v:\n got  %q\n want %q\n%s", tt.args, got, tt.want, errOut.String())
		}
		if strings.Contains(errOut.String(), "cannot match file paths") {
			t.Errorf("%v: an existing folder is not a dead pattern:\n%s", tt.args, errOut.String())
		}
	}
}
