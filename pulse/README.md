# Pulse Band: Activity History

## A note from product

> Hey, thanks for picking this up!
>
> Quick background: the Pulse band records your heart rate and steps, and uploads
> readings through your phone. When the phone has signal, data shows up within
> seconds. When it doesn't (gym basement, airplane mode, dead phone), the band
> keeps buffering and dumps everything once it reconnects, sometimes hours later.
> That late data still belongs in the user's history.
>
> We need a small service that reads the raw event feed and builds **minute
> summaries** for the Activity History screen. For each user and each minute: their
> average heart rate and their total steps.
>
> Users notice immediately when these numbers look wrong ("I did NOT walk 400 steps
> in one minute"), so correctness matters more than speed here. Some things we know
> about the data (it's... not pristine):
>
> - The upload client retries, so the same reading can show up more than once.
>   `event_id` is unique per reading.
> - Readings arrive out of order, especially after an offline sync.
> - Older firmware sends a heart rate of `0` when the sensor couldn't get a
>   reading. That's not a real heart rate.
> - There's some garbage in the feed. Don't let one bad line take the whole thing
>   down. Skip it, but we want to know how many we skipped.
> - A firmware update went out this week that changed how some bands format
>   timestamps.
>
> The one thing I honestly don't know the answer to: **sometimes a retry doesn't
> match the original.** Same `event_id`, different value. The firmware team says the
> band occasionally re-computes a reading before re-sending it, but they couldn't
> tell me which version is more trustworthy. Which one do we keep? Pick something
> reasonable and be ready to tell me why.
>
> Thanks!
> Sam (PM, Pulse)

---

## The details

### Input

Newline-delimited JSON, one reading per line, **in the order our server received
them**. See `testdata/events.ndjson` for a real sample.

```json
{"event_id":"evt_877432d102","device_id":"d_01","user_id":"u_ana","type":"heart_rate","value":71,"recorded_at":"2026-03-14T09:00:05Z","received_at":"2026-03-14T09:00:06Z"}
```

| Field         | Meaning                                                    |
|---------------|------------------------------------------------------------|
| `event_id`    | Unique per reading. Retries reuse the same ID.             |
| `user_id`     | Who the reading belongs to.                                |
| `type`        | `heart_rate` (value in bpm) or `steps` (steps since the last steps reading) |
| `recorded_at` | When the band took the reading (RFC 3339).                 |
| `received_at` | When our server received it (RFC 3339, UTC).               |

### Definitions

- **Minute:** the UTC minute that contains `recorded_at`.
- **Average heart rate:** the mean of the valid heart-rate readings in that minute.
  If a minute has no valid heart-rate readings, `avg_heart_rate` is `null`.
- **Steps:** the sum of the steps readings in that minute.

### Output (already wired up in `main.go`)

One JSON line per (user, minute) that has data, sorted by user and then by minute.
Skipped lines and stats go to stderr.

```json
{"user_id":"u_123","minute":"2026-03-10T18:42:00Z","avg_heart_rate":131.5,"steps":88}
```

### What's provided

| File                 | What it is                                                     |
|----------------------|----------------------------------------------------------------|
| `main.go`            | Reads the feed and prints output. You shouldn't need to change it. |
| `model.go`           | Input and output types. Extend them if you need to.            |
| `aggregator.go`      | **Your work goes here.** Implement `Ingest`, `Summaries` and `Stats`. |
| `aggregator_test.go` | One starter test plus helpers. Add more.                       |
| `testdata/events.ndjson` | About 250 lines of realistic, messy feed data.             |

```sh
go test ./...
go run . testdata/events.ndjson
```

### Suggested order

You won't necessarily finish everything, so prioritize:

1. Parse, validate and bucket readings into minute summaries.
2. Dedupe, including your answer to the mismatched-retry question.
3. Tests for the cases you think are most likely to break.

Where the spec leaves something open, pick an answer and write it down, either in
a short code comment or in a `DECISIONS.md` in this folder.
