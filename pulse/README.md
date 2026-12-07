# Pulse Band: Activity History & Heart-Rate Alerts

## A note from product

> Hey, thanks for picking this up!
>
> Quick background: the Pulse band records your heart rate and steps, and uploads
> readings through your phone. When the phone has signal, data shows up within
> seconds. When it doesn't (gym basement, airplane mode, dead phone), the band
> keeps buffering and dumps everything once it reconnects, sometimes hours later.
>
> We need a small service that reads the raw event feed and produces two things:
>
> 1. **Minute summaries** for the Activity History screen. For each user and each
>    minute: their average heart rate and their total steps.
> 2. **High heart-rate alerts** pushed to the user's phone. If someone's heart rate
>    stays above 120 bpm for 3 or more minutes in a row, send them a heads-up.
>    **One alert per episode, please.** Nobody wants six notifications during one
>    spin class.
>
> Some things we know about the data (it's... not pristine):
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
> The one thing I honestly don't know the answer to: **what do we do about data
> that shows up really late?** Say someone's band syncs 3 hours late, and it turns
> out they had a high heart-rate episode back then. Do we alert them now? Does
> that data still go into their history? I have opinions, but I'd like yours.
> Pick something reasonable and be ready to tell me why.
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
| `received_at` | When our server received it (RFC 3339, UTC). Treat this as "now" when the line is processed. |

### Definitions

- **Minute:** the UTC minute that contains `recorded_at`.
- **Average heart rate:** the mean of the valid heart-rate readings in that minute.
- **High minute:** a minute whose average heart rate is above 120 bpm.
- **Episode:** 3 or more consecutive high minutes for the same user. A minute with
  no valid heart-rate readings breaks the streak.
- **Sending an alert** means returning it from `Ingest`. `main.go` prints it right
  away, as if it were pushed to the phone.

### Output (already wired up in `main.go`)

Alerts are printed as they are triggered. Summaries are printed at the end, sorted
by user and then by minute. Stats go to stderr.

```json
{"kind":"alert","user_id":"u_123","episode_start":"2026-03-10T18:42:00Z"}
{"kind":"summary","user_id":"u_123","minute":"2026-03-10T18:42:00Z","avg_heart_rate":131.5,"steps":88}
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

1. Correct summaries: parse, validate, dedupe, bucket by minute.
2. Alerts, with one per episode.
3. Your late-data policy.
4. Tests for the cases you think are most likely to break.

Where the spec leaves something open, pick an answer and write it down, either in
a short code comment or in a `DECISIONS.md` in this folder.
