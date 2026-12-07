#!/bin/sh
set -eu

release_url=https://github.com/crisbraatz/chronova/releases
root="$HOME/.chronova"
bin="$HOME/.local/bin"

case "$(uname -s)/$(uname -m)" in
    Darwin/arm64) target=darwin-arm64 ;;
    Darwin/x86_64) target=darwin-amd64 ;;
    Linux/x86_64) target=linux-amd64 ;;
    *) printf '%s\n' 'Chronova supports Apple Silicon and Intel Macs, and x64 Linux.' >&2; exit 1 ;;
esac

if ! command -v curl >/dev/null 2>&1; then
    printf '%s\n' 'Chronova requires curl to download the release.' >&2
    exit 1
fi

mkdir -p "$root/versions" "$bin"
work=$(mktemp -d "$root/.install.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
trap 'exit 1' HUP INT TERM

download() {
    curl -fsSL --proto '=https' --proto-redir '=https' --connect-timeout 10 --max-time 120 -o "$2" "$1"
}

download "$release_url/latest/download/SHA256SUMS" "$work/SHA256SUMS"
release=$(awk -v target="$target" '
    NF == 2 && $2 ~ ("^chronova-v(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)-" target "\\.tar\\.gz$") &&
        length($1) == 64 && $1 ~ /^[0-9a-fA-F]+$/ { result = $2; count++ }
    END { if (count == 1) print result; else exit 1 }
' "$work/SHA256SUMS") || { printf '%s\n' 'No stable Chronova release found for this system.' >&2; exit 1; }

package=${release%.tar.gz}
version=${package#chronova-}
version=${version%-"$target"}
download "$release_url/download/$version/$release" "$work/$release"
(
    cd "$work"
    awk -v release="$release" 'NF == 2 && $2 == release { print tolower($1) "  " $2 }' SHA256SUMS > CHECKSUM
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum -c CHECKSUM
    else
        shasum -a 256 -c CHECKSUM
    fi
)

tar -xzf "$work/$release" -C "$work" "$package/chronova"
test -f "$work/$package/chronova"
chmod 700 "$work/$package/chronova"
mv "$work/$release" "$work/$package/$release"
version_dir="$root/versions/$version"
mkdir -p "$version_dir"
mv -f "$work/$package/$release" "$version_dir/$release"
mv -f "$work/$package/chronova" "$version_dir/chronova"

cat > "$work/chronova" <<'LAUNCHER'
#!/bin/sh
root="$HOME/.chronova"
version=$(cat "$root/current" 2>/dev/null)
case "$version" in
    v[0-9]*) ;;
    *) printf '%s\n' 'Chronova installation is incomplete. Run the installer again.' >&2; exit 1 ;;
esac
case "$version" in
    *[!v0-9.]*) printf '%s\n' 'Chronova installation is incomplete. Run the installer again.' >&2; exit 1 ;;
esac
exec "$root/versions/$version/chronova" "$@"
LAUNCHER
chmod 755 "$work/chronova"
mv -f "$work/chronova" "$bin/chronova"
printf '%s\n' "$version" > "$work/current"
mv -f "$work/current" "$root/current"

add_path() {
    profile=$1
    # Keep these variables literal for the next shell session.
    # shellcheck disable=SC2016
    line='export PATH="$HOME/.local/bin:$PATH"'
    if ! grep -Fxq "$line" "$profile" 2>/dev/null; then
        printf '\n%s\n' "$line" >> "$profile"
    fi
}

case ":${PATH:-}:" in
    *":$bin:"*) ;;
    *)
        case "${SHELL##*/}" in
            zsh) add_path "${ZDOTDIR:-$HOME}/.zshrc" ;;
            bash)
                add_path "$HOME/.bashrc"
                if [ -f "$HOME/.bash_profile" ]; then
                    add_path "$HOME/.bash_profile"
                elif [ -f "$HOME/.bash_login" ]; then
                    add_path "$HOME/.bash_login"
                else
                    add_path "$HOME/.profile"
                fi
                ;;
            fish)
                fish_config="${XDG_CONFIG_HOME:-$HOME/.config}/fish/conf.d"
                mkdir -p "$fish_config"
                # Keep the home variable literal for the next fish session.
                # shellcheck disable=SC2016
                printf '%s\n' 'fish_add_path --prepend "$HOME/.local/bin"' > "$fish_config/chronova.fish"
                ;;
            *) add_path "$HOME/.profile" ;;
        esac
        ;;
esac

printf '\nChronova %s is installed. Open a new terminal and run chronova.\n' "$version"
