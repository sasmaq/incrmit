package cli

import "io"

// This file is the single source of truth for incrmit's usage and help text.
// Every command (bump, discover, version, and help) references the constants
// below so the `-h` / `--help` output and the `incrmit help` output stay in
// sync and are never duplicated across separate fs.Usage strings.

// bumpFlags and discoverFlags are the single source of truth for each
// command's flag block. They are composed into both the per-command help
// (bumpHelp, discoverHelp) and the top-level overview so the flag text never
// drifts out of sync or gets duplicated across help strings.
const bumpFlags = `  -c, --config string       path to the TOML config file (default "incrmit.toml")
  -f, --file string         bump the version in one file (skips config)
  -k, --key string          with --file, the key that names the version
  -M, --major               bump the major version (resets minor and patch)
  -m, --minor               bump the minor version (resets patch)
  -p, --patch               bump the patch version (default)
  -r, --release             promote a prerelease (1.2.3-rc.1 -> 1.2.3)
  -e, --pre id              start or advance a prerelease (1.2.3 -> 1.2.4-id.1)
  -s, --max-file-size size  refuse to read a larger target (default no limit)
  -w, --wait                wait for another incrmit run instead of failing
  -d, --dry-run             print the new version without writing
`

const discoverFlags = `  -P, --path string         root directory to scan (default ".")
  -o, --output string       path for the generated config (default "incrmit.toml")
  -s, --max-file-size size  skip files larger than this (default 32MiB)
  -w, --wait                wait for another incrmit run instead of failing
  -d, --dry-run             print discovered files without writing the config
`

const previewFlags = `  -c, --config string       path to the TOML config file (default "incrmit.toml")
  -f, --file string         preview one file (skips config)
  -k, --key string          with --file, the key that names the version
  -s, --max-file-size size  refuse to read a larger target (default no limit)
`

const undoFlags = `  -c, --config string  path to the TOML config file (default "incrmit.toml")
  -w, --wait           wait for another incrmit run instead of failing
  -d, --dry-run        preview the revert (new -> old) without writing
`

// prereleaseNote documents how prereleases and build metadata are handled. It
// is appended to the bump help, where the flags it describes live.
const prereleaseNote = `
A version may carry the semver prerelease and build-metadata sections
(1.2.3-rc.1, 1.2.3+build.7, v2.0.0-beta.1+exp.sha.5114f85); the whole token is
matched and rewritten, never just the numbers inside it.

A --major/--minor/--patch bump drops both sections, so 1.2.3-rc.1 patches to
1.2.4. Use --release to promote a prerelease in place (1.2.3-rc.1 -> 1.2.3);
it is an error (exit 2) on a version that has no prerelease. Use --pre to
start or advance one: 1.2.3 -> 1.2.4-rc.1, then 1.2.4-rc.1 -> 1.2.4-rc.2.
Naming a component alongside --pre opens a new line instead, so --minor --pre
rc gives 1.3.0-rc.1. --release and --pre cannot be combined.
`

// keyNote documents an entry's key and --key. It is appended to the bump
// help, since the bump is what a key steers.
const keyNote = `
An entry with a key rewrites only the occurrences the key names; without one,
it rewrites every occurrence of its version. A key is read the way its file
is. In a .json, .toml, .yaml, .yml, or .cff file it is a path from the top of
the document, and in any other file it is the text right before the version
on its line, matched byte for byte:

  package.json   key = "version"           not dependencies.left-pad
  Cargo.toml     key = "package.version"   not anyhow = { version = ... }
  Chart.yaml     key = "appVersion"        not dependencies[0].version
  Makefile       key = "VERSION ?= "       not .../tool-1.2.3.tar.gz

A path is written like a TOML dotted key: quote a part that holds anything
but letters, digits, "_", and "-" ('"."', 'dependencies."@types/node"'), and
write an array index as [N] (bin[0].version). A key that names no value
holding the entry's version, or a path the file has twice, fails with exit 3,
and so does a YAML key that names an alias, which has no bytes of its own:
the error names the anchored value to use instead. Two entries that claim one
occurrence are a config error (exit 1), and so are two that the bump takes to
one version, as --major does 1.2.3 and 1.9.0, unless each has a key of its own.
Either way nothing is written. With --file, pass the key as --key:
incrmit --file package.json --key version.
`

// concurrencyNote explains the one-writer-per-project rule once, and is
// appended to the help of each command that writes.
const concurrencyNote = `
Only one incrmit may write to a project at a time. A writing command takes an
exclusive lock on the directory holding the config (in --file mode, on the
directory holding that file) and holds it until it is done, so two runs can
never erase each other's bump. A second run exits 1 rather than waiting; pass
--wait to queue behind the first instead. Read-only commands (preview and any
--dry-run) take no lock, so they neither block nor are blocked, and may see a
bump in progress.
`

// sizeNote explains the --max-file-size value format once, and is appended to
// the help of each command that takes it.
const sizeNote = `
A size is a plain byte count (1048576) or a value with a unit suffix such as
512KB, 32MiB, or 2G. A size of 0 means no limit.
`

const helpFlags = `      --no-banner      hide the ASCII banner above the overview
`

// banner is the incrmit logo printed above the top-level overview. It is
// plain 7-bit ASCII (no Unicode, no color) and 35 columns wide, so it renders
// identically on Linux, macOS, and Windows terminals and stays well inside the
// conventional 80-column width. The middle row is spliced around a backtick,
// which a Go raw string literal cannot contain.
const banner = ` _                           _ _
(_)_ __   ___ _ __ _ __ ___ (_) |_
| | '_ \ / __| '__| '_ ` + "`" + ` _ \| | __|
| | | | | (__| |  | | | | | | | |_
|_|_| |_|\___|_|  |_| |_| |_|_|\__|
`

// overviewHelp is the top-level summary printed by `incrmit help` and by
// top-level `-h` / `--help` (with no subcommand). It lists the commands and
// reuses the centralized flag blocks so the available flags are discoverable
// without drilling into each command's help.
const overviewHelp = `incrmit — increment semantic versions across one or more files

usage:
  incrmit [flags]            bump the version in the configured files (default)
  incrmit discover [flags]   scan the tree for version-bearing files and write a config
  incrmit preview [flags]    show each file's version and its next patch/minor/major
  incrmit undo [flags]       revert the most recent bump
  incrmit version            print the incrmit tool version
  incrmit help [command]     show this overview, or help for a specific command

Bump flags (default command):
` + bumpFlags + `
Discover flags (incrmit discover):
` + discoverFlags + `
Preview flags (incrmit preview):
` + previewFlags + `
Undo flags (incrmit undo):
` + undoFlags + `
Help flags (incrmit help, incrmit -h):
` + helpFlags + `
The version command takes no flags. The --version, -version, and -v flags
print the tool version.

A prerelease or build section is part of the version token: 1.2.3-rc.1 patches
to 1.2.4 (both sections are dropped), --release promotes it to 1.2.3, and
--pre rc starts or advances one (1.2.3 -> 1.2.4-rc.1 -> 1.2.4-rc.2).

An entry's key says which occurrence in its file is the project's version, so
a bump leaves the rest alone: a path in a .json, .toml, or YAML file
(key = "package.version"), and the text right before the version in any other
(key = "VERSION ?= "). discover writes keys for JSON, TOML, and YAML; with
--file, pass one as --key. See "incrmit help bump".

A --max-file-size value is a plain byte count (1048576) or a value with a unit
suffix such as 512KB, 32MiB, or 2G. A size of 0 means no limit.

Only one incrmit may write to a project at a time: bump, discover, and undo
take an exclusive lock on the project directory, and a second run exits 1
unless it passes --wait. preview and --dry-run take no lock.

Run "incrmit help <command>" for details, for example "incrmit help discover".
`

// bumpHelp documents the default bump command. It is shown by `incrmit -h`
// (in bump context), `incrmit help bump`, and on a bump usage error.
const bumpHelp = `usage: incrmit [flags]

Bump the semantic version in the configured files.

Flags:
` + bumpFlags + keyNote + prereleaseNote + sizeNote + concurrencyNote

// discoverHelp documents the discover command. It is shown by
// `incrmit discover -h`, `incrmit help discover`, and on a discover usage error.
const discoverHelp = `usage: incrmit discover [flags]

Scan a directory tree for version-bearing files and generate a config.

Flags:
` + discoverFlags + parsersNote + pathsNote + outputNote + sizeNote + concurrencyNote

// parsersNote says how discover reads each file, and what the dry run shows of
// it. It is appended to the discover help, since discover is where a file's
// parser is first chosen and recorded.
const parsersNote = `
A .json, .toml, .yaml, .yml, or .cff file is read by its format (the
extension is compared ignoring case): a version counts only where it is a
whole string value, such as "version": "1.2.3" or version: 1.2.3, and never
inside a URL, a range such as ^18.3.1, an image reference such as
ghcr.io/me/app:1.2.3, or a comment. The dry run prints each one's key next to
its line number (L3 package.version: ...). Every other file is scanned as
text, where any version token counts.

In YAML, a version written plain or in quotes counts, and one in a | or >
block, or with a tag of its own (!semver 1.2.3), does not. An alias is not a
version of its own: the version counts once, where it is anchored, and the
dry run lists the aliases a bump changes with it.

A file that does not parse, such as a tsconfig.json with comments or a conda
meta.yaml with Jinja templates, is scanned as text instead, and so is a YAML
file of more than one document, such as a Kubernetes manifest: the dry run
says why, and its entries get parser = "text". An entry's parser key
("json", "toml", "yaml", or "text") chooses for that file whatever its name.
A bump never falls back: an entry whose parser cannot read its file fails
with exit 3, naming the line, and nothing is written. To track an image tag
in a manifest, keep parser = "text" and give the entry the text before the
tag as its key: key = "ghcr.io/me/app:".

Each version in a .json, .toml, or YAML file gets an entry of its own with
its key, so a bump moves that value and no other. In a manifest discover
knows, only the project's own version gets one, and every other version, a
dependency's, is listed by the dry run as skipped, with the key that would
track it:

  package.json, composer.json, deno.json, jsr.json   version
  Cargo.toml       package.version or workspace.package.version
  pyproject.toml   project.version or tool.poetry.version
  pubspec.yaml, snapcraft.yaml, galaxy.yml, CITATION.cff   version
  Chart.yaml       version and appVersion

A Helm chart gets both: version is the chart's and appVersion the
application's, and many charts keep them equal. Delete the entry for the one
you version separately.

A known manifest with no version at those keys, such as a private monorepo
root, gets no entry, and the dry run says so. A text file gets one entry per
distinct version and no key, since the text before a version is often prose;
add a key such as key = "VERSION ?= " by hand. Running discover again over a
config written before keys existed writes them in.
`

// pathsNote says what the paths discover writes are relative to. It is
// appended to the discover help, where --path and --output live.
const pathsNote = `
Each path is written relative to the directory --output is in, which is where
every command resolves it, so --path and --output may name different
directories. The config's ignore patterns are matched against those same
paths.
`

// outputNote says what discover's --output may replace. It is appended to the
// discover help, where the flag lives.
const outputNote = `
--output may name a file that does not exist yet, an empty file, or an
incrmit config, which is regenerated with its ignore list kept. Any other file
(a README, a manifest, another tool's TOML) is refused with exit 1 before the
scan, --dry-run included, and left as it was: choose another --output, or
remove the file if it should be replaced.
`

// previewHelp documents the preview command. It is shown by
// `incrmit preview -h`, `incrmit help preview`, and on a preview usage error.
const previewHelp = `usage: incrmit preview [flags]

Show, for every file in the config, the version it holds today alongside what a
--patch, --minor, and --major bump would write, as an aligned table:

  PATH        CURRENT  PATCH   MINOR   MAJOR
  README.md   0.1.15   0.1.16  0.2.0   1.0.0

preview is read-only: it writes no file, no config, and no bump history. It
also takes no project lock, so it never blocks and is never blocked — which
means a preview run while a bump is writing may show a half-applied tree.

A "v" prefix is carried into every projected version (v1.2.3 previews as
v1.2.4 / v1.3.0 / v2.0.0), and a prerelease or build section is dropped by all
three bumps, exactly as a real bump would. A file listed once per version it
contains gets one row per version.

An entry with a key gets it in a KEY column, so the value a bump will move is
plain; a text key is quoted, since its spaces count. With --file, --key names
the version as it does for a bump.

Rows whose version differs from the one most entries hold are marked "*" and
explained under the table, so a file left behind by a partial bump is visible
at a glance. Only semver precedence counts as a difference: v1.2.3 and 1.2.3
name the same release and are not marked.

Flags:
` + previewFlags + sizeNote

// undoHelp documents the undo command. It is shown by `incrmit undo -h`,
// `incrmit help undo`, and on an undo usage error.
const undoHelp = `usage: incrmit undo [flags]

Revert the most recent bump, restoring the previous version in every file it
changed (and the version recorded in incrmit.toml). The bump history is read
from a state file kept next to the config, and only files the config still
lists at the version the bump wrote are reverted. A file that was edited since
the bump is left untouched and the undo is refused, so your changes are never
clobbered. Repeated undos walk back through successive bumps.

A bump that stopped partway, and could not put back the files it had written,
leaves its entry marked unfinished. Undo then reverts the files it reached and
reports the rest as already at their old version. An undo that stops partway
can be run again to finish.

Flags:
` + undoFlags + concurrencyNote

// versionHelp documents the version command. It is shown by
// `incrmit version -h` and `incrmit help version`.
const versionHelp = `usage: incrmit version

Print the incrmit tool version. The --version, -version, and -v flags are
aliases for this command.
`

// helpHelp documents the help command itself (`incrmit help help`).
const helpHelp = `usage: incrmit help [command] [--no-banner]

Show the incrmit overview, or detailed help for a specific command
(bump, discover, preview, undo, version, or help). The overview is printed
under an ASCII banner; --no-banner leaves it out.

Flags:
` + helpFlags

// overview renders the top-level help. The banner is shown by default and only
// here: per-command help (for example `incrmit help discover`) never carries it,
// so drilling into a command stays terse. showBanner is false when the user
// passed --no-banner.
func overview(showBanner bool) string {
	if !showBanner {
		return overviewHelp
	}
	return banner + "\n" + overviewHelp
}

// parseBannerFlag removes the --no-banner opt-out from args and reports whether
// the banner should still be printed. It is handled here rather than through
// the flag package because the help paths take a bare topic name rather than a
// flag set, and the opt-out has to work in both `incrmit help --no-banner` and
// `incrmit -h --no-banner`.
func parseBannerFlag(args []string) ([]string, bool) {
	rest := make([]string, 0, len(args))
	showBanner := true
	for _, arg := range args {
		if arg == "--no-banner" || arg == "-no-banner" {
			showBanner = false
			continue
		}
		rest = append(rest, arg)
	}
	return rest, showBanner
}

// runHelp implements the `help` subcommand. With no argument it prints the
// top-level overview; with a command name it prints that command's help. An
// unknown command name is an error (exit code ExitUsage) with a hint.
func runHelp(args []string, stdout, stderr io.Writer) int {
	args, showBanner := parseBannerFlag(args)
	if len(args) == 0 {
		fprint(stdout, overview(showBanner))
		return ExitOK
	}
	switch args[0] {
	case "bump":
		fprint(stdout, bumpHelp)
	case "discover":
		fprint(stdout, discoverHelp)
	case "preview":
		fprint(stdout, previewHelp)
	case "undo":
		fprint(stdout, undoHelp)
	case "version":
		fprint(stdout, versionHelp)
	case "help":
		fprint(stdout, helpHelp)
	default:
		fprintf(stderr, "incrmit: unknown command %q\n", args[0])
		fprintln(stderr, "Run 'incrmit help' to see available commands.")
		return ExitUsage
	}
	return ExitOK
}
