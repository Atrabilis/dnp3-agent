# Configuration

Reference of the YAML file given with `--config`. There is an example in the [README](../README.md#usage) and a longer one
in [`configs/example.yml`](../configs/example.yml).

In the tables, **Values** lists everything a key accepts. A key without a default, and not marked as required, can be left
out. A key that the agent does not know is an error, so a misspelled one is noticed at the start.

- [Top level](#top-level)
- [`devices`](#devices)
- [Point names](#point-names)
- [`output`](#output)

## Top level

| Key | Values | Default | Meaning |
|---|---|---|---|
| `plant` | text | | Site the data belongs to. Required |
| `devices` | list | | Outstations. At least one. See [`devices`](#devices) |
| `output` | block | | Where to store. Required to listen; not used by `check` and `check-events`. See [`output`](#output) |

## `devices`

| Key | Values | Default | Meaning |
|---|---|---|---|
| `name` | text, not repeated | | Name stored with the data, and used with `--device`. Required |
| `host` | IP address or host name | | Address of the device. Required |
| `port` | 1 to 65535 | `20000` | TCP port |
| `outstation` | 0 to 65519 | `0` | DNP3 address of the device |
| `master` | 0 to 65519 | `0` | DNP3 address of the agent. Use the one the device has for its master. It must differ from `outstation` |
| `timeout` | duration | `5s` | Time to wait for a connection or a reply |
| `poll_interval` | duration | `2s` | How often events are read |
| `integrity_interval` | duration | `1h` | How often the state of the inputs is stored in the events table. `0s`: only when a session starts |
| `telemetry_interval` | duration | `60s` | How often a snapshot is stored in `postgres_shadow`. `0s`: only along with the state above |
| `heartbeat` | duration | `30s` | How often a session reports that it is alive. A session silent for 3 heartbeats plus 2 timeouts is restarted |
| `binary_inputs`, `double_inputs`, `counters` | map of index to text | | See [Point names](#point-names) |
| `analog_inputs` | map of index to block | | See [Point names](#point-names) |

A duration is a number with a unit: `500ms`, `5s`, `10m`, `1h`. In `timeout`, `poll_interval` and `heartbeat`, `0s` means
the default. The telemetry interval is rounded up to the next poll.

## Point names

Points are identified by their index in the device. A name makes the stored data readable, and does not select what is
read: points without one are stored too.

```yaml
binary_inputs:
  0: Closed
double_inputs:
  0: Position
analog_inputs:
  0: {name: Ia, scale: 0.01}
counters:
  6: Operations
```

| Key | Name of the points not listed |
|---|---|
| `binary_inputs` | `BI<index>` |
| `double_inputs` | `DBI<index>` |
| `analog_inputs` | `AI<index>` |
| `counters` | `C<index>` |

Each analog input:

| Key | Values | Default | Meaning |
|---|---|---|---|
| `name` | text | `AI<index>` | Name of the point |
| `scale` | number other than 0 | `1` | Factor applied to the number the device sends |

Two points of the same kind with the same name overwrite each other in the snapshots.

## `output`

| Key | Values | Default | Meaning |
|---|---|---|---|
| `postgres_events` | block | | Table of [events](storage.md#postgres_events). Required to listen |
| `postgres_shadow` | block | | Table of [snapshots](storage.md#postgres_shadow). Without it, only events are stored |

All the keys of each block are required:

| Key | Values | Meaning |
|---|---|---|
| `host_env`, `port_env`, `user_env`, `password_env`, `database_env` | name of a variable | Names of the environment variables with the connection values, so no secret is written in this file |
| `schema`, `table` | lowercase letters, digits and `_` | Table to write. The two outputs need different tables |
