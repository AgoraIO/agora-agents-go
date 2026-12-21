# Releasing v3

This branch releases **v3** of the SDK. The steps for v2 are in `RELEASING.md` on [`release/v2.x`](https://github.com/AgoraIO/agora-agents-go/blob/release/v2.x/RELEASING.md).

| Line | Branch | Tags | Changes allowed |
|---|---|---|---|
| v2 | `release/v2.x` | `v2.x.y` | Fixes and small compatible additions |
| v3 | `main` | `v3.x.y` | Current development |

Never merge one branch into the other. If a fix belongs in both, open a pull request for each. The two versions use different APIs, so adapt the fix instead of copying it.

## Before you tag

**Pushing a `v*` tag starts the release, and a published version can't be replaced.** Coding agents must get a maintainer's approval before creating or pushing a tag.

1. Merge the fix into `main` through a pull request.
2. In a release pull request, add a dated `## [v3.0.1]` section to `changelog.md` and update the version in:

- `core/request_option.go`: both version headers

3. Run the checks:

```sh
bash scripts/check-release-workflow.sh
go build ./...
go test ./agentkit/... ./platform/...
```

4. Merge the release pull request and wait for CI to pass on `main`.

## Tag the release

Replace `v3.0.1` with your version. Check that the first command's output is the release commit before you go on.

```sh
git fetch origin && git log -1 --oneline origin/main
git tag -s v3.0.1 origin/main -m "v3.0.1"
git push origin v3.0.1
```

## What gets published

- The module path ends in `/v3`, so tags must be `v3.x.y`. Go rejects any other major version.
- Stable tags are marked "Latest" on GitHub. Tags with a hyphen, such as `v3.1.0-beta.1`, are marked as prereleases.

## After the release

Check that the release workflow passed, the GitHub release has the right notes, and a fresh install gets the version you expect.
