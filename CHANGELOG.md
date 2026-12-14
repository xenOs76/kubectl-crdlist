<!-- markdownlint-disable MD024 -->

# Changelog

All notable changes to `kubectl-crdlist` will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.0] - 2026-12-14

### Added

- **CLI Version Flag**: Added `--version` flag wired to `internal/cmd.Version` via GoReleaser ldflags.
- **Release Packaging & Attestation**: Added Alpine `apk` packages in `.goreleaser.yaml` and GitHub SLSA Build Provenance attestation (`actions/attest-build-provenance`) in `.github/workflows/release.yml` for `.deb`, `.rpm`, `.apk`, and `*_checksums.txt`.
- **CI Linting Workflow**: Added `.github/workflows/lint.yml` running `golangci-lint` `v2.15` on `main` and pull requests.
- **Documentation**: Added root `AGENTS.md` and updated `README.md` with signed `repo.os76.xyz` APT, DNF, and APK installation instructions.

### Changed

- **Go Toolchain & CI**: Upgraded Go to `1.27.5` in `go.mod` and updated GitHub Actions workflows to Go `1.27` and `actions/checkout@v6`.
- **Dependencies**: Upgraded all direct dependencies (`bubbletea/v2` `v2.3.0`, `lipgloss/v2` `v2.1.1`, `chroma/v2` `v2.27.0`, `testify` `v1.12.1`, `k8s.io/*` `v0.37.4`) plus `golang.org/x/net` (`v0.65.0`) and `golang.org/x/text` (`v0.45.0`), resolving all `govulncheck` CVEs.
- **Release Targets**: Excluded `darwin/amd64` builds in `.goreleaser.yaml` (macOS builds target `arm64`).
- **Linting**: Enabled `revive` `exported` checks, configured `unhandled-error` allowlist, and refined vendor exclusions in `.golangci.yml` (`0 issues`).
- **Test Coverage**: Refactored `main` and `internal/cmd` for testability and expanded the unit test suite across `main`, `internal/cmd`, `internal/k8s`, and `internal/ui` (`95.7%` statement coverage).

### Fixed

- **Release Version Injection**: Fixed GoReleaser `ldflags` package path to `github.com/xenos76/kubectl-crdlist/internal/cmd.Version`.
- **Editor Path Quoting**: Passed the temporary manifest path as a positional shell argument (`"$1"`) in `editorCommand` to avoid shell expansion of special characters in `TMPDIR`.
- **Viewport & UTF-8 Filter Safety**: Clamped visible rows to at least `1` on small/uninitialized terminals and switched filter input/backspace handling to rune-safe operations.

## [0.3.0] - 2026-05-30

### Added

- **YAML Edit**: Added resource editing functionality — press `e` in the YAML view to edit the selected Kubernetes custom resource in `KUBE_EDITOR` / `EDITOR` and apply changes via the Kubernetes API.

### Changed

- **Go Toolchain & Dependencies**: Updated Go version to `1.26` and bumped Kubernetes and related project dependencies.

### Fixed

- **Nil Session Guard**: Guarded `CompleteResourceEdit` against a nil `EditSession`.

## [0.2.0] - 2026-05-06

### Changed

- **Architecture**: Moved packages under `internal/`.

### Fixed

- **Context Propagation**: Fixed missing context propagation for listing functions.
- **Filter Persistence & Tests**: Fixed filter persistence per view in the TUI, explicitly discarded `Fprintf` return values, and added missing tests on namespaced resources.

## [0.1.2] - 2026-04-27

### Fixed

- **Cluster-Scoped CRDs**: Fixed namespace toggle inclusion conditions and error handling for non-namespaced CRDs.

## [0.1.1] - 2026-04-26

### Changed

- **Unit Tests**: Refactored and expanded the unit test suite.
- **SBOM & Security**: Added Syft SBOM generation to GoReleaser and Trivy scans to `codeChecks` workflow.

### Fixed

- **CI Permissions**: Fixed permissions in the `codeChecks` GitHub Actions workflow.

## [0.1.0] - 2026-04-10

### Added

- Initial import of `kubectl-crdlist` TUI plugin with BubbleTea v2 / LipGloss v2, Catppuccin Mocha YAML syntax highlighting via Chroma, GoReleaser packaging (`deb`, `rpm`, Homebrew cask, NUR Nix package, Krew manifest), and read-only CRD/resource/YAML browsing.

[Unreleased]: https://github.com/xenOs76/kubectl-crdlist/compare/0.4.0...HEAD
[0.4.0]: https://github.com/xenOs76/kubectl-crdlist/compare/0.3.0...0.4.0
[0.3.0]: https://github.com/xenOs76/kubectl-crdlist/compare/0.2.0...0.3.0
[0.2.0]: https://github.com/xenOs76/kubectl-crdlist/compare/0.1.2...0.2.0
[0.1.2]: https://github.com/xenOs76/kubectl-crdlist/compare/0.1.1...0.1.2
[0.1.1]: https://github.com/xenOs76/kubectl-crdlist/compare/0.1.0...0.1.1
[0.1.0]: https://github.com/xenOs76/kubectl-crdlist/releases/tag/0.1.0
