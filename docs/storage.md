# Storage

What the agent writes. The keys that configure the outputs are in [Configuration](configuration.md#output). The agent does
not create tables.

- [`postgres_events`](#postgres_events)
- [`postgres_shadow`](#postgres_shadow)
- [When the database fails](#when-the-database-fails)
- [Metrics](#metrics)

## `postgres_events`

One row per change of a binary or double-bit input. The table and its indexes are in
[`events.sql`](https://github.com/Atrabilis/relay-events/blob/main/sql/events.sql) of relay-events, the library that
stores them, which also serves other protocols.

| Column | Value |
|---|---|
| `plant`, `device_name` | From the configuration |
| `source` | `dnp3:<outstation>` |
| `kind` | `value`: a point. `session`: the agent connected. `gap`: the device says it [lost events](#when-the-database-fails) |
| `ref` | Name of the point |
| `reasons` | `{event}`: a change. `{static}`: the state of the point, read when a session starts and every `integrity_interval` |
| `device_ts` | Time of the change, by the clock of the device. `NULL` in `static` rows |
| `time_quality` | `0`, or `32` if the clock of the device was not synchronized |
| `quality` | DNP3 flags, in hexadecimal. `01` is a normal value |
| `value` | JSON with the value in `stVal` |
| `received_at` | When the agent received it |
| `epoch`, `seq_num` | Used by the library |

`entry_id`, `report_ts` and `conf_rev` are for other protocols and stay empty.

`stVal` is `true` or `false` for binary inputs, and a number for double-bit inputs: `0` intermediate, `1` off, `2` on, `3`
indeterminate.

The changes of a device, most recent first:

```sql
SELECT device_ts, ref, value->>'stVal' AS value, time_quality
FROM edge.example_relay_events
WHERE plant = 'example_plant' AND device_name = 'recloser' AND kind = 'value' AND 'event' = ANY (reasons)
ORDER BY device_ts DESC
LIMIT 20;
```

**Repeated events.** An event with the same point, device time and value as a stored one is skipped. Events without a time
cannot be told apart, so they are all stored.

## `postgres_shadow`

One row per snapshot, with the current value of every point. The table is in
[`sql/postgres_shadow.sql`](../sql/postgres_shadow.sql).

| Column | Value |
|---|---|
| `plant`, `device_name` | From the configuration |
| `ts` | When the snapshot was read |
| `slave_name`, `series_key` | Always `telemetry` |
| `payload` | The values, by kind and name |

```json
{
  "BI": {"Closed": true, "Trip": false},
  "DBI": {},
  "AI": {"Ia": 12.5},
  "Counter": {"Operations": 41},
  "FrozenCounter": {},
  "flags": {"AI/Ia": "03"},
  "iin": "0010",
  "iin_flags": ["need_time"]
}
```

- `AI` values already have their `scale`.
- `flags` lists only the points whose DNP3 flags are not `01`, the normal value.
- `iin` are the internal indications of the device, and `iin_flags` their names.

```sql
SELECT ts, (payload #>> '{AI,Ia}')::double precision AS ia
FROM edge.example_dnp3_shadow
WHERE plant = 'example_plant' AND device_name = 'recloser' AND slave_name = 'telemetry'
ORDER BY ts DESC
LIMIT 10;
```

## When the database fails

| When | Events | Snapshots |
|---|---|---|
| At the start | The agent exits with status 1. The device keeps the events | Not taken |
| While listening | Not confirmed, so the device keeps them. The agent closes the session and tries again, waiting from 5 seconds to 5 minutes | Lost, with a message in the log |

The device keeps events only while they fit in its buffer. When it says that the buffer overflowed, the agent stores a
`gap` row, except at the start of a session: **events lost while the agent was disconnected are only reported in the
log** (`overflow flag while history is unknown`), because a device that nobody was reading also sends that flag.

## Metrics

With `--metrics-file`, the agent writes a file for the
[textfile collector](https://github.com/prometheus/node_exporter#textfile-collector) of node_exporter. The metrics start
with `relay_events_` and have the labels `device` and `source`:

| Metric | Meaning |
|---|---|
| `up` | 1 while a session works |
| `last_heartbeat_timestamp_seconds` | Last sign of life of the session |
| `last_report_timestamp_seconds` | Last time points were stored in the events table |
| `sessions_total`, `reports_total` | Sessions started and messages stored since the agent started |
| `gaps_total` | `gap` rows stored |
| `unsynced_timestamps_total` | Points whose time came from a clock that was not synchronized |
| `last_exit_status` | Result of the last session; 0 is normal |

`channel_busy`, `bad_lines_total` and `reports_without_entry_id` are for other protocols. If the agent stops abruptly, the
file keeps its last values, `up` included: alert on the age of `last_heartbeat_timestamp_seconds`.
