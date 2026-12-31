# Contributing

Questions and bug reports go in the [issues](https://github.com/Atrabilis/dnp3-agent/issues). For a bug, include the
output of `dnp3-agent --version`, the configuration without addresses or names that should stay private, and the output of
`DNP3_DEBUG=1 dnp3-agent --mode check`.

Pull requests are accepted. Before opening one:

- run the [tests](#testing); a change of behavior comes with a test;
- update the [documentation](README.md#documentation) if the change alters how the agent is configured or used; a test
  fails if a key is missing from [`docs/configuration.md`](docs/configuration.md);
- describe it in [CHANGELOG.md](CHANGELOG.md).

Changes to how events are stored, retried or counted belong in [relay-events](https://github.com/Atrabilis/relay-events).

## Building

With the Go version of [`go.mod`](go.mod) or later:

```bash
go build -o dnp3-agent ./cmd/dnp3-agent
```

A binary built this way reports `dev+<commit>` as its version. Releases follow [Semantic Versioning](https://semver.org/):
pushing a tag `vX.Y.Z` runs the [release workflow](.github/workflows/release.yml), which tests, builds and publishes the
binaries.

## Testing

```bash
go vet ./...
go test -race ./...
```

The tests in `dnp3/` cover the frames and objects. Those in `master/` run sessions against a simulated outstation, with
lost connections, storage failures and wrong addresses. The test of `storage/postgres_shadow` is skipped unless
`DNP3_AGENT_E2E_PG` points to a PostgreSQL server:

```bash
docker run -d --rm --name dnp3-e2e-pg -e POSTGRES_PASSWORD=e2e -p 127.0.0.1:55434:5432 postgres:17.9
DNP3_AGENT_E2E_PG=postgres://postgres:e2e@127.0.0.1:55434/postgres go test ./storage/...
docker stop dnp3-e2e-pg
```
