"""Validate a stable release against the tagged checkout and published versions."""

import os
import re
import subprocess
from pathlib import Path

PREFIX = "v"
BRANCH = "main"
NUMBER = r"(0|[1-9][0-9]*)"
PATTERN = re.compile(re.escape(PREFIX) + r"\.".join([NUMBER] * 3))


def version(tag):
    match = PATTERN.fullmatch(tag)
    if not match:
        raise ValueError(f"Invalid stable tag: {tag}")
    return tuple(map(int, match.groups()))


def latest(tags):
    return max((tag for tag in tags if PATTERN.fullmatch(tag)), key=version, default=None)


def validate(tag, tags, published):
    current = version(tag)
    previous = latest(t for t in tags if t != tag)
    if tag not in tags or (previous and current <= version(previous)):
        raise ValueError("Missing or stale release tag")
    if any(latest(source) != previous for source in published):
        raise ValueError("Tag and publication history disagree. Reconcile before publishing.")
    return previous


def notes(text, number):
    sections = re.split(r"^##[ \t]+", text, flags=re.M)[1:]
    matches = [s.partition("\n")[2] for s in sections
               if s.split() and s.split()[0] in (number, f"[{number}]")]
    if len(matches) != 1 or not re.search(r"^[^#\s]", matches[0], re.M):
        raise ValueError("Expected exactly one nonempty changelog section")
    return matches[0]


def run(*args):
    return subprocess.check_output(args, text=True).strip()


def main():
    tag = os.environ["GITHUB_REF_NAME"]
    version(tag)
    if run("git", "rev-parse", f"refs/tags/{tag}^{{commit}}") != run("git", "rev-parse", "HEAD"):
        raise ValueError("Checkout differs from the tagged revision")
    run("git", "merge-base", "--is-ancestor", "HEAD", f"refs/remotes/origin/{BRANCH}")
    sources = []
    releases = run("gh", "api", "--paginate", "repos/{owner}/{repo}/releases?per_page=100",
                   "--jq", ".[] | select(.draft == false and .prerelease == false) | .tag_name")
    sources.append(releases.splitlines())
    previous = validate(tag, run("git", "tag").splitlines(), sources)
    if previous:
        run("git", "merge-base", "--is-ancestor", f"refs/tags/{previous}^{{commit}}", "HEAD")
    body = notes(Path("CHANGELOG.md").read_text(), tag[len(PREFIX):])
    (Path(os.environ["RUNNER_TEMP"]) / "notes.md").write_text(body)
    print(f"Validated {previous} -> {tag}")


if __name__ == "__main__":
    main()
