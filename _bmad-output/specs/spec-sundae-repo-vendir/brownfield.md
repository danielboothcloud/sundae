# Brownfield notes: `.sundae` repo with vendir

## Sundae today

- The About tab reads `README.md` from a repository named `.sundae` (`pkg/ui/pages/selection/selection.go:558`). Without it, the tab shows "No readme found". Users create `.sundae` by hand.
- Private paths: Sundae keeps them on `refs/sundae/private`. Sundae restores them on `session start` and `session attach`, and adds each to `.git/info/exclude`. Sundae saves added, changed, and deleted files on suspend, delete, and `session save-private`.
- Private paths need a forge link today:
  - `pkg/forge/private.go`: `PrivatePathsOf` and `SetPrivatePaths` call `linkedForge`, which returns `ErrNotLinked`.
  - `pkg/sessionctl/sessionctl.go` (`RepoSpec`): sets `PrivatePaths` only when `ForgeRemote` is not nil.
  - `pkg/ssh/cmd/private_paths.go:43` refuses repositories without a link.
  - `effectivePrivatePaths`: the repository list (`sundae.privatepath`) replaces the forge `private_paths`.
- The forward guard (`pkg/forge/forward.go`, `guardPrivatePaths`) refuses forwarded commits that add a private path. It does not guard a path that the forge default branch already tracks.
- The restore and save scripts (`pkg/openshell/private.go`) warn and skip a path that the repository tracks.
- Sandbox image: `deploy/sandbox/Containerfile`.
- This repository has `_bmad/` as a private path, with local edits in `_bmad/custom/config.toml`.

## vendir facts used by this spec

- `vendir sync` reads `vendir.yml` and writes `vendir.lock.yml`. `-d <path>` syncs one directory.
- vendir deletes everything in a managed directory that `vendir.yml` does not specify.
- `contents[].ignorePaths`: files that sync does not overwrite or delete.
- `contents[].manual: {}`: a sub-path that vendir does not manage. The directory must exist.
- `contents[].lazy: true` skips a fetch when the config did not change.
- vendir is written in Go (Apache 2.0): <https://github.com/carvel-dev/vendir>. Spec: <https://carvel.dev/vendir/docs/develop/vendir-spec/>.

## Spike result (vendir 0.47.0)

- With `ignorePaths: [custom/**]`, `_bmad/custom/config.toml` stayed after a sync to a new source version.
- An edited vendored file (`_bmad/core/a.txt`) was overwritten with the new source version.
- A file removed from the source was deleted.
- Without `ignorePaths`, the sync deleted `_bmad/custom/` and exited with code 0, with no warning.

## Example for this repository

```yaml
directories:
  - path: _bmad
    contents:
      - path: .
        git: { url: <bmad repo>, ref: <tag> }
        ignorePaths: [custom/**]
```

Private path: `_bmad/custom/`, not `_bmad/`.
