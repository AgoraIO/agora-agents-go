# SDK maintenance

## Working on v3

Start with the [repository card](docs/ai/L0_repo_card.md). Follow the relevant links for your change. Read the [GrillMe decisions](docs/ai/L2/agentkit-design-decisions.md) before changing AgentKit behavior. Keep the public guides, request tests and this record aligned. The shared rationale lives in the Fern configuration repository at `platform/AGENTKIT-DECISIONS.md`.

## Release branches

- Keep `main` stable. Open the consolidated `release/v3-platform` PR directly against `main`. Use a dedicated worktree for release work.
- Maintain v2 fixes on `release/v2.x`, which starts at the published `v2.21.0` tag. Target maintenance PRs there. Review relevant provider fixes against the Platform contract before porting them to v3.
- Use prerelease tags for release candidates. Check package versions, publishing workflows and distribution channels before creating a tag. Pushing a version tag can publish packages.
- Before retiring a branch, verify its changes are preserved and check open PR bases, installation instructions, GitHub Actions and Fern targets.

While the module path ends in `/v2`, use a compatible v2 prerelease tag. A tag such as `v3.0.0-rc.1` requires the module and import paths to move to `/v3` first.
