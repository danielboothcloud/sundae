---
id: SPEC-sundae-repo-vendir
companions:
  - brownfield.md
sources:
  - ../../forge/sundae-repo-vendir/forged-idea.md
---

> **Canonical contract.** This SPEC and the files in `companions:` are the complete, preservation-validated contract for what to build, test, and validate. Source documents listed in frontmatter are for traceability — consult them only if you need narrative rationale or prose color this contract intentionally omits.

# Default `.sundae` repo with vendir

## Why

Pain. Projects need files in sessions that must not go into source control, for example agent skills and the BMAD framework. Today, users must copy these files into each repository by hand. A default `.sundae` repository with a default `vendir.yml` lets each project declare these files and fetch them with vendir. Rule: keep the first version simple.

## Capabilities

- **CAP-1**
  - **intent:** Sundae has a `.sundae` repository by default, only on Sundae. It holds `README.md` for the About tab and the default `vendir.yml`.
  - **success:** On a new Sundae server, `.sundae` exists, and the About tab shows its `README.md`. Sundae never sends `.sundae` to a forge. An existing `.sundae` repository is not changed.
- **CAP-2**
  - **intent:** A repository gets a copy of the default `vendir.yml` when it has none.
  - **success:** After a session start, a repository without `vendir.yml` has a copy of the default. A repository with `vendir.yml` keeps its file byte for byte.
- **CAP-3**
  - **intent:** `vendir.yml` and `vendir.lock.yml` persist on Sundae and never reach the forge, in every repository.
  - **success:** An edit to `vendir.yml` is still there after suspend and resume, also in a repository without a forge link. A push that adds `vendir.yml` or `vendir.lock.yml` to a forge-linked repository is refused.
- **CAP-4**
  - **intent:** A user runs vendir in a session when the user decides to.
  - **success:** `vendir sync` and `vendir sync -d <path>` run in the default sandbox image.
- **CAP-5**
  - **intent:** jj does not track the directories that `vendir.yml` vendors.
  - **success:** After a session start or attach and a `vendir sync`, `jj status` shows no file under a `path` from `vendir.yml`.

## Constraints

- Sundae never overwrites an existing `vendir.yml` or an existing `.sundae` repository.
- Sundae never runs `vendir sync` by itself.
- A repository `vendir.yml` replaces the default completely. There is no merge.
- Sundae does not save vendored files. A new session gets them again with `vendir sync`, pinned by `vendir.lock.yml`.
- `vendir.yml` and `vendir.lock.yml` are built-in private paths. Sundae always adds them to the effective list, because a repository list replaces the forge list.
- Private paths work in repositories without a forge link. Sundae reads `sundae.privatepath` from the repository config, with no forge defaults.
- Sundae copies the default `vendir.yml` at session start, after the private restore. The normal private save stores it. Sundae does not write `refs/sundae/private` on the server.
- Sundae updates `.git/info/exclude` from `vendir.yml` at every session start and attach.
- A vendored path and a private path must not overlap. On overlap, Sundae shows a warning and continues.
- A vendored path that the repository tracks gets a warning only.
- Changes to the default `vendir.yml` do not reach repositories that already have a copy.

## Non-goals

- Automatic `vendir sync` at session start.
- A merge of the repository file and the default file.
- A Sundae command that wraps or confirms `vendir sync`.
- Save and restore of vendored files as private paths.
- vendir on the Sundae server with a cache.
- Exclude updates during a session, between start and attach.

## Success signal

- A user starts a session for a repository. The session has the default `vendir.yml`. The user edits it and runs `vendir sync`, then attaches again. `jj status` shows no vendored files, a push sends none of them, and the edited `vendir.yml` is still there in the next session.

## Assumptions

- The operator chooses the default `vendir.yml` content. Sundae ships a minimal example that shows `ignorePaths`.
- A path added to `vendir.yml` during a session stays tracked by jj until the next start or attach. The user accepts this for v1.

## Open Questions

- Spike: confirm that vendir `ignorePaths` keeps an edited file such as `_bmad/custom/config.toml` after `vendir sync`.
