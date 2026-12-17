# Contributing to Chronova

Read the [code of conduct](CODE_OF_CONDUCT.md). For larger changes to the interface or file operations, an issue can help discuss the expected behavior before implementation.

## Set up and validate

Install [Go 1.27.5](https://go.dev/dl/#go1.27.5), [OSV-Scanner](https://github.com/google/osv-scanner), and [Gitleaks](https://github.com/gitleaks/gitleaks). Run the following from the repository root. On Windows, use Git Bash for the shell script.

```sh
git config --local core.hooksPath .githooks
go run ./cmd/chronova
bash scripts/check.sh
```

Format changed Go files with `gofmt`. Add tests for changes in behavior. Use temporary directories and small synthetic fixtures for file operations. Keep personal photos, videos, and file paths out of commits and public reports.

## Submit a change

1. Create a branch from `main`.
2. Keep the change focused and run the local checks.
3. Open a pull request with the reason for the change, its verification, and a related issue when available.

Follow the [security policy](SECURITY.md) for vulnerabilities.

See the [repository rules](docs/repository.md) and [terminal accessibility guide](ACCESSIBILITY.md).
