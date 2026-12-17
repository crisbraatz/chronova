# Publish Chronova

The [release workflow](../.github/workflows/release.yml) builds and publishes tagged Chronova releases. It runs the same [checks as CI](../.github/workflows/ci.yml) before making the archives available.

## 1. Account

Use a repository administrator account to create version tags. The `release` environment accepts only tags matching `v*`. Use the repository's normal review process for changes to `main`.

## 2. Credentials and secrets

GitHub Actions supplies the release job's token. The workflow grants that job permission to write repository contents. The validation and packaging jobs use read-only access.

## 3. Connect the repository

Enable GitHub Actions and allow the actions pinned in the workflows. Apply the repository's review and required-check rules to `main`. Enable private vulnerability reporting under the repository's security settings so users can report through [the security policy](../SECURITY.md).

## 4. First release

1. Verify that the intended commit is on `main` and that CI passed.
2. Create an annotated stable version tag on that commit and push the tag. For example:

   ```sh
   git tag -a v1.0.0 -m "Release Chronova v1.0.0"
   git push origin refs/tags/v1.0.0
   ```

3. Check the Release workflow. Once all jobs pass, verify the release contains four archives and `SHA256SUMS`. Run the [README installation command](../README.md#install) on each supported system and launch Chronova.

| Target | Archive format |
| --- | --- |
| Linux AMD64 | `.tar.gz` |
| macOS Apple Silicon | `.tar.gz` |
| macOS Intel | `.tar.gz` |
| Windows AMD64 | `.zip` |

The release tag is embedded in the executable. The installers and background updater use the latest stable GitHub release and verify its archive against `SHA256SUMS` before activating it.

Each archive contains the executable, the project license, and the applicable third-party notices. Verify the checksum of the archive you downloaded against the entry with the same filename in `SHA256SUMS`. Use `sha256sum <archive>` on Linux, `shasum -a 256 <archive>` on macOS, or `Get-FileHash -Algorithm SHA256 <archive>` on Windows. Extract the archive and run the executable in an interactive terminal.

### Test packaging locally

With Go 1.27.5, Bash and the standard archive tools, build a target package from the repository root:

```sh
bash scripts/package.sh v1.0.0 darwin arm64 dist
```

Use the target's Go identifiers for another platform. Windows packaging requires `zip`.

## 5. Backups

Keep release tags, commits, archives and checksums. They identify both the source and the binaries distributed for each version.

## 6. Recovery

If a tagged workflow fails before publishing, review its logs and rerun it when the failure is transient. If the commit needs a fix, apply it to `main` and tag a new version. If a published release has a defect, mark it withdrawn in its release notes, then publish a new version from the fixed or reverted commit.
