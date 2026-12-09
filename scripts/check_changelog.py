#!/usr/bin/env python3
"""
scripts/check_changelog.py
Fail a pull request that changes user-facing code without adding a bullet under
[Unreleased] in CHANGELOG.md.

Usage:
    python3 scripts/check_changelog.py <base-ref> [<head-ref>]

<base-ref> is the pull request target (for example the base branch SHA) and
<head-ref> defaults to HEAD. The script compares the merge base of the two refs
with <head-ref>:

  * no user-facing file changed  -> pass
  * [Unreleased] gained a bullet -> pass
  * otherwise                    -> fail and list the changed paths

User-facing means code that ships to users. Documentation, tests, agent and
plan notes, GitHub metadata and developer/release scripts are ignored; see
IGNORED_PREFIXES below.

Exit status: 0 pass, 1 missing changelog entry, 2 usage or git error.
"""

import argparse
import subprocess
import sys

CHANGELOG = "CHANGELOG.md"

# Paths that never need a changelog bullet.
IGNORED_PREFIXES = (
    ".agents/",
    ".github/",
    ".jules/",
    ".vscode/",
    "docs/",
    "node_modules/",
    "plans/",
    "scripts/",
    "tests/",
    "wiki/",
)
# Markdown anywhere is documentation, not shipped behaviour.
IGNORED_SUFFIXES = (".md",)
IGNORED_FILES = {".env.example", ".gitignore", "LICENSE"}

UNRELEASED_HEADER = "[unreleased]"
MAX_REPORTED_PATHS = 20


def git(*args):
    """Run a git command and return its stdout, or None on failure."""
    proc = subprocess.run(["git"] + list(args), stdout=subprocess.PIPE,
                          stderr=subprocess.PIPE, text=True)
    if proc.returncode != 0:
        return None
    return proc.stdout


def commit_exists(ref):
    return subprocess.run(
        ["git", "cat-file", "-e", ref + "^{commit}"],
        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0


def merge_base(base, head):
    out = git("merge-base", base, head)
    return out.strip() if out else ""


def changed_paths(base, head):
    out = git("diff", "--name-only", "-z", base, head)
    if out is None:
        return None
    return [path for path in out.split("\0") if path]


def needs_entry(path):
    """Report whether a changed path needs a [Unreleased] changelog bullet."""
    if path in IGNORED_FILES:
        return False
    if path.startswith(IGNORED_PREFIXES):
        return False
    if path.endswith(IGNORED_SUFFIXES):
        return False
    return True


def unreleased_bullets(ref):
    """Return the bullet lines of the [Unreleased] section at ref."""
    text = git("show", ref + ":" + CHANGELOG)
    if text is None:
        return []
    bullets = []
    inside = False
    for line in text.splitlines():
        stripped = line.strip()
        if stripped.startswith("## "):
            if UNRELEASED_HEADER in stripped.lower():
                inside = True
                continue
            if inside:
                break
            continue
        if inside and stripped[:2] in ("- ", "* "):
            bullets.append(stripped)
    return bullets


def report(paths):
    print("changed user-facing files that need a changelog bullet:", file=sys.stderr)
    for path in paths[:MAX_REPORTED_PATHS]:
        print("  " + path, file=sys.stderr)
    if len(paths) > MAX_REPORTED_PATHS:
        print("  ... and %d more" % (len(paths) - MAX_REPORTED_PATHS), file=sys.stderr)


def main(argv=None):
    parser = argparse.ArgumentParser(
        description="Fail when a pull request changes user-facing code without "
                    "an [Unreleased] bullet in CHANGELOG.md.")
    parser.add_argument("base", help="base ref or commit of the pull request")
    parser.add_argument("head", nargs="?", default="HEAD",
                        help="head ref or commit (default: HEAD)")
    args = parser.parse_args(argv)

    for ref in (args.base, args.head):
        if not commit_exists(ref):
            print("error: commit %s is not available; check out the full "
                  "history (fetch-depth: 0)" % ref, file=sys.stderr)
            return 2

    base = merge_base(args.base, args.head)
    if not base:
        print("error: no merge base between %s and %s" % (args.base, args.head),
              file=sys.stderr)
        return 2

    paths = changed_paths(base, args.head)
    if paths is None:
        print("error: could not diff %s against %s" % (base, args.head),
              file=sys.stderr)
        return 2

    user_facing = [path for path in paths if needs_entry(path)]
    if not user_facing:
        print("changelog: no user-facing changes, nothing to check")
        return 0

    before = set(unreleased_bullets(base))
    added = [bullet for bullet in unreleased_bullets(args.head)
             if bullet not in before]
    if added:
        print("changelog: found %d new [Unreleased] bullet(s)" % len(added))
        return 0

    print("error: this pull request changes user-facing code but adds no bullet "
          "under [Unreleased] in CHANGELOG.md", file=sys.stderr)
    print("", file=sys.stderr)
    report(user_facing)
    print("", file=sys.stderr)
    print("Add a bullet under \"## [Unreleased]\" -> \"### Fixed\" (or another "
          "unreleased heading) in CHANGELOG.md.", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main())
