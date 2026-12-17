# Repository policy

Chronova is a public, solo-maintained GitHub project. This guide describes the intended rules. Verify the active rules in GitHub before relying on enforcement.

## Protect main

In Settings → Rules → Rulesets, create or edit an active branch ruleset targeting `main`. Require a pull request with zero required approvals so the maintainer can merge their own changes. Block force pushes and deletion. Require only the GitHub Actions check `verify`. It checks the combined results of the Go matrix and security job, including these runs.

- `Go checks (ubuntu-latest)`
- `Go checks (macos-latest)`
- `Go checks (windows-latest)`
- `Dependency and secret scans`

Compare the check names with [CI](../.github/workflows/ci.yml) after any matrix change. Verify a pull request is blocked while a check is pending or failing.

## Protect releases

Restrict `v*` creation to administrators via a creation-only ruleset. Block updates, deletion and force pushes in a separate ruleset without bypass. Allow only `v*` tags in the `release` environment. No additional approval is required. Check the effective rules before [publishing](deploy.md). Never move a published tag.

The release workflow checks the previous stable tag against GitHub Releases and uses the single nonempty changelog section for the new version as the release notes.
