# Notes for agents

- Goal and status: README.md. Specs, one per radio: docs/spec/ (update them with the code; TestSpecTables checks their tables). How each fact was found: docs/ARCHIVE.md (1225 family), docs/MODELS.md (other 1225 models), docs/gm300/ (GM300 family). Next steps: docs/ROADMAP.md. RSS screens to duplicate: docs/RSS-UI.md. Radio link notes: docs/PROTOCOL.md (1225), docs/gm300/PROTOCOL.md (never tried on a radio).
- Go standard library only. Run `make check` before pushing, and `make check-saves` when archives/ holds the RSS saves: `make check` skips those comparisons.
- Never commit Motorola's files (RSS, its DLL/EXE/HLP, VM images) or a radio's
  archive: they carry serial numbers. Tests that need real archives read them
  from `MRSS_ARCHIVES` (and the other `MRSS_*` variables in the docs),
  through internal/testenv: a relative path is taken from the repo root, and
  a missing or empty folder, or one with nothing to compare, fails the test.
- Codeplugs people attach to issues are treated the same: into archives/,
  never git, and no serials or channels quoted in replies, commits or docs.
- Never write to a radio without first reading it and saving that read as an
  archive RSS can open. A bad codeplug write can leave the radio needing RSS
  to recover.
- Releases: push a `v*` tag; .github/workflows/release.yml builds Windows, macOS and Linux binaries and publishes them. No CI on ordinary pushes.
