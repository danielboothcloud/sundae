# Forged idea: default `.sundae` repo with vendir

Outcome: HARDENED

## Idea

Sundae creates a `.sundae` repository by default. It configures the About tab and holds a default `vendir.yml`. Each project gets a copy of that file. You use vendir to add skills, BMAD and other files to a project without source control.

## Decisions

- Rule: keep it simple first. There is no automatic sync, no merge, and no Sundae sync command.
- `.sundae` exists by default and only on Sundae. Sundae never clones it to a forge or forwards it.
- `.sundae` holds `README.md` for the About tab (this exists today: `pkg/ui/pages/selection/selection.go:558`) and the default `vendir.yml`.
- When you import a repo or start a session, Sundae copies the default `vendir.yml` into the repo. It does this only if the repo has no `vendir.yml`.
- Sundae never overwrites an existing `vendir.yml`.
- A repo `vendir.yml` replaces the default completely. There is no merge.
- `vendir.yml` and `vendir.lock.yml` are private paths of the repo. Sundae saves them between sessions and never sends them to the forge.
- The sandbox image includes `vendir`. You run `vendir sync` (or `vendir sync -d <path>`) when you want to.
- Sundae reads each `path` in `vendir.yml` and adds it to `.git/info/exclude`. Sundae does not save the vendored files. In a new session, run `vendir sync` again, and `vendir.lock.yml` gives the same versions.

## Rejected

- Automatic `vendir sync` at session start: it can overwrite your edits.
- Merge of the repo file and the default file by path: too complex for a first version.
- A Sundae command that asks before it syncs: more work to build.
- Vendored directories as private paths: they use more space in `refs/sundae/private`.
- vendir on the Sundae server with a cache: Sundae must manage the cache.

## Open risks (not verified)

- `vendir sync` replaces all files in each listed directory. Edits in those directories are lost, for example `_bmad/custom/config.toml`.
- Edits in vendored directories are not saved to a new session, because only `.git/info/exclude` covers them.
- If a vendored path is already tracked on the forge, exclusion does not stop jj from tracking it.
- If you edit `vendir.yml` in a session, Sundae must update `.git/info/exclude`. When it does this is not decided.
- Vendored paths and private paths can overlap, for example `_bmad/`. The rules for an overlap are not decided.
- Existing `.sundae` repositories already exist on some servers. Sundae must not overwrite them.
