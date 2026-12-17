# Repository policy

Chronova is a public, solo-maintained GitHub project. This guide describes the intended rules. Verify the active rules in GitHub before relying on enforcement.

## Protect main

In Settings → Rules → Rulesets, create or edit an active branch ruleset targeting `main`. Require a pull request with zero required approvals so the maintainer can merge their own changes. Block force pushes and deletion. Require these checks from GitHub Actions after they have run on a pull request.

- `Go checks (ubuntu-latest)`
- `Go checks (macos-latest)`
- `Go checks (windows-latest)`
- `Dependency and secret scans`

Compare the check names with [CI](../.github/workflows/ci.yml) after any matrix change. Verify a pull request is blocked while a check is pending or failing.

## Protect releases

Use a separate active tag ruleset targeting `v*`. Restrict creation, updates and deletion. Allow only the maintainer to create release tags through the bypass list. Check the effective rules before [publishing](deploy.md). Never move a published tag.
