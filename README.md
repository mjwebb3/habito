# habito

A small CLI habit tracker. One JSON file under `~/.habito/`. No accounts, no
servers, no sync, no telemetry.

## Install

```bash
go install github.com/mjwebb3/habito@latest
```

## Usage

```bash
habito add "morning walk"
habito done "morning walk"
habito list
```

That's the whole loop. Days you mark `done` are appended to a list inside
`~/.habito/store.json`. Forget a day, no big deal — the file just won't have
that entry.

### Commands

| Command            | What it does                       |
| ------------------ | ---------------------------------- |
| `habito add NAME`  | add a new habit                    |
| `habito done NAME` | mark today complete                |
| `habito list`      | show every habit and its day count |

## Why

Most habit apps want notifications, accounts, streak shame, and a paid tier.
I just wanted a thing I could `done` from a terminal at the end of the day
and forget about. So this exists.

## License

MIT. See LICENSE.
