---
id: SPEC-atuin-threads
companions:
  - brownfield.md
sources:
  - ../../forge/atuin-threads/forged-idea.md
---

> **Canonical contract.** This SPEC and the files in `companions:` are the complete, preservation-validated contract for what to build, test, and validate. Source documents listed in frontmatter are for traceability — consult them only if you need narrative rationale or prose color this contract intentionally omits.

# Atuin Threads in Sundae

## Why

Pain and opportunity. Agent transcripts in a session are not kept in `/sandbox`, so a suspend can lose them. Users cannot find or reuse old agent work for a repository. Atuin Threads (Atuin 18.24+) captures agent sessions, syncs them encrypted, and resumes or forks them. Sundae can use Atuin as an internal part and make threads a first-class item of each repository.

## Capabilities

- **CAP-1**
  - **intent:** An operator turns on Atuin with one Helm value, and Sundae finds the Atuin server.
  - **success:** With `atuin.enabled: true`, the chart deploys `atuin-server` with SQLite on a persistent volume, and Sundae connects to it. With `false` or unset, the chart creates no Atuin resources.
- **CAP-2**
  - **intent:** Sundae creates one hidden Atuin account and key for each Sundae user, and removes them with the user.
  - **success:** Two Sundae users get two Atuin accounts. User A cannot see the threads of user B on any Sundae surface. After a Sundae user is deleted, the Atuin account, its threads, the key, and the local store are gone.
- **CAP-3**
  - **intent:** Each session captures agent conversations as threads and syncs them to the Atuin server, with no user setup.
  - **success:** In a new session, a Pi run creates a thread on the Atuin server. The user typed no Atuin command and edited no Atuin config. The thread holds the conversation and tool names, but no tool input, tool output, or diffs.
- **CAP-4**
  - **intent:** The repo page lists the threads of the current user for that repository.
  - **success:** A thread from `/sandbox/<forge>/<owner>/<repo>` shows on the page of that repository only. It still shows after the session is suspended or deleted. Subagent threads do not show.
- **CAP-5**
  - **intent:** A user resumes a thread in the session of the repository.
  - **success:** The action starts or attaches the repo session and runs `atuin resume <id>`. The agent opens with the thread history.
- **CAP-6**
  - **intent:** A user resumes or forks a thread in a new session.
  - **success:** The action starts a new session and runs `atuin resume <id>`, or `atuin resume <id> --fork` for a fork. After a fork, the original thread is unchanged.

## Constraints

- Atuin is optional. With Atuin off, Sundae behaves as it does today.
- The user does no Atuin setup. Sundae creates accounts, keys, and config.
- Users never use the Atuin server directly. It serves only Sundae.
- The default sandbox image includes `atuin`. At session start, Sundae writes the Atuin config and the user key, then starts the Atuin daemon.
- Sundae sets `[threads] capture_tools = false`. Threads keep the conversation only.
- Sundae stores the Atuin keys encrypted in its database, like forge tokens.
- Sundae lists threads with the `atuin` binary and `--style json`. Sundae does not reimplement the Atuin record format or encryption in Go.
- `atuin threads` needs a running daemon. Sundae runs one daemon for each user on demand, each with its own `ATUIN_CONFIG_DIR`, `data_dir`, and a short `socket_path`.
- A thread belongs to a repository when its `cwd` is `/sandbox/<forge>/<owner>/<repo>` or below it.
- Sundae pins one Atuin version in the image and the chart. The config keys changed between 18.24 and 18.25.

## Non-goals

- Atuin AI (the `?` shell command generator) and `atuin-ai-server`.
- Tool input, tool output, and diffs in threads (for now).
- Shell history sync.
- Sharing threads between users or teams.
- An external or user-supplied Atuin server.
- Thread decryption written in Go.
- Atuin setup by the user in a session profile.

## Success signal

- An operator sets `atuin.enabled: true`. A user runs Pi in a session, then suspends it. Later, the user opens the repo page, sees the thread, and forks it into a new session with its history. The user typed no Atuin command.

## Assumptions

- Atuin captures Pi sessions in the pinned version.
- "Repo page" means the TUI repo page (`pkg/ui/pages/repo`). The SSH CLI and the web UI are not in scope.

## Open Questions

- Spike: measure the disk use and sync time of one user store on the Sundae server.
- Spike: measure the memory and start time of one daemon for each user, including the index rebuild after a start. Decide when Sundae stops an idle daemon.
