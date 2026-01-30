# codex-status

CLI for browsing Codex session logs grouped by working directory and git worktree.

## Features

- Scans `~/.codex/sessions` and loads only the last 7 days for fast startup.
- Groups sessions by `cwd`, then by git root + worktree.
- Sorts sessions by the last message timestamp (newest first) within each group.
- Renders a Bubble Tea UI with a spinner for active sessions.

## Install

```bash
# from repo root

go build -o codex-status ./cmd/codex-status
```

## Usage

```bash
./codex-status
```

Optional flag:

```bash
./codex-status -base /path/to/.codex/sessions
```

## Spinner behavior

A session shows a spinner only when it appears to be in progress:

- Last line is a user message and it is newer than 10 seconds.
- No later assistant message has been observed.

A spinner is suppressed when:

- The last line is `event_msg` with `payload.type=turn_aborted`.
- The last line is `response_item` with `payload.type=message` and `role=assistant`.
- The last line is `event_msg` with `payload.type=token_count`.
- A user message is older than 10 seconds.

## Tests and coverage

```bash
go test ./...
```

```bash
scripts/coverage.sh
```

The coverage report is written to `coverage.html`.
