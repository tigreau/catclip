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

For the full command reference: `catclip --help` or `catclip --help-all`.
Run `catclip --check-update` to check for a newer release and show the update
command for the current installation.
For smart snippet boundaries, see
[Snippet Smart Block Rules](SNIPPET_SMART_BLOCK_RULES.md).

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

## Local AI agents and scripts (no menus, token budgets)

`--headless` works like `--print --quiet` and never asks anything: no picker, no tree, no confirmation. Output goes to stdout and errors to stderr. Where a person would get a menu, it fails with a message instead.

```bash
catclip . --no-ignore --paths --headless              # every file path, ignored ones included
catclip src --headless -tl 32000                      # src, capped at about 32k tokens
catclip . --metadata --then src --headless -tl 64000  # file report + src, 64k tokens in total
```

`--token-limit` (`-tl`) covers the whole command, `--then` scopes included. The budget is spent in output order, so the file report uses part of it before `src` starts. When the limit is reached, the last file is cut, marked `partial="true"`, and a note says where it stopped.

For the full agent reference, run `catclip --help-all`.

---

## Contributing

PRs welcome! Keep changes portable across macOS, Linux, and Windows.
