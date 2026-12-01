# Forged idea: Atuin Threads in Sundae

Outcome: HARDENED

## Idea

Sundae can deploy an Atuin server. Agent threads (captured agent sessions) become first-class items of each repository. You can resume or fork a thread from the Sundae repo page.

## Decisions

- Atuin is optional. To turn it on, set `atuin.enabled: true` in `helm/sundae/values.yaml`. The chart deploys `atuin-server` with SQLite on a persistent volume. Sundae finds the server.
- Atuin is an internal part of Sundae. Users never work with Atuin directly.
- Rule: setup is seamless. Sundae does all Atuin setup.
- Each Sundae user has one hidden Atuin account. Sundae creates and stores the key of each user. A user sees only their own threads.
- Sundae holds the keys and lists threads on the server. The Atuin server serves only Sundae.
- To list threads, Sundae runs the `atuin` binary for each user, with that user's key and a local synced store.
- Project scope is the Atuin `repo` (workspace) scope. It works because each session uses the same path: `/sandbox/<forge>/<owner>/<repo>`.
- The sandbox image includes `atuin`. At session start, Sundae writes the Atuin config and the user's key, then starts the daemon.
- The repo page supports both actions:
  - Resume in the repo session: `atuin resume <id>`.
  - Resume or fork in a new session: `atuin resume <id>` or `atuin resume <id> --fork`.

## Rejected

- Client holds the key: every client needs Atuin installed.
- A sandbox makes the list: the list is empty when no session runs.
- One shared Atuin account: chats can contain secrets and private notes.
- Decryption written in Go: Sundae must follow each change to the Atuin record format.
- External Atuin server: more setup for the user.
- User setup in a session profile: threads are not first class.

## Open risks (not verified)

- If an attacker gets into Sundae, the attacker can read the chats of all users.
- Each user needs a local Atuin store on the Sundae server. Disk use and sync cost are not known.
- `atuin threads` possibly needs a running daemon for its index. Check this for server use.
- Check if `atuin threads` has machine-readable output (for example JSON).
- Subagents in jj workspaces work in other folders. Their threads possibly do not match the `repo` scope.
- Today, Pi transcripts are in `~/.config/pi/sessions` on the root file system, not in `/sandbox`. Without sync, they are probably lost when a session suspends.
- Atuin removes secrets by pattern only. Some secrets can stay in captured threads.
