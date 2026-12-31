# Changelog

## v0.4.1 (2026-12-31)

### Fixed

- Events that the outstation lost while the agent was disconnected are recorded as a `gap`. Before, an overflow reported at the start of a session was only logged.
- An overflow is one `gap`, however long the outstation keeps the indication set. Before, every poll added a row.

## v0.4.0 (2026-12-31)

### Changed

- `check` and `check-events` accept a configuration without the `output` section: they only read the device. `listen` and `--check-config` still require it.
- README rewritten after the [Standard Readme](https://github.com/RichardLitt/standard-readme) specification. The reference moved to `docs/configuration.md`, `docs/storage.md` and `docs/dnp3.md`, and building and testing to `CONTRIBUTING.md`. A test fails when a key of the configuration is not documented.

### Fixed

- Docs: the README said that a buffer overflow is recorded as a gap except in the very first session. It is not recorded at the start of any session, only logged.

## v0.3.0 (2026-12-31)

### Changed

- Options are written in lowercase with dashes, as GNU programs do: `--config` (was `configPath`), `--env-file` (`envPath`), `--check-config` (`checkConfig`) and `--metrics-file` (`metricsFile`). The old names still work and print a notice.

## v0.2.0 (2026-12-23)

### Security

- Build toolchain: `toolchain go1.27.5` in `go.mod`. Releases were built with the `go` line (Go 1.25.0) and carried
  its standard-library vulnerabilities (crypto/tls, crypto/x509, encoding/asn1, encoding/xml and others, reported by
  govulncheck). The `go` line stays as the minimum.

### Added

- CI: `security` workflow on every push and pull request with pinned scanners: gitleaks (new commits), Semgrep
  `p/default`, Trivy (dependencies, misconfigurations, licenses) and govulncheck. Any finding fails the check, except
  vulnerabilities without a fixed version (only reported) and permissive licenses (only restricted or forbidden ones
  fail).

### Changed

- `-version` prints `dnp3-agent <version>`, the commit and the Go toolchain (it printed the bare version). The
  version comes from the build label (`-X main.version`, the release tag) and the commit Go stores in the binary; a
  plain build reports `dev+<commit>`. The listener logs the same version.
- Release assets: one `SHA256SUMS` for both binaries and an SPDX SBOM (`sbom.spdx.json`), besides the one `.sha256`
  per binary that deployments use. Binaries are built with the tag as their version, and the release fails if
  `-version` does not report it. The tag input of a manual run goes through `env:` (it was expanded inside `run:`).
- Workflows reference actions by commit SHA instead of mutable tags, and run with read-only permissions unless they
  publish.

## v0.1.1 (2026-11-25)

- The outstation's restart (IIN1.7) and need-time (IIN1.4) indications are logged once per session instead of on
  every poll (they stay set until a master clears them, which this agent does not do).

## v0.1.0 (2026-11-25)

- First version: pure Go DNP3 master over TCP (link, transport and application layers).
- Events: binary and double-bit inputs with the outstation's time, recorded through relay-events (`listen` mode):
  confirmation only after storing, gaps on event buffer overflow, unsynchronized-time marking.
- Telemetry: analog inputs and counters (running and frozen); optional `postgres_shadow` output with a class 0
  snapshot every `telemetry_interval`, with names and scale factors per point in the config. Analog and counter
  events are confirmed and dropped.
- Read-only `check` and `check-events` modes.
