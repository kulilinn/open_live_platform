# Public release checklist

This checkout contains the public reference edition. It has a fresh root commit and only includes the small example service, documentation, and local development files.

Before publishing it from a clean clone:

1. Run `pwsh -File scripts/check-public-release.ps1`.
2. Run `go test ./...`.
3. Review the staged file list and confirm that all examples use synthetic data.
4. Push only the sanitized branch. Do not push every local branch or tag.
5. Configure the repository's default branch and visibility in the hosting service.

The previous development history is kept only in the local `private-before-public` branch so it can be recovered if needed. Keep that branch private and do not push it to a public remote.

If the old repository history was already published, replace the remote repository or force-update it from the sanitized branch, then review cached releases, tags, forks, issue attachments, and CI logs separately. Removing a branch pointer does not guarantee that a hosting provider has immediately purged every historical object.

