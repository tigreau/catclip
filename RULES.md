# catclip: Architecture and Product Rules

catclip is a context gatherer for LLMs. This is the Go rewrite of the original Bash implementation.

This file is the single reference for current architecture and product rules. Historical benchmark figures describe their recorded workloads, not universal latency guarantees.

## How to use this file

**Keywords.** The key words MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are to be interpreted as described in BCP 14 ([RFC 2119](https://www.rfc-editor.org/rfc/rfc2119), [RFC 8174](https://www.rfc-editor.org/rfc/rfc8174)) when, and only when, they appear in all capitals. MUST rules are invariants: breaking one is a bug. SHOULD rules are defaults: deviate only with a stated reason. Sentences without a keyword describe current behavior. Imperative bullets ("Keep…", "Use…") describe the expected implementation and carry SHOULD strength unless a keyword says otherwise.

**Rule anatomy.** Each rule has:

- a numbered title and a one-sentence **statement**
- **Why:** the reason the rule exists
- requirements, split into numbered parts (such as 20.7) when a rule is large
- **Examples** of correct and incorrect usage, where they help
- **Enforced by:** the tests or guards that check it, if any
- **See:** reference functions and design documents
- **History:** past regressions or measurements that shaped it, if any

**Numbers are permanent IDs.** Code comments, commit messages and design documents cite rules by number. Never renumber a rule; add new rules at the end. Update this file in the same change as any behavior it describes.

## Terms

| Term | Meaning |
| --- | --- |
| Scope | Targets plus the modifiers that follow them, up to the next `--then` |
| Stage | One modifier within a scope (`--only`, `--recent`, `--contains`, …), applied in order |
| Generation | The sealed, ordered set of paths an interactive target selection observed (rules 19, 20) |
| Retained state | Entries kept from a generation after accepted stages; written as checkpoints for previews |
| Checkpoint | A temp file holding retained state for a preview subprocess |
| Parent, child | The main catclip process, and the `--internal-*` preview subprocesses fzf launches |
| Focused output | Snippets, line ranges and patches, as opposed to whole files |
| Refinement | A focused stage (`--snippet`, a diff) that narrows a file to excerpts |
| Payload | The plain bytes catclip emits |
| Sink | Where the payload goes: stdout, clipboard text, or a bundle file |
| Picker | An interactive fzf screen. Every picker is fzf; fzf filter mode under `--headless` ranks candidates without a screen and is not a picker. Each picker has one name, listed in [Pickers](#pickers) |
| Bundle | The payload saved as a file and copied to the clipboard as a file reference |
| Root | The coordinating package `catclip` in `internal/catclip`, not the repository root |
| `.hiss` | catclip's own ignore file, layered on `.gitignore` |

### Pickers

| Picker | Prompt | Opens when |
| --- | --- | --- |
| Target picker | `select>`, or `then>` for a later scope | bare `catclip`, an ambiguous target, or a new scope after `--then` |
| Filter menu | `filter>` | bare `--`; lists `[unpack]` (before any filter), `[finish early]`, `[extras]`, `[file inclusion]` and the filters |
| Value pickers | `only>`, `depth>`, `recent>`, `match>`, `token-limit>`, … | a filter or Extras option that needs a value. Per-row stage pickers (rule 24) are value pickers whose rows are candidate stage values, such as `--size` buckets or `--depth` levels |
| Output picker | `output>` | choosing the sink (`startup_sink_picker.go` in code) |
| Unpack picker | `unpack>` | `--unpack`, after the root question; the `[unpack]` submenu also uses `unpack>` and `file>` |
| Theme browser | `theme>` | `--theme` |

The target picker, filter menu, value pickers and output picker build a command interactively; the code calls this the startup flow (`startup_*.go`).

## Index

| Area | Rules |
| --- | --- |
| Selection | [1 Truthful views](#1-selection-and-payload-views-must-be-truthful) · [2 Working-tree paths](#2-working-tree-paths-win) · [3 Selector badges](#3-selectors-drive-status-ui) · [4 Explicit ignored roots](#4-explicit-roots-can-enter-ignored-paths) · [5 Exact beats fuzzy](#5-exact-beats-fuzzy) · [6 Scopes and merging](#6-one-scope-one-meaning) · [7 Stage order](#7-stage-order-is-semantic) · [11 Binary detection](#11-decoded-nul-defines-binary-content) · [12 No silent skips](#12-no-silent-skips) · [31 File inclusion](#31-file-inclusion-is-scope-local) · [32 No `--include`](#32---include-stays-removed) |
| Output | [8 Single writer](#8-single-writer-integrity) · [16 Sinks and binaries](#16-same-plain-payload-different-sink) · [25 Bounded previews](#25-body-previews-are-bounded-complete-tree-documents-and-final-output-remain-complete) · [26 Empty plans](#26-never-open-the-output-picker-for-an-empty-plan) · [27 Smart snippets](#27-smart-snippet-finds-first-then-chooses-a-block) · [29 `--unpack`](#29---unpack-writes-only-what-was-confirmed-all-checks-first) · [30 `--token-limit`](#30---token-limit-cuts-the-final-payload-at-a-byte-budget) |
| Interactive | [10 Convenience layer](#10-interactive-is-a-convenience-layer) · [14 Quiet and progress](#14-quiet-means-minimal-ux-not-different-semantics) · [15 Reversible input](#15-interactive-recovery-state-must-be-reversible) · [19 Discovery once](#19-discovery-is-the-parents-job-once-per-authorized-target-generation) · [20 Sealed generations and caches](#20-args-describe-the-command-the-sealed-generation-owns-interactive-membership) · [23 Scope-local previews](#23-value-picker-previews-are-scope-local) · [24 Lazy per-row pickers](#24-per-row-stage-pickers-stay-lazy) · [28 Progress footer](#28-interactive-progress-is-a-derived-filter-outline) · [33 Short flags](#33-short-flags-are-for-submenu-options-never-for-filters) |
| Platform and structure | [9 Fast visible path](#9-safe-path-is-fast-path) · [13 Diagnostics and presentation](#13-diagnostics-must-be-actionable-presentation-never-changes-meaning) · [17 Bundled tools](#17-bundled-tooling-is-part-of-the-product) · [18 fzf command transport](#18-picker-previews-stay-posix-free) · [21 Pipeline linearity](#21-pipeline-linearity) · [22 Resolved command parity](#22-resolved-command-parity) |

Other sections: [Layout](#layout), [Execution flow](#execution-flow), [Output tags](#output-tags), [Path / picker rules](#path--picker-rules), [Git / rg performance](#git--rg-performance-rules), [Output pipeline](#output-pipeline-rules), [Clipboard by platform](#clipboard-by-platform), [Known remaining costs](#known-remaining-costs), [Profiling](#profiling), [Notes for future passes](#notes-for-future-passes).

## Layout

- `cmd/catclip/main.go` is the thin binary entrypoint.
- Package `catclip` in `internal/catclip` coordinates startup, dispatch, package wiring, diagnostics and final output. It moved there from the module root in v0.7.16 to keep the repository root short; the package name stayed, so only import paths changed.
- The module root keeps one Go file, `version.go`, which embeds `VERSION` (`go:embed` cannot reach a parent folder). `internal/catclip` reads it as `root.SourceVersion`; release builds set `github.com/tigreau/catclip/internal/catclip.releaseVersion` with `-ldflags -X`. A stale project-local or installed `VERSION` file therefore cannot redefine the executable's version.
- Domain implementation lives in the `internal/*` packages. The broad single-package layout was replaced in v0.6.0; its former rationale MUST NOT be used to bypass the existing boundaries.

### Package ownership

Listed roughly in pipeline order (rule 21). File names are relative to their owning package.

| Package | Responsibility and reference files |
| --- | --- |
| `internal/catclip` (package `catclip`) | `main.go` startup and wiring; `cli.go` dispatch and parsed-command adapters; `run_output.go` report/emit orchestration; positional glob/dotfile normalization; diagnostic policy and styles; explicit update-check action |
| `internal/command` | Typed command, scope, stage, invocation and output-mode models; canonical command rendering; stage flag spellings |
| `internal/cli` | Strict and startup parsing, flag metadata, validation/order rules, help/version text and resolved-command formatting |
| `internal/discovery` | Target resolution, visible/ignored membership, ignore attribution, ordered scope stages, Git selectors, focused-refinement evidence and checkpoint transport (`resolver.go`, `target_glob.go`, `scope_stages.go`, `run_discovery.go`) |
| `internal/search` | rg enumeration/content matching, Go text/binary classification, process-local inventory/classification caches and reload cancellation (`ripgrep.go`, `text_classifier.go`, `path_classification_cache.go`) |
| `internal/git` | Git subprocess queries and repository context |
| `internal/output` | Output plans and deduplication, prepared snippets/lines/diffs, text snapshots, reports, omission notices, plain serialization and sink transport (`output_plan.go`, `prepared_output.go`, `emit.go`) |
| `internal/ui` | Startup, modifier and output pickers, undo and retained state, preview helpers and frame cache, metadata report/presentation, date formatting and the tree bridge into render |
| `internal/render` | Precomputed tree/file document rendering and syntax highlighting; no discovery, Git or rg work. A leaf: no catclip imports and no `os`, `os/exec` or `path/filepath` (`requireRenderPackageAvoidDerivationDeps`). It replaced the `catclip-tree` companion binary in v0.6.0, removing a JSON pipe that cost 268 ms (99k entries) to 930 ms (195k entries) on every preview refresh |
| `internal/picker` | fzf invocation, shell/argument transport and picker process/session ownership |
| `internal/platform` | OS, terminal/palette, editor, bundled-tool lookup and Windows process-lifetime helpers |
| `internal/updatecheck` | Explicit, foreground-only release check for `--check-update`: no startup, preview, clipboard, cache or background work. Stdlib-only leaf package. One response, bounded in time and size, serves both the version check and the release notes, which appear only when a newer release exists, with terminal Markdown formatting, and stay plain when redirected. It detects Homebrew, direct-release and source installs (the `INSTALL_METHOD` receipt) and prints the update command without running it |
| `internal/unpack` | `--unpack` bundle parsing, path safety, line-range edits, moves, the write plan and atomic writes (`bundle.go`, `paths.go`, `edits.go`, `plan.go`, `write.go`); dependency limit in rule 29 |
| `internal/theme` | Saved presentation preferences and lazy palettes; MAY depend on platform helpers and Chroma, MUST NOT depend on discovery, output, UI, search or Git |
| `fileclip` | File-reference clipboard support: the bundle file and attached binaries on copy, and copied files read by `--unpack` on macOS/Linux ([Clipboard by platform](#clipboard-by-platform)) |

### Why the coordinating package still exists

- Root coordinates packages that cannot import one another: it adapts parsed commands, installs callbacks, chooses actions and owns process exit policy.
- Discovery, output planning, interactive UI and rendering have separate owners. Evolving tree/preview behavior belongs in those packages, with root supplying the orchestration.
- `architecture_guard_test.go` enforces the import and call boundaries: render consumes precomputed documents, output cannot import UI or render, and discovery cannot import the CLI parser or root.
- New extractions SHOULD establish a useful ownership boundary and a small API. That is a design criterion, not a reason to move domain code back into root or to add a generic shared-types package.

### Why Go replaced Bash

catclip started as a Bash 3.2 script. v0.3.0 rewrote it in Go to ship one binary instead of a shell pipeline, replace shell-global state and string-heavy control flow with typed data, cut process overhead in filtering, matching and output, and make testing and platform support easier. Flags, scope semantics, `.hiss` and the `<file path="...">` output stayed the same.

**History:** benchmarks showed the remaining Bash cost was in repository-wide selection and orchestration, not only output. On linux-master a narrow `--only` took about 2 min 17 s in Bash and 4.3 s in Go; on vscode-main `catclip -q -p .` took 10.8 s and 3.2 s.

## Execution flow

How a normal run moves from argv to output. The rules below refer to these steps.

1. **Parse** args and build scopes through the `CommandSpec`/`FlagSpec` declarative model.

2. **Bypass fzf when a token is exact enough** (interactive TTY runs):
   - exact existing paths win immediately
   - exact basename file hits can also bypass the target picker
   - glob patterns (`*`, `?`, `[`) bypass the target picker and resolve directly
   - only genuinely ambiguous or shorthand queries go to fzf

3. **Resolve each target** into one of:
   - an exact file
   - an exact directory subtree
   - a glob pattern matched against the scope's visible or no-ignore file inventory
   - an fzf-backed fuzzy selection
   - an exact target, including a path hidden by an ignore rule

4. **Discover files** for resolved targets:
   - rg is the primary engine for visible file enumeration, exact visible directory targets, exact basename lookup and `--contains` matching
   - no-ignore and explicit ignored-root traversal also use rg-backed enumeration, with separate ignore attribution and nested-rule handling
   - symlinks are excluded everywhere by policy
   - visible directory targets are derived from the visible file set, so there is no separate directory walk in the hot path; they inherit rg/`.gitignore` visibility and `.hiss` filtering
   - consequence: empty directories, and directories with no surviving text files, are intentionally absent from the visible target picker

5. **Establish target membership before content classification:**
   - apply the target's ignore policy during enumeration
   - match explicit target globs against enumerated names and paths before classifying the matching subset
   - keep the complete eligible inventory for the target picker's editable fuzzy query
   - the visible target picker classifies only the visible paths it walked, never the whole no-ignore universe
   - `--only`, `--exclude`, `--depth` and other ordered stages MUST NOT be hoisted into this step

6. **Classify text/binary** through the shared hybrid classifier (rule 11): filename shortcuts, Go-only decoded-NUL scanning, empty-file admission and successful per-path reuse within the invocation.
   - classification never expands discovery membership
   - `--with-binaries` admits binary entries without the default text-only filtering; payload-specific work may still need content classification

7. **Keep candidate entries lightweight:**
   - target picker and index candidates store `RelPath` first
   - `AbsPath` is materialized only when a file survives to real work such as `--contains`, preview sizing, snippets/diffs or final emission

8. **Apply scope stages in order** (left to right within each scope):
   - **Stages run on the scope's file list**: what the targets brought in after ignore rules and binary classification.
     - File inclusion comes first and is the only part that adds files: `--no-ignore` adds ignored files below the targets, `--with-binaries` keeps binary files (rule 31).
     - Every later stage keeps or removes entries and MUST NOT add any; a path not in the list does not exist for it.
     - Stages borrow entry metadata (20.2); content filters read the contents of listed files.
     - Checks on stage values (is this value an exact path or name?) MUST use the list, never the disk. Naming an exact path as a target stays the way past ignore rules (rule 4). Known violation: the filter menu's `--only`/`--exclude` value check still stats the disk (`startupFileSetQueryMatchesExistingPath`, from v0.4.0); the fix is planned for v0.7.18.
   - **The stage that empties a scope owns the message.** When a stage removes the last entries of a scope, the scope stops there.
     - The message names that stage and its values, and gives the command that lists what the stage searched in: the scope up to that stage with `-ot` / `--only-tree`, or with `--paths` when headless (output forms dropped, so the command runs; 13.1).
     - Later stages do not run and MUST NOT be blamed, and no list of guessed causes is printed.
     - `--depth` keeps its own error, Git selectors their own message, and `--then` refinement scopes their notice (6.2).
   - **Multiple targets form one scope.** Resolve their files, union and deduplicate them, then apply the scope's stages once to the combined set, like the multiple search roots of `find`, `grep` and ripgrep.
     - `--recent N` keeps N across the union, `--size` orders the union once, and ordinary predicates apply uniformly.
     - `--depth N` measures from each resolved target independently before combining survivors.
     - `--then` is the explicit boundary for independent target sets and pipelines.
   - **Exact ignored paths belong in the target list** (`catclip src src/generated --recent 20`). They join the combined stage input, so selective ignored traversal needs no separate authorization stage.
   - **Fuzzy queries** see visible candidates only without `--no-ignore`. With it, they search one complete universe of visible and ignored files and directories; ignore policy MUST NOT become an ignored-only fallback tier.
   - **Exact paths beat basename and fuzzy lookup**, even with `--no-ignore`. A root `index.js` stays the exact target; without that path, `index.js` is visible-only basename navigation unless `--no-ignore` broadens the universe.
   - **Stages:**
     - `--no-ignore`, `-wb`: file inclusion (rule 31)
     - `--only` / `--exclude`: sequential file-set stages; literal suffix patterns match directly, with the canonical regex as fallback; `--only -` and `--exclude -` read exact paths from stdin
     - `--recent N`: sorts by mtime, keeps the top N
     - `--depth N`: filters retained entries by target-relative depth, direct children at depth 1; never a new rg walk, and never a reason to push this stage ahead of earlier filters
     - `--contains`: filters by PCRE2 regex content match, smart case by default (rg-backed)
     - `--snippet`: extracts the smallest recognized enclosing unit (a declaration, an XML/HTML element, a JSON object, a config section) for each match, falling back to blank-line-bounded paragraphs. `--snippet REGEX N` returns the matching lines plus N lines of context instead. The `snippet mode>` value picker lists the smart block and every fixed context from 0 to 200, each with a live preview, and previews emphasize only the exact regex span. The stage pins matched line numbers on entries (`SnippetMatchLines`), so output preparation never searches again
     - `--lines [START [END]]`: slices each surviving file to that 1-based range
     - Git selectors: `--changed`, `--staged`, `--unstaged`, `--untracked`
     - output shape: `--paths` (terminal), `--*-diff`, or default full-file
   - **Interactive file-set normalization** happens before argv emission: redundant literals covered by a selected pattern are dropped, repeated basename families may collapse into a wildcard, and a completely selected directory may collapse into one subtree selector when full current-scope coverage proves equivalence, without quadratic exact-path comparison. The rewritten argv MUST satisfy rule 22.
   - **Live `--only`/`--exclude` previews** MUST NOT expand every marked row into subprocess argv. Pass fzf's selected-row temp file (`{+f}`) to the checkpoint-backed internal preview and parse its value column in-process. If checkpoint setup fails, omit the live preview instead of restoring an unbounded argv fallback. This keeps the preview command a constant size for large `--no-ignore` scopes (see `docs/versions/v0.7.0/reports/RESOLVED_BUG_large_file_set_selection_argmax.md`).

9. **Build preview metadata and render the tree and summary** when needed.
   - **`--metadata` output mode.**
     - Scope-local, one row per selected path in emission order, over ordinary clipboard/stdout/bundle transport. Composes with source or paths in other `--then` scopes.
     - Paths, lines, snippets and diffs conflict only within the same scope; global `--raw` stays incompatible.
     - In the menu it sits directly below paths, outside Extras, with symmetric compatibility hiding.
     - Adjacent metadata scopes share one deduplicated report; a source/path section separates reports.
     - Metadata rows MUST NOT suppress or replace source, including empty refinements.
     - Prepared reports are reused for output measurement, preview and emission.
   - **Metadata header.** An RFC3339 materialization time, best-effort Git branch/commit with selected change counts, per-scope exact raw-visible/final-selected coverage, and causal ignored boundary paths. Extension composition is ranked by selected bytes and capped at five groups. Selections of at least 20 files may also show five directory groups and the five largest selected files. These summaries consume retained entries and MUST NOT change membership.
   - **Ignored boundaries.**
     - Keep the exact boundary total. List ignored folders first, each on its own line; then rules that ignored several files, with their count and three example paths; then single ignored files.
     - Each list shows at most 20 entries, shallower paths first. Paths under a listed folder are not repeated.
     - The collector keeps only a count and a few examples per rule and stats only listed paths. It MUST NOT calculate recursive ignored-directory sizes or stat the whole ignored inventory to rank it.
     - `--no-ignore` scopes omit ignore-derived coverage and provenance entirely.
     - Project ignore sources display relative to the project; the global `.hiss` displays as a home path, so it never looks project-owned. Windows extended and short-form paths are normalized first, with filesystem identity as the fallback for matching the global source.
   - **Binary rows** carry a final `binary` flag and add bytes but not estimated tokens to row, aggregate and footer token totals.
   - **Metadata styling.** Print and output-picker preview share field styling: emphasized basenames, dim parents, Git states, size thresholds shared with the tree, and Today/Yesterday labels. Token fields stay neutral, timestamps follow report materialization, and plain payload accounting ignores color. Previews and terminal print use the saved theme surface (13.6).
   - **The tree is a structural, path-sorted view.** Bare `--recent` and bare `--size` reorder the payload (newest or largest first) but never the tree rows. Bounded forms (`--recent N`, `--size MIN [MAX]`) may change which files remain; the surviving rows stay path-sorted.
   - **Tree flags.**
     - `--no-tree` governs only the pre-emission tree; it never suppresses the `--metadata` payload.
     - Normal `-q` runs skip tree rendering and confirmation entirely, which makes `-y` and `-nt` redundant in normal content-output runs.
     - Git status for the tree is collected only when a tree will render; `--metadata` also collects it because Git state is part of that payload.
     - Preview Git badges are selector-aligned (rule 3).
   - **Size summary.** The selection size/token summary is a fast estimate (`bytes / 4`). Metadata confirmation uses the encoded metadata payload's bytes and tokens instead, so file contents that will not be emitted cannot trigger a warning.
   - **`--only-tree`/`-ot`** is the invocation-wide never-emit policy.
     - It renders the normal selection report to stdout and exits successfully at the same boundary as declining confirmation: no prompt, no payload serialization or body streaming, no clipboard/bundle sink, no emission-success message.
     - Plan preparation MAY keep the established snippet/line/diff state, but MUST NOT keep ordinary full-file bodies.
     - Global across `--then` scopes; incompatible with `--yes`, `--print`, `--no-tree` and `--quiet`.
     - With `--headless` it prints a plain report to stdout, for explicit targets and no interaction.
     - The output picker offers "Only tree - no copy" above Headless, hidden when incompatible with the chosen output options. Focusing it switches the preview to the tree/report and disables Ctrl-T; other choices return to the source preview.

10. **Emit output** to stdout or the clipboard sink, only when the invocation's emission policy permits it.
    - Wrappers and attributes are listed in [Output tags](#output-tags).
    - `--raw` (`-r`): bare file bodies with no wrappers; several files concatenate like `cat a b`; with `--lines`, line-number prefixes are stripped, because numbered but unwrapped text is unsafe across files. A path list is already plain, so `--raw` leaves `--paths` as it is; with `--then`, the names run straight into the raw contents. Snippets and diffs stay incompatible with `--raw` (for `--metadata`, see step 9).
    - Diff modes (`--*-diff`) cover files that exist, like every other output: a deleted file cannot pass the stages (`--contains`, `--lines`, `--recent N`…), so it is not shown, and `git status --short` tells a chat what was deleted. A move Git detects shows as one rename patch with only the changed lines.
    - Unresolvable targets: warn on stderr (even with `-q`), emit what resolved, exit 1.

### Output tags

`--unpack` reads these attributes back (rule 29), so their spelling and meaning MUST NOT change without updating the reply format and unpack together.

| Output | Wrapper |
| --- | --- |
| Full file (default) | `<file path="...">` |
| `--paths` | bare relative paths, one per line, no wrapper |
| `--snippet` | `<file path="..." lines="L-L" out-of="N">`; `out-of` is the file's line count |
| Ranged `--lines` | the same `lines` and `out-of` attributes |
| Bare `--lines` | `numbered="true"`; the body carries generated line numbers |
| `--*-diff` | `<file path="..." type="diff">` (`--changed-diff`), `type="staged-diff"`, `type="unstaged-diff"`; the reply guide explains all three as one patch row |
| Untracked diff fallback | `type="untracked"` (6.3) |
| Binary | `type="binary"` description (rule 16) |
| Cut by `--token-limit` | `partial="true"` (rule 30) |
| Move, in replies | `from="OLD"` (rule 29) |

## Product rules

### 1. Selection and payload views must be truthful

The tree, metadata report and summary MUST describe the exact selected membership or final payload they label, never a looser approximation.

**Why:** users confirm and paste based on these views. An approximation means they approve something other than what they get.

### 2. Working-tree paths win

Displays MUST use paths observed in the working tree rather than historical Git names, even when Git metadata is simplified.

**Why:** users act on files as they exist in the working tree.

- This is not a live-refresh promise: interactive membership and completed preview frames follow the stable-session contract (20.2).

### 3. Selectors drive status UI

Tree badges SHOULD serve `--changed`, `--staged`, `--unstaged` and `--untracked`, not raw porcelain fidelity.

**Why:** a badge previews what a Git selector would select.

- The badges are `[S]`, `[M]`, `[?]` and `[SM]`. There is no dedicated rename badge.
- The narrowed porcelain trade-off depends on this ([Git / rg performance](#git--rg-performance-rules)).

### 4. Explicit roots can enter ignored paths

Exact file and directory targets are direct user instructions and MUST be honored even when a parent ignore rule hides them.

**Why:** naming a path exactly is a deliberate choice; refusing it forces users to disable all ignore rules to reach one folder.

- An exact ignored directory bypasses only the rule hiding that root; nested ignore rules MUST still apply.
- `--no-ignore` is the separate broad policy (rule 31). `--include` is gone for good (rule 32).
- Filters MUST NOT authorize traversal.

**Examples:**

- Correct: `catclip src/generated` enters an ignored directory; nested ignore rules inside it still apply.
- Incorrect: expecting `catclip src --only "generated/*"` to reach ignored files. `--only` filters what discovery found; it never widens it.

### 5. Exact beats fuzzy

Exact existing paths and exact basename hits MUST execute directly; genuinely ambiguous fuzzy resolution belongs to fzf, not local heuristics.

**Why:** a deterministic answer should never wait on a picker, and choosing between ambiguous matches belongs to the user.

**Examples:** `catclip src` runs directly. `catclip Button.tsx` resolves by exact basename. `catclip btn` opens fzf interactively, or returns a ranked ambiguity error with `--headless` ([Menus and headless](#menus-and-headless)).

### 6. One scope, one meaning

Targets come first, modifiers apply to that scope, and `--then` starts a new scope.

**Why:** a deterministic scope grammar lets every command, typed or picked, be read and replayed the same way.

**6.1 Scopes**

- Each scope MUST be evaluated independently, then its contribution merged under the output plan's deduplication and refinement rules. This is not literal concatenation of separate command outputs.
- Scope grammar MUST stay deterministic.
- Coverage is path-subtree based, not "conceptually related": selecting `src/vs` does not make a later `src` redundant.

**6.2 Empty refinements**

- Empty snippet/diff refinements keep negative evidence from their actual ordered stage evaluation.
- At final `--then` merging, that evidence suppresses overlapping whole bodies in either scope order. It does not affect path-list sections or files excluded before the focused stage.
- Matching, discovery and Git MUST NOT be rerun to reconstruct it.
- Valid sibling output succeeds; entirely empty output keeps no-result handling.
- Only an entirely empty focused scope gets a notice below the tree: every omitted full-file path up to five, otherwise only the count. The confirmation preview and final report share it, headless writes it as plain stderr, and payloads MUST NOT contain it.

**6.3 Cross-scope output identity is not path membership**

| Case | Result |
| --- | --- |
| Repeated whole bodies | collapse into one |
| Bare numbered output and plain full output | numbered replaces plain |
| Focused snippets, explicit ranges or real patches against a whole body | the focused output replaces the body, in either order |
| Distinct snippets or ranges, overlapping ranges included | all kept |
| Patches and focused source | both kept |
| Staged, unstaged and combined comparisons | all kept; MUST NOT be ORed together |
| Equivalent excerpts | deduplicated only with identical presentation; numbered slices and unnumbered snippets differ |

- Snippet boundaries MUST be recorded during preparation, not by parsing source wrappers or rereading or hashing files.
- Untracked diff fallback is source: one full body or the surviving focused excerpts keep `type="untracked"`.
- Paths stay independent. Tree rows and counts use unique paths; mode tags and byte/token accounting describe every surviving output unit.
- One output mode per scope and ordered filters are unchanged.

**6.4 Multi-scope reports**

- Group surviving contributions by owning scope, with one summary.
- Rows MUST be derived from the prepared plan, and grouped trees cached. Files MUST NOT be rediscovered or reread for presentation.
- Range badges list every retained excerpt; a cutoff contribution gets a separate `[partial]` badge.
- "Resolved command:" prints after the report and before confirmation or the outcome, at most once, including on empty output, early errors and clipboard failure. Tree-only reports end with the command.

### 7. Stage order is semantic

Within one scope, `--only` and `--exclude` MUST run as sequential stages, not as a globally merged rule set.

**Why:** order carries meaning. Repeated stages intersect, and interactive selections need a deterministic command form that runs identically without fzf.

- Values inside one occurrence OR together; later occurrences run after earlier ones.
- `--only` is a first-class file-set stage, not removable target-glob sugar. Targets establish the candidate scope; `--only` recursively filters it.
- Value pickers resolve human queries into exact values or patterns and emit normal `--only` stages, so the echoed command runs identically without fzf.
- `--only` MUST NOT be collapsed into target syntax: that conflates navigation with filtering, loses repeated-stage intersection, and breaks interactive-to-headless parity.
- The same applies to subtractive `--exclude` selections.

**Examples:**

- Correct: `catclip src --only "*.ts" --only "*test*"` keeps TypeScript files, then the test files among them.
- Incorrect: rewriting `catclip src --only "*.tsx"` as `catclip "src/*.tsx"`. The target glob matches only direct children of `src/`, so nested files disappear ([Filter globs](#filter-globs)).

### 8. Single writer integrity

Output order MUST stay deterministic, with exactly one sink writer and loud failure on read or write errors.

**Why:** concurrent writers or silent retries corrupt the payload in ways users cannot see before pasting.

- Details in [Output pipeline rules](#output-pipeline-rules).

### 9. Safe path is fast path

Normal visible discovery MUST stay on the optimized `.gitignore` plus `.hiss` path.

**Why:** visible discovery runs on almost every invocation; ignored and bypass flows are rare.

- rg enumerates Git-visible files; `.hiss` is applied with `rg --ignore-file`.
- Slower ignored and bypass flows MAY run off the hot path.

### 10. Interactive is a convenience layer

Complete deterministic commands MUST stay directly executable; startup fzf only helps resolve ambiguity or unfinished human input.

**Why:** catclip is both a scripting CLI and an interactive tool, and agents rely on the scripting side.

### 11. Decoded NUL defines binary content

A file is binary when its decoded content contains a NUL; filename shortcuts are deliberate approximations of that test.

**Why:** one precise definition keeps selection, previews and output consistent across platforms and rg configurations. Classification runs in Go rather than rg because it is several times faster than batched rg NUL scans, needs no rg process per batch, and keeps the binary rule fixed whatever the user's rg configuration. rg stays responsible for file enumeration and content search.

**11.1 The scanner**

- Unknown-format regular files use a bounded parallel Go scanner: reject on the first decoded NUL, otherwise read to EOF.
- UTF-16 LE/BE BOMs select aligned code-unit scanning; BOM-less input uses byte NULs. Invalid encoding alone is not binary.
- Classification MUST always run in Go and ignore `RIPGREP_CONFIG_PATH`; that variable still affects rg discovery and content queries.
- The scanner MUST NOT open symlinks or special files, infer binary content from read failures, or broaden already-enumerated membership.
- Scanner metadata SHOULD be reused for empty-file admission and preview capture.
- Cancellation MUST join workers and discard partial results.

**11.2 Name shortcuts**

- Keep the known-text and known-binary name shortcuts and empty-file admission. The lists exist to avoid opening files: on Windows, Defender charges per file read, not per enumerated path.
- The lists are asymmetric on purpose: binary names require formats that structurally guarantee NULs, while known-text names accept rare NUL-bearing misnames as a pinned divergence.

**11.3 Classification evidence is invocation-local**

- One CLI process assumes unchanged files, including across `--then` scopes.
- Successful per-path content and metadata observations SHOULD be reused, and concurrent scans coalesced. Failed or cancelled observations MUST NOT be cached as completed.
- A cancelled batch publishes no selection; independently completed file evidence MAY stay reusable.
- The cache MUST NOT own membership or ignore policy, and MUST NOT be shared across processes.
- Explicit target globs are matched against enumerated paths before classification. Ordered `--only`, `--exclude`, `--recent` or `--depth` stages MUST NOT be moved to get that optimization.
- An already complete no-ignore inventory SHOULD be reused instead of enumerating again for classification.

**Enforced by:** independent bundled-rg parity tests, separate hybrid-selection tests, and a Linux classifier race check in CI.

**History:**

- v0.6.5 added the name lists: Windows cold start on vscode-main fell from about 50 s to about 4 s.
- v0.7.7 replaced batched rg NUL scans with the Go classifier. On the external catclip-test-data corpus it classified 17,902 visible unknown-format files in a 199 ms three-run median versus 686 ms for batched rg (678 ms with rg's early stop), and 18,628 no-ignore files in 222 ms versus 885 ms. These are warm classification-phase measurements, not end-to-end startup.
- v0.7.9 narrowed explicit target globs before classification: on the Linux source corpus under Windows, classification candidates fell from 93,172 paths to 70 and warm discovery from 4.066 s to 2.875 s.
- Persistent cross-process classification caching was evaluated in v0.7.6 and deferred.

### 12. No silent skips

If catclip excludes something significant, that MUST be a deliberate product decision, never an accidental side effect.

**Why:** an unexplained gap in pasted context is worse than an error; the reader assumes the context is complete (see rules 1 and 13).

### 13. Diagnostics must be actionable; presentation never changes meaning

A diagnostic MUST tell the user what to do next, not only what went wrong. Colors and themes are presentation only: they MUST NOT change message text, payload bytes or exit status.

**Why:** a message without a next step leaves users guessing, and styling that leaks into text breaks scripts, pipes and pasted output.

**13.1 Diagnostics**

- Failed rg enumeration MUST keep bounded stderr explanations, including permission causes and a count of omitted diagnostics, not only exit status 2.
- An empty filtered Git selection MUST NOT claim the repository is clean.
- An empty result names its cause (step 8): the stage that emptied the scope, or why the targets brought no files.
  - Content filters that emptied a scope name their pattern ("No file contains 'X'.", "Every file contains 'X', so --not-contains left none.", "No lines matched --snippet 'X'.") with how to escape it, without unrelated ignore-rule tips.
  - `--only` / `--exclude` / `--size` name their values ("--only '*.zzz' matched no file.", "--exclude '*.py' removed every file."). A missed `--only` path with `/` explains that such paths start from the folder catclip runs in and, when files deeper down end with that path, lists up to three of them with the `*/` form that selects them. The message lists and MUST NOT choose: the user judges whether a listed file is what they meant. The lookup is one suffix pass over the stage's own list.
  - Targets that bring no files name the cause when catclip can tell cheaply: "'X' has no files.", "Everything in 'X' is ignored." (with `-ni`, `--all-ignore-rules` and `--hiss`), or "'X' has only binary files." (only with classification evidence, rule 31). Otherwise one general text, "No files found in 'X'.", with the ignore and binary tips. These checks run only on an empty result, and each stops at the first file it finds.
  - A missing path whose folder exists lists that folder's entries, ignored ones last and tagged `(ignored)`, from one rg listing of that folder on this error path only.
- A suggested command that uses an option with a short form SHOULD be shown in both forms, one above the other, under "(both do the same)" (`catclip . -ot` / `catclip . --only-tree`), so readers learn where the short form comes from. Hint lines that only explain an option name both inline: "add -ni (--no-ignore)".
- In a `--headless` run, a suggestion to look at files shows `--paths` instead of `-ot` / `--only-tree`: an agent reads a plain list, not a tree. Suggestions do not repeat `--headless`; an agent adds it to its commands anyway.
- A target pattern whose folder does not exist (`app/products/[id]/page.tsx`) says so in plain words ("The folder 'app/products' doesn't exist.") and shows every file in the nearest folder that exists. It does not suggest the folder name alone (a loose search): two agents read "doesn't exist" next to `catclip app/products` as a contradiction, and the file list alone led them to the right file.
- A target pattern that matched nothing says, in plain words, what it looked for and why nothing matched, with a blank line before what to run: "No file name in any folder ends in '.zzz'." (also "starts with", "contains", or "matches" plus how `*`, `?` and `[abc]` work), "A pattern picks files, not folders.", "'app/product/*.tsx' only looks at files directly in 'app/product'." with "In a target, * doesn't reach into subfolders.", and, inside an ignored folder, the ignore source and the folder to name. A target with `**` is refused as "A target can't contain '**' (got 'X')." with the folder-plus-`--only` command. Messages never use internal terms such as "glob", "cwd-relative" or "fuzzy".
- An unknown flag lists every similar flag (one: "Did you mean --contains?"), grouped by its `--help` section, using fzf's matching and a typo distance, then the pointer to `catclip --help`. When no flag is spelled like it (a flag guessed by meaning, such as `--grep` or `--function`), it lists every flag in the `--help` tables, then `catclip --help` for examples and `catclip --help-all` for the full manual, so a reader without the manual still finds `--contains` or `--snippet`. The lookup reads the rendered `--help` text and runs only on that error.
- A pattern ripgrep refuses ("'Main(' is not a valid regular expression.") says which characters to escape, and exits 2.
- A typed content pattern that is exactly a catclip flag name (`--contains --headless`, `--snippet -ni`) MUST be refused with exit 2, before any picker or other error, naming the escaped form that searches the same text (`--contains '\-\-headless'`: `\-` is a literal hyphen) and how to use the flag (give a pattern first). The check runs on the typed command only, never inside picker sessions or fzf preview commands. Pickers write a typed query of that kind in the escaped form, so the Resolved command replays (rule 22).
  - Why: a forgotten pattern (`--snippet --headless`) silently turned the next flag into the pattern, so the run was not headless and copied to the clipboard. rg and git grep refuse a bare flag-like pattern too and take it after `-e`; catclip's content filters already work like `-e`, so escaping is the way to search for such text.

**13.2 Broad selection keeps accessible files**

- Permission failures and vanished enumerated descendants are handled from required operations only. There MUST NOT be an extra stat/open preflight or a successful-access cache.
- Explicit missing targets still fail. Metadata does not require readable contents.
- Partial rg enumeration MAY be accepted only when every diagnostic identifies a permission failure; exit code 2 alone is not enough.
- A source failure MAY be skipped only before that file writes bytes. Partial writes, other I/O errors and cancellation MUST still fail.
- Preview and export counts MUST describe retained output.
- Bounded, path-attributed omissions are reported apart from payloads: on stderr, after output and before clipboard success, headless included.
- Permission errors and vanished paths MUST be distinguished. An all-unavailable selection MUST NOT report success.

**13.3 Unavailable line ranges are output omissions, not read failures**

- When a range only partly exceeds EOF, emit the available lines with their actual bounds.
- Entirely unavailable excerpts are omitted without restoring overlapping full-file bodies.
- Hide empty entries in the lines preview. Show warnings above the output tree/report and on final stderr, after a blank line.
- Broad selections list up to ten omissions, then summarize by requested range with average and longest file lengths. Explicit file selections keep their details.
- Line counts MUST be reused from preparation; diagnostics MUST NOT rescan.
- Valid siblings succeed unless another error applies. All-empty output exits 1 without opening the output picker.
- Headless warnings are plain, and omission text MUST NOT enter the payload.

**13.4 Diagnostic colors**

- Shared error output: plain errors red, warnings yellow, guidance dim, catclip recovery commands green. Already-styled discovery diagnostics keep their styling.
- Headless output, redirected diagnostics and `NO_COLOR` MUST stay plain.
- Early error handling MUST distinguish a real `--headless` flag from a fixed-arity operand with that spelling.
- Coloring MUST NOT add filesystem work, subprocesses or command reparsing.

**13.5 Terminal print colors are sink presentation only**

- Automatic syntax highlighting uses the original stdout terminal check and honors `NO_COLOR` and `TERM=dumb`.
- Headless, raw and quiet output, pipes, redirects, clipboard and bundle files MUST get the plain serialization.
- Metadata uses the same terminal policy for field colors, without lexing or a report-size cutoff. Byte/token accounting stays plain.
- Bounded source units are highlighted using their prepared boundaries. Units over 16 KiB stream unchanged, without rereading, clipping, or parsing user-written wrapper lookalikes as structure.
- A lexer failure MUST fall back before writing a colored block.
- The application supplies the renderer callback to output; output MUST NOT import render.

**13.6 Themes**

- **Coverage.** One saved theme supplies the whole picker, tree/code/metadata previews and print surfaces. Default Terminal inherits terminal colors; named themes supply their own surfaces. Final CLI trees keep their terminal palette.
- **Emphasis.** UI emphasis stays consistent across themes; source emphasis follows syntax styles. Authored search help uses explicit UI roles, never a programming-language lexer.
- **Restore.** Terminal defaults MUST be restored on success or failure, without padding or altering payload text.
- **Lazy.** Plain and headless flows MUST NOT read theme preferences or initialize palettes. Preferences are read at most once per process when presentation needs them, and only used styles load. Indexed syntax mappings are prepared only when actually highlighting, and reused within the process. File lexers and output boundaries stay independent: no eager full-style registry, extra filesystem probes or terminal color queries.

**13.7 Theme selection is an explicit settings action**

- `--theme` uses built-in samples without project I/O.
- Only Enter saves; cancel and hover MUST leave preferences unchanged.
- Only the theme browser MAY relaunch fzf for palette changes. Relaunches MUST preserve focus, query and queued input, restore terminal state on every exit, and keep fzf the sole input reader.
- Redraw and debounce handling stay in this browser; ordinary pickers and Ctrl-T MUST NOT relaunch.

**13.8 Terminal.app is the macOS development baseline**

- Validate presentation in light and dark profiles with `TERM_PROGRAM=Apple_Terminal`, `TERM=xterm-256color` and `COLORTERM` unset.
- Truecolor support is additional; it MUST NOT be forced to hide 256-color defects.
- Picker chrome and preview helpers MUST agree on terminal capabilities.

**See:** implementation rationale belongs beside the code. Theme provenance is in [SOURCES.md](internal/theme/SOURCES.md); theme behavior, limitations and validation history are in the [v0.7.11 notes](docs/versions/v0.7.11/ACTIVE_NOTE_version_scope.md) when available (`docs/` is locally ignored).

### 14. Quiet means minimal UX, not different semantics

`-q` MAY suppress presentation, confirmation and tree output; it MUST NOT change which files are selected. Pickers still open; only `--headless` forbids them.

**Why:** scripts and agents use `-q` to cut noise, and a quiet run that selects differently would silently change their results.

**14.1 Discovery progress is delayed and phase-aware**

- Fast runs show no spinner.
- After one second of an unknown-name classification batch, show that batch's completed/total jobs. Files MUST NOT be enumerated or read just to report progress.
- Slow non-classification discovery uses a generic label. After five seconds the terminal MAY ask whether cwd is the intended project.
- Transient status MUST be cleared before pickers and final output.
- Quiet, headless and nonterminal diagnostics MUST NOT enable the observer.
- Persistent-cache success notices require a real successful save; invocation-local reuse is not a disk cache.

### 15. Interactive recovery state must be reversible

Invalid interactive input MUST NOT poison the current scope state or silently mutate the command being built.

**Why:** users explore in pickers; a mistake should cost one Esc, not a restart.

- **Esc.** On the first interactive window Esc exits; on every later window, the output picker included, it steps back one picker frame. Headers say `[Esc] exit` or `[Esc] undo` to match.
- **What undo restores.** The argument frame and its retained state (20.1). fzf's own UI state (query text, cursor row, marked rows, preview scroll) is not part of undo.

**History:** undo shipped in v0.5.3 as a stack of argument frames, which kept memory bounded by command history instead of project size.

### 16. Same plain payload, different sink

Every text sink MUST get the same serialization for a resolved selection. The one exception is a default clipboard copy with binaries, whose bundle names the attached files (below).

**Why:** what users preview, print, pipe or paste must be the same bytes, or the preview stops being trustworthy (rule 1).

- **Text sinks.** stdout, `--print`, `--headless`, clipboard text and the bundle file.
- **Colors.** Terminal `--print` MAY add presentation-only ANSI colors (13.5). Pipes, headless output, clipboard and bundle files keep plain bytes.
- **Accounting.** Size/token accounting and bundle decisions use the plain payload.
- **Bundle or text.** Without binaries, a clipboard copy of 4 KiB or more goes as a bundle file, smaller text as clipboard text.
  - Why: chat web UIs (Claude, ChatGPT, Gemini) take a pasted file as an attachment, and file managers as a file. A file reference does not paste as text in terminals or editors, so `--no-bundle` forces text.
  - The default clipboard path buffers the whole payload, because the decision depends on its size. `--no-bundle` streams straight into the clipboard tool, and stdout streams too, so intentional large-text runs keep memory bounded.
- **Bundle file.** `{Documents}/catclip/{project}-{HHMMSS}.txt`, where `{Documents}` is `~/Documents`, or `XDG_DOCUMENTS_DIR` from `user-dirs.dirs` on Linux. `CATCLIP_BUNDLE_DIR` overrides the folder; the temp folder is the last fallback.
  - Why Documents: sandboxed browsers such as Firefox Snap can attach files from ordinary home folders, but not from `/tmp` or hidden folders.
  - The folder is created with mode 0700 and the file written with 0600. Each new bundle removes earlier catclip-named bundles in that folder and nothing else, and a failed copy removes the new bundle.
  - A binary that disappeared after selection is dropped from the offer, because clipboard tools reject a missing path and would lose the whole copy.
- **Binaries travel as files beside the text bundle.**
  - A default clipboard copy puts the text bundle and the original binary files on the clipboard in one offer, with the bundle at any size. Binary-only output creates no bundle.
  - Inside that bundle, each attached binary's entry says it is attached rather than omitted.
  - That wording MUST be applied after the token limit, so only binaries whose entries survive are attached, and copy-on-write, so the retained plan shared with previews and other sinks stays unchanged.
  - `--no-bundle`, `--raw` and stdout attach nothing.
  - The output picker previews the clipboard choice with the attached wording.

**See:** [Clipboard by platform](#clipboard-by-platform).

### 17. Bundled tooling is part of the product

Packaged installs MUST carry private fzf and ripgrep binaries; runtime MUST NOT silently fall back to PATH copies.

**Why:** PATH fallback brings version drift, machine-specific behavior, weaker install guarantees and harder debugging and support.

- **Pins.** ripgrep 15.2.0 and fzf 0.74.5 MUST match across the test and release workflows, the Makefile and `scripts/build-release.sh`.
- **Updates.** Release installers replace the bundled tools, so an update delivers new pins.
- **Overrides.** Packaged installs resolve fzf and rg from app-private paths. `CATCLIP_RG` and `CATCLIP_FZF` overrides are for tests and developer runs, never a user-facing PATH fallback.
- **Installer.** `install.sh` MUST run under macOS's Bash 3.2.
- **Provenance.** `--version` prints catclip, fzf and rg, each with its resolved path, marked `(CATCLIP_FZF)` or `(CATCLIP_RG)` when an override supplied it. It skips the required-tool check so it still works when a tool is missing, and a parity test keeps it in agreement with the runtime resolvers.

**History:** rg 14.1.1 handled nested ignores differently and broke inventory parity, which is why the pins must match everywhere.

### 18. Picker previews stay POSIX-free

Every command string handed to fzf MUST use program invocations with placeholder substitution, never a POSIX shell script.

**Why:** fzf's executor differs by platform and configuration (cmd, PowerShell or a POSIX shell), and shell syntax that works in one breaks in another.

**18.1 Executors**

- This covers preview commands, `start:reload:` and `change:reload:` bindings, and future bind actions.
- Windows fzf defaults to cmd when `SHELL` is unset, but its executor can also be PowerShell or a POSIX shell. `internal/picker/command_quote.go` follows that selection; the terminal application alone does not decide escaping.
- Conditional logic MUST live in Go-side `--internal-*` subcommands. Commands MUST NOT use `set --`, `"$@"`, `if [ -n "$x" ]`, shell loops or assignments that break under another executor.

**18.2 Placeholders**

1. **Standalone token.** Every fzf placeholder (`{2}`, `{+2}`, `{q}`, …) MUST be a whitespace-delimited token, never part of a compound string.
2. **Trivial structural value.** Structural artifact references MUST be a bare number or key, without spaces, backslashes or shell metacharacters. The hazardous part (an absolute temp path, possibly with spaces) goes as a fixed argument through the picker command-quoting helpers. User query values and selection-file placeholders are not structural keys; 18.4 and 18.5 cover them.

**Examples:**

- Incorrect: `dir/{2}.json`, `'{2}'.json`, `name={2}`.
- Correct: `catclip --internal-tree-preview --input-dir <fixed-quoted-dir> --input-stem {2}`, joining the path in Go. Keep `--input-dir`/`--input-stem`; a full-path column in `--input-file {N}` is the incorrect form.

**18.3 Internal launcher boundary**

- Executable invocation, fixed-argument escaping and dynamic placeholder substitution MUST stay distinct.
- Quote for the actual execution shell, not Go string-literal syntax, and protect literal fzf placeholder text in fixed operands.
- Public replay rendering and direct `exec.Command` argv keep their separate contracts.
- Changes to shell selection, cwd or environment MUST get an explicit compatibility review for user-supplied fzf commands.

**18.4 Selection-file transport**

- File-backed placeholders do not get the same quoting as ordinary fields.
- The generated filename MUST reach the reader literally, quoted exactly once for the supported fzf version and execution shell.
- The file placeholder MUST stay standalone. Any manual quoting exception belongs to the file transport only, never to ordinary placeholders.
- Spaces, backslashes and shell metacharacters MUST be validated with real native subprocess tests; a spaced-path case alone does not prove safe transport.

**18.5 Exact dynamic values**

- Query and focused-field values MUST be preserved literally, including empty strings, quotes, backslashes and option-shaped text.
- Transport changes MUST keep query-refresh behavior and MUST NOT reinterpret data as flags.
- Internal argument normalization MUST NOT change public CLI semantics.
- Query and focused-field transport are tested independently across supported execution shells.

**Enforced by:** `TestRunPipelineArchitectureGuards` (`requirePreviewPlaceholdersStayStandalone`), for part 1 only. It scans every builder in `previewCommandBuilders` for embedded placeholders and POSIX shell fragments, and a meta-check fails the build when a new placeholder-using function in a builder file is not classified as a shell-command builder or an fzf-native exemption (`fzfPlaceholderExemptFuncs`, such as `--preview-window` offsets). Reintroducing `dir/{2}.json` fails the test. Part 2 cannot be checked statically, because triviality depends on runtime row data: passing the guard means "not concatenated", not "safe to push any value through fzf". Keep structural references trivial and test arbitrary-value transport natively. A fragment guard also rejects `catclip-tree`, `CATCLIP_TREE`, `--internal-tree-payload` and a bare `|` in any fzf preview command literal, and in discovery only `interactive_choose.go` may call `picker.Run`.

**See:** reference shapes `startupCheckpointFileSetPreviewCommand`, `fzfCheckpointContentMatchListCommand`, `buildDepthPickerPreview`, `recentPickerPreviewCommand`; `docs/versions/v0.6.0/reports/RESOLVED_PLAN_unify_preview_rendering.md`.

**History:** the placeholder rules regressed and were re-fixed four times; see `docs/versions/v0.5.0/reports/RESOLVED_BUG_windows_preview_posix_shell.md`.

### 19. Discovery is the parent's job, once per authorized target generation

The interactive target flow MUST enumerate its visible universe once and seal the confirmed membership as a session generation.

**Why:** fzf reruns previews on every cursor move. Discovery in that path costs hundreds of milliseconds per keystroke, invisible on small repositories and crippling on large ones.

**19.1 Generations**

- An explicit `--no-ignore` or a genuinely new target or scope universe MAY create another generation.
- Value pickers (`--depth`, `--recent`, `--only`, …), the output picker and final execution consume retained state. They MUST NOT run `discovery.EvaluateScope` to replace same-generation membership.
- The parent MAY apply a candidate stage or bounded content/Git work to retained paths and write the result to a temp file.
- Preview helpers consume those checkpoints, doing candidate-stage or content work only where their handler contract allows. They MUST NOT rediscover membership.
- There is no automatic filesystem refresh. A future user-visible refresh MUST be an explicit generation boundary.
- Every membership enumeration is instrumented with path-free kind, policy, reason, scope, generation, result, failure and cancellation fields. Only authoritative target discovery admits membership; diagnostic inventories and target-root content scans MUST NOT.

**19.2 No discovery in preview hot paths**

- A preview command that runs `catclip` with scope-bearing arguments in a free-form modifier hot path is broken by definition: reaching `discovery.EvaluateScope` from there means rg, classification and stage work per keystroke.
- Target selection before a settled generation, per-file live reads and static render-only previews have separate contracts; none permits same-generation directory discovery.
- The rule MUST hold at design time, because the cost does not show on small test repositories.
- Reference: `--recent`. The parent serializes entries with `writeRecentPreviewData`; the preview reads the TSV and formats it.
- Per-row stage pickers (`--size`, `--depth`): the parent writes one shared checkpoint and the per-focus child applies the row's stage on the fly (rule 24).

**19.3 Shared checkpoint transport is generation-owned, not a body cache**

- Large retained states MAY reference an immutable binary inventory through a versioned JSON descriptor with a generation token, ordered file IDs and state-local output fields.
- The reader MUST preserve order, duplicate IDs, snippet lines, per-entry overrides, Git observations and ignore policy exactly, and MUST reject mismatched artifacts instead of rediscovering.
- Inventory changes invalidate future reuse; they MUST NOT overwrite an old base that undo still needs.
- The session owns base cleanup independently of state directories.
- Small or narrow states keep standalone JSON. Preview rendering stays asynchronous.

**19.4 The metadata ignore trace is diagnostic, never target authority**

- It runs only when a normal-ignore `--metadata` payload is materialized: one streaming `rg --files --debug` over the compacted union of the applicable targets, with the ordinary visible-walk flags and `.hiss` overlay.
- NUL-delimited stdout gives exact raw-visible coverage. stderr gives only causal non-whitelist Gitignore boundary decisions, with their deciding source and pattern. Sources include root and nested `.gitignore` files, `.git/info/exclude`, configured global Git excludes and `.hiss`.
- The trace MUST NOT add, remove, reorder or reclassify the retained selected entries.
- Instrument it as diagnostic authority with reason `metadata-ignore-trace`. Keep only exact scalar totals and bounded display rows in the report.
- It MUST NOT run for ordinary payloads, `--metadata --only-tree`, or metadata where every scope is `--no-ignore`.
- Normally one process per report, not per target or scope. Oversized literal root lists use bounded batches with identical ordered policy flags and transient union deduplication. Every actual subprocess is counted, and a wider root MUST NOT be substituted to fit argv.
- Both pipes MUST be drained concurrently. Keep version-pinned Unix, escaped-pattern and Windows-path parser fixtures.

**Enforced by (19.2):** `TestRunPipelineArchitectureGuards` (`requireInternalRenderHandlersAvoidDerivation`) asserts that the per-refresh render handlers in `internal/ui` (tree, lines, content-match list, file, recent, output-picker preview/toggle/focus, token-limit, snippet-boundary and tree-payload file previews) never call `discovery.EvaluateScope`, `discovery.DiscoverInvocation`, `discoverFilesUnder`, or the leaf Git and rg entry points. The exact function lists live in `internal/catclip/architecture_guard_test.go`; register a new render handler there. Picker drivers and the content-match `change:reload:` path are structurally exempt; retained-state integration tests MUST prove that those paths derive from sealed candidates rather than enumerate.

**See:** `docs/versions/v0.7.4/reports/ACTIVE_PLAN_interactive_single_enumeration_snapshot.md`; `docs/versions/v0.7.6/reports/ACTIVE_REPORT_shared_checkpoint_transport_2026_09_09.md`.

### 20. Args describe the command; the sealed generation owns interactive membership

The args say what the user chose; the generation holds the exact files that choice selected.

**Why:** args alone cannot reproduce an interactive session's file set once the filesystem changes, and the generation alone cannot be replayed as a command. Keeping both makes undo exact and replay possible.

**20.1 Args and generations**

- Modifier chaining stays string concatenation, and canonical `currentArgs []string` records what the user chose.
- Script and direct execution evaluate the args normally.
- Once an interactive target selection is confirmed, the resolved command is paired with an immutable generation: the exact ordered paths that run observed.
- Undo (Esc) MUST restore the argument frame and its retained state together. Redo by selection MAY reuse a retained child.
- A cache miss, eviction, checkpoint failure or sink/final mismatch MUST rebuild from the generation or return an invariant error. It MUST NOT evaluate the args against a newer filesystem view.

**20.2 Stable filesystem within one run**

- `Lstat` starts alongside target classification. Target confirmation is the barrier: before any filter or output screen opens, every selected entry MUST be ready, vanished or unreadable. Bare commands are not an exception.
- `--size`, `--recent`, previews, reports and output planning MUST reuse the recorded size, modification time and mode, without another primary stat.
- An explicit `--no-ignore` generation stats only the newly admitted paths, before it is sealed.
- Pressing Enter immediately can wait at the barrier for selected stats; time spent choosing targets lets them finish concurrently, so later menus need no primary stat phase.
- Files created, deleted, renamed, replaced, chmodded or modified during the run are outside the contract. Low-level read errors MAY surface, but nothing triggers reconciliation, a watcher, retries or rediscovery.

**20.3 Preview frame cache**

- Completed preview frames are cached lazily within the run, keyed by immutable generation/state artifacts and the semantic request. Storage is bounded to 128 frames and 64 MiB per picker session; a frame over 16 MiB renders normally without caching, and incomplete, cancelled or corrupt entries are rejected.
- Revisited bodies and Git badges MAY replay the earlier observation. A miss or eviction uses the normal scoped readers.
- No per-focus source validation and no eager rendering.
- The cache MUST NOT supply final full or raw bodies. Content filters and final emission keep their normal reads and prepared-payload behavior.
- 13.2 and 13.3 also apply to output-picker previews and reused sizing buffers. Omission notices stay out of payloads and byte/bundle accounting, existing preview and decision caps still prevent later opens, and omission handling never refreshes the snapshot.

**20.4 Derived states**

| Cache | Keyed by | Lifetime |
| --- | --- | --- |
| Process caches | working directory, `.hiss`, normalized targets | valid for the whole process, outside this session contract |
| Derived session states | owning inventory/generation, parent/state identity, ordered candidates, stage semantics, output projection | MUST NOT be evicted while needed to reconstruct the user's selection, even though canonical args exist |
| Transient materializations, encoded checkpoints | the state they encode | MAY be evicted only when rebuildable without discovery |

- Derived states keep exact ordered membership and stage overlays as immutable children of a sealed parent. A modifier value alone MUST NOT be a key.

**20.5 Memo values are immutable at the ownership boundary**

- Copying an outer Go struct is not enough when it holds slices or maps. Scopes, stages, stage operands, entries, pinned snippet lines, diagnostics, notices and cached Git observations can all share backing storage with the retained state.
- Every lookup or materialization MUST return a deep-detached command and discovery view. A caller MAY mutate anything it gets back without changing a later lookup.
- Output projection is not inventory identity. After projecting retained file IDs back into entries, the current scope's output mode and its fields (`--lines`, `--snippet` or diff) MUST be stamped before planning or checkpointing.
- A cached checkpoint MUST validate the caller's selection and output projection against its retained state. It MAY tolerate newer cached metadata, but MUST NOT serialize corrupted mode fields.

**20.6 Search result cache**

- Candidates MAY be narrowed only with proof that the new result is a subset of the old one.

  | Change | Reuse prior matches? |
  | --- | --- |
  | Identical pattern | yes, the exact session result |
  | Literal prefix extension (`foo` to `foobar`) | yes, when both patterns are provably literal |
  | Regex extension (`foo` to `foo\|bar` widens the language; `foo` to `foo*` changes the preceding token) | no; rescan the complete retained candidate set |

- A rescan is a bounded content scan over retained paths, never directory discovery.
- A conservative miss is correct. A false hit that drops files breaks rules 1 and 12.
- A pattern ripgrep refuses is recorded apart from this memo, so it never narrows a later search. The value picker words ripgrep's refusal rather than judging the regex itself.
- The memo also signals a finished search: an empty result shows "No matches" (or "Every file matches" for `--not-contains`), never a lasting "Searching".

**20.7 Multi-stage pickers**

- A modifier that needs several inputs MUST be a Go loop over single-purpose pickers, not one picker tracking "what stage am I in".
- `--size` is the reference: each iteration opens MIN, then MAX. Esc in MIN leaves the whole modifier; Esc in MAX `continue`s the loop and reopens MIN from scratch.
- The chosen MIN is a local variable that goes out of scope on the next iteration, so there is nothing to clean up.
- `currentArgs` gains `--size` only after both pickers commit; a half-committed run is a true no-op.
- Each preview command is built fresh from the surviving inputs; MAX bakes the chosen MIN in as literal text, so nothing leaks between stages.

**Examples (20.7):**

- Incorrect: one combined picker holding `currentStage`, `committedMin` and `pendingMax`. It forces an internal state machine, blurs Esc, and tempts leaking the in-progress MIN into a cache or global.
- Correct: two single-purpose pickers in a Go loop. Each is testable in isolation, and args-as-state holds by construction.

**Enforced by (20.5):** tests mutate returned nested fields and compare retained sink payloads byte for byte with canonical discovery.

**See:** `resolveStartupSizeArgsWithEscHint` (20.7); `docs/versions/v0.7.4/ACTIVE_NOTE_retained_picker_cache_correctness.md`.

**History:** v0.7.4 introduced sealed generations. On the 9.8 GB catclip-test-data corpus, target confirmation to the next picker fell from a 1.554 s median to about 0.40 to 0.49 s, and an output handoff that repeated a 27.06 s content scan became a 63.1 ms retained-ID projection. v0.7.8 added the preview frame cache: large-snippet revisits on Windows fell from 1.56 to 1.90 s to 0.13 to 0.23 s.

### 21. Pipeline linearity

Normal selection and output flows MUST follow `command.Parsed → command.Resolved → discovery.Result/Discovered → output.Plan → report/presentation → emit`.

**Why:** fixed boundary types keep each stage testable and stop features from reaching across stages.

- Immediate actions such as help and version skip the selection pipeline.
- State MUST NOT be carried across stages in a mutable god-object, a stage MUST NOT read back into an earlier one, and a shortcut MUST NOT fuse two stages by skipping a boundary.
- The boundary types are the contract. New features SHOULD extend a stage's input or output shape instead of reaching across.
- Picker preview commands (`--internal-*`) enter at their retained-state or render boundary instead of re-deriving the chain.

### 22. Resolved command parity

Every "Resolved command:" MUST describe the same targets, stages, ordering and output choices the user committed.

**Why:** users and agents copy this command to rerun a selection without the pickers.

- On a stable filesystem, pasting it into a new non-interactive run MUST produce the same selection.
- **After a picker, always.** Whenever a picker opened, the Resolved command MUST print (to stderr), also with `-q`: it is the result of an interactive choice, not decoration.
  - Only a picker that actually opened counts. A step decided without one (a single fuzzy match used directly, an exact path, a match count of zero) MUST NOT count.
  - The same test decides whether Esc returns to that step and whether the session ends in the output picker. The output picker also follows a disambiguation picker, because the user picked from a guess and should see the files.
- The target picker, value pickers, the output picker and argv normalizations (pattern inference collapsing repeated literals into wildcards, redundant-literal removal) all build this canonical argv. They MUST NOT change its meaning through hidden picker-frame state, randomness or in-process side effects.
- A normalization that rewrites argv MUST be truly equivalent under the same filesystem observation. Losing or gaining a file is a bug, not a normalization.
- Interactive execution also follows 20.1: after targets are confirmed, output consumes the sealed paths paired with the command instead of rerunning it. A later replay may see files added or removed since; compact argv cannot preserve historical membership, and persistent membership checkpoints are not promised.
- Shell rendering is part of the contract: POSIX shells on macOS, Linux and WSL, PowerShell on Windows, with literal handling of spaces, `$`, backticks, backslashes, glob characters and apostrophes. Internal fzf preview commands follow rule 18 instead.
- Paths shown to users use `~` on POSIX and `$HOME` on Windows (`platform.DisplayPath`), because PowerShell does not expand `~` for external programs. CI checks that help text stays paste-runnable on each platform.

**History:** v0.7.17: `catclip . --only crt` used its single match directly but still counted as a picker, so the session ended in the output picker and Esc or Ctrl+C reopened it in a loop. Since then only a picker that opened counts (`startupFileSetFuzzyMatches`, `ChooseRootTargetMatches` reporting whether fzf ran).

### 23. Value-picker previews are scope-local

Once a scope has a stage checkpoint (`entries[N]`), a value picker MUST preview or test a pending same-scope stage starting from that checkpoint.

**Why:** the preview must show what the stage will do to this scope's current entries, not to some reconstruction of them.

- Start from the surviving entries of the scope's accepted stages, in order, and apply exactly the candidate stage (`N+1`) to a copy for display or search.
- It MUST NOT rebuild a synthetic scope, re-evaluate from the original targets, inspect sibling `--then` scopes, flatten the full command, or skip or backfill earlier stages.
- The target picker before a settled scope, per-file previews and output-picker previews have their own contracts, and MUST NOT smuggle cross-scope knowledge into a value-picker preview.
- Cross-scope unioning and final dedupe happen only after scope evaluation, in output planning.

### 24. Per-row stage pickers stay lazy

When a value picker's rows are candidate stage values (every `--size` bucket, every `--depth` level), the parent MUST write one shared checkpoint of the entry list (rule 19) and MUST NOT pre-render one tree payload per row.

**Why:** pre-rendering every row costs seconds before the picker can open; lazy previews cost one row at a time.

- A preview cache miss applies the row's stage against that checkpoint; a completed frame MAY be reused (20.3).
- In a MIN→MAX chain (20.7), each picker owns its own tmpdir, written when the picker opens and `defer`-cleaned when it closes, with nothing shared across loop iterations. The checkpoint is render-only infrastructure, never the carrier of user choices.

**24.1 fzf substitution**

Ordinary `{N}` substitutions are escaped as individual arguments for fzf's selected executor; cmd, PowerShell and POSIX shells quote differently. A whitespace-containing field cannot inject several argv values.

1. **Flag names MUST be literal command parts, not column data.** Put `--size` or `--depth` as literal tokens in the preview command's parts slice.
2. **Substituted values MUST stay single-token.** For variable-arity stages, bake the fixed prefix into the command parts and substitute only the varying tail. An out-of-range "no maximum" sentinel (`999999999`) satisfies `ValidateSizeBounds` while staying a no-op against any real corpus.

**Examples (24.1):**

- Correct: `parts := []string{…, "--size", "{4}"}`.
- Incorrect: a column holding `--size 5`. It reaches the child as one argument whose text is literally `--size 5`, and `internal/cli/parse.go` rejects it as an unknown option.
- Correct: the MAX picker emits `["--size", strconv.Itoa(chosenMin), "{4}"]`, where column 4 is the max KiB only.
- Incorrect: a column holding `--size 1 10`. The two integers reach the child as one quoted argument.

**Relation to 18.2.** This refines 18.2 part 1: the guard catches concatenated placeholders but cannot check that a substituted value is one shell token. Keep the value trivial by construction, as 18.2 part 2 does.

**Enforced by:** both reference shapes route through `RunInternalPrediscoveredTreePreview` (rule 19's render-only entry point), so `requireInternalRenderHandlersAvoidDerivation` keeps the child from calling `discovery.EvaluateScope`.

**See:** `buildSizePickerPreview`, `buildDepthPickerPreview`.

**History:** in the v0.6.1 Windows measurement (6,400 entries, about 280 size buckets across MIN and MAX), eager per-bucket writes cost about 30 s upfront, while lazy preparation took about 225 ms with about 100 ms per focus. These are not current cached-revisit timings. See `docs/versions/v0.6.1/reports/RESOLVED_PLAN_windows_interactive_latency_fixes_part_one.md` Item 5.

### 25. Body previews are bounded; complete tree documents and final output remain complete

Multi-file body previews MUST read only what a scrollable pane needs; tree documents and final output MUST stay complete.

**Why:** previews run on every cursor move, and cold file reads (especially on Windows) are expensive; the payload itself must never be shortened.

**25.1 Multi-file body previews**

- They MUST use `output.PreviewCapWriter` with `output.PreviewByteLimit` (128 KiB) and the handler's cancellation context (`search.ReloadCancelContext()` for internal reload helpers). Output-picker preview rendering uses its own cancellable context.
- On `output.ErrPreviewLimitReached`: success with truncation when `cap.Truncated()`, silent cancellation when `cap.Cancelled()`, never failure.
- Cooperative cancellation stops work between writes, but does not replace subprocess ownership: normal fzf supersession uses Unix process-group termination or Windows picker/helper jobs. Code MUST NOT assume hard kills run deferred cleanup, or generalize one measured cancellation time to all reads.
- Single-file previews (per-file focus, content-match-list rows, the `--recent` table) are bounded by file size or document length and need no cap.

**25.2 Core tree documents stay uncapped**

- `RenderTreePreviewFromPlan`, `renderTreeDocument`, `EncodeTreePayloadFromPlan` and the `--internal-tree-preview`/`--internal-tree-payload` handlers describe the complete selected scope.
- The output picker's tree/report and metadata panes are explicit bounded excerpts. They MAY use the cap, but MUST show the truncation footer and MUST NOT truncate the underlying plan, final report or payload. A displayed prefix MUST NOT be presented as the complete selection.

**25.3 Final emit never uses the preview cap**

- The bytes the user pastes, bundles or saves MUST be complete.
- Preview-only and bounded sink-size-decision readers live in `internal/ui`; final emission runs through root `run_output.go` and `output.EmitOutputPlan`.
- A threshold probe MUST NOT supply a shortened final payload.
- The separate 16 KiB syntax-highlighting limit streams larger units completely, without color.

**Enforced by:** `TestRunPipelineArchitectureGuards` (`requireMultiFilePreviewHandlersWrapInPreviewCap` and `requirePreviewCapWriterStaysInPreviewHandlers`). Each named multi-file rendering implementation must call `output.NewPreviewCapWriter`, each public cache wrapper must delegate to that implementation, and only whitelisted preview files may construct one. A new multi-file body preview without the cap, or a refactor routing final emit through it, fails the build.

**See:** `docs/versions/v0.6.2/reports/RESOLVED_PLAN_multi_file_preview_cap.md`.

### 26. Never open the output picker for an empty plan

With an empty `output.Plan`, the output picker MUST NOT open.

**Why:** the output picker asks where usable output should go and previews it; with nothing to emit every choice is meaningless and the preview is blank.

- Both startup output-picker entry points (`maybeResolveStartupSinkPickerArgs` and undo-aware `runStartupSinkFrame`) MUST carry the prepared discovery and plan forward without invoking fzf.
- Normal execution then owns the resolved-command header, precise discovery diagnostics, the generic no-files fallback when it still applies, and the exit code.
- This gate MUST NOT become an early custom error: that bypasses the shared diagnostic policy and makes interactive empty results differ from replaying the resolved command.
- A confirmed empty Git selection is an empty result, not a cancellation: it MUST NOT reopen the target picker.

### 27. Smart snippet finds first, then chooses a block

PCRE2 finds every regex match, exactly as for `--contains`; the smart-block engine MUST keep every match and only choose the surrounding block.

**Why:** users narrow matches with the regex they write. A block engine that drops matches would hide results the pattern asked for.

- Return the smallest recognized block, or the documented fallback when none is recognized.
- Matches in comments, strings, examples, function calls or longer names are still valid. Narrow matches with a more precise regex.

**See:** `SNIPPET_SMART_BLOCK_RULES.md` for the per-language and per-probe rules.

### 28. Interactive progress is a derived filter outline

The rounded progress footer appears only in the `filter>` and `output>` pickers and MUST be derived from already-parsed state.

**Why:** the footer shows where the user is in the filter sequence; deriving it means Esc restores it automatically and it costs nothing per keystroke.

- **Layout.** Committed `[extras]` flags come right after `catclip`, then committed stages and `--then` in order. One `--` stands for each current or remaining filter menu, and `▶` marks the current position.
- **Left out.** Targets, modifier values, unrelated sink flags and sink choices. The later "Resolved command:" stays the detailed executable authority.
- **Source.** Derive it from already-parsed extras and scopes, so Esc reflects restored state and operand text cannot pose as an extra.
- **Cost.** One line, built only when a picker opens: it MUST NOT reparse argv, run discovery, touch the filesystem, start a subprocess, query terminal size, register a resize callback, or do per-keystroke work. Formatting allocates only the returned short string.

**Examples:** `catclip --quiet --only ▶ -- --` and `catclip --quiet --only --exclude ▶ output`.

**See:** `docs/versions/v0.6.10/reports/RESOLVED_PLAN_interactive_command_progress.md`.

### 29. `--unpack` writes only what was confirmed, all checks first

`--unpack` applies a catclip bundle, or a chat reply in the same `<file>` format, to the current working directory, and MUST check everything before writing anything.

**Why:** a reply is one change. Applying half of it can leave code that no longer builds, and a bad path can write outside the project.

- **Input.**
  - `--unpack FILE` reads that file. Without FILE it reads the clipboard: reply text, one copied bundle file, or a copied path to one ([Clipboard by platform](#clipboard-by-platform)). The clipboard MUST only be read, never cleared.
  - `--headless` MUST NOT read the clipboard and requires FILE.
  - `--unpack` takes no targets or filters and combines only with `--print`, `--yes`, `--headless`, `--quiet` and `--verbose`.
- **Parsing.**
  - Text outside entries (prose, code fences) becomes the reply's notes, shown in the unpack picker's preview, the report and `--print`.
  - An indented opening tag sets a margin removed from the whole entry, so replies pasted from chat apps unpack as written.
  - A copied reply format is refused.
  - A reply that only asks for more code lists the catclip commands to run ("one at a time" when there are several).
- **Safe paths.**
  - catclip MUST NOT read or write any path other than the exact relative paths named in the bundle.
  - The whole bundle MUST be refused before any prompt for absolute paths, `..`, `.git`, symlinks, junctions, Windows-invalid names, malformed tags, or one path listed twice with different content. Move sources get the same checks.
  - Moves MUST be refused for existing destinations, duplicate sources, sources the same reply writes, and destinations that would have to be both a file and a folder, comparing with case folding and Unicode normalization.
- **What is applied.** Whole files, line-range edits (`lines="A-B"`) and moves (`from="OLD"`). Local files missing from the bundle MUST NOT be deleted.
  - **Edits.** An edit replaces exactly lines A to B, applied bottom-up; the body may be shorter or longer. `out-of="N"` is a hard check: a file that no longer has N lines changed since the copy and MUST NOT be touched. `out-of="0"` creates a new file. Generated line numbers are removed, and backslashes in tag paths are folder separators.
  - **Moves.** An empty body keeps the original bytes; a body replaces the contents and keeps the source's line endings. The source MUST be a regular file. Binaries MAY move but MUST NOT be rewritten with text. If the source is gone and the destination exists here, the move counts as done.
  - **Line endings.** Existing files keep theirs; new files are LF. Bytes are kept as parsed, CRLF included.
  - **Skipped.** Git patches, binary descriptions and `partial="true"` entries are listed as skipped, never errors.
- **A reply is one change.** If any entry cannot be applied (a stale excerpt, a missing file, a folder or binary in the way, code shortened to a placeholder such as `// ... rest unchanged`, or a move conflict), catclip MUST NOT write anything. Group the problems by kind, explain each kind once in plain words, then say what to do next.
- **Decide, then write.**
  - Ask whether cwd is the project root (`[Y/n]:`, Enter means yes), then open the unpack picker, listing only the new, changed and moved files, all selected, with identical files counted in the header.
  - Picker rows are tagged `[new]` or `[changed]`; moves are counted separately and name the old path. The preview is a colored unified diff (local to bundle, three lines of context, git-style headers without index hashes so it also works outside Git). Moves show rename headers, plus content hunks when the contents change; an unchanged move skips the line diff. Ctrl-T switches the preview to the tree view. Tab toggles a file, the platform's toggle-all key toggles every file, Enter writes, and Esc cancels with nothing written.
  - Every chosen file MUST be checked before writing (existing files opened for writing, folders probed for new ones), so a read-only or locked file stops the unpack with nothing changed.
  - Writes MUST go through a temp file in the destination folder, renamed into place. A move MUST write the destination before removing the source.
  - The report names each written, new, changed or moved file; after a partial failure it names what was and was not written.
- **Speed.** Lstat each folder once and cache the result instead of calling `EvalSymlinks` per file, and compare local files eight at a time. The placeholder check runs a byte search first. Move conflicts use the bundle's paths without a filesystem walk.
- **Flags.** `--headless` implies `--yes`. Without a terminal to ask, say to run in one or add `--yes`. `--print` only shows diffs and MUST NOT write, including with `--headless`.
- **Reply format.**
  - `--unpack-reply-format` copies the guide a web chat needs. Its text lives in Go.
  - The editable copy at `~/.config/catclip/unpack-reply-format-for-agents.md` MUST change only after an explicit choice: when it differs, catclip asks every time and requires 1 or 2. `--headless --yes` adopts the built-in guide.
  - `--print` shows the saved copy and `--print --yes` the built-in one. Both are read-only, including on first use, and any difference is hinted on stderr so stdout stays ready to paste.
  - Install scripts MUST NOT touch the file.
  - The tag attributes it teaches are an output contract ([Output tags](#output-tags)).
- **Independence.** `internal/unpack` MUST depend only on the standard library and `golang.org/x/text/unicode/norm`, so its write path stays independent of discovery, Git, clipboard and output.

### 30. `--token-limit` cuts the final payload at a byte budget

`--token-limit`/`-tl [N]` is global and MUST apply to the final merged output across `--then` scopes. Bare use means 100000, the same threshold as the large-output warning.

**Why:** chat context windows are finite; a predictable byte cut is cheaper and more honest than guessing a semantic boundary.

- **What counts.** Source is estimated as bytes/4. Wrappers, generated line numbers and notices stay outside the budget; paths and metadata count their emitted text.
- **Where it cuts.** At a hard byte position, never a guessed semantic boundary, backing up only to keep a UTF-8 character whole. Close formatted wrappers and tag the cut file `partial="true"`. An exact fit needs no notice.
- **What the user sees.** The notice names the cutoff path and source line, or patch output line. Formatted and headless output include it; `--raw` keeps it on stderr. Reports show a separate `[partial]` badge instead of claiming the requested ranges survived.
- **No extra work.** The cut MUST use retained body sizes only, with no source reads, stats or line counts to find a nicer boundary. Complete files keep their normal emission path, and the cut unit is not highlighted.
- **Warnings.** An explicit budget replaces the large-output warning and confirmation, including budgets above the usual threshold.
- **Interactive.** The `[extras]` token-limit submenu offers 4000, 8000, 16000, 32000, 64000, 100000, 200000 and 500000. Cancelling the presets keeps pending Extras marks, and choosing one replaces an existing budget without consuming flag-shaped operands.

### 31. File inclusion is scope-local

`--no-ignore` and `-wb`/`--with-binaries` widen what one scope may include, and MUST come right after its targets.

**Why:** inclusion changes which files exist for every later stage, so it must be settled before any filter runs, and only for the scope that asked.

- **Placement.** Both apply to their own scope and reset with `--then`. They MUST come before every other modifier in the scope, in either order, and each MUST NOT appear more than once per scope.
- **`--no-ignore`** disables `.gitignore` and `.hiss` below all resolved targets in its scope ([Ignored paths](#ignored-paths-and---no-ignore)).
- **Menu.** In the filter menu, the `[file inclusion]` submenu sits below `[finish early]` and `[extras]`, above the regular filters, while inclusion is legal. Users can mark either or both options. `--no-ignore` is offered whenever parser ordering permits it; catclip MUST NOT enumerate just to decide whether to offer it.
- **Generations.** Confirmation reopens target selection with that eligibility and seals a new generation. Escape restores the prior generation and its inclusion policy. Ordinary filters MUST NOT rediscover it.
- **Exact files.** An exact existing regular-file path is an explicit inclusion, binaries included. Its classification evidence MUST stay on the entry so text filters exclude it without restoring its full body. This does not widen directory, glob or fuzzy inventories; those still need `-wb` for binaries. Exact directory roots keep their narrower ignore bypass, not a binary bypass.
- **Content filters on mixed selections.**
  - `--contains`, `--not-contains` and `--snippet` work on the text files only; negative matching also excludes binaries.
  - Classify selected unknown paths when a content filter starts, reuse invocation observations, and write text-only checkpoints before live value-picker reloads.
  - Hide these choices only when every selected entry is known binary. Unknown names are not proof of binary content.
  - Files MUST NOT be classified just to populate a menu or color a tree.
  - Git patches stay incompatible with binary inclusion in that scope.
- **Binary-only failures.** When every entry reaching a content filter is known binary, say so and explain how to remove the filter, instead of listing unrelated ignore or typo causes. Reuse retained evidence; diagnosis MUST NOT scan. Mixed text misses and an earlier filter's empty result MUST NOT be blamed on binaries. Valid sibling scopes keep their behavior.
- **Binary evidence.** Suggest `--with-binaries` only when classification supplies positive binary-exclusion evidence. Unreadable files, configured rg omissions, empty directories and filtered-empty results MUST NOT count as that proof. An existing binary-only exact target MUST NOT be reported as hidden by ignore rules.
- **Tree hints.** Binary hints use filename rules and retained evidence with no extra I/O. Known empty files stay text. Binaries get cyan filenames and a `[binary]` marker.
- **Output.**
  - Formatted output uses a prepared `type="binary"` description with the original size and clearly labelled filename-derived format information.
  - Text sinks say the contents are omitted; a default clipboard copy attaches the original files instead (rule 16).
  - Reports count the description body; metadata keeps the original size.
  - `--raw` full-file output keeps the original bytes and preparation accounting.
  - Unknown selected names may need the Go classifier, reusing invocation observations; directories MUST NOT be enumerated again.
  - Focused previews stay bounded and lazy.
  - Decodable hex text is v0.8.0 work.

### 32. `--include` stays removed

`--include` MUST NOT come back as a flag, alias, stage, picker or hidden authorization model. Exact targets (rule 4) and `--no-ignore` (rule 31) are the whole language for reaching ignored paths.

**Why:** `--include` went through two designs, and both failed, for opposite reasons (History has the details).

- **Additive (until v0.4.1).** It was the only modifier that reached outside the scope's targets: `catclip src --include node_modules` silently added 17k+ files from the root `node_modules/`. That broke rule 6, made results impossible to predict without knowing the project layout, and matched no comparable tool (`rg -uuu`, `fd -u`, `grep -r` and `find` all stay within their search paths).
- **Authorization (v0.4.1 to v0.6.10).** Bounded to the targets, it could only permit ignored paths a target already walked. Users had to name the same path twice (`catclip docs --include docs`), and an include outside every target did nothing without saying so (`catclip cmd --include docs` quietly walked only `cmd`).
- **In both designs** one path was at once an authorization, a positional stage, a picker query, a checkpoint input and sometimes a target-resolution aid. Each role needed its own rewrites, and the rewrites kept colliding.

ripgrep already has the model that needs neither: `rg PATTERN src node_modules` enters an ignored `node_modules/` because it is a named root, while ignore files below it still filter descendants. catclip adopted that in v0.7.0 (rule 4).

- **Replacements.**
  - Ignored directory: `catclip docs`.
  - Ignored file: `catclip .env.local`.
  - Visible tree plus one ignored child in one ranking pool: `catclip src src/generated --recent 20`. `--then` is not the replacement, because a new scope ranks and filters on its own.
  - Every ignored path below a target: `catclip src --no-ignore`.
- **Rejection.** Every spelling (`--include`, `--include=VALUE`, `--include -`) MUST get the dedicated migration error in direct, interactive, stdin and replayed commands, never alias behavior. Help examples and picker-generated commands MUST NOT emit it.
- **No disguised return.** Filters MUST NOT authorize traversal (rule 4). A proposal that lets `--only`, `--only -` or a new option reach ignored files is `--include` under another name.
- **Why never again.** Any return reopens one of the two failures. An option that reaches outside the targets breaks rule 6 again; one that stays inside them repeats what the target already says.
- **Cost.** An exact ignored target MUST stay a path lookup plus target-bounded enumeration, never a working-directory-wide walk.

**Examples:**

- Correct: `catclip src src/generated --recent 20` ranks visible `src` files and the ignored `src/generated` together.
- Incorrect: `catclip docs --include docs` fails with "Error: --include is not a supported option." and points at `catclip src/generated` and `catclip src --no-ignore`.

**Enforced by:** `cli.IsUnsupportedIncludeOption`, checked by the strict parser (`internal/cli/parse.go`), by the interactive startup preflight before any picker opens (`internal/cli/preflight.go`, called from `internal/ui/startup_picker.go`), and again during undo replay (`internal/ui/startup_undo.go`). `main_test.go` covers the spaced, `=` and stdin spellings on the strict path; `cli/preflight_test.go` covers the interactive path.

**See:** rule 4, rule 31, [Ignored paths and `--no-ignore`](#ignored-paths-and---no-ignore), `docs/versions/v0.7.0/reports/ACTIVE_PLAN_remove_include.md`, `docs/versions/v0.7.0/IGNORED_TARGETS_REFERENCE.md`.

**History:**

- v0.3.1: `--include` became one additive stage per scope, adding ignored files back where `--only` and `--exclude` narrow.
- v0.4.1: it was bounded to the scope's targets, for the reasons under Why; combining `src` with the root `node_modules` moved to `--then`. The same release fixed authorization applied too late (an exact ignored target was dropped as "already selected" and opened an empty `include>` picker) and coverage that checked exact paths only, so an included directory did not cover targets inside it (`docs/versions/v0.4.1/reports/ACTIVE_PLAN_include_scoping_to_targets.md`, `ACTIVE_PLAN_include_authorization_pre_target_resolution.md`).
- v0.5.1 and v0.5.3: deep `--include` paths needed automatic rewrites into `--include <ancestor> --only <descendant>`.
- v0.5.7: a bare `--include` combined with file targets built nonsense paths such as `agent.md/claude_code_cli-main`.
- v0.6.4: the synthesized `--only` silently dropped `cmd` from `catclip cmd docs --include docs/policy`, and the narrow-confirm screen emitted several `--only` flags (AND) instead of one with several values (OR), so disjoint ignored subtrees returned nothing.
- v0.6.10: `--include '*'` became `--no-ignore`.
- v0.7.0: the flag, its stage, picker and authorization model were removed. Normal visible runs were unchanged; the same ignored 15k-file subtree went from 422.2 ms to 374.9 ms with one fewer `rg --files` call, an exact ignored subtree with nested rules kept took 172.3 ms, and the binary shrank by about 220 KB (1.9%).

### 33. Short flags are for submenu options, never for filters

Filters (`--only`, `--exclude`, `--contains`, `--snippet`, `--recent`, …) MUST NOT get a short flag. Short flags are for the other options, which the filter menu reaches only through a submenu (file inclusion, extras), or not at all (`-h`, `-V`).

**Why:** a command must read clearly without a manual, and the filter menu is how filters are typed quickly (`catclip --`, type `sn` for `--snippet`). Options in a submenu (file inclusion, extras) would otherwise take a trip into it.

- In a short flag, `no` is always `n`, `with` is always `w`, and `only` is always `o`.

**Examples:** `-ni` = `--no-ignore`, `-wb` = `--with-binaries`, `-ot` = `--only-tree`.

## Path / picker rules

### Targets

- In an interactive TTY, bare `catclip` opens the target picker with `[select all files]` first; non-interactive runs default to `.`.
- Exact existing targets such as `.`, `src` or `dir/file` run directly instead of opening fzf (rule 5).
- Slashless shorthand such as `common`, `btn` or `node` reaches fuzzy lookup only after existing paths and exact basenames miss. Headless ambiguity is an error, not a picker.
- **Full paths.** catclip reads only what is under the folder it runs in. A full path that points inside it (a file dragged into the terminal, an agent writing full paths) is that relative path, in every `--then` scope and output mode, `--headless` included. A full path outside it MUST be refused ("is outside this folder") with the `cd` that works.
  - Why: bundle labels stay relative, so `--unpack` and chats can use them; Git selectors and ignore rules belong to that folder; and a chat that tells the user which commands to run cannot ask for files elsewhere (`~/.ssh`).
- **Dotfiles.** Existing dotfiles are exact targets too. A missing slashless `.something` that triggers bare-extension validation MAY add bounded, name-based ignored-path suggestions. This error-only lookup reads no candidate contents, is not a special case for `.env`, and never runs for successful root paths or directory selections. Multi-dot filenames that pass that check use ordinary target resolution and ignored-ancestor guidance.
  - A missing `.something` counts as a bare extension only when its tail is at most six alphanumeric characters; a file on disk always wins. Why: `os.Stat` alone gave different answers in different checkouts, so the same test passed locally and failed on CI.
- **Option-shaped names.** A root filename that looks like a public option needs an explicit path prefix such as `./--paths`; picker-generated commands MUST NOT emit a bare option-shaped target. The current picker replay defect is tracked in `docs/versions/v0.6.8/reports/ACTIVE_BUG_option_shaped_root_target_replay.md`. Flag-shaped filter operands MUST NOT be mistaken for global sink flags, and an option-shaped regex operand (such as a literal `--no-ignore` pattern) MUST NOT change discovery policy.

### Target globs

- **One metacharacter boundary.** No `*`, `?` or `[` means exact or fuzzy file-and-directory navigation; any of them means deterministic file-glob selection, unless the path exists as written (below).
- **Wrapper stars are not fuzzy punctuation.** `catclip "*util*"` MUST reach the glob resolver unchanged; `catclip util` is the fuzzy form.
- **No picker.** Glob targets MUST NOT open fzf, on zero, one or many matches, and interactive and headless runs MUST select the same file set.
- **An existing path wins first**, as in git: a target with `*`, `?` or `[` that exists exactly as written is that path, so framework routes such as Next.js `app/product/[handle]/page.tsx` work. Only a target that does not exist is a glob. This costs one `Lstat`, only for targets with those characters.
- **Quoting.** Shell quoting preserves one argv value but does not override the target grammar: a filename containing `*`, `?` or `[` that does not exist as written is a target glob.
- **Case.** Glob matching is case-sensitive. A literal target spelled with different case is accepted only when `os.SameFile` confirms it names the same file.
- **Slashless globs are recursive filename queries** over the visible cwd tree: `catclip "*.tsx"` matches direct and nested TSX basenames. This follows the rg/gitignore convention, not shell expansion, so examples stay quoted.
- **Path-shaped globs keep structural depth.** `catclip "src/*.tsx"` matches only direct TSX children of `src/`, because target `*` does not cross `/`.
- **Files only.** Target globs match file basenames and cwd-relative file paths, never directory entries. `catclip "internal/*/"` matches nothing even when suitable directories exist; use the exact directory target (`catclip internal`) for recursive traversal.
- **No `**` in targets.** Target patterns containing `**` are rejected rather than keeping Go `path.Match`'s misleading one-component behavior. Recovery commands MUST NOT use target `**` (the corrected v0.6.7 diagnostic is in `RESOLVED_BUG_recursive_glob_hint_uses_unsupported_doublestar.md`).
- **Globstar is not a priority.** Exact basenames (`Button.tsx`) and parent-qualified suffixes (`components/Button.tsx`) already resolve anywhere through the ambiguity gate, and recursive typed selection is `catclip src --only "*.tsx"`. A recursive target `**` would mostly duplicate target discovery.

### Filter globs

- **`--only` and `--exclude` stay recursive post-target filters.** Their legacy stage `*` may cross `/`, so `catclip . --only "src/*.tsx"` includes nested TSX files below `src/`, unlike the same string as a positional target.
- **`**` is rejected in CLI filter values.** It adds no expressive power in this matcher and falsely suggests ripgrep globstar. Exact paths read by `--only -`/`--exclude -` are identities and exempt. The single-star compatibility SHOULD stay unless a future version deliberately redesigns the matcher (see `docs/versions/v0.6.8/reports/RESOLVED_PLAN_reject_cli_double_star.md`).
- **The rejection stops at the argv grammar.** `.gitignore`, `.hiss` and internal ripgrep queries keep real globstar, where `*` stays within a path component and `**` crosses components. The CLI rule MUST NOT apply to ignore files, PCRE2 content patterns or internal discovery globs.
- **Trailing slash in filters is literal-only.** `--only "handler/"` and `--exclude "handler/"` select a directory subtree, but any glob metacharacter changes the matcher class first: `--only "*/"` is a file-path glob ending in `/` and matches nothing. Help and diagnostics MUST NOT recommend glob-shaped trailing-slash spellings.
- **Dead glob values warn.** An all-dead `--only` stage owns the resulting empty state instead of printing speculative generic causes (step 8).
- **An existing path wins first** here too: a value with pattern characters that names a path in the stage's list exactly (a file, or a folder holding listed files) is that path, not a pattern. Real patterns are unchanged: `app/[p]age.tsx` names no path, so it stays a pattern. Only values with pattern characters pay one extra pass over the list.
  - Why: Next.js and SvelteKit name folders and files `[id]`, `[slug]` or `[...all]`; read as a pattern, `app/[id].tsx` selected `app/d.tsx` and `app/[page]/page.tsx` nothing.
- **Typed words in the filter menu.** A typed `--only`/`--exclude` value that is neither an existing path nor a pattern is first counted against the value picker's rows: no match keeps the word as typed and the run explains (step 8); one match is used directly, without a picker; several open the value picker (rule 5). An empty picker MUST NOT open. Headless runs keep the word as typed.

### Trailing slash in targets

- Trailing slash is not a picker-mode command. `src` and `src/` resolve to the same directory, and neither opens a directory-only picker.
- Overloading target `dir/` to change picker contents, or to mean "everything under this directory" as a separate mode, is intentionally rejected. If directory-only or directory-first picker modes return, they SHOULD use explicit flags or picker toggles.
- Normalization removes the slash before filesystem resolution, so `foo/` can also select an exact file named `foo`. A directory-kind assertion would be a separate compatibility decision.
- This is separate from filter syntax, where `--only "handler/"` is a recursive subtree selector. Exact targets stay exact, scoped targets like `layout/Footer.tsx` use normal resolution, and fuzzy discovery stays with fzf.

### Ignored paths and `--no-ignore`

- The target picker is visible-only unless `--no-ignore` broadens it.
- Exact ignored targets are valid direct instructions (rule 4). Use a complete relative path such as `src/generated` for selective traversal; nested ignore rules still apply.
- `--no-ignore` takes no value and disables `.gitignore` and `.hiss` below all targets in the current scope (rule 31). Typed, it applies immediately; chosen from the filter menu, it broadens the next target picker to one combined visible-and-ignored universe.
- `catclip --no-ignore` opens that combined target picker. `catclip index.js --no-ignore` resolves exact basenames or fuzzy matches from the same universe. Without the flag, basename and fuzzy navigation stay visible-only.
- `.` means every normally visible target; `catclip . --no-ignore` means every eligible target below cwd with ignore rules disabled.
- **Listing rules.** `catclip --all-ignore-rules` prints, to stdout only, the deduplicated union of every ignore rule in effect: `.hiss`, each `.gitignore` in the tree, `.git/info/exclude` and the global `core.excludesFile`. Each pattern is one row tagged with every `source:line` origin, highest precedence first. This is display, not evaluation; rg still makes the decision.
- **Precedence.** `.gitignore` overrides `.hiss` (checked with rg 15.1.0 in both conflict directions). Ignored-path errors point to `catclip --all-ignore-rules` to find the deciding rule and `catclip --hiss` to edit catclip's own layer.
- **Ignored-ancestor probe.** When a typed target misses, catclip checks whether it exists under an ignored ancestor and names the topmost blocked directory, which is where the rule actually matched: for `lodash.js` under an ignored `node_modules/`, the rule matched the folder, not the file. The message suggests the complete path or `--no-ignore`.
  - It runs only on a target-resolution miss, never for filters or `--no-ignore` runs, so successful runs pay nothing. Its rg call has a 5 s hung-process guard.
  - History: v0.5.7 measured about 30 ms on a 16k-file repository and a 220 ms median on 195k files.

### Scopes and continuation

- **Coverage is literal and subtree-based.** Selecting `src/vs` covers only `src/vs/...`, so a later `--then src` stays valid and available.
- **Overlapping scopes are allowed** in scripting mode, even when a later scope is already covered. Keep the user's literal scope structure, then deduplicate within section and mode boundaries. Path-list and content sections can both describe the same file; the payload is not one global unique-path set.
- **`--then` is a fresh evaluation boundary**, followed by the final merge in rule 6. Interactive target recovery MUST NOT turn it into "remaining files only"; focused-output suppression at final planning is a separate step.
- **Same-scope continuation is target-based, not result-based.** Later target pickers in the same scope exclude previously selected target paths and subtrees, without evaluating prior modifiers (`--only`, `--exclude`, `--contains`, `--changed`, `--snippet`, `--diff`). So `src --only "*.ts"` still counts all of `src` as covered, and a prior `.` still means every safe target is covered, even if modifiers later narrow the scope.

### Menus and headless

- **Filter menu.** Open it with bare `--`; each repeated bare `--` inserts one more modifier stage.
  - Before any filter, `[unpack]` sits on top. It opens `[clipboard]` (preselected, with a summary such as "3 files from a chat reply", when a reply is copied), `[file]` (a path input whose preview follows what is typed; surrounding quotes are stripped, backslash escapes are removed outside Windows, and a leading `~` is the home folder) and `[reply format]`. Esc goes back at every step, "n" at the root question returns to the menu, and problems are worded for the menu ("use [file]") instead of as command-line advice.
  - `[finish early]`, `[extras]` (global flags, including the `--token-limit` presets) and `[file inclusion]` (`--no-ignore`, `--with-binaries`) follow, then the filters, whose values the menu collects.
  - Typed value-taking flags still require values.
- **Windows JetBrains terminals** (detected through `TERMINAL_EMULATOR`, Git Bash included) get SGR mouse encoding around fzf, and the console output mode is restored afterward. Other terminals are unchanged.
- **Questions.** Yes/no questions end in `[Y/n]:` so they read as input. On Windows a question asks only on a real console; input redirected from NUL MUST NOT be taken as Enter.
- **Git selectors** chosen from startup recovery MAY open follow-up `--only`/`--exclude` value pickers; the resolved command still compiles back to normal CLI syntax.
- **`--headless` is the explicit no-prompt switch.**
  - It MUST forbid interactive pickers (startup recovery, the target picker, value pickers) but not non-interactive fuzzy target lookup. Agents and scripts pass it to guarantee no picker opens, so reaching a prompt under `--headless` is a bug, not a fallback. The bundled fzf MAY still run in filter mode to rank candidates.
  - Exact paths and exact basenames still win before fuzzy fallback.
  - After an exact miss, the same complete, mixed file-and-directory rows the target picker uses go through one fzf filter pass, and fzf's complete ranked result is used. A matching directory and matching files below it stay separate candidates, as in the picker.
  - One result auto-resolves; several return a ranked ambiguity error listing candidates so the caller can refine the command.
  - File-only and directory-only errors are kept when every result has one kind; `[file]`/`[dir]` labels are used when mixed. A fuzzy branch MUST NOT accept its lone match before both kinds are considered.
  - Without targets, `--headless` MUST refuse a run ("requires explicit targets"), but tool commands work without one: `--help`, `--help-all`, `--version`, `--check-update`, `--all-ignore-rules`, and `--hiss`, which prints the `.hiss` path to stdout (and how to see every rule to stderr) instead of opening an editor. `--hiss-reset` overwrites only with `--yes`, as a user-edited file changes only after an explicit choice (rule 29's reply format). `--theme` is a picker, so `--headless` refuses it.
  - `-q` is independent: it skips the tree and confirmation (rule 14) but does not stop pickers from opening; only `--headless` does.
  - The resolved fall-through defect is in `docs/versions/v0.6.8/reports/RESOLVED_BUG_headless_fuzzy_dir_shadowing.md`.

## Git / rg performance rules

- **rg owns ignore semantics.** `.gitignore` uses rg's native engine (with `--no-require-git`, so it works outside repositories); `.hiss` uses `--ignore-file`. There MUST NOT be a Go-side gitignore matcher or a `git check-ignore` subprocess.
- **Argv budgets.** Complete rg command lines are budgeted to each platform's command-line limit, and large target selections travel to helpers through files. Batching MUST NOT widen the selected roots.
- **Repository detection** uses one `git rev-parse --show-toplevel --show-prefix` call.
- **Source attribution.** `.hiss` versus `.gitignore` attribution compares `visibleAll` (gitignore only) with `visibleWithHiss` (gitignore plus `.hiss`). Results are cached process-wide; without a `.hiss` overlay, the second set reuses the first. Metadata's causal boundary trace follows 19.4.
- **Ignored-target explanations.** Already-enumerated child paths SHOULD serve as proof that their ancestor directories are nonempty. A parent membership walk MUST NOT be repeated per candidate; guidance MUST NOT need quadratic traversal.
- **Git context reuse.** A direct startup probe's Git context MAY be reused only for the same working directory, including a known non-repository result. A retained Git context is not a prepared output plan and MUST NOT authorize skipping discovery.
- **Diff batching.**
  - Batch literal tracking identities and compatible same-path patches, with bounded argv.
  - Staged, unstaged and HEAD comparisons MUST stay separate.
  - Unborn-HEAD concatenation, renames, unusual patch formats and custom drivers keep per-path fallback. Batching MUST NOT guess patch boundaries or disable user diff configuration to fit.
  - Drop consumed batch observations as prepared payloads take ownership.
- **Metadata root compaction** uses retained resolved file/directory kinds and ancestor lookup. Legacy scopes MAY stat a retained root once, never again per sibling comparison. The union of diagnostic roots MUST stay the same.
- **Directory inventory reuse** is resolver-local and policy-specific.
  - Reuse a normal-ignore parent only when its raw inventory proves a visible descendant under the child; otherwise the explicit child gets its own traversal.
  - No-ignore inventories stay separate.
  - Custom rg configuration can impose root-relative limits, so it disables parent-inventory reuse.
  - Exact-target checks, order and `TargetRoot` attribution MUST be preserved.
- **No Git blob batching without new measurements.** A `git cat-file --batch` fast path was benchmarked and was much slower than direct working-tree streaming for catclip's "wrap and emit many files" workload.
- **Narrowed porcelain.**
  - Tree badge collection narrows `git status --porcelain` to selected roots or pathspecs when the path list is small enough. It falls back to repository-wide porcelain only for broad or unsafe path sets or Git failure. This materially improved tree-enabled scoped runs.
  - Trade-off: boundary-crossing rename/copy cases can be less complete than repository-wide status. That is acceptable while the tree shows only staged, unstaged and untracked states (rule 3); rename-specific UI MUST revisit these fallbacks.
- **Direct rg for content pickers.** When `command.IsDirectModeEligible` holds (one bare target and no earlier stage that changes membership), per-keystroke `--contains` and `--snippet` reloads run one rg call over the target instead of chunking rg across the candidate list, and intersect the result with the checkpoint so earlier filtering still wins. A scope with `--not-contains` stays on the chunked path. Glob targets never use direct mode. Direct and chunked calls share the same smart-case semantics.
- **History.**
  - v0.6.3 direct rg: content-picker reloads fell from 650 ms to 71 ms on vscode-main and from 8.66 s to 1.55 s on linux-master (warm POSIX).
  - v0.7.9 ignored-target explanations: the ignored-dotfile diagnostic fell from 22.062 s to 0.696 s, membership scans from 185 to 3.
  - v0.7.10 diff batching: a 50-file diff on Windows fell from 19.681 s to 2.333 s and Git starts from 105 to 7, with identical output.
  - v0.7.10 root compaction: 1,000-explicit-file metadata output on Windows fell from 66.175 s to 2.423 s.

## Output pipeline rules

- **One writer.** Full-file emission uses bounded read-side concurrency, but exactly one goroutine MUST write to the sink.
- **Integrity.** Multiple readers are fine, with exactly one writer, complete per-file buffers only, immutable handoff from worker to writer, ordered commit, and loud failure on read error.
- **Corruption risks.** Multiple sink writers, shared or reused mutable buffers, out-of-order commit, silent skip/retry logic, or reading files modified mid-run.
- **Read workers.** The default SHOULD stay 2. Tracked-linux benchmarks showed large wins at 2, 4 and 8 workers; 2 delivered the major jump, while 4 and 8 added much smaller gains. 2 still overlaps reads and is less likely to thrash spinning disks, so it is the safer cross-machine default.
- **Mode tags.** Ordinary full-file plans skip combined mode-tag aggregation; metadata, paths, focused output and untracked provenance keep the full merger.
- **Closed stdout.** When the reader of catclip's own stdout closes early (`catclip --version | head -1`), catclip exits 1 without an error message. A broken pipe to a clipboard tool is a failed copy and MUST still be reported.

### Clipboard by platform

| Platform | Copy text | Copy files (bundle, binaries) | Read for `--unpack` |
| --- | --- | --- | --- |
| macOS | `pbcopy` | fileclip | fileclip, then `pbpaste` |
| Linux (Wayland) | `wl-copy` | fileclip, live `text/uri-list` | fileclip, then `wl-paste` |
| Windows | clipboard API, `CF_UNICODETEXT` | `Set-Clipboard -LiteralPath` | native `CF_UNICODETEXT` / `CF_HDROP` |
| WSL | `clip.exe` through `cmd.exe`, code page 65001 | `Set-Clipboard -LiteralPath` | one PowerShell `Get-Clipboard` call |

- **X11 is blocked.** Detected X11 MUST fail every command at startup with exit 2, including `--help` and `--version`, before the required-tool check so a missing rg or fzf cannot hide the message.
  - Why: X11 cannot deliver the file paste catclip exists for. In the v0.5.3 investigation even the desktop's own file manager failed (Ubuntu 22.04 and 24.04 Nautilus, Firefox Snap), and catclip does not keep code paths for a display server it will not verify by hand. Blocking at startup leaves no X11-only behavior to regress.
- **Unknown or displayless Linux** (SSH, Docker, TTY, CI) runs stdout and file output normally; clipboard sinks fail with `--print`/`--headless` guidance.
- **Wayland.** A missing `wl-copy` gets the multi-distro install hint, a dead compositor fails instead of reporting success, and GNOME below 46 gets a warning while the copy is still attempted.
- **Windows text.** Encode in chunks straight into clipboard memory, with no child process. Text MUST NOT be piped into `clip.exe` on Windows: it decodes by the console code page, so non-ASCII text arrives garbled. LF becomes CRLF, existing CRLFs are kept, and invalid UTF-8 becomes U+FFFD. If another program holds the clipboard open, retry briefly, then suggest `--print`.
- **WSL text.** Code page 65001 is set inside that child only, and `cmd.exe` starts in a Windows folder (from a Linux folder it prints "UNC paths are not supported").
- **File references.** `-LiteralPath` keeps names with `[ ] * ?` from being treated as wildcards.
- **PowerShell helpers** (Windows file references, WSL) run with `-NoProfile -NonInteractive`, so PSReadLine or publisher prompts never block a copy. Execution policy and certificate trust stay unchanged.
- **Clipboard wait.** On macOS, giant clipboard runs are mostly limited by `pbcopy`/pasteboard wait, not catclip's payload generation. This matters for pathological full-repository copies such as `catclip .` on a Linux kernel checkout. At `vscode-main` scale the wait was about 1.2 s, negligible for normal use.

## Known remaining costs

- Exact basename lookup can need a separate rg enumeration before fuzzy fallback.
- Broad directory, fuzzy and no-ignore inventories still classify unknown-format files. A first run can be dominated by content reads and Windows antivirus or filesystem cache state, even for `--metadata`; target-glob narrowing does not remove that cost.
- No-ignore browsing enumerates with rg and may also need cached visible sets for ignore attribution. Those policy queries are distinct from the duplicate classification walk removed in v0.7.9.
- First previews and cache misses can still need scoped Git queries, content reads and rendering. Completed session frames are reused and sealed entries keep size, mtime and mode, so cursor moves do not restat every file. Broad Git path sets can still fall back to repository-wide status. Quiet and no-tree runs avoid badge-only work, not Git needed by explicit selectors or metadata.
- The dominant cost depends on the workload: cold classification, first-preview preparation, final emission or clipboard wait. Earlier large clean-repository measurements do not establish a universal bottleneck.

## Profiling

`cmd/catclip/main.go` exposes opt-in profiling. It is off unless an env var is set, so it is safe in the shipped binary. Point each variable at an output path:

| Variable | Open with | Shows |
| --- | --- | --- |
| `CATCLIP_CPUPROFILE=cpu.prof` | `go tool pprof cpu.prof` | on-CPU time only |
| `CATCLIP_MEMPROFILE=mem.prof` | `go tool pprof -inuse_space mem.prof` or `-alloc_space` | live memory, or total allocations and GC churn; one file holds both |
| `CATCLIP_TRACE=trace.out` | `go tool trace trace.out` | the full timeline: syscalls, GC, scheduling, blocking |

Pick the tool by the question:

- **"What's the hot function?"** CPU profile.
- **"Why is it slow, where does wall-clock time go?"** Trace first, CPU profile second. catclip runs are mostly off CPU, waiting on rg, file-read syscalls, fzf and GC; one investigated interactive run was only about 37% on CPU, and the CPU profile cannot see the rest.
- **"Memory or allocation pressure?"** Mem profile: `-inuse_space` for retention (bounded read-prefetch buffers, prepared snippets and diffs), `-alloc_space` for the GC churn the benchmarks track.

**Helper timeline.** `CATCLIP_INTERNAL_BENCH_LOG=<path>` writes an opt-in key=value event log from the parent and every `--internal-*` helper fzf spawns, which a profile of the parent alone misses. It is a developer tool, not telemetry: catclip MUST NOT write it unless the variable is set, and it records counts and elapsed times, not paths, regexes or preview commands. Reproduce through a real picker entrypoint such as `catclip -- --`.

**Caveat.** `catclip.Main()` returns normally on success but calls `os.Exit()` on error paths, which skips deferred functions. A profile is flushed only when `Main()` returns, so profile a run that succeeds (such as a completed interactive run). Profiling error paths would need `Main()` to return an exit code instead.

**Pairing.** Profiling shows where time and memory go within one process. Use `hyperfine` for end-to-end cost, including the spawn and runtime-init floor a profile cannot see, and `go test -bench` for pure hot functions below that floor (see [Notes for future passes](#notes-for-future-passes)).

## Notes for future passes

### Design

- Chroma, fzf and ripgrep MUST stay unmodified; optimize catclip through their public APIs, without forks, patched vendoring or local module replacements. Keep the picker working directory unchanged: v0.7.6 evaluated private working directories and dependency patching for unusual temp-path quoting, and discarded both in favor of fixes inside catclip.
- User-facing semantics SHOULD win over "cleaner" abstractions. A refactor that changes target meaning, preview truthfulness or startup recovery behavior is probably the wrong refactor.
- Extract an internal package only when it can own a small API without exporting half the app's internals; a split that mainly moves files is premature.
- Evolving tree/preview UX SHOULD stay within the UI/output/render ownership boundaries. Pass derived documents and callbacks across them instead of moving discovery into render or letting output import UI.
- Interactive input MUST be validated on a candidate copy before mutating startup state; an invalid choice gets a clear error without poisoning the current scope or command (rule 15).
- If startup recovery grows, it MUST keep deterministic CLI semantics, file-set stage ordering, and `--then` as a fresh command boundary rather than a subtraction operator.
- When file counts or tree contents change, investigate selection and classification first; output-path changes MUST NOT change which files are selected.

### Benchmarking

- **Use `hyperfine` for end-to-end cost**, not ad-hoc `time` loops. Most perf-relevant work is per invocation (per-refresh preview commands, full runs), and the spawn plus runtime-init floor (about 26 ms on macOS) is part of what users pay. hyperfine captures it and handles warmup, repeats and mean ± σ.
  - Conventions: explicit binary paths (not PATH); set `CATCLIP_RG`/`CATCLIP_FZF` so `ensureRequiredTools` takes its real path; `-N` to skip the intermediate shell, `-w` for warmup, `-M` for a run cap.
  - hyperfine measures warm steady state. Cold-cache and first-touch cost are not captured (macOS `purge` needs root), so reason about cold paths separately.
  - Use `go test -bench` only to isolate a pure hot function below the spawn floor (such as `PreviewModeTags` or stage application).
  - hyperfine says how long; the profiling variables say where, the trace especially, since most cost is off CPU.
- **Benchmark explicit binaries**, not whatever `catclip` is on PATH; old installed binaries can silently invalidate before/after results.
- **Benchmark the path you changed.** Tree/porcelain optimizations are measured with tree-enabled commands, not `-q -nt` runs that skip that work.
- **Use large corpora for preview and content work.** Validate against a local folder of several large real-world checkouts (linux, vscode, chromium) when one is set up. Small fixtures catch correctness, but 100k+ file corpora expose O(N), repeated-rg, JSON decode and file-body scan regressions. The folder's location is machine-specific and not in the repository; ask the user rather than guessing.
- **Git performance.** Use real tracked clones as the primary testbed; odd, partially detached or untracked trees hide or distort Git costs. Compare any Git-based "optimization" against the rg plus direct-filesystem baseline on such a clone; earlier `git cat-file --batch` experiments lost badly.
- **Clipboard benchmarks** separate catclip's generation time from clipboard backend wait; large macOS runs were dominated by `pbcopy`.
- **Local workflow.** Where available, `docs/BENCHMARKING.md` records the local agent workflow and versioned diagnostic artifacts. It is gitignored and may be absent. Keep historical corpora under their recorded versions, and isolate production package roots when running Go checks so corpora are not treated as application packages.

### Testing

- `go test` resolves rg and fzf from the repository's `bin/` as absolute paths (`.exe` on Windows) unless `CATCLIP_RG`/`CATCLIP_FZF` are set.
- Tests that write the real clipboard run only with `CATCLIP_TEST_REAL_CLIPBOARD=1`.
- Short and full help draw their examples from one registry, and an executable React and Go fixture runs them, so help examples cannot drift from real behavior.
