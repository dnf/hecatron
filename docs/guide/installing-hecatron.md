# Installing hecatron

Hecatron runs on the bash and Python 3 that current macOS and Linux ship
(bash 3.2 or later, Python 3.9 or later). Install it, or update it to the
latest release:

```bash
curl -fsSL https://raw.githubusercontent.com/dnf/hecatron/main/install.sh | sh
```

This installs anything hecatron itself needs that's missing (the Command
Line Tools on macOS; git, Python 3 and perl on Linux), then the latest
release into `~/.hecatron` with its Go binary for the machine (checked
against its checksum), and adds a line sourcing `~/.hecatron/env` to your
shell's startup files (bash, zsh and fish). Run it again to update. From a
clone instead, source the installer, which also sets up the shell you're in:

```bash
git clone https://github.com/dnf/hecatron ~/.hecatron && . ~/.hecatron/install.sh
```

| Variable | Effect |
| --- | --- |
| `HECATRON_VERSION` | Install another release (`v0.6.1`), a series' latest (`v0.6`), or `main` |
| `HECATRON_INSTALL_DIR` | Install somewhere other than `~/.hecatron` |
| `HECATRON_NO_MODIFY_PATH=1` | Leave the startup files alone |
| `HECATRON_NO_GO=1` | At run time: keep to the bash and Python scripts, not the binary |
| `HECATRON_NO_UPDATE_CHECK=1` | At run time: no automatic update check, request or cache write ([paths](#paths-hecatron-reads-and-writes)) |

## Updating and removing

**Updates: notify and self update, never auto-update (decided
2026-10-28).** Hecatron generates CI workflows and a Dockerfile, so a
silent version change would change a project's generated files under it.
So it only says a release is out and updates when asked, as `gh` does:

- `hct self update` (`internal/selfupdate`; binary only) updates an
  installation install.sh made (a clone at a release tag, with
  `bin/.hecatron-go` at that commit and `env`) to the latest release, or
  `--version X.Y.Z`. It finds the release through GitHub's releases API
  (`GITHUB_TOKEN` when set; `HECATRON_UPDATE_URL` replaces the API
  address, for tests), downloads the machine's binary and `SHA256SUMS`
  and refuses a mismatch or a short download, fetches the tag into the
  installation's clone, clones that beside the installation with the
  binary and the installation's untracked files (the cache, the skill
  record), writes `env` and `env.fish` as the release's install.sh would
  (a Go port of its writer, held to install.sh's output byte for byte by
  a parity test, and the new binary's own `hct _write-env` when it has
  one), so new PATH entries reach shells, and swaps the two directories
  by renaming, undoing the first rename if the second fails. It refuses a dev build (`hct
  self build`'s or `go build`'s), a checkout on a branch or with changes
  ("update with git pull"), a directory install.sh didn't make, and one it
  can't write. It then refreshes the skill copies `hct skill install`
  made (`--user`, and each `--dir`, recorded in `.skill-installs`).
  `--check` only reports: exit 0 up to date, 3 a newer release, 1 the
  check failed.
- **`hct self uninstall`** (binary only) removes an installation
  install.sh made, its lines in the startup files (each line ending
  `  # hecatron`, as install.sh replaces them), fish's conf.d file and the
  skill copies, lines first, so a failure never leaves a shell sourcing a
  file that's gone. Run from a checkout it keeps the checkout. It refuses
  an installation with changes to its own files. Toolchains stay: they're
  the projects', and `hct uninstall <language>` knows what each installed;
  `--all` adds the data directory (unpacked toolchains, receipts, links)
  and the download cache. It asks first, and without a terminal needs
  `--yes`.
- **The notice.** A release binary (not a dev build) reads
  `.update-check.json` in the installation (the latest version and when it
  was checked) before each command. Once it is 24 hours old, it writes the
  time and starts `hct _update-check` on its own, which asks the API with a
  10-second timeout and caches the answer, so no command waits on the
  network. The check runs only when `CI` is unset and
  `HECATRON_NO_UPDATE_CHECK` is not `1`; `hct self update` and hidden
  commands never run it. A newer release than this one is said in one line
  on stderr after the command (before a delegated one), only with stderr a
  terminal and human output: never in CI (`CI` set), with `--output`,
  `--json` or `HECATRON_OUTPUT` naming another format, in an agent's
  session, in GitHub Actions, or with `HECATRON_NO_UPDATE_CHECK=1`.
  `hct status` reports the cached newer release in every format (`update`
  in JSON) and suggests `hct self update`, asking the user first; it never
  checks itself.

## Paths hecatron reads and writes

The **installation directory** is `$HECATRON_HOME`: `~/.hecatron` for an
install `install.sh` made (`$HECATRON_INSTALL_DIR` when it installed it
elsewhere), or the checkout hecatron runs from. The **data directory** is
`~/.local/share/hecatron` (`$XDG_DATA_HOME/hecatron` where
`XDG_DATA_HOME` is set) and the **cache directory** is `~/.cache/hecatron`
(`$XDG_CACHE_HOME/hecatron` where that is set). Some language installers
use `~/.local/share/hecatron` directly rather than `$XDG_DATA_HOME`.

### Install

| Path | Read or written | Under installation directory |
| --- | --- | --- |
| `$HECATRON_INSTALL_DIR` (default `~/.hecatron`), or the clone `install.sh` runs from, with its `.git/` | Written: cloned, fetched or checked out at the release, and its `bin/hecatron` must be there | Yes |
| `<installation>/bin/.hecatron-go` and `.hecatron-go.commit` | Written when a release binary exists for the machine; removed when there is none | Yes |
| `<installation>/env` and `env.fish` | Written; the shell sources `env` | Yes |
| `~/.profile`, existing `~/.bashrc`, `~/.bash_profile`, `~/.bash_login`, `~/.zshrc` and `~/.zshenv`, and `~/.config/fish/conf.d/hecatron.fish` | Read and written unless `HECATRON_NO_MODIFY_PATH=1`; a zsh user with neither zsh file gets `~/.zshrc`; the fish file is written when fish is installed or `~/.config/fish` exists | No |
| `$TMPDIR` (or `/tmp`) | Written: `mktemp -d` holds the downloaded binary and `SHA256SUMS` before moving them | No |
| System package-manager locations | Written when the prerequisites are missing: the Command Line Tools on macOS; git, Python 3, perl and curl on Linux through apt-get, dnf or zypper, with `sudo` when not root | No |
| `HECATRON_REPO` (default `https://github.com/dnf/hecatron`), over the network | `git ls-remote --tags` and `git fetch`, then the release binary and `SHA256SUMS` from `releases/download/<tag>` | No |

`hct self update` reads the installation's `.git/`, `VERSION`,
`bin/.hecatron-go`, `bin/.hecatron-go.commit` and `env` (or refuses a
checkout or branch), fetches from the repository and the releases API,
writes a staging directory beside the installation (so its parent must be
writable too), swaps it in, and refreshes the skill copies recorded in
`.skill-installs` and `~/.claude/skills/hecatron`. `hct self build` reads
the checkout's Go sources and writes `bin/.hecatron-go` and
`.hecatron-go.commit`. `hct self uninstall` removes the installation, its
lines in the startup files above, the fish file and the skill copies;
`--all` also removes the data and cache directories. Installing toolchains
(`hct install`, `hct doctor --fix`) writes the data and cache directories
and the locations each language's definition uses (system package managers
with `sudo`, Homebrew, or per-user toolchain homes).

### Running a command

| Path | Read or written | Under installation directory |
| --- | --- | --- |
| `$HECATRON_HOME` as a whole: `bin/hecatron`, `bin/.hecatron-go` and `.commit`, `VERSION`, `libexec/`, `languages/`, `plugins/hecatron/skills/hecatron/` and `docs/agents.md` | Read on every command: the launcher and binary read `VERSION` and `.git/HEAD` to pick a binary; commands read the scripts, definitions, skill and `hct help agents` page they run | Yes |
| `$HECATRON_HOME/.git/HEAD` (or the gitdir a `.git` file names) | Read by the launcher and the release-binary check | Yes (the gitdir can be outside in a worktree) |
| `$HECATRON_HOME/libexec/**/__pycache__/` | Python may write bytecode there when its scripts import modules; it ignores a read-only directory; `PYTHONDONTWRITEBYTECODE=1` stops it | Yes |
| `$HECATRON_HOME/.update-check.json` and a temporary `.update-check.json.*` beside it | Read and written by the automatic update check (below) | Yes |
| `$HECATRON_HOME/.skill-installs` | Written by `hct skill install` in a release installation | Yes |
| `~/.claude/skills/hecatron`, `.claude/skills/hecatron` or `--dir` (with `hct skill install`) | Written by `hct skill install` and refreshed by `hct self update` | No |
| `~/.local/share/hecatron` (`$XDG_DATA_HOME/hecatron`): `bin/`, `toolchains/<lang>/<version>/`, `receipts/<lang>.json`, and `python/`, `node/`, `dotnet/`, `elixir/`, `ruby/`, `ruby-build/`, `quicklisp/` | Read at run time (`bin/` is on `PATH`, and toolchains and receipts are checked); written by `hct install`, `uninstall`, `doctor --fix` and the installers | No |
| `~/.cache/hecatron` (`$XDG_CACHE_HOME/hecatron`): `downloads/`, `corepack-shims/`, `pharo/` | Read and written by installs and by the hooks that use those caches (the JavaScript and TypeScript package managers write corepack shims; Pharo downloads its image) | No |
| Project root: `.hecatron/config.json`, `.hecatron/local.json`, `.hecatron/languages/`, git metadata, pin files and sources | Read; written by commands that change the project (`init`, `add`, `remove`, `enable`, `disable`, `format`, `dockerfile`, `workflows`, `version`, `metadata`, `clean`, `prune`) and by build and test hooks | No |
| `<logs>/` (config `logs`, default `.logs/`): `<action>/<label>.log`, `history.log`, `.lock` | Written by run commands and read by `hct status`; `HECATRON_REPORT_DIR` and `GITHUB_STEP_SUMMARY` are written when set | No |
| `.git/hecatron/detected.json`, `local.json` and `logs/` | Read and written in a git repository with no `.hecatron/config.json`: detection cache, per-user settings and logs | No |
| `$TMPDIR` (or `/tmp`) | Written: temporary files and directories for format checks, reports, doctor logs, audit findings and other scratch | No |
| Toolchain locations from each language definition, e.g. `~/.cargo/bin`, `~/.local/bin`, `/opt` or Homebrew | Read and run; hooks and build tools also write their own outputs and caches under the project and `$HOME` | No |

### The update check

Only a release binary (not a dev build or `HECATRON_NO_GO=1` scripts) runs
it, and only when `CI` is unset, `HECATRON_NO_UPDATE_CHECK` is not `1`, and
the command is not `hct self update` or a hidden command. Before each such
command it:

- reads `$HECATRON_HOME/.update-check.json` (and `VERSION`,
  `bin/.hecatron-go`, `bin/.hecatron-go.commit` and `.git/HEAD` to tell the
  version and that this is its release binary);
- at most once every 24 hours, or when the cache is missing or dated in
  the future, writes `checked` to `.update-check.json` through a temporary
  `.update-check.json.*` in the installation directory and starts
  `hct _update-check` detached; a cache it can't write means no check
  starts, and the command carries on;
- the detached check makes one HTTPS request to
  `${HECATRON_UPDATE_URL:-https://api.github.com/repos/dnf/hecatron}/releases/latest`
  with a 10-second timeout (sending `GITHUB_TOKEN` as a bearer token when
  set) and writes the result to `.update-check.json`.

The notice is only stderr output. `hct status` reads `.update-check.json`
and never checks. `hct self update --check` and `hct self update` are
explicit: they request the API (and downloads) whether or not
`HECATRON_NO_UPDATE_CHECK=1` is set, write `.update-check.json` when the
installation can update itself, and `self update` rewrites the
installation.

**`HECATRON_NO_UPDATE_CHECK=1`** stops the automatic check entirely: the
check does not read or write `.update-check.json`, start
`hct _update-check`, send an update request or show a notice. (`hct status`
still reports whatever the cache already holds.) It does not stop every
write to the installation or every update request: the explicit
`hct self update` and `hct self update --check` still make theirs, a
direct `hct _update-check` still writes the cache and asks,
`hct skill install` still writes `.skill-installs`, `hct self build`
still writes the binary, and Python may still write `__pycache__` when its
scripts run (set `PYTHONDONTWRITEBYTECODE=1` to stop that). `CI` set also
stops the automatic check. There is no other switch or config key for it.

### In a sandbox or with a read-only home

- **Readable:** the installation directory in full, not only `bin/`:
  `bin/`, `VERSION`, `libexec/`, `languages/`,
  `plugins/hecatron/skills/hecatron/`, `docs/agents.md`, and `.git/HEAD`
  (or the gitdir a `.git` file names). The project root and the data
  directory (`bin/` links and toolchains on `PATH`) must be readable too.
- **Writable:** the project root (logs, detection cache and build
  output), `$TMPDIR`, and whichever data, cache and toolchain locations
  the command installs or its hooks use. The installation directory needs
  writing only for the automatic update check (unless
  `HECATRON_NO_UPDATE_CHECK=1`) or an explicit `hct self update`,
  `hct self build` or `hct skill install`; `hct self update` also needs
  the installation's parent directory writable. With a read-only
  installation directory the update cache write fails and the check is
  skipped, so commands still run. Set `PYTHONDONTWRITEBYTECODE=1` if even
  Python's `__pycache__` writes are unwanted.
- Language hooks and the tools they run write their own caches under
  `$HOME` (for example `~/.cargo`, `~/.npm` and `~/.cache`); hecatron does
  not redirect them.

## Pinning a project's hecatron

**A project pins its hecatron (decided 2026-10-28).** Teammates and CI
should run the hecatron a project was set up with, as Go's `toolchain`
line, Gradle's wrapper and mise do; auto-update was ruled out above. So
config.json's `hecatron` takes a version as well as a minimum: `"0.7"`
pins a series (any 0.7.x, matched on dot boundaries, so not 0.70.0),
`"0.7.0"` a release, and `">=0.7.0"` stays a minimum. A version older than
the pin is refused as a minimum is, by both implementations; the rest is
the binary's only (`internal/project/pin.go`):

- **A warning.** Every command that finds the project says once on stderr
  `hecatron: warning: this project pins hecatron 0.6, but this is 0.7.0
  (hct self update --version 0.6.N installs one that matches)`, but not
  `hct help`, `--version`, `self`, `version` or the hidden commands; the
  hct commands it runs (tasks, hooks) don't repeat it
  (`HECATRON_PIN_WARNED`).
- **`hct check` fails** on the mismatch, so CI catches drift, and on a
  `hecatron` that is neither a version nor a minimum. A dev build (`hct self
  build`'s, `bin/.hecatron-go.commit` saying `dev`) only warns: its VERSION
  is the last release's whatever the checkout holds, so the pin can't tell
  whether it matches.
- **Generated CI installs the pin.** The GitLab pipeline's
  `HECATRON_VERSION` is the pinned version (else the generating one, as
  before), and toolchain cache keys carry it. A release is installed by its
  own install.sh; a series (`v0.6`) by main's, which resolves it to the
  series' latest tag. The Dockerfile doesn't install hecatron, and GitHub
  workflows are the project's own templates, so neither changes.
- **Later:** hct fetching and running the pinned version itself, as Go
  does with `GOTOOLCHAIN`, from `hct self update`'s download and checksum
  code.
