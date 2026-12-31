# DNP3 behavior

- [What a session does](#what-a-session-does)
- [Time of the events](#time-of-the-events)
- [When something fails](#when-something-fails)
- [Connecting a new device](#connecting-a-new-device)
- [Supported objects](#supported-objects)

## What a session does

1. Connects and reads the events of classes 1, 2 and 3 that the device kept while nobody read them.
2. Reads class 0, the current value of every point, and stores the state of the inputs.
3. Every `poll_interval`, reads the events again. It also accepts the messages the device sends by itself (unsolicited
   responses), but does not enable them.
4. Every `integrity_interval` and `telemetry_interval`, reads class 0 again.

**Each message is confirmed only after it is stored.** Until then the device keeps its events and sends them again.

Changes of analog inputs and counters are confirmed and dropped, so they do not fill the buffer of the device. Their values
are in the snapshots.

The agent sends reads, confirmations and answers to link status requests. It does not send controls, set the clock, or
clear the restart indication.

## Time of the events

`device_ts` is the time given by the device, which must be set by other means. If the device asks for the time (IIN1.4) or
says that its clock is not synchronized, the event is stored with `time_quality` 32. The agent logs that request once per
session.

## When something fails

| Problem | What the agent does |
|---|---|
| The device does not answer or the connection is lost | Tries again, waiting from 5 seconds to 5 minutes |
| A message with errors in its frame (CRC) | Discards the frame |
| The answer comes from another outstation address | Exits with status 1 |
| The device rejects the read of the classes | Exits with status 1 |
| The database fails | See [Storage](storage.md#when-the-database-fails) |

## Connecting a new device

Start with `--mode check`, which confirms nothing and does not affect the events that another master is waiting for.

| Symptom | Cause |
|---|---|
| `connection refused` or a timeout when connecting | Address or port, or the device accepts only one connection and another master holds it |
| Connects, but `i/o timeout` when reading | `outstation` or `master` does not match the device; some ignore addresses they do not know |
| `frame for master address 5 (ours is 1)` | Set `master: 5` |
| `answer from outstation 4, expected 3` | Set `outstation: 4` |
| `object size unknown` | The device sends an object that is not [supported](#supported-objects) |

The environment variable `DNP3_DEBUG=1` makes `check` and `check-events` print each frame received.

When a response comes in several parts, `check` stops at the first one that asks for confirmation, and the summary says
`"more_fragments_pending": true`.

## Supported objects

DNP3 over TCP, without TLS or secure authentication. `g` is the group and `v` the variation.

| Points | Current value | Changes |
|---|---|---|
| Binary inputs | g1 v1, v2 | g2 v1, v2, v3 |
| Double-bit inputs | g3 v1, v2 | g4 v1, v2, v3 |
| Analog inputs | g30 v1 to v6 | g32 v1 to v8, not stored |
| Counters | g20 v1, v2, v5, v6 | g22 v1, v2, v5, v6, not stored |
| Frozen counters | g21 v1, v2, v5, v6, v9, v10 | g23 v1, v2, v5, v6, not stored |

Changes with relative time (v3) use the common time of occurrence, g51 v1 and v2.

Delta counters, frozen analog inputs and the state of outputs are skipped. Any other object makes the read fail.
