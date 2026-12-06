<picture>
  <source media="(prefers-color-scheme: dark)" srcset="brand/logo-dark.svg">
  <img src="brand/logo.svg" alt="Chronova" width="333">
</picture>

# Chronova

Chronova is an interactive terminal app for putting photos and videos in capture order. It is built for people with collections spread across folders who want to review changes before touching their files.

The current scaffold starts an interactive terminal session. Planned features include a chronological preview, optional removal of byte-identical duplicates, and a way to gather photos and videos into the selected folder. These operations will run locally.

## Run from source

Install [Go 1.27.4](https://go.dev/dl/#go1.27.4), then run this from the repository root:

```sh
go run ./cmd/chronova
```

Run the installed executable as `chronova` to open the terminal interface. Press `q` to close this preview build. The planned media workflows will be available from its menus.

## Releases

Tagged builds are distributed through [GitHub Releases](https://github.com/crisbraatz/chronova/releases) as archives with SHA-256 checksums. See the [release guide](docs/deploy.md) for supported targets and verification steps.

## Project information

[Contributing](CONTRIBUTING.md) · [Support](SUPPORT.md) · [Security](SECURITY.md) · [Changelog](CHANGELOG.md) · [MIT license](LICENSE)
