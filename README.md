# dnp3-agent

Records the events and measurements of DNP3 outstations, such as reclosers and protection relays, in PostgreSQL.

The agent is a DNP3 master over TCP. It stays connected to one outstation, collects the changes of its binary inputs
(pickups, trips, breaker position) with the time of the device, and can store periodic snapshots of every point. It can
also read a device once and print what it has, without a database.

- **No lost events:** the outstation keeps each event until it is stored, so a database outage or a restart loses nothing
  that fits in its buffer.
- **No duplicates:** an event that is sent again is stored once.
- **Read-only:** it sends reads, confirmations and link status answers. It never operates a point, sets the clock or
  clears a flag of the device.

## Table of Contents

- [Install](#install)
- [Usage](#usage)
- [Documentation](#documentation)
- [Maintainers](#maintainers)
- [Contributing](#contributing)
- [License](#license)

## Install

Download the Linux binary (`amd64` or `arm64`) of the [latest release](https://github.com/Atrabilis/dnp3-agent/releases/latest)
and check it:

```bash
arch=amd64   # or arm64, e.g. Raspberry Pi
base=https://github.com/Atrabilis/dnp3-agent/releases/latest/download
curl -fL --remote-name-all "$base/dnp3-agent-linux-$arch" "$base/SHA256SUMS"
sha256sum --check --ignore-missing SHA256SUMS
sudo install -m 0755 "dnp3-agent-linux-$arch" /usr/local/bin/dnp3-agent
dnp3-agent --version
```

To build it from source, see [CONTRIBUTING.md](CONTRIBUTING.md#building).

### Dependencies

None to read a device and print its values. To record events, a PostgreSQL server.

## Usage

### Read a device

No database is needed. Describe the outstation in `config.yml`; the addresses and the names of the points come from its
configuration or manual:

```yaml
plant: example_plant

devices:
  - name: recloser
    host: 192.0.2.10
    port: 20000
    outstation: 3               # address of the device
    master: 1                   # address of this agent, as configured in the device
    binary_inputs:              # names by index; the others are called BI0, BI1...
      0: Closed
      1: Trip
    analog_inputs:
      0: {name: Ia, scale: 0.01}
```

`--mode check` prints the current value of every point, one JSON object per line:

```bash
dnp3-agent --config config.yml --device recloser --mode check
```

```text
{"event":false,"flags":"01","group":1,"index":0,"ref":"Closed","type":"point","value":true,"variation":2}
{"event":false,"flags":"01","group":1,"index":1,"ref":"Trip","type":"point","value":false,"variation":2}
{"event":false,"flags":"01","frozen":false,"group":30,"index":0,"kind":"AI","raw":1250,"ref":"Ia","type":"measure","value":12.5,"variation":1}
{"confirm_requested":false,"iin":"0002","iin_flags":["class1_events"],"more_fragments_pending":false,"note":"nothing was confirmed or written","points":3,"skipped_objects":0,"type":"summary"}
```

`--mode check-events` prints the events that the device has not delivered yet, and leaves them there.

### Record events

**1. Create the tables** in PostgreSQL. The agent does not create them. The events table comes from the
[relay-events](https://github.com/Atrabilis/relay-events) library; the other one is optional, for the snapshots:

```bash
curl -fLO https://raw.githubusercontent.com/Atrabilis/relay-events/main/sql/events.sql
curl -fLO https://raw.githubusercontent.com/Atrabilis/dnp3-agent/main/sql/postgres_shadow.sql
psql -h 127.0.0.1 -U postgres -d postgres -f events.sql -f postgres_shadow.sql
```

**2. Add the output** to `config.yml`:

```yaml
output:
  postgres_events:              # names of environment variables, not values
    host_env: PG_HOST
    port_env: PG_PORT
    user_env: PG_USER
    password_env: PG_PASSWORD
    database_env: PG_DB
    schema: edge
    table: example_relay_events
  postgres_shadow:              # optional: a snapshot of every point each minute
    host_env: PG_HOST
    port_env: PG_PORT
    user_env: PG_USER
    password_env: PG_PASSWORD
    database_env: PG_DB
    schema: edge
    table: example_dnp3_shadow
```

**3. Put the connection values** in `dnp3-agent.env`:

```bash
PG_HOST=127.0.0.1
PG_PORT=5432
PG_USER=postgres
PG_PASSWORD=change-me
PG_DB=postgres
```

**4. Check the configuration and listen:**

```bash
dnp3-agent --config config.yml --check-config
dnp3-agent --config config.yml --device recloser --env-file dnp3-agent.env
```

The agent runs until it is stopped. Recorded events look like this:

```text
         device_ts          |  ref   | reasons  | value
----------------------------+--------+----------+-------
 2026-12-31 21:04:33.091+00 | Trip   | {event}  | true
 2026-12-31 21:05:03.091+00 | Trip   | {event}  | false
```

### Run it as a service

One process listens to one device. With this systemd template, `systemctl enable --now dnp3-agent@recloser` starts the
one called `recloser`:

```ini
# /etc/systemd/system/dnp3-agent@.service
[Unit]
Description=DNP3 events of %i
Wants=network-online.target
After=network-online.target

[Service]
ExecStart=/usr/local/bin/dnp3-agent --config /etc/dnp3-agent/config.yml --device %i --env-file /etc/dnp3-agent/dnp3-agent.env
Restart=always
RestartSec=30

[Install]
WantedBy=multi-user.target
```

**Only one master should collect the events of an outstation address.** Events that another master confirms are not sent
to the agent, and the other way around. Many devices accept several masters, each with its own address and buffer.

### CLI

| Option | Values | Default | Meaning |
|---|---|---|---|
| `--config` | path | | Configuration file. Required |
| `--device` | `name` of a device | | Device to use. Required, except with `--check-config` and `--version` |
| `--mode` | `listen`, `check`, `check-events` | `listen` | `listen` records events until it is stopped. `check` prints the current values and `check-events` the pending events; both read once and store nothing |
| `--env-file` | path | `/etc/dnp3-agent/dnp3-agent.env` | File with the environment variables, for `listen`. If it does not exist, the variables must already be set |
| `--metrics-file` | path | | File to write [metrics](docs/storage.md#metrics) for Prometheus, for `listen` |
| `--check-config` | | | Validate the configuration, output included, and exit: status 0 if it is valid, 1 otherwise. Does not use the network |
| `--version` | | | Print the version, the commit and the Go toolchain |

The names used until v0.2.0 (`-configPath`, `-envPath`, `-checkConfig` and `-metricsFile`) still work and print a notice.

**Exit status:** 0 when `listen` is stopped with SIGTERM or SIGINT. 1 when the configuration cannot be used, the database
cannot be reached at the start, or the device [does not match the configuration](docs/dnp3.md#when-something-fails). 2
when `check` or `check-events` cannot read the device. Other failures are retried without exiting.

## Documentation

| Document | Content |
|---|---|
| [Configuration](docs/configuration.md) | Every key of the YAML file, with its values and default |
| [Storage](docs/storage.md) | The two tables, how values are represented, and metrics |
| [DNP3 behavior](docs/dnp3.md) | What a session does, supported objects, failures and how to connect a new device |
| [Changelog](CHANGELOG.md) | Changes of each version |

## Maintainers

[@Atrabilis](https://github.com/Atrabilis)

## Contributing

Questions and bug reports go in the [issues](https://github.com/Atrabilis/dnp3-agent/issues). Pull requests are
accepted; [CONTRIBUTING.md](CONTRIBUTING.md) explains how to build and test.

## License

[MIT](LICENSE) © Angel Andrade
