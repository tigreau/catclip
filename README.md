# catclip

Copy code context for AI assistants. One command, smart defaults, no setup.

```bash
catclip src                # copy src/ to your clipboard
```

**[↓ Jump to installation](#installation)**: paste a line into your terminal.

---

## You don't need to remember the flags

Interactive mode builds commands through menus. Each `--` opens one filter menu.

No target? A menu opens with a list of project's files:

```bash
catclip                    # choose any files or folders as targets
```

Add a filter menu:

```bash
catclip --                  # pick targets, then open one filter menu
catclip src --              # one filter menu for src
```

Choose two filters for `src`:

```bash
catclip src -- --
```

Choose the 10 most recently modified files in the first menu, then only `*.tsx` files in the second.

```bash
# Generated command:
catclip src --recent 10 --only "*.tsx"
```

No need to type it yourself. The generated command can be reused later.

---

## Direct commands (when you know what you want)

These examples use one project with a React app in `src/`, Go code in `cmd/`
and `internal/`, and documentation in `docs/`.

```bash
# Targets
catclip src                            # a folder
catclip Button.tsx                     # a file (finds it anywhere)
catclip btn                            # fuzzy picker
catclip src internal docs              # multiple targets
catclip "*.go"                         # glob pattern — all Go files
catclip src "*.go"                     # union: src/ + all Go files

# Share the project structure
# Let an AI suggest which files to read, without copying their contents.
catclip . --paths                      # simple file path listing
catclip . --metadata                   # detailed listing with sizes, Git status and dates

# Filtering
catclip src --only "*.tsx"             # keep only TSX components
catclip src --exclude "*.css"          # skip the styles
catclip internal --only "handler/"     # keep files under handler/ directories
catclip internal --exclude "handler/"  # skip files under handler/ directories
catclip src --recent 5                 # 5 most recently modified
catclip src --size 0 100               # files up to 100 KiB, largest first
catclip src --depth 1                  # just the top level of src
catclip src --contains TODO            # files mentioning TODO
catclip src --snippet useAuth          # smart block: smallest enclosing unit
catclip src --snippet useAuth 3        # each match plus 3 lines of context

# Git
catclip . --changed                    # all uncommitted files
catclip . --changed-diff               # uncommitted changes as patches
catclip . --staged-diff                # staged changes as patches

# Output
catclip src --paths                    # bare file paths, one per line
catclip src -p                         # print to stdout instead of clipboard
catclip cmd/api/main.go -r             # raw file body, no wrappers

# --then — like running two catclip commands and combining results
catclip . --paths --then src           # project structure + full React files
catclip . --metadata --then src        # project structure with sizes, Git status and dates + full React files
catclip src --only "*.tsx" --then docs --recent 5  # TSX components, plus 5 newest docs
```

## Order matters:
Filters run left to right.

```bash
catclip src --recent 10 --only "*.tsx"  # 10 newest, then keep TSX
catclip src --only "*.tsx" --recent 10  # TSX first, then 10 newest of those
```

---

## Big copies become a file, automatically

Large copies (over 4 KB) are saved to `~/Documents/catclip/` and placed on your clipboard as a *file* — paste it into a chat as an attachment instead of a giant blob. Smaller copies stay plain text.

---

## Installation

### Homebrew (macOS / Linux)
```bash
brew tap tigreau/catclip && brew install catclip
```

### Direct install (macOS / Linux)
```bash
curl -fsSL https://raw.githubusercontent.com/tigreau/catclip/main/install.sh | bash
```

### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/tigreau/catclip/main/install.ps1 | iex
```

Clipboard tool required: `pbcopy` (macOS, built-in), none on Windows (catclip uses the Windows clipboard directly), `cmd.exe` and `clip.exe` under WSL (built-in), `wl-clipboard` (Linux — Wayland-only, install needed).

<details><summary>X11 is unsupported</summary>

catclip is Wayland-only on Linux: X11 sessions are refused at startup, which
excludes Cinnamon, MATE, Xfce, and any GNOME/KDE session started in X11 mode.
Verified working: GNOME 46+ (older GNOME warns), KDE Plasma on Wayland, and WSL.
Other Wayland compositors such as Sway or Hyprland should work but are untested.

</details>

<br>

catclip bundles its own `fzf` and `ripgrep` — no external dependencies needed.

### Updating & uninstalling

Run `catclip --check-update` to compare your version with the latest release
and show the correct update command. Catclip does not run that command for you.

Uninstall (Homebrew):
```bash
brew uninstall catclip
```

Uninstall (macOS / Linux):
```bash
curl -fsSL https://raw.githubusercontent.com/tigreau/catclip/main/uninstall.sh | bash
```

Uninstall (Windows PowerShell):
```powershell
irm https://raw.githubusercontent.com/tigreau/catclip/main/uninstall.ps1 | iex
```

For a checkout-local install, run `./uninstall.sh` from the repo root instead.

<details><summary>Manual install, build from source</summary>

#### Manual install (Windows release bundle)

Download `catclip_windows_amd64.zip` from releases.

```powershell
$InstallRoot = Join-Path $env:LOCALAPPDATA "Programs\catclip"
$BinDir = Join-Path $InstallRoot "bin"
$ShareDir = Join-Path $InstallRoot "share\catclip"
$ToolsDir = Join-Path $ShareDir "bin"

New-Item -ItemType Directory -Force -Path $BinDir, $ToolsDir | Out-Null
Expand-Archive -LiteralPath .\catclip_windows_amd64.zip -DestinationPath .
Copy-Item .\catclip.exe (Join-Path $BinDir "catclip.exe") -Force
Remove-Item (Join-Path $BinDir "catclip-tree.exe") -Force -ErrorAction SilentlyContinue
Remove-Item (Join-Path $ShareDir "VERSION") -Force -ErrorAction SilentlyContinue
Set-Content (Join-Path $ShareDir "INSTALL_METHOD") "direct-release" -Encoding ASCII
Copy-Item .\bin\rg.exe (Join-Path $ToolsDir "rg.exe") -Force
Copy-Item .\bin\fzf.exe (Join-Path $ToolsDir "fzf.exe") -Force
```

Add `%LOCALAPPDATA%\Programs\catclip\bin` to your user `PATH`.

#### Manual install (Linux release bundle)

Download `catclip_linux_amd64.tar.gz` or `catclip_linux_arm64.tar.gz` from releases.

```bash
PREFIX="${PREFIX:-$HOME/.local}"
mkdir -p "$PREFIX/bin" "$PREFIX/share/catclip/bin"
tar -xzf catclip_linux_amd64.tar.gz
install -m 755 catclip "$PREFIX/bin/"
rm -f "$PREFIX/bin/catclip-tree"
rm -f "$PREFIX/share/catclip/VERSION"
printf '%s\n' direct-release > "$PREFIX/share/catclip/INSTALL_METHOD"
install -m 755 bin/rg bin/fzf "$PREFIX/share/catclip/bin/"
```

#### Build from source (developer-only)

macOS / Linux:

```bash
git clone https://github.com/tigreau/catclip.git
cd catclip && ./install.sh
```

Windows PowerShell:

```powershell
git clone https://github.com/tigreau/catclip.git
cd catclip
powershell -NoProfile -NonInteractive -ExecutionPolicy Bypass -File .\install.ps1
```

The Windows command sets execution policy only for the installer process; it does not change your saved policy.

Requires Go (version in `go.mod`), `rg`, and `fzf` at install time.

</details>

---

## Unpack chat replies and bundles into your project

Let a chat in the browser change your code. `catclip --unpack` writes its reply from your clipboard into your project.

Each of these copies to your clipboard. Paste them into the chat: the reply format once, then your file list and the code to change.

```bash
catclip --unpack-reply-format   # the format its reply must use, so --unpack can read it
catclip . --metadata            # every file path, so it knows where things are
catclip Button.tsx              # the code to change: it can only edit what it has seen
```

Ask for the change. If the chat needs more code, it asks for catclip commands: run them and paste the output. Then copy its reply, and in your project root run:

```bash
catclip --unpack                # reads the reply from your clipboard
```

The chat answers as a catclip bundle (`<file path="...">` blocks). `--unpack` doesn't read ordinary chat text. You see every change before anything is written, and nothing is written if any part of the reply has a problem.

A teammate sent you a bundle? Copy it and run `catclip --unpack`, or give the file. A chat changes the parts of files you sent it, so they fit your files. A teammate's parts come from their copy, which may differ, so ask teammates for whole files.

```bash
catclip --unpack bundle.txt
```

---

## Ignored files and configuration

catclip skips `.gitignored` paths and paths matched by `.hiss` (the ignore config at `~/.config/catclip/.hiss`). Created automatically on first run.

```bash
catclip src/generated        # read this exact ignored folder
catclip src --no-ignore      # read visible and ignored text files under src

catclip --hiss               # edit ignore rules
catclip --hiss-reset         # restore defaults

catclip --all-ignore-rules   # list every ignore rule in effect, .gitignore files included
```

An exact ignored file or folder can be named directly. Ignore rules nested
inside an explicitly named folder still apply. Use `--no-ignore` when you want
to disable `.gitignore` and `.hiss` filtering throughout the selected targets.

The reply format for chat agents is saved in the same folder, at
`~/.config/catclip/unpack-reply-format-for-agents.md`, the first time you run
`catclip --unpack-reply-format`. You can edit it. If your copy differs from
catclip's version, catclip asks whether to switch to its version or keep yours.

---

## One more thing…

Want to read the manual before installing? `catclip --help` is the short overview, `catclip --help-all` the full reference.

A few things you might have missed:

- See what a copy would contain, and how many tokens it costs, before copying anything (`--only-tree`)
- Show a chat just what you changed (`--changed-diff`)
- Copy only the files you just created and Git doesn't track yet (`--untracked`)
- Copy everything except files still marked `TODO`, so a chat only sees finished code (`--not-contains TODO`)
- Send screenshots and PDFs along with your code (`--with-binaries`)
- Copy just the first lines of every file, for a quick overview of a folder (`--lines 1 20`)
- Pick the syntax highlighting colours for previews and printed output (`--theme`)
- Run catclip from scripts and AI agents: no questions asked, and one token budget for the whole command (`--headless`, `--token-limit`)

<details>
<summary>catclip --help (short overview)</summary>

<!-- BEGIN catclip --help -->
```text
catclip v0.7.17 — Recursively copy code context for AI prompts

Usage:  catclip [target ...] [option ...] [filter ...]

Examples use one project: React TypeScript in src/, Go in cmd/ and internal/, and Markdown in docs/.

Quick Start:
  catclip                    Pick files or folders from a menu
  catclip src                Copy a folder
  catclip Button.tsx         Copy a file (finds it for you)
  catclip btn                Fuzzy picker (Button.tsx ranks first)
  catclip src internal docs  Copy multiple folders
  catclip "*.go"             All Go files in the project (glob pattern)
  catclip src "*.go"         Union: src/ files + all Go files
  catclip "src/*.tsx"        React entry files directly inside src/

Share the project structure:
  Share a file listing so an AI can suggest which files to read.

  catclip . --paths     Copy a simple file name listing
  catclip . --metadata  Copy a detailed listing with sizes, Git status and dates

Interactive mode (build commands from menus):
  catclip --         Pick files or folders, then choose filters from menus
  catclip src --     Pick filters for src from a menu
  catclip src -- --  Chain menus to build a full command

Filtering:
  Targets choose where catclip looks; filters narrow the files found there.
  Filters run left to right. Changing the order changes the result.

  When the result is the same, narrow by file name before searching file contents.

  catclip src --only "*.tsx"                      Only TSX files
  catclip src --exclude "*.css"                   Skip CSS files
  catclip internal --only "handler/"              Only files under handler/ directories
  catclip internal --exclude "handler/"           Skip files under handler/ directories
  catclip src --recent 3                          Keep the 3 most recently modified files
  catclip src --size 0 100                        Keep files up to 100 KiB, largest first
  catclip src --depth 1                           Just the top level of src
  catclip . --depth 1                             Copy only the files in the project root
  catclip src --contains TODO                     Find files containing specific text
  catclip src --not-contains TODO                 Drop files containing TODO; keep the rest
  catclip src --snippet useAuth                   Smart block around each match
  catclip src --snippet useAuth 3                 Matching lines plus 3 lines around each match
  catclip internal/handler/user.go --lines        Add line numbers to one Go file
  catclip internal/handler/user.go --lines 40 80  Read lines 40-80 with line numbers

  You can give --only and --exclude more than one value.
  Examples: --only "*.ts" "*.tsx"   --exclude "*.css" "*.scss"
  In --only and --exclude, filename patterns and single directory names match anywhere below the targets:
    --only "*.tsx" keeps TSX files in nested folders too.
    --only "handler/" keeps files below every directory named handler.
  A value containing a folder path starts from the directory where you run catclip:
    catclip src --only "src/components/*", not --only "components/*"

  These two commands are different:
  catclip src --recent 10 --only "*.tsx"  Take the 10 newest files, then keep the .tsx ones
  catclip src --only "*.tsx" --recent 10  Keep .tsx first, then take the 10 newest of that set

  One combined example:
  catclip src --only "*.tsx" --exclude "*.test.tsx" --contains "Button" --recent 3
    Start with files under src.
    Keep only .tsx files.
    Remove test files.
    Then keep only the ones that mention "Button".
    Finally, take the 3 most recently modified files left.


Git Filters (requires a git repo):
  catclip src --changed   Only changed React files
  catclip --changed-diff  Show changes as patches instead of full files
  Other git filters: --staged, --unstaged, --untracked, --staged-diff, --unstaged-diff.

--then (chain another catclip command):
  catclip src --only "*.tsx" --then docs --recent 5
    Keeps only TSX files from src, then adds the 5 most recent files from docs.

  catclip . --paths --then src
    Give an AI the project structure and the code in src.
    Use this for a compact overview of where files belong.

  catclip . --metadata --then src
    Give an AI a detailed project overview and the code in src.
    Also shows file sizes, estimated tokens, Git status and modification dates.

  catclip src docs --only "*.tsx"
    Bad here because it would also throw away every non-TSX file in docs.
    Use --then when the next target should use different filters or output shape.

Ignored Files:
  catclip skips .gitignored paths and paths matched by .hiss (catclip's own ignore rules, on top of .gitignore).

  catclip src/generated    Read a nested ignored directory by its exact path
  catclip src --no-ignore  Include every ignored text file below src
  catclip --hiss           Edit catclip's ignore rules (~/.config/catclip/.hiss)

  Name an ignored file or directory by its complete relative path.
  Use --no-ignore when you want all ignored paths below the selected targets.

  catclip src/generated
    Reads that ignored directory while nested ignore rules still apply.

Piping:
  Use --only - or --exclude - to read exact relative paths from stdin.

  git diff --name-only --relative main | catclip . --only -
    Copy files changed from main in the current folder and its subfolders.

  catclip src --paths -p | xargs vim
    Open the matching source files in vim for editing (works with nano too).

  catclip src -p > snapshot.txt
    Save the output to a file instead of copying it to the clipboard.

Unpack (let a chat change your code):
  Paste into the chat: the reply format once, then the file list and the code to change.

  catclip --unpack-reply-format  Copy the format the chat's reply must use
  catclip . --metadata           Copy every file path, so it knows where things are
  catclip Button.tsx             Copy the code to change: it can only edit what it has seen

  Then copy the chat's reply and run one of these from the project root:

  catclip --unpack             Apply the copied reply: it reads the clipboard, no pasting needed
  catclip --unpack bundle.txt  Or apply a bundle file, e.g. from a teammate

  You see every change before anything is written, and nothing is written if any
  part of the reply has a problem.
  A chat changes the parts of files you sent it, so they fit your files. A teammate's
  parts come from their copy, which may differ, so ask teammates for whole files.

Options:
  -p, --print             Print to terminal instead of clipboard
  -r, --raw               Bare file body — no wrappers, no line numbers
  -q, --quiet             No yes/no prompts, decorations, or tree preview
  --headless              Script mode: stdout, quiet, no prompts (see --help-all)
  -tl, --token-limit [N]  Limit source to ~N tokens (default 100000; global)
  -y, --yes               Skip confirmation for large copies
  -ot, --only-tree        Show the selection tree and summary without copying
  -nt, --no-tree          Skip the file tree preview
  --no-bundle             Force text clipboard; skip bundle for large output
  -v, --verbose           Debug info and timings

Tools:
  -h, --help             Show this help
  --help-all             Full reference manual (every flag, every rule)
  --version              Show version
  --theme                Choose and save a theme for interactive mode and terminal --print
  --check-update         Check for a newer release and show how to update
  --unpack [FILE]        Apply a copied chat reply or a bundle FILE to this project (asks first)
  --unpack-reply-format  Copy the reply format to paste into a chat before asking for changes
  --hiss                 Edit catclip's own ignore rules (applied on top of .gitignore)
  --hiss-reset           Reset catclip's ignore rules to defaults
  --all-ignore-rules     List every ignore rule in effect — your .gitignore(s) + .hiss, merged

File inclusion (after targets, before filters):
  -ni, --no-ignore      Include ignored files
  -wb, --with-binaries  Include binary files (images, PDFs, etc.)

Filters and modifiers:
  --only VALUE...        Keep matching files
  --exclude VALUE...     Remove matching files
  --recent [N]           Newest files first; optionally keep N
  --size [MIN [MAX]]     Largest files first; optionally keep a KiB range
  --depth N              Keep files up to N levels below each target
  --contains REGEX       Keep files whose contents match
  --not-contains REGEX   Remove files whose contents match
  --snippet REGEX [N]    Copy a smart block, or N nearby lines, around each match
  --lines [START [END]]  Add line numbers; optionally keep a line range
  --paths                Copy file paths instead of file contents
  --metadata             Output selected-file details instead of contents
  --changed              Keep all changed Git files
  --staged               Keep staged Git files
  --unstaged             Keep unstaged Git files
  --untracked            Keep new untracked Git files
  --changed-diff         Copy patches for all changed Git files
  --staged-diff          Copy patches for staged Git files
  --unstaged-diff        Copy patches for unstaged Git files
  --then                 Start another target and filter group

Full reference manual: catclip --help-all
```
<!-- END catclip --help -->

</details>

<details>
<summary>catclip --help-all (full reference)</summary>

<!-- BEGIN catclip --help-all -->
```text
catclip v0.7.17 — Reference Manual

Everything catclip does, in one place. For the short tour, run catclip --help.

One rule underpins the whole tool: modifiers are scope-local and run left
to right, resetting at each --then. Not every flag is global — the Modifier
Reference at the end lists which is which.

EXAMPLE PROJECT

  Concrete examples use one React + Go project:

    src/main.tsx
    src/App.tsx
    src/components/Button.tsx
    src/components/Button.test.tsx
    src/components/Header.tsx
    src/pages/Login.tsx
    src/pages/Profile.tsx          (untracked)
    src/lib/api.ts
    src/hooks/useAuth.ts
    src/styles/globals.css
    cmd/api/main.go
    internal/handler/user.go
    internal/store/store.go
    docs/api.md
    .env.example                (ignored by .hiss)
    dist/index.html             (gitignored)
    dist/assets/index.js        (gitignored)
    node_modules/react/index.js (gitignored)

COMMON TASKS

  catclip TARGET --paths                              List files
  catclip TARGET --no-ignore --with-binaries --paths  List everything, ignored and binary included
  catclip TARGET --contains 'REGEX' --paths           Which files mention this?
  catclip TARGET --not-contains 'REGEX'               Everything except files mentioning this
  catclip TARGET --snippet 'REGEX'                    Smart block: smallest enclosing unit
  catclip TARGET --snippet 'REGEX' 3                  Matches with 3 lines of context
  catclip TARGET                                      Read full files
  catclip FILE -r                                     One file, raw bytes
  catclip FILE --lines                                One file, numbered
  catclip FILE --lines 400 450                        A numbered slice
  catclip FILE -r > dest                              Copy a file byte-exact
  catclip TARGET --changed-diff                       Git changes as patches
  catclip TARGET --metadata                           Copy file metadata without file contents
  catclip TARGET --metadata --print                   Print that report to stdout

  A workflow that scales: start with --paths to see what's there,
  then narrow with content filters or read specific targets in full:

    catclip . --paths                   # see what's in the project
    catclip . --depth 2 --paths         # files at the root and one directory below

  If you know ripgrep: --contains --paths is like rg --files-with-matches
  (which files match?), and --snippet is like rg with context (which blocks
  match?). By default --snippet returns the smart block: the complete unit
  around each match, a whole function/class/method, an XML element, or a
  config section; add N for fixed +/- N line windows. With neither, you get
  full file contents.

  --metadata outputs a per-file report of path, size, estimated tokens,
  git status, and modified date for the selected files, without their contents.
  An AI can use this overview to suggest which files to share next.
  Copy it to the clipboard by default, or add --print for stdout.

  catclip replaces find + grep + cat pipelines with a single command.
  One process handles discovery, filtering, content matching, and output —
  no per-file fork overhead. Faster than per-file cat loops on large codebases.
  Bundles its own ripgrep — no external dependency needed.

TARGETING (where)

  Navigate by path. Targets are relative paths from the current working directory.

  catclip src                        All text files under src/
  catclip src/components             Narrow to a subdirectory
  catclip src/components/Button.tsx  One specific file
  catclip src internal docs          Multiple targets in one scope

  Plain non-exact targets use the fuzzy file/folder picker. A target containing
  *, ?, or [ is a deterministic file glob and never opens that picker:

  catclip Button      Fuzzy file/folder navigation
  catclip '*Button*'  Every visible file matching *Button*

  Glob patterns are also valid targets:

  catclip '*.tsx'         All TSX files in the project
  catclip '*.go' '*.tsx'  All Go and TSX files (union)
  catclip src '*.go'      src/ files + all Go files (union)
  catclip 'src/*.tsx'     React entry files directly inside src/

  Keep glob targets quoted so the shell passes the pattern to catclip.
  CLI patterns do not support **. Since filter * already crosses folders,
  use a directory target plus a single-star recursive filter:
  catclip src --only '*.tsx'

  Glob targets match against all visible files in the project, not scoped to
  sibling path targets. Modifiers apply to the full combined set:
  catclip src '*.go' --exclude '*_test.go' --recent 5

  Use targets to choose where catclip looks. Use --only and --exclude to
  filter the files found there.

  Absolute paths and paths above cwd (../) are not allowed.

FILTERING (which files)

  --only and --exclude keep or remove files by name, path, subtree, or glob.
  Targets choose where catclip looks; these filters act on the files found there.

  Glob values:
  --only "*.ts"              Keep only .ts files
  --only "*.ts" "*.tsx"      Keep .ts and .tsx (values OR together)
  --exclude "*.test.*"       Remove test files
  --exclude "*.css" "*.svg"  Remove CSS and SVG files

  A literal directory name ending in / selects its subtree:
  catclip internal --only "handler/"     Only files under handler/ directories
  catclip internal --exclude "handler/"  Skip files under handler/ directories
  A glob ending in / (such as "*/") cannot match file paths.

  Bare names match directory segments:
  --exclude handler  Remove a file named handler or files beneath handler/ directories

  A trailing / means directories only:
  --only "handler"   A file named handler, plus files below handler/ directories
  --only "handler/"  Only files below handler/ directories

  Filter globs support *, ?, and [...]; * can cross folder boundaries.
  ** is rejected in CLI targets and filters; it remains valid in ignore files.
  --contains and --snippet use PCRE2 regex (supports lookaround,
  backreferences, atomic groups, named captures).

  Patterns use smart-case matching. If your pattern is all lowercase,
  matching is case-insensitive. If your pattern contains any uppercase
  letter, matching is case-sensitive.

    --contains 'config'  matches Config, config, CONFIG (all lowercase → insensitive)
    --contains 'Config'  matches only Config            (uppercase C → sensitive)
    --contains 'TODO'    matches only TODO              (uppercase → sensitive)
    --contains 'todo'    matches TODO, Todo, todo       (all lowercase → insensitive)

  This matches ripgrep's --smart-case behavior. The (?i) inline flag
  still works if you need to force case-insensitive on a mixed-case
  pattern: --contains '(?i)handleClick' matches HandleClick, handleclick, etc.

NARROWING (which ones)

  --contains 'REGEX'      Keep files whose contents match the regex
  --not-contains 'REGEX'  Drop files whose contents match the regex
  --changed               Any git-modified file
  --staged                Files in the git index
  --unstaged              Tracked files with working-tree changes
  --untracked             New files not yet tracked
  --recent N              Keep N most recently modified files
  --recent                Sort all files newest-first (no limit)
  --size                  Sort all files largest-first
  --size MIN              Keep files at least MIN KiB, largest-first
  --size MIN MAX          Keep files between MIN and MAX KiB inclusive
  --depth N               Keep files N levels or fewer below each target
                         (README.md = 1, src/lib/api.ts = 3, internal/handler/user.go = 3)

OUTPUT SHAPE (what to emit)

  (default)            Full file contents in <file> wrappers
  --paths              Bare relative paths, one per line
  --metadata           Per-file report (path, size, tokens, git, modified)
  --snippet 'REGEX'    Smart block around each regex match
  --snippet 'REGEX' N  Matching lines plus N lines before and after
  --changed-diff       All changed files as unified diff patches
  --staged-diff        Staged changes as unified diff
  --unstaged-diff      Unstaged changes as unified diff
  --lines              Add line numbers to output
  --lines START        Line numbers from START to end of file
  --lines START END    Line numbers for lines START through END
  -r, --raw            Bare file body — no wrappers, no line numbers

  --raw emits raw bytes — no <file> tags, no `cat -n`-style line numbers.
  Multi-file raw concatenates contiguously with no separator (same as
  `cat a b`). With --lines, raw drops the line numbers because numbered-
  but-unwrapped output is the worst of both modes: not parseable for edits
  (no file path) and not pipeable (numbers corrupt downstream tools). For
  numbered, edit-targetable output, drop -r and use the wrapped form.

  --print highlights supported source and patches when stdout is a terminal.
  Metadata uses terminal colors for headings, paths and Git status too.
  Pipes, redirects, --headless, --quiet, --raw and stored bundles stay plain.
  NO_COLOR or TERM=dumb disables highlighting. File units above 16 KiB
  stream plain to bound highlighting work; output is never truncated.

  --snippet defaults to the smart block: the complete unit containing each match.
  In code that is the whole function, class, or method; in XML/HTML the
  enclosing <tag> element; in INI/TOML the [section]. Unrecognized syntax
  falls back to the surrounding paragraph.
  Add a context number for fixed rg/grep-style line windows: N=0 emits only
  matching lines; N=3 emits each match plus three lines before and after.
  Already focused — head/tail piping is usually unnecessary.

  --lines START END reads a file slice directly. Use it instead of:
    catclip FILE -r | sed -n '400,450p'
    catclip FILE | head -450 | tail -50
  The built-in slice is faster, numbered, and keeps file wrappers.

  Diff modifiers already filter to their change set — no need to double-filter:
    catclip . --only '*.tsx' --unstaged-diff             # correct
    catclip . --unstaged --only '*.tsx' --unstaged-diff  # redundant --unstaged

PIPELINE MODEL

  Stages run left to right. Each stage receives only what the previous stage kept.
  The set can only shrink after --no-ignore broadens discovery to ignored files.

  When the result is the same, narrow by file name, path, or depth before
  searching file contents, so fewer files need to be read.

  [all discovered files under TARGET]
    → --no-ignore          adds every ignored path below the targets (before filters)
    → --only PATTERN      keeps files matching PATTERN; discards rest
    → --exclude PATTERN   removes files matching PATTERN; keeps rest
    → --recent N          sorts by mtime, keeps top N
    → --size MIN MAX      filters by KiB size, sorts largest-first
    → --depth N           removes files more than N levels below each target
    → --contains REGEX    removes files whose contents don't match
    → --not-contains REGEX removes files whose contents DO match
    → --changed           removes files not changed in git
    → output shape        --paths | --snippet REGEX | --*-diff

  --no-ignore and --with-binaries go immediately after targets, before filters.
  Other modifiers can appear multiple times. Each occurrence
  is a separate step.

    catclip src --only "*.tsx" --exclude "*.test.tsx" --recent 3
    # 1. keep .tsx files  2. remove tests  3. keep 3 newest survivors

  Order matters because the input set differs at each step:
    --recent 10 --only "*.tsx"  take 10 newest, then keep .tsx ones
    --only "*.tsx" --recent 10  keep .tsx first, then take 10 newest of those

  Ordering constraints after output-shape modifiers:

    --paths              nothing can follow (terminal)
    --snippet REGEX [N]  no --contains or --not-contains after (already content-filtered)
    --*-diff             no --contains, --not-contains, or git filters after (diff owns both)

  Output modes cannot repeat or combine (--paths --snippet is an error).

SCOPES (--then)

  Multiple targets form one scope. Catclip combines their files, then applies
  the scope's modifiers to that combined set. --depth is still multi-target,
  but measures its limit independently below each target before combining.

  --then starts a fresh scope with independent targets and modifiers.
  Each scope has its own contribution tree; one summary covers the output.

  catclip src --only "*.tsx" --then docs --recent 5
  # Scope 1: .tsx files under src  |  Scope 2: 5 newest under docs

  catclip src docs --recent 5
  # One scope: 5 newest files across the combined src + docs set

  catclip src --recent 5 --then docs --recent 5
  # Two scopes: up to 5 newest files from src and up to 5 from docs
  # The same combined-set rule applies to --size within each scope.

  catclip . --paths --then src
  # Scope 1: full repo listing as paths  |  Scope 2: full file bodies from src

  catclip . --metadata --then src
  # Scope 1: project overview with file details  |  Scope 2: code from src

  Without --then, all targets share the same modifiers.
  Repeated full files appear once. Focused snippets, line ranges and patches
  replace overlapping full bodies, regardless of scope order. Different
  excerpts survive together; identical excerpts with the same presentation
  appear once. Patches can accompany snippets/ranges, and staged/unstaged
  comparisons stay separate. Path lists and metadata remain independent of file content.
  Untracked diff fallback is source content: excerpts replace its full body
  and retain type="untracked". One output mode per scope still applies.
  An empty snippet or diff omits an overlapping whole file, in either scope order.
  Other files still emit. An entirely empty refinement scope gets a notice
  below the tree (plain stderr in --headless); no output keeps exit status 1.

IGNORED PATHS (--no-ignore)

  catclip only discovers files visible to git (.gitignore) and its own .hiss config.
  An exact ignored file or directory can be named directly as a target.
  An exact ignored directory becomes a traversal root; ignore files nested
  below that root still apply. This stays fast because catclip stats the path
  and walks only that target instead of inventorying every ignored path.

  catclip src/generated --paths
  catclip src/generated/client.ts -r

  --no-ignore          Disable ignore rules within the selected targets.
                    Uses target-bounded no-ignore discovery.
                    Text/binary filtering still applies unless --with-binaries is set.
                    Makes ignored paths available to fuzzy target selection.
                    Pair with --paths for inventory; avoid combining with
                    body emit on uncurated repos. On a project with a full
                    node_modules/build tree this can mean megabytes of
                    payload and thousands of files — far more than you want
                    on a clipboard or in a prompt.

  Rules:
    1. --no-ignore and --with-binaries precede filters in their own scope
    2. It applies only below that scope's targets; use --then for another policy
    3. Filters such as --only and --exclude do not bypass ignore rules
    4. A fuzzy query sees ignored candidates only with --no-ignore

  Examples:
  catclip src/generated --paths    # exact nested ignored directory
  catclip .env.local -r    # exact ignored file
  catclip src --no-ignore --paths    # all text files under src/, ignore rules disabled

  catclip --no-ignore opens one picker containing visible and ignored files and folders.
  A fuzzy query with --no-ignore uses that same combined visible and ignored
  target universe. Without --no-ignore, fuzzy target search stays visible-only.

  catclip's own ignore rules: ~/.config/catclip/.hiss (--hiss to edit; applied on top of .gitignore)

PIPELINES

  --paths --headless produces one path per line on stdout.
  --only - and --exclude - read exact relative paths from stdin.
  Combined, catclip plugs into either side of a shell pipeline.

  Catclip as input source (stdout → tool):

    # Line counts per file, biggest first:
    catclip src --only '*.tsx' --paths --headless | xargs wc -l | sort -rn

    # Bulk find-and-replace (macOS sed -i '' syntax):
    catclip src --only '*.tsx' --contains 'oldName' --paths --headless \
      | xargs sed -i '' 's/oldName/newName/g'

    # Open matched files in vim:
    vim $(catclip src --contains TODO --paths --headless)

    # File count and payload size of your current selection:
    catclip src --only '*.tsx' --paths --headless | wc -l
    catclip src --only '*.tsx' --headless | wc -c

  Catclip as filter sink (tool → stdin):

    # Copy files changed against an arbitrary git ref from the current folder
    # and its subfolders (--changed is HEAD-only):
    git diff --name-only --relative main | catclip . --only - --headless

SCRIPTING MODE (--headless)

  --headless makes catclip safe to call from scripts, CI, and other tools:

    • stdout = payload, stderr = errors only (no decorations, no prompts)
    • rejects ambiguous invocations (bare --, fuzzy ambiguity, token warns)
    • requires explicit targets (no implicit `.` — pass `.` if you mean cwd)

  Anywhere a human would get a menu or a confirmation, --headless fails
  loudly instead — a script can't answer a prompt. Use it on every
  non-interactive invocation.

  Add --only-tree (-ot) for a plain selection tree and size/token summary
  on stdout instead of source content. Warnings remain on stderr.

OUTPUT FORMAT

  Full files (default):
    <file path="src/lib/api.ts">
    ...file contents...
    </file>

  Snippets (--snippet REGEX [N]):
    <file path="src/components/Button.tsx" lines="42-57" out-of="210">
    ...matched block...
    </file>

    With N set, lines="..." is the fixed context window around the match.
    out-of="210": the whole file had 210 lines when copied (not the
    excerpt's length). --unpack uses it to check the file is unchanged.

  Lines (--lines):
    <file path="cmd/api/main.go" numbered="true">
         1	package main
         2	...
    </file>

  Lines range (--lines 42 57):
    <file path="internal/handler/user.go" lines="42-57" out-of="210">
        42	func main() {
        43	  ...
    </file>

    --lines output terminates each emitted line with a newline, even if the
    source file's final line has none.

    Ranges ending past EOF emit available lines with actual wrapper bounds.
    Wholly unavailable ranges are omitted with a stderr explanation; valid
    output continues (exit 0). If nothing survives, nothing is copied (exit 1).
    Above 10 broad-selection omissions, diagnostics summarize line counts;
    explicitly selected files keep individual details. Previews omit empty
    excerpts; omission messages appear in the output tree/report preview and
    final diagnostics, never copied content. Headless diagnostics use plain text.

  Diff (--changed-diff, --staged-diff, --unstaged-diff):
    <file path="src/lib/api.ts" type="diff">
    ...unified diff...
    </file>

    <file path="src/pages/Profile.tsx" type="untracked">
    ...full content for untracked files in changed-diff...
    </file>

  Paths (--paths):
    src/components/Button.tsx
    src/components/Header.tsx
    (bare relative paths, one per line)

  Raw (-r with -p):
    ...file body without any wrapper tags...
    (requires exactly one surviving full-file item)

  Metadata (--metadata):
    PATH                              SIZE      TOKENS   GIT   MODIFIED
    src/components/Button.tsx         2.14KB      ~547   M     Today
    src/components/Header.tsx         1.05KB      ~256   -     Jun 3, 2026
    (selected-file details replace contents in this scope; clipboard by default)
    Combine structure and code: catclip . --metadata --then src/auth.go
    --contains and --not-contains can filter files before --metadata.
    They search text files only; -wb does not keep binaries in those results.
    Paths, lines, snippets and diffs are alternative output modes within a scope.
    Use --then to combine them with metadata. --raw remains incompatible.

  Only tree (--only-tree / -ot):
    Render the normal selection tree and summary to stdout, then stop.
    No file contents are emitted and the clipboard is left unchanged.
    Cannot be combined with --yes, --print, --no-tree, or --quiet.

  Diff type attributes: type="diff", type="staged-diff", type="unstaged-diff", type="untracked"

CLIPBOARD DELIVERY

  catclip auto-selects the clipboard delivery mode based on payload size:

    < 4096 bytes   text clipboard (pbcopy / wl-copy / Windows clipboard)
                   pastes anywhere — terminals, editors, web UIs, etc.
    ≥ 4096 bytes   bundle file at {Documents}/catclip/{project}-{HHMMSS}.txt
                   placed on the clipboard as a file reference; pastes as
                   an attachment in web UIs (Claude, ChatGPT, etc.) and
                   as a file in file managers (Finder, Explorer). Does NOT
                   paste as text in terminals or editors.

  Selected binary files (-wb, or an exact binary path) are copied as references
  to the original files, like copying them in a file manager:

    text + binaries  one text bundle (any size) plus each binary, in one copy
    binaries only    the original files; no text bundle is created

  The bundle lists each binary's project path. --paths and --metadata describe
  files and never attach them. A binary omitted by --token-limit is not
  attached. Whether a pasted file is accepted depends on the receiving app.

  --no-bundle      Force text clipboard regardless of size or file type. Use
                   when you want to paste raw text into a terminal or editor.
                   Binaries then contribute file details, not attachments.

  Bundle file contents are byte-identical to -p (stdout) output.
  CATCLIP_BUNDLE_DIR overrides the bundle directory.
  --headless implies stdout, so bundling never applies in headless mode.

UNPACKING A BUNDLE (--unpack)

  Writes a catclip bundle, or an AI agent's reply in the same format, back
  into your project. Copy the reply in the chat (or the bundle, or a bundle
  file, or its path), then run catclip --unpack from the project root: it
  reads the clipboard, shows the changes and asks before writing.

  catclip --unpack                  Apply what you copied to this project
  catclip --unpack FILE             Apply a bundle file to this project
  catclip --unpack --yes            Write every change without asking
  catclip --unpack FILE --headless  The same, for scripts and agents
  catclip --unpack FILE --print     Show the diffs, write nothing

  What gets written:
    - Each file replaces the one at the same relative path, or is added.
    - from="OLD" moves OLD to the path, and never onto an existing file.
    - Other files are never deleted. Identical files are skipped.
    - Every file is checked before the first write, so a read-only or
      locked file stops the unpack with nothing changed.
    - Existing files keep their line endings. New files get LF.
    - There is no undo. Commit or back up first.

  Excerpts (lines="A-B" out-of="N"):
    - lines="40-60" out-of="210" means lines 40 to 60, out of a file that
      had 210 lines when the excerpt was copied.
    - If your file no longer has 210 lines, it changed since the copy and
      line 40 may now be other code: nothing is written.
    - Otherwise lines 40-60 are replaced by the body, which may be shorter
      or longer. Several excerpts of one file are applied bottom-up.
    - Line numbers added by --lines are removed.
    - Excerpts are for a chat to send back. To share your changes with a
      teammate, copy whole files: their line numbers would not fit yours.

  A reply is one change. If any file in it has a problem, nothing is
  written, and catclip lists what to fix:
    - its file changed, or is missing here
    - its code was shortened with a placeholder such as
      "// ... rest unchanged", which would delete the code it stands for

  Skipped and listed: Git patches, binary descriptions, and files cut by
  --token-limit. Send binaries separately.

  Refused before anything happens: absolute paths, '..', paths into .git
  or through a symlink, and overlapping or conflicting entries for a file.

  Output:
    - The report lists each file written (changed or new) and each skipped
      entry with its reason.
    - --print writes a plain unified diff to stdout when piped, and the
      summary to stderr: catclip --unpack bundle.txt --print > changes.patch
    - --headless keeps stderr silent. It never reads the clipboard, so it
      needs a FILE.
    - --unpack takes no targets or filters. It combines only with
      --print, --yes, --headless, --quiet and --verbose.

REPLY FORMAT FOR CHAT AGENTS (--unpack-reply-format)

  Copies the guide a chat agent needs to send changes --unpack can apply:
  how to reply, how to ask you for more code, and what your tags mean.

  catclip --unpack-reply-format          Copy it
  catclip --unpack-reply-format --print  Show the saved guide, or the built-in guide on first use
  catclip --unpack-reply-format --print --yes  Show the built-in guide without saving it

  Paste it once into the chat's custom instructions or a Project, or at the
  start of a new chat with your code and request. Paste it again if replies
  stop following it.

  Your copy is ~/.config/catclip/unpack-reply-format-for-agents.md and you can
  edit it. If it differs from catclip's version (your edits, or an update),
  catclip asks which one to use. Choose 1 for catclip's version or 2 to keep yours.

  What to send the chat:
    The project layout, first        catclip . --metadata
    A small file (about 150 lines)   catclip FILE
    A function in a bigger file      catclip FILE --snippet 'func Login'
    Its imports                      catclip FILE --lines 1 15
    A one-line fix                   catclip FILE --lines START END

  When the agent needs more, it asks for catclip commands: run each one and
  paste the output. If you copy such a reply, catclip --unpack lists those
  commands. The agent's notes are shown before anything is written.

EXIT CODES

  0    Success — all targets resolved; output was emitted or intentionally withheld by --only-tree
  1    Partial or no results — one or more targets not found, or runtime error
  2    Usage error — invalid flags, arguments, or validation failure

  When some targets resolve and others don't, catclip emits output for the
  resolved targets, warns on stderr (even with -q), and exits 1.
  This matches cat/ls/grep behavior: process what you can, warn, exit non-zero.

LIMITATIONS

  Interactive membership stays fixed within a run. Completed previews may
  be reused when revisited, including file contents and Git badges. Restart
  catclip to observe external changes; final output uses its normal reads.

  By default catclip skips binary files and ignored paths.
  Use --with-binaries to include binaries, --no-ignore to include ignored paths,
  or both for a complete inventory equivalent to find:

    catclip TARGET --no-ignore --with-binaries --paths --headless

  Path semantics:
    • Absolute paths are not accepted. Run catclip from the project root
      and pass relative paths.
    • Symlinks are not followed.
    • Path case sensitivity follows the target filesystem/volume. On
      case-insensitive filesystems (default macOS, default Windows), repos
      with case-colliding paths in the git index may have git selectors
      (--changed, --staged, etc.) miss entries whose index spelling differs
      from the materialized path. Use Linux or a case-sensitive volume for
      exact git selector behavior on those repos.

MODIFIER REFERENCE

  File inclusion (after targets, before filters):
    -ni, --no-ignore      Include ignored files
    -wb, --with-binaries  Include binary files (images, PDFs, etc.)
  Use either option or both, in either order. --then starts a fresh scope.
  An existing file's complete relative path includes it even if ignored or binary.
  Clipboard delivery copies selected binaries as references to the original
  files, beside one text bundle for everything else (see CLIPBOARD DELIVERY).
  In text output (--print, --headless, --no-bundle and the bundle itself) a
  binary contributes file details instead of contents.
  --contains, --not-contains and --snippet search text files only, even with -wb.
  Binaries are excluded from their results. Git patches cannot share a scope with -wb.

  Scope modifiers (per-scope, left to right):
    --only VALUE...        Keep matches by name, path, subtree, or glob
    --exclude VALUE...     Remove matches by name, path, subtree, or glob
    --recent [N]           Sort by mtime; optional top-N
    --size [MIN [MAX]]     Sort/filter by file size in KiB
    --depth N              Max path depth
    --contains REGEX       Content filter — keep files matching REGEX
    --not-contains REGEX   Content filter — drop files matching REGEX (repeatable)
    --snippet REGEX [N]    Smart block around matches, or +/- N line context
    --lines [START [END]]  Line numbers; optional range slice
    --paths                Emit bare paths instead of file bodies
    --metadata             Selected-file details instead of contents
    --changed              Git-modified files
    --staged               Git index files
    --unstaged             Tracked working-tree changes
    --untracked            New untracked files
    --changed-diff         Changed files as unified diff
    --staged-diff          Staged changes as unified diff
    --unstaged-diff        Unstaged changes as unified diff
    --then                 Start a new scope

  Global flags:
    --headless              Script mode: stdout output, quiet stderr, no prompts
                            (rejects bare --, fuzzy ambiguity, token-warn prompt)
    -q, --quiet             No yes/no prompts, decorations, or tree preview
    -p, --print             Stdout instead of clipboard
    -r, --raw               Bare file body, no wrappers or numbers
    -tl, --token-limit [N]  Limit source to ~N tokens (default 100000; global)
    -y, --yes               Skip confirmation
    -ot, --only-tree        Show the selection tree and summary without copying
    -nt, --no-tree          Skip tree preview
    --no-bundle             Force text clipboard; skip bundle file for ≥4KB output
    -v, --verbose           Debug info and timings
    --hiss                  Edit catclip's own ignore rules (on top of .gitignore)
    --hiss-reset            Reset catclip's ignore rules to defaults
    --all-ignore-rules      List every ignore rule in effect — .gitignore(s) + .hiss, merged
    --theme                 Choose and save a theme for interactive mode and terminal --print
    --check-update          Check for a newer release and show the update command
    --unpack [FILE]         Apply a copied chat reply or a bundle FILE to this project
    --unpack-reply-format   Copy the reply format for chat agents (--print shows it)
```
<!-- END catclip --help-all -->

</details>

How `--snippet` finds the function or block around a match: [Snippet Smart Block Rules](SNIPPET_SMART_BLOCK_RULES.md).

---

## Contributing

PRs welcome! Keep changes portable across macOS, Linux, and Windows.
