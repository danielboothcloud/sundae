# Brownfield notes: Atuin Threads

## Sundae today

- Sessions run in Kubernetes Pods. Only `/sandbox` persists across a suspend.
- Pi transcripts are in `~/.config/pi/sessions` (or `PI_CODING_AGENT_DIR`), which is not always under `/sandbox`.
- Session start and attach: `pkg/openshell/session.go`. Private files are restored there (`restorePrivate`).
- TUI repo page: `pkg/ui/pages/repo`.
- Helm chart: `helm/sundae` (`values.yaml`). Sandbox image: `deploy/sandbox/Containerfile`.
- Sundae is written in Go.

## Atuin facts used by this spec

- Threads need Atuin 18.24+. Capture config: `[threads] capture = true` in 18.24, `[threads] enabled = true` in 18.25. `capture_tools = false` keeps only tool names. The daemon does the capture.
- Threads are end-to-end encrypted. The server stores records that it cannot read.
- `atuin-server` uses PostgreSQL, MySQL, or SQLite. Set `open_registration = false`. Manage users with `atuin-server admin user create`, `set-password`, and `delete`.
- Kubernetes sets `ATUIN_PORT` as `tcp://...` for a Service named `atuin`. Atuin ignores that form with a warning.
- `atuin threads list|show|search` talk to the daemon. Without one, they fail: `no daemon is running`. After a start, the daemon rebuilds its index and refuses reads until done.
- Output: `--style auto|plain|pretty|json|ndjson`. A session has `cwd`, `git_branch`, `title`, `model`, parent and root ids, and timestamps.
- Several daemons can run on one host. Give each one `ATUIN_CONFIG_DIR`, `data_dir`, and `socket_path`. A Unix socket path must be shorter than 108 bytes on Linux. `[daemon] autostart = true` starts a daemon on demand.
- The picker does not list subagent threads, because they cannot be resumed.
- CLI: `atuin resume <id>`, `atuin resume <id> --fork`, `atuin resume <id> --print`. A thread restored from sync resumes in its recorded directory, if that exists.

Sources: <https://docs.atuin.sh/18.24/ai/threads/>, <https://docs.atuin.sh/18.24/self-hosting/server-setup/>, <https://docs.atuin.sh/latest/configuration/config/>, `atuin-ai` source `src/commands/session.rs` on docs.rs, and a field report on 18.24.6 (itnotetk.com, 2026-11-12).
