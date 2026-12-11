# Changelog

All notable changes to `incrmit` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.16] - 2026-12-11

### Fixed

- A bump that takes two versions in one file to the same number no longer
  leaves a project `incrmit` cannot use. With a README holding `1.2.3` and
  `1.9.0`, both listed by `discover`, `incrmit --major` took both to `2.0.0`,
  wrote two identical entries, and exited `0`. Every later command then failed
  with `duplicate path "README.md" with version "2.0.0"`, `undo` included. Now
  the bump is refused with exit `1` and nothing written, `--dry-run` included,
  naming the two entries. Remove one, or give each a `key`. A config an earlier
  version left this way still has to be repaired by hand: delete one of the two
  entries.
- A bump that would change the text an entry's own `key` matches is refused the
  same way. With `key = "1.2.3 -> "` beside an entry that bumps `1.2.3`, the
  bump exited `0`, and neither the next bump nor `undo` could find the keyed
  version again.
- `undo` no longer changes text the bump never wrote. With `app 1.2.3` listed
  and `needs lib 1.2.4` in the same file, a patch bump and its `undo` left
  `needs lib 1.2.3`, because `undo` reverted every `1.2.4` it found. The state
  file now records which occurrences the bump wrote whenever the file already
  held the new version, and `undo` reverts those alone. If the file has gained
  or lost an occurrence since, `undo` refuses rather than guess. A bump of
  several such files that was killed partway could also leave a project that
  neither `undo` nor the next bump would touch; `undo` now finishes it.

## [0.3.15] - 2026-11-19

### Changed

- `incrmit` builds against `go.yaml.in/yaml/v3` v3.0.6, up from v3.0.5, and
  `golang.org/x/sys` v0.50.0, up from v0.48.0. The YAML release changes only
  how a map key spelled `<<` is written out, now quoted so it is not read back
  as a merge key. `incrmit` reads YAML with the library but never writes it,
  so YAML files, merge keys included, are read, bumped, and undone as before.
  `golang.org/x/sys` is used only for the lock on Windows. Building still
  requires Go 1.27 or later; CI builds with Go 1.27.4.

## [0.3.14] - 2026-10-23

### Changed

- `.incrmit.lock` no longer stays in a project between runs. The run holding
  the lock removes the file before it lets go, so one is left only by a run
  that crashed, which the next run removes, or on Windows, where it is still
  kept. The file an earlier version left in each project goes at the next
  bump, undo, or discover. Only a file `incrmit` made is removed, one holding
  its note or nothing and with no other name: a file holding anything else is
  used as the lock and left as it was. A run that takes the lock now keeps it
  only if the name still leads to the file it locked, and otherwise starts
  over, so removing the file never lets two runs in at once. Keep the
  `.gitignore` entry for the cases that still leave one.

## [0.3.13] - 2026-10-22

### Added

- `.yaml`, `.yml`, and `.cff` files are read as YAML, so a version counts
  there only as a whole string value (`version: 1.2.3`, `appVersion: "1.4.2"`),
  written plain or in quotes, and never inside an image reference, a range, a
  description, a `|` or `>` block, a comment, or a key. An anchored version
  counts once, at its anchor, and `discover --dry-run` lists the aliases a bump
  changes with it (`L1 base: base: &v 1.2.3 (aliased at pinned)`); a `key`
  that names an alias fails, naming the anchored value instead.
  `parser = "yaml"` reads YAML under any other name. `discover` knows
  `Chart.yaml` (`version` and `appVersion`, an entry for each), `pubspec.yaml`,
  `snapcraft.yaml`, `galaxy.yml`, and `CITATION.cff` (`version`), and lists
  their dependencies in `--dry-run` as skipped. A YAML file that does not
  parse, such as a Jinja-templated conda `meta.yaml`, or that holds more than
  one document, such as a Kubernetes manifest, is scanned as text, with the
  reason in `--dry-run` (`deploy.yaml: 2 YAML documents, scanned as text`). A
  bump drops a `pubspec.yaml` build number as it drops any build metadata:
  `2.3.1+45` patches to `2.3.2`.

### Changed

- **A config written by an earlier `discover` for a YAML file may need
  regenerating.** An entry for a `.yaml`, `.yml`, or `.cff` file now matches
  only whole string values, so an entry that pinned a version found only in a
  comment, a range, or a longer string finds nothing, and an entry for a file
  of several documents names a file the YAML parser does not read. Either way
  the bump fails with exit `3` before it writes anything. Run
  `incrmit discover` again, or set `parser = "text"` on an entry to keep the
  old behavior for that file. The case most likely to surprise is an image tag
  in a Kubernetes manifest: track it with `parser = "text"` and the text before
  the tag as its key (`key = "ghcr.io/me/app:"`). `undo` reads each file the
  way the bump that wrote it did, so a bump made by an earlier version is
  undone as text.
- `incrmit` now depends on `go.yaml.in/yaml/v3`, which has no dependencies of
  its own. The binary grows by about 0.3 to 0.4 MB.

### Fixed

- A version in a YAML file's range, description, image reference, or comment
  is no longer taken for the project's. With a `Chart.yaml` at `version: 0.7.3`
  and `appVersion: "1.4.2"`, holding `kubeVersion: ">=1.22.0-0"`, dependencies
  at `12.5.6` and `"~17.11.3"`, the version in its description, and an image
  reference in an annotation, `discover` wrote an entry for each and `--minor`
  moved all seven with exit `0`, the range becoming `">=1.23.0"`. A
  `pubspec.yaml` lost its SDK range and dependency pins the same way. Now the
  chart's `version` and `appVersion` and the pubspec's `version` move alone.

## [0.3.12] - 2026-10-22

### Added

- An optional `key` on a `[[files]]` entry says which occurrence in the file is
  the project's version, and an entry with one bumps exactly that occurrence.
  In a `.json` or `.toml` file it is a path from the top of the document
  (`key = "version"`, `"package.version"`, `"bin[0].version"`); in any other
  file it is the text right before the version on its line
  (`key = "VERSION ?= "`). A key that names nothing holding the entry's
  version fails the bump with exit `3` before anything is written, and two
  entries that would bump one occurrence are a config error. `--key` does the
  same for `--file`, so `incrmit --file package.json --key version` bumps a
  manifest that holds dependencies without a config. `preview` shows each
  entry's key, and `undo` reverts the occurrences the bump's key named.
- `discover` writes a key for every version in a `.json` or `.toml` file. In
  `package.json`, `composer.json`, `deno.json`, `jsr.json`, `Cargo.toml`, and
  `pyproject.toml` it writes only the project's own version and lists each
  dependency in `--dry-run` as skipped, with the key that would track it; such
  a manifest with no version of its own, like a private monorepo root, gets no
  entry. **Run `incrmit discover` again to write the keys into an existing
  config**; its `ignore` list is kept.

### Changed

- A bump's, `undo`'s, and `discover`'s summary lines name an entry's key after
  its path (`package.json version: 1.2.3 -> 1.2.4`). Lines for entries
  without a key read as before.

### Fixed

- A dependency pinned at the project's version no longer moves with it once
  the config says where the version is. With a `package.json` at `1.2.3`
  pinning `"left-pad": "1.2.3"` and `"lodash": "4.17.21"`, and a `Cargo.toml`
  at `0.4.0` with `anyhow = { version = "0.4.0" }` and `serde = "1.0.200"`,
  the config `discover` wrote listed each file and version and nothing more,
  so `--minor` moved `left-pad` to `1.3.0` and `anyhow` to `0.5.0` with the
  projects, and the entries for `4.17.21` and `1.0.200` bumped `lodash` and
  `serde` outright, all with exit `0`. `discover` now writes
  `key = "version"` and `key = "package.version"` and no entry for a
  dependency, and the bump moves the two projects' versions alone. An entry
  without a key still bumps every occurrence of its version.

## [0.3.11] - 2026-10-19

### Added

- An optional `parser` key on a `[[files]]` entry (`"json"`, `"toml"`, or
  `"text"`) chooses how its file is read: `"text"` for a `.json` file with
  comments such as `tsconfig.json`, and `"toml"` for TOML under another name
  such as `Pipfile`. Omitted, the extension decides. `discover` scans a `.json`
  or `.toml` file that does not parse as text, writes `parser = "text"` into
  its entries, and says why in `--dry-run`, which also prints each JSON or
  TOML occurrence's key next to its line number (`L3 package.version: ...`). A
  bump never falls back to text: an entry whose parser cannot read its file
  fails with exit `3`, naming the line, and nothing is written.

### Changed

- **A config written by an earlier `discover` may need regenerating.** An
  entry for a `.json` or `.toml` file now matches only whole string values, so
  an entry that pinned a version found only in a URL, a range, or a comment
  finds nothing, and the bump fails with `expected version not found` (exit
  `3`) before it writes anything. Run `incrmit discover` again, or set
  `parser = "text"` on an entry to keep the old behavior for that file. `undo`
  reads each file the way the bump that wrote it did, so a bump made by an
  earlier version is undone as text.

### Fixed

- A version inside a JSON or TOML file's URL, range, or comment is no longer
  taken for the project's. Every file was scanned as text, so a `package.json`
  with a `$schema` URL holding `2.0.0`, `"react": "^18.3.1"`, and
  `"engines": { "node": ">=20.0.0" }`, beside a `Cargo.toml` whose `version`
  line ended in `# was 0.3.9`, gave `discover` eight entries, and `--minor`
  moved all eight with exit `0`: the URL became `.../2.1.0/...`, the ranges
  `^18.4.0` and `>=20.1.0`, and the comment `# was 0.4.0`. A `.json` or
  `.toml` file is now read by its format, and a version counts there only as a
  whole string value, such as `"version": "1.2.3"`. A dependency pinned at the
  project's version (`"left-pad": "1.2.3"`) is a whole string value too, so it
  still moves with it.

## [0.3.10] - 2026-10-17

### Added

- A git pre-commit hook in `.githooks/` runs `make check` on the staged changes
  before each commit. `make hooks` turns it on for a clone.

### Changed

- CI lints with `golangci-lint` v2.15.0, up from v2.13.2. Go 1.27.2 changed the
  export data format it writes for the standard library, and v2.13.2 could not
  read it, so every lint run failed with typecheck errors in `syscall`, `os`,
  `testing`, and `time` rather than on anything in this repository. The cause
  is the `golang.org/x/tools` the linter is built against, not the Go that
  built it as the v2.13.2 entry below says: both releases were built with Go
  1.27.0.

### Fixed

- A bump that fails partway through its files no longer leaves some of them
  bumped. If `c/VERSION` sat in a read-only folder, `incrmit` bumped
  `a/VERSION` and `b/VERSION`, failed on `c/VERSION`, and exited `1`. The bump
  had written no undo history, so `incrmit undo` answered "Nothing to undo",
  and the next bump failed because the config no longer matched the files.
  Now the files already written are put back and the bump exits `1` having
  changed nothing, saying `rolled back a/VERSION, b/VERSION; no file was
  changed`. The undo history is written before any file, so if a file cannot
  be put back either, or `incrmit` is killed partway, `incrmit undo` reverts
  the bump; the error names the files left changed and the command to run.
  Until then, a new bump refuses to run and points at `undo`.
- A config whose pinned version is missing from a file is now reported before
  anything is written. The check ran file by file as the bump wrote, so
  `version = "9.9.9"` on the second file left the first one bumped, and
  `--dry-run`, which never got that far, reported success. Both exit `3`, and
  nothing is written.
- `undo` is all or nothing too. One that failed partway left the files it had
  reverted at the old version and the rest at the new one, and every later
  undo refused, because the reverted files no longer held the version the bump
  wrote. Now it puts those files back, and an undo that is killed partway can
  be run again to finish.
- A bump in a project whose config folder cannot be written now fails before
  any target is changed, at the undo history. The config used to be the first
  write to fail there, after every target had already been bumped, leaving the
  targets at the new version, the config at the old one, and no undo history.

## [0.3.9] - 2026-10-08

### Fixed

- `discover` writes each path relative to the config it writes, which is where
  every command resolves it. Paths were relative to `--path` instead, so the two
  agreed only when the config went into the folder that was scanned. Run from
  the project root, `incrmit discover --path sub` wrote `path = "VERSION"` for
  `sub/VERSION`. If `./VERSION` held the same version, the next bump rewrote
  `./VERSION` and reported success. If it did not exist, the config failed to
  load. `-o sub/incrmit.toml` broke the same way in the other direction. Now
  `--path src -o release/incrmit.toml` lists `../src/VERSION`. The `--dry-run`
  listing and the summary print the paths the config holds, and a dry run
  whose paths are not relative to the scanned folder says what they are
  relative to. **If you ran `discover` with `--path` or `-o` pointing at a
  different folder from the other, run it again**: the old config's paths may
  name files that exist and hold the same version, so nothing can detect it.
- `ignore` patterns are matched against those same config-relative paths, so a
  config means the same thing whatever `--path` `discover` is run with. A
  pattern containing a slash used to be relative to `--path`: under
  `--path sub`, `gen/**` skipped `sub/gen`, and it now names `gen` beside the
  config. Write `sub/gen/**` (or the bare `gen/`) instead. A bare pattern such
  as `*.lock` matches at any depth, as before. The comment above `ignore` in
  every config now says what patterns are relative to.
- `discover --path FILE` recorded the file as `path = "."`, a config no command
  could load; it now records the file's path.

## [0.3.8] - 2026-10-03

### Fixed

- `discover` no longer overwrites a file that is not an incrmit config.
  `incrmit discover -o NOTES.md` replaced the Markdown file with a generated
  config and exited `0`, and `-o package.json` or `-o VERSION` would have done
  the same to a manifest or a target. `--output` may now name a file that does
  not exist yet, an empty file, or an incrmit config (TOML that sets only
  `ignore` and `files`), which is regenerated as before. Anything else is
  refused with exit `1` before the scan, `--dry-run` included, with a message
  that says why and suggests choosing another `--output` or removing the file.
  A config holding a key incrmit does not use, such as a misspelled `ignroe`,
  is refused too, rather than regenerated without that key.

## [0.3.7] - 2026-10-01

### Fixed

- A bump past 9223372036854775807, the largest number incrmit can count to, is
  refused instead of wrapping. `1.2.9223372036854775807` bumped to
  `1.2.-9223372036854775808`, which was written to the file and the config as
  a success, and after which every command found no version at all. The same
  happened to the minor and major components and to a prerelease counter under
  `--pre`. Such a bump now exits `3`, naming the file and the component, and
  writes nothing, `--dry-run` included; `preview` shows that column as `n/a`.
  Bumping a different component still works.
- `--pre` refuses a prerelease counter too large for incrmit to count
  (`rc.99999999999999999999`) instead of appending `.1` to it. The result
  ranked higher, but the next `--pre rc` no longer saw it as part of the `rc`
  series and restarted at `rc.1`, below both.

## [0.3.6] - 2026-09-28

### Security

- A state file can no longer point `undo` at a file outside the project. It was
  the one way incrmit wrote to a path no trusted input named: the config is
  trusted like a Makefile, but a repository can commit `.incrmit.state.toml`,
  and its recorded absolute paths sent `undo` to any file you can write that
  held the recorded version. `undo` now writes only to files the config lists
  and to that config. An absolute or `../` path is still undone when the config
  lists it.

### Changed

- `undo` works on the project whose config it is given, not the directory the
  bump ran in. The state file recorded every file's absolute path and the
  config's, and `undo` acted on those, so undo in a copy of a project reverted
  the original, reported the change as though it were local, and popped the
  copy's entry, and undo in a moved project failed looking for the config where
  it used to be. Entries now record each path as `incrmit.toml` lists it,
  resolved against the config `undo` is given. Older state files still load,
  with the absolute paths ignored.
- `undo` reverts only files the config lists at the version the bump wrote, and
  otherwise refuses, naming the file, with nothing written. This also stops an
  undo after the config was edited since the bump, which used to revert the
  files and leave the edited config entries as they were.

### Removed

- Releases no longer publish `checksums.txt` and `checksums-macos.txt`. GitHub
  records a SHA-256 digest for every release asset and shows it on the release
  page, so the files duplicated what is already there. The `checksums` and
  `pkg-checksums` make targets are gone with them.

## [0.3.5] - 2026-09-27

### Security

- The config and the state file are no longer opened when they are not ordinary
  files. `incrmit.toml`, the `--output` that `discover` reads an `ignore` list
  from, and `.incrmit.state.toml` skipped the check that bump targets get, so a
  named pipe at any of them hung the command with no output. That included
  `preview` and `discover --dry-run`, the commands meant for a tree you do not
  own. A repository can also commit `incrmit.toml -> /dev/zero`, which was read
  without end. Each is now reported as `not a regular file` with exit `1` before
  anything is written. A link to an ordinary file is still followed.
- The config and the state file are capped at 16 MiB. The state file drops its
  oldest entries rather than grow past the cap, so a project with thousands of
  files keeps fewer than 20 bumps to undo instead of failing to read its own
  history.

### Fixed

- A bump whose state file cannot be read now fails before writing anything. The
  state file used to be read last, so a bump could rewrite every target and the
  config and then fail, leaving no entry for `undo` to find. `--dry-run` reads
  it too and reports the same failure.

## [0.3.4] - 2026-09-26

### Security

- The project lock no longer writes through a symbolic link. `.incrmit.lock`
  was opened following links and truncated to hold the lock's note, so a
  repository that committed it as a link to a file outside the tree had that
  file's contents replaced with two lines of lock text by the first `discover`,
  bump, or `undo` in the clone, and a dangling link created the file it named.
  The lock file is now opened without following links. A link, a directory, or
  a named pipe at that path is left as it is, named in a warning, and the run
  continues unlocked. A regular file already there is used as the lock but
  never rewritten: the note goes only into a lock file that is empty.

### Fixed

- The warning for an unavailable project lock names the lock file once, rather
  than repeating its path inside the OS error.

## [0.3.3] - 2026-09-25

### Security

- Names and file contents no longer reach the terminal raw. A file in a scanned
  tree could carry escape sequences in its name or on its version line, and
  `discover --dry-run` — the command meant for trees you do not own — printed
  them as they were, letting the file clear the screen, retitle the window,
  plant a hyperlink, or write to the clipboard on terminals that allow it. All
  output now passes through an escaping layer: a name with a control character,
  a bidirectional override, or a byte that is not UTF-8 is shown Go-quoted
  (`"invoice\u202efdp.exe"`), and such characters in a context line appear as
  escapes (`\x1b[2J`). Ordinary names and text print unchanged, and files are
  still read, written, and recorded under their real names.

### Fixed

- `incrmit discover` on Linux no longer writes a config that cannot be loaded
  when a file name is not valid UTF-8. TOML cannot hold such a name, so the file
  is now skipped with a warning.
- A filesystem error names the file once, rather than repeating its raw path
  after the name (`reading X: stat X: file name too long`).

- `incrmit discover` no longer slows to a crawl on minified files. Each
  occurrence kept a copy of its whole line and recounted lines from the top of
  the file, so a 620 KB one-line bundle holding twenty thousand versions took
  seconds and allocated about 12 GB. The scan is now a single pass, and the
  `--dry-run` context for a long line is clipped to 80 bytes on each side of the
  version, with `...` marking each cut.
- `discover --dry-run` numbers lines correctly in files with classic-Mac (`\r`)
  line endings. Such a file was reported as one line, and its carriage returns
  were printed to the terminal, which overprinted the output. A lone `\r` now
  ends a line, as it does in an editor, and a UTF-8 byte-order mark is left out
  of the first line's context.
- A file that grows past the discovery size cap while it is being read is
  skipped, as a file over the cap already was, rather than scanned up to the
  cap. A cut falling mid-token could record `1.2.34` as `1.2.3`.

### Documented

- What a bump keeps and what it gives up: line endings, a byte-order mark, and a
  missing final newline are preserved exactly; UTF-16 files are not supported
  and report no version; and because the new contents are renamed into place,
  permission bits survive (a read-only file is still bumped) while setuid,
  setgid, and sticky bits, hard links, ownership, and extended attributes do
  not. See "What a bump keeps" in `README.md`.
- `ignore` patterns match a metacharacter literally when it is bracketed
  (`v[*].txt`); a config `path` and `--file` are always literal names.

## [0.3.2] - 2026-09-22

### Fixed

- A version with a leading zero in one of its numeric components (`1.02.3`) no
  longer reports a successful bump while leaving the file untouched. The token
  parsed as `1.2.3`, so the rewriter went looking for the text `1.2.3`, found
  nothing, and wrote the file back unchanged — `incrmit --patch` printed
  `1.2.3 -> 1.2.4` over a file that still said `1.02.3`. Leading zeros are
  rejected now, as semver requires, so the file reports "no semantic version
  found" and says which file it is.
- A version token ending in a hyphen (`1.2.3+0-`) is rejected for the same
  reason: semver permits it, but the scanner stops at the word boundary and
  reads it back out of a file as `1.2.3+0`, so a config could pin a token no
  bump could ever locate.
- `--max-file-size` now accepts the `1234 bytes` spelling that `incrmit` itself
  prints for a limit that is not a whole number of KiB/MiB/GiB. The flag showed
  a default the flag would not take back.

### Added

- Fuzz targets over the version parser, the token scanner, the file rewriter,
  the size parser, and config loading, with `make fuzz` to run them locally and
  a CI job that runs a bounded pass on every push. See `doc/DEVELOPMENT.md`
  §12.1 for what each one proves; the three fixes above are what the first pass
  found.

## [0.3.1] - 2026-09-19

### Fixed

- Two `incrmit` runs against one project no longer erase each other. Every
  mutating command is a read-modify-write over shared on-disk state, and nothing
  coordinated them: run two bumps at once — `make -j`, a CI matrix, a file
  watcher, two terminals — and the second save silently overwrote the first,
  leaving the tree bumped twice while `incrmit.toml` recorded one version and
  the journal one entry. The erased bump could never be undone, because nothing
  recorded it. Atomic writes are what made this easy to miss: no file was ever
  *corrupt*, only lost. `bump`, `undo`, and `discover` now take an exclusive
  advisory lock on the project (`.incrmit.lock`, kept next to the config) before
  reading anything and hold it until they are done. Because the lock belongs to
  the operating system, a crash or `kill -9` releases it — there is no stale
  lock to clear by hand.
- `discover` no longer records an in-flight `.incrmit-*.tmp` write as a real
  target. One is a copy of a target with a new version already in it, so a scan
  that caught a concurrent run mid-write generated a config listing a path that
  vanishes at the next rename. The walk now skips the pattern, and a run holding
  the project lock clears the ones a crashed run left behind — the one moment
  they are provably safe to delete.
- `undo` now names the file that diverged when it refuses a revert, and refuses
  in one more case: another run having bumped the file past the version the
  journal recorded. A lock only serializes the runs that take it, so `undo`
  verifies before it writes rather than putting an older version back over newer
  work.

### Added

- `--wait` (`-w`) on `bump`, `discover`, and `undo` queues behind a run already
  holding the project instead of failing. The default is still to fail fast,
  exiting `1` without writing anything: a bump takes milliseconds, so a second
  one arriving mid-run is usually a mistake rather than a queue, and a tool that
  blocks silently turns a CI misconfiguration into a hung job instead of a
  failed one. `preview` and every `--dry-run` stay lock-free, so inspecting a
  project can neither block nor be blocked.

## [0.3.0] - 2026-09-19

### Fixed

- Broadened test coverage over paths that had none, so the behavior they
  describe cannot regress unnoticed: reading a version from a file, splitting a
  version token across the config's keys, semver precedence for prerelease
  numbers too large for a 64-bit integer, drift detection following the version
  most files hold rather than the first one listed, ignore patterns that trim to
  nothing or outrun the path, an unreadable file being skipped by `discover`
  instead of failing the scan, and `undo` refusing a journal whose recorded
  version does not parse. Coverage rose from 92.9% to 95.8%.

### Changed

- The build and release pipeline runs on current GitHub Actions: `checkout`
  v7.0.1, `setup-go` v7.0.0, and `action-gh-release` v3.0.3, each still pinned
  to a commit SHA. The previous pins ran on the deprecated Node 20 runtime,
  which GitHub had begun forcing onto Node 24 anyway.
- Building `incrmit` now requires Go 1.27 or later, up from Go 1.26. The `go`
  directive in `go.mod` and the requirement documented in `README.md` were
  raised together; CI already built with whatever `stable` resolves to, which is
  Go 1.27.
- CI lints with `golangci-lint` v2.13.2, up from v2.12.2. A released
  `golangci-lint` can only typecheck the standard library of the Go it was built
  with or older, so Go 1.27 becoming `stable` made the older pin fail on Go's
  own `internal/poll` rather than on anything in this repository.

## [0.2.1] - 2026-08-18

### Added

- An `incrmit preview` command shows, for every file in the config, the version
  it holds today alongside what a `--patch`, `--minor`, and `--major` bump
  would write — all three outcomes in one aligned table, without a `--dry-run`
  per component. It is read-only: no target file, config, or bump history is
  written. The `v` prefix is carried into every projection, a prerelease or
  build section is dropped exactly as a real bump would drop it, and a file
  listed once per version it contains gets one row per version.
  - Rows whose version differs from the one most entries hold are marked `*`
    and explained under the table, so a file left behind by a partial bump is
    visible at a glance. Only semver precedence counts as a difference, so
    `v1.2.3`, `1.2.3`, and `1.2.3+build.7` are never marked against each other.
  - `--file` / `-f` previews a single target without a config, and
    `--max-file-size` / `-s` applies as it does to a bump.

## [0.2.0] - 2026-08-14

### Added

- Semver prerelease and build metadata are now first-class:
  `1.2.3-rc.1`, `1.2.3+build.7`, and `v2.0.0-beta.1+exp.sha.5114f85` are parsed,
  recorded by `incrmit discover`, and rewritten as whole tokens. A `version`
  pinned in `incrmit.toml` matches the full token, so a prerelease and the
  release it names are never mistaken for each other, even in the same file.
  A version welded into a longer hyphen-joined word keeps only its numbers, so
  release filenames and download URLs still bump as expected
  (`incrmit-1.2.3-linux-amd64.tar.gz` -> `incrmit-1.2.4-linux-amd64.tar.gz`)
  rather than having the filename read as a prerelease and rewritten away.
- `incrmit.toml` records a running prerelease in its own `prerelease` key (and
  build metadata in `build`) beside the numeric `version`. `--pre` writes the
  key, `--release` and any component bump remove it, so the config reads as the
  project's actual state. Because the config now says which suffix belongs to
  the version, a prerelease is tracked correctly even where it sits inside a
  release filename: `--release` turns `app-1.2.3-rc.1.zip` into
  `app-1.2.3.zip`, and a prerelease written into a download URL is found again
  on the next step instead of being stranded at `-rc.1`. Configs that spell the
  whole token in `version` (`version = "1.2.3-rc.1"`) keep working and are
  migrated to the split form on the next write.
- A `--release` / `-r` flag promotes a prerelease to the release it names
  (`1.2.3-rc.1` -> `1.2.3`) without touching the numbers. Using it on a version
  that has no prerelease, or alongside `--pre` or a component flag, is a usage
  error (exit `2`).
- A `--pre <id>` / `-e <id>` flag starts or advances a prerelease:
  `1.2.3` -> `1.2.4-rc.1`, then `1.2.4-rc.1` -> `1.2.4-rc.2`. Naming a component
  alongside it opens a new release line instead (`--minor --pre rc` gives
  `1.3.0-rc.1`).

### Fixed

- A bump no longer mangles a prerelease or build version. The token matcher
  stopped at the numeric core, so `1.2.3-rc.1` bumped to `1.2.4-rc.1` and
  `1.2.3+build.7` to `1.2.4+build.7` — both wrong under semver, and both leaving
  a suffix attached to a version it no longer described. A `--major`, `--minor`,
  or `--patch` bump now drops both sections (`1.2.3-rc.1` -> `1.2.4`), matching
  every other bump tool; use `--release` or `--pre` to work within a prerelease.

## [0.1.15] - 2026-08-03

### Added

- A `--max-file-size` / `-s` flag sets the largest file `incrmit` will read.
  Values are written as a byte count (`1048576`) or with a unit suffix (`512KB`,
  `32MiB`, `2G`), and `0` means no limit.
  - `incrmit discover --max-file-size` adjusts the 32 MiB cap that decides which
    files a scan reads: lower it to keep a scan light on a tree full of large
    generated files, or set `0` to scan everything.
  - `incrmit --max-file-size` puts a cap on the files a bump reads. There is
    still no cap by default, since targets are listed by hand; when one is set,
    a target over the limit is reported (naming the file and the limit) and the
    bump writes nothing at all.

### Security

- `incrmit discover` no longer follows symlinks. Previously a link inside the
  scanned tree pointing at a file elsewhere was read, its matched line shown in
  `--dry-run` output, and — once recorded in the config — its contents copied into
  the tree by the next bump. Scanning a checkout you did not author can no longer
  reach outside the directory you pointed at.
- `incrmit discover` now reads only regular files. A named pipe in the tree used
  to hang the scan indefinitely (a read waits for a writer), and a link to an
  endless device such as `/dev/zero` read without limit until memory ran out.
- A bump target that is not an ordinary file is now reported instead of hanging.
  Naming a pipe in `incrmit.toml` or passing one to `--file` used to leave
  `incrmit` waiting forever with no output. A config entry is rejected up front
  as `config: target <path> is not a regular file`, alongside the existing check
  for a target that is a directory; a `--file` target is reported as
  `reading <path>: not a regular file`.
- `incrmit discover` now skips files larger than 32 MiB, so one very large file
  in a tree can no longer drive the scan's memory use without bound. Version
  strings live in small text files, and files listed in the config by hand are
  unaffected.
- Every published artifact now has a SHA-256 hash. The macOS `.pkg` installers
  previously shipped with none, even though `README.md` documented verifying them;
  their hashes are now published as `checksums-macos.txt` alongside the existing
  `checksums.txt`.
- Release binaries are built with `-trimpath`, so they no longer embed absolute
  paths from the machine that built them and the same source produces the same
  bytes anywhere.
- GitHub Actions in both workflows are pinned to commit SHAs instead of movable
  tags, workflow permissions default to read-only with write granted only to the
  jobs that publish, and `govulncheck` now gates both CI and the release. Steps
  that install a Go tool set `GOPROXY` and `GOSUMDB` explicitly, so the
  checksum verification that makes a pinned version immutable cannot be lost
  to a change in the runner's defaults.

### Fixed

- Documented that `incrmit.toml` is trusted input: a target `path` may be
  absolute or reach outside the config's directory with `../`, so review a config
  before running `incrmit` in a checkout you do not control.
- Documented that a target which is a symlink is replaced by a regular file rather
  than written through, leaving whatever it pointed at untouched.

## [0.1.14] - 2026-07-30

### Added

- Release archives now include a Windows arm64 build
  (`incrmit-X.Y.Z-windows-arm64.zip`), alongside the existing Windows amd64,
  Linux amd64/arm64, and macOS amd64/arm64 downloads.

### Changed

- Building `incrmit` now requires Go 1.26 or later rather than exactly Go
  1.26.4, matching the requirement already documented in `README.md`. Building
  no longer forces a specific patch-level toolchain download.

### Fixed

- Documented two intentional consequences of the atomic write: a read-only
  target is still rewritten when its directory is writable (protection comes
  from directory permissions, not the file mode), and an unwritable directory
  fails before anything changes, leaving no partial write or stray temp file.
- Documented that a bump regenerates `incrmit.toml` from its parsed contents:
  your `[[files]]` entries and `ignore` list are preserved, but hand-written
  comments and custom formatting are not.
- The `incrmit(1)` man page now documents that the highest component wins when
  `--major`, `--minor`, and `--patch` are combined (major > minor > patch),
  matching `README.md`.

## [0.1.13] - 2026-07-27

### Added

- The top-level help overview (`incrmit help` and top-level `-h` / `--help`)
  now opens with an `incrmit` ASCII banner. It is plain ASCII and fits an
  80-column terminal, so it renders the same on Linux, macOS, and Windows.
- New `--no-banner` flag for `incrmit help` and top-level `-h` / `--help` to
  print the overview without the banner. The banner is otherwise always shown,
  including when the output is piped, so the overview stays reproducible.
  Per-command help (for example `incrmit help discover`) never shows it.

### Changed

- RPM install instructions in `README.md` now use `dnf install` instead of
  `rpm -i`.

## [0.1.12] - 2026-07-10

### Added

- New `incrmit undo` command that reverts the most recent bump, restoring the
  previous version token in every file it changed and the versions recorded in
  `incrmit.toml`. Repeated undos walk back through successive bumps. `undo`
  supports `--dry-run`/`-d` to preview the revert (`new -> old`) and
  `--config`/`-c` to locate the config and its state file.
- To make undo possible, a successful (non-`--dry-run`) bump now records a small
  history entry — the files it touched, their old and new versions, and a
  timestamp — in a state file named `.incrmit.state.toml`, kept next to
  `incrmit.toml`. This file is local working state and is not meant to be
  committed; add it to your `.gitignore`. Single-file (`--file`) bumps are not
  recorded.
- `undo` refuses to revert a file that was edited since the bump (its current
  version no longer matches what the bump wrote), so your changes are never
  clobbered. With no history to revert it prints a friendly message and exits
  `0`.

## [0.1.11] - 2026-07-08

### Added

- Discovery can now skip folders and files via an optional top-level `ignore`
  list in `incrmit.toml` (for example `ignore = ["testdata/", "*.lock",
  "docs/**"]`). Patterns are matched against paths relative to the scan root:
  a trailing slash marks a directory to prune, a slash-less pattern matches a
  file or folder name at any depth, and a pattern with a slash matches the whole
  path with `**` spanning any number of segments. These patterns apply on top of
  the built-in ignored directories (`.git`, `node_modules`, `vendor`, build
  outputs). `discover --dry-run` notes the applied ignore rules.

- Configs written by `incrmit` now include a short description of the `ignore`
  option and, when there are no ignore patterns yet, a commented-out example —
  so the feature is discoverable and can be enabled by uncommenting a line. This
  applies both to configs generated by `discover` and to the config rewritten
  after a bump.

### Changed

- The `ignore` list is preserved when `discover` regenerates the config and when
  a bump rewrites it, so hand-authored ignore entries are never dropped.

## [0.1.10] - 2026-07-02

### Added

- Discovery now finds every version occurrence in a file instead of stopping at
  the first. A file that contains several *differing* versions is recorded as one
  `[[files]]` entry per distinct version (identical repeats collapse to a single
  entry), and a bump rewrites every occurrence of each targeted version.
- `discover --dry-run` lists each occurrence with its line number and the text of
  the line for context, rather than a single per-file result.

### Changed

- Bumping groups config entries by file and rewrites all of a file's known
  versions in a single pass (`files.SetKnownVersions`), so overlapping bumps do
  not cascade and entries that share a path no longer clobber each other.
- Config validation allows the same `path` in more than one entry when each pins
  a distinct, non-empty version; exact `(path, version)` duplicates and ambiguous
  version-less repeats are still rejected.

## [0.1.9] - 2026-06-30

### Added

- The top-level help (`incrmit help` and top-level `-h` / `--help`) now lists
  the available flags, not just the commands: the bump and discover flag blocks
  are shown inline so they are discoverable without drilling into each command.

### Changed

- Each command's flag text is factored into shared constants in
  `internal/cli/help.go` and reused by both the per-command help and the
  overview, so the flag listings stay in sync with no duplicated strings.

## [0.1.8] - 2026-06-29

### Added

- Discovery now ignores IPv4 addresses: a four-octet token such as
  `192.168.1.1` or `10.0.0.255` is never read as a `MAJOR.MINOR.PATCH` version
  (and no three-component slice is pulled out of it), since a version has
  exactly three components. A real version on the same line as an address is
  still detected.

## [0.1.7] - 2026-06-29

### Added

- macOS installer packages (`.pkg`) for `amd64` and `arm64`, built with
  `pkgbuild` via `make pkg` and `scripts/build-pkg.sh`. The package installs
  `/usr/local/bin/incrmit` and `/usr/local/share/man/man1/incrmit.1`.
- A `release-macos` job in the release workflow builds and uploads the `.pkg`
  installers (on a macOS runner) alongside the existing release artifacts.
- Support for an optional leading `v`/`V` prefix on version tokens (e.g.
  `v1.2.3`). Discovery detects and records the prefix in `incrmit.toml`, and an
  in-place bump preserves it (`v1.2.3` → `v1.2.4`; a bare `1.2.3` stays bare).
  A prefix is only recognized at a word boundary, so look-alikes such as
  `rev1.2.3` and `dev1.2.3` are not treated as versions.

## [0.1.5] - 2026-06-18

### Added

- Debian (`.deb`) packages for Linux `amd64` and `arm64`, built with
  [nFPM](https://nfpm.goreleaser.com/) via `make deb` and `packaging/nfpm.yaml`.
- RPM (`.rpm`) packages for Linux `x86_64` and `aarch64`, built with the same
  nFPM config via `make rpm`.
- `incrmit(1)` man page (`doc/man/incrmit.1`), installed under
  `/usr/share/man/man1/` in both Linux package formats.
- `make deb` and `make rpm` targets; `make release` now also produces Linux
  packages and includes them in `dist/checksums.txt`.

### Changed

- Release workflow uploads `.deb` and `.rpm` artifacts alongside existing
  archives.
- README and development docs updated with Debian and RPM install and build
  instructions.

## [0.1.4] - 2026-06-18

### Added

- `help` subcommand (`incrmit help [command]`) with per-command help for `bump`,
  `discover`, `version`, and `help`.
- Centralized help text so `-h` / `--help` and `incrmit help` stay in sync across
  all commands.
- GitHub Actions release workflow triggered by pushing a `v*` tag: runs CI
  gates, builds cross-compiled archives, and publishes a GitHub Release with
  notes extracted from this changelog.
- `make dist-archives` and `make release` targets that package per-platform
  `.tar.gz` / `.zip` archives and a `checksums.txt` with SHA-256 hashes.
- `scripts/changelog-notes.sh` to extract the matching section from
  `CHANGELOG.md` for release notes.

### Changed

- Explicit `-h` / `--help` on `bump` and `discover` now prints help to stdout;
  usage errors still print help to stderr.
- Unknown subcommands are rejected with a clear error instead of being treated as
  bump flags.
- README and development docs updated for the help commands and tag-to-release
  flow.

## [0.1.3] - 2026-06-17

First public release.

### Added

- `bump` (default command) that locates a `MAJOR.MINOR.PATCH` version in each
  configured file and increments the major, minor, or patch component
  (`--major`/`-M`, `--minor`/`-m`, `--patch`/`-p`; patch is the default).
- TOML configuration (`incrmit.toml`) listing the target files to keep in sync,
  with an optional per-entry `version` that pins the exact token to bump.
- `--file`/`-f` to bump a single file without a config.
- `--dry-run`/`-d` to preview `old -> new` changes without writing anything.
- `discover` command that scans a directory tree and generates `incrmit.toml`
  from the first version token found in each text file. Binary files, common
  noise directories (`.git`, `node_modules`, `vendor`, build outputs), and the
  config file itself are skipped.
- `version` subcommand and `--version`/`-v` flag that print the tool's own
  version.
- Config self-maintenance: after a successful bump, each entry's `version` in
  `incrmit.toml` is updated to the new value so repeated runs stay in sync.
- Atomic, in-place writes that change only the version token and preserve the
  surrounding file contents and mode.
- Predictable exit codes for scripting and CI (success, error, usage, and a
  dedicated code for "no version found").
- Cross-compiled release binaries for Linux, macOS, and Windows
  (`make dist`), and version stamping via `-ldflags` (`make build`).

[0.1.10]: https://github.com/sasmaq/incrmit/releases/tag/v0.1.10
[0.1.9]: https://github.com/sasmaq/incrmit/releases/tag/v0.1.9
[0.1.8]: https://github.com/sasmaq/incrmit/releases/tag/v0.1.8
[0.1.7]: https://github.com/sasmaq/incrmit/releases/tag/v0.1.7
[0.1.5]: https://github.com/sasmaq/incrmit/releases/tag/v0.1.5
[0.1.4]: https://github.com/sasmaq/incrmit/releases/tag/v0.1.4
[0.1.3]: https://github.com/sasmaq/incrmit/releases/tag/v0.1.3
