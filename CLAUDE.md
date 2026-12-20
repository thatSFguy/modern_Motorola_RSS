# Notes for agents

- Goal and status: README.md. Formats found so far: docs/ARCHIVE.md (1225 family), docs/MODELS.md (other 1225 models), docs/gm300/ (GM300 family). Next steps: docs/ROADMAP.md. RSS screens to duplicate: docs/RSS-UI.md. Radio link notes (unconfirmed): docs/PROTOCOL.md.
- Go standard library only. Run `make check` before pushing.
- Never commit Motorola's files (RSS, its DLL/EXE/HLP, VM images) or a radio's
  archive: they carry serial numbers. Tests that need real archives read them
  from `MRSS_ARCHIVES` (and the other `MRSS_*` variables in the docs). Give
  them absolute paths: `go test` runs in each package's folder, so a
  relative path finds nothing and the test passes having compared 0 files.
- Never write to a radio without first reading it and saving that read as an
  archive RSS can open. A bad codeplug write can leave the radio needing RSS
  to recover.
- Releases: push a `v*` tag; .github/workflows/release.yml builds Windows, macOS and Linux binaries and publishes them. No CI on ordinary pushes.
