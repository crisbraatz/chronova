---
name: chronova-go
description: Apply Go 1.27.5 module, build, filesystem, and testing practices to Chronova.
license: MIT
---

# Go for Chronova

## Toolchain and modules

- Run development, CI, and release builds with the selected Go 1.27.5 toolchain.
- Keep one Go module for the executable and its internal packages. Use the repository path as the module path.
- Commit dependency checksums in `go.sum`. Keep module metadata tidy and verify it in CI with `go mod tidy -diff` and `go mod verify`.
- Set `GOOS` and `GOARCH` explicitly for each release target. Run tests on the target OS for filesystem behavior that a cross-compile cannot verify.

## Local files and cancellation

- Use `filepath` when handling native file paths. Review the traversal rules of `filepath.WalkDir`, including root and symbolic-link behavior, before choosing how to scan.
- Handle each traversal error explicitly. For filesystem mutations, keep planning and mutation separate and verify the platform-specific behavior of rename and directory removal.
- Open files as needed and close them promptly during traversal. Pass cancellation to long-running operations and keep file I/O out of terminal rendering code.

## Tests and checks

- Use the standard `testing` package and `t.TempDir` for fixture trees. Prefer real files and directories when checking filesystem behavior.
- Run `go test ./...` and `go vet ./...`. Add target-specific cases when behavior depends on the platform.

## References

Go 1.27.5 documentation accessed on 2026-12-17. See [source details](SOURCE.md).

- [Go 1.27 release notes](https://go.dev/doc/go1.27)
- [Go Modules Reference](https://go.dev/ref/mod)
- [Go command documentation at go1.27.5](https://pkg.go.dev/cmd/go@go1.27.5)
- [Native path handling at go1.27.5](https://pkg.go.dev/path/filepath@go1.27.5)
- [Testing package at go1.27.5](https://pkg.go.dev/testing@go1.27.5)
