# Fork notes

This repository is a fork of [restic/rest-server](https://github.com/restic/rest-server)
maintained by `gwg605`.

## Versioning

Fork releases use SemVer build metadata on top of the upstream base version:

```
<upstream-base>+gwg605.<fork-revision>
```

The fork revision is incremented for each release. `0.15.0+gwg605.0` was the
versioning baseline; `0.15.0+gwg605.1` is the first fork release (JSON/YAML
configuration files and per-repository append-only policies).

- `VERSION` contains the full release version (for example `0.15.0+gwg605.0`).
- `cmd/rest-server/main.go` contains the release version while tagged, and
  `<version>-dev` between releases.
- The upstream base is the part before `+`. It must match the upstream tag the
  fork is based on.
- Release tags are named `v<version>` (for example `v0.15.0+gwg605.0`) and are
  never reused for upstream tags.
- `rest-server --version` and the startup log line print both the full fork
  version and the upstream base, plus the Git commit. Local builds from a dirty
  working tree show a `-dirty` commit suffix.

## Updating the upstream base

1. Fetch upstream tags: `git fetch upstream --tags` (set `upstream` to
   `https://github.com/restic/rest-server.git` if it is not configured).
2. Rebase or merge fork branches onto the new upstream tag.
3. Update `VERSION` to `<new-upstream-base>+gwg605.<next-revision>` and update
   the version string in `cmd/rest-server/main.go`.
4. Run the tests and create the next fork release tag.

## Release process

The fork follows the upstream release process (`Release.md`) with two
deliberate differences: Docker images and GPG signing are not published, and
`CHANGELOG.md` is not regenerated from upstream changelog fragments. Release
notes are provided in the GitHub release.

Prerequisites: Go 1.26 or newer, `goreleaser`, and a GitHub token with access
to `gwg605/restic-rest-server` (for example via `GITHUB_TOKEN` or `gh auth`).

1. Set the version (bash: `export VERSION=0.15.0+gwg605.1`, PowerShell:
   `$env:VERSION = "0.15.0+gwg605.1"`).
2. Update `VERSION` and the `var version` line in `cmd/rest-server/main.go`,
   then commit:

   ```sh
   echo "${VERSION}" > VERSION
   sed -i "s/var version = \"[^\"]*\"/var version = \"${VERSION}\"/" cmd/rest-server/main.go
   git commit -m "Update VERSION files for ${VERSION}" VERSION cmd/rest-server/main.go
   ```

3. Check the build in snapshot mode:

   ```sh
   goreleaser release --snapshot --clean
   ```

4. Create and push the annotated tag (use `-s` only if a GPG key is
   configured):

   ```sh
   git tag -a -m "v${VERSION}" "v${VERSION}"
   git push origin "v${VERSION}"
   ```

5. Build and publish the GitHub release. Write the release notes to a file
   first (this also works in PowerShell, where process substitution is not
   available):

   ```sh
   goreleaser release --clean --release-notes release-notes.md
   ```

6. Bump `cmd/rest-server/main.go` back to `${VERSION}-dev` and commit:

   ```sh
   sed -i "s/var version = \"[^\"]*\"/var version = \"${VERSION}-dev\"/" cmd/rest-server/main.go
   git commit -m "Update version for development" cmd/rest-server/main.go
   ```

The GoReleaser configuration builds the upstream architecture matrix, Windows
ZIP archives, source archive and `SHA256SUMS`. Docker images and checksum
signing are intentionally disabled.

## Local builds

Use the regular Go command for development builds; the version comes from
`cmd/rest-server/main.go` (`-dev`) and the commit is read from the Go VCS build
information:

```sh
go build -o rest-server.exe ./cmd/rest-server
./rest-server.exe --version
```

`go run build.go` is kept for upstream CI compatibility. It builds with the
version from `VERSION` and the commit from the Go VCS build information.
