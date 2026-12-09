# Changelog Guard

Every pull request against `main` must add a bullet under `[Unreleased]` in
`CHANGELOG.md` when it changes user-facing code. A check named `changelog`
enforces this rule. The check is required, so a pull request without the bullet
cannot merge.

## What needs a bullet

A change needs a bullet when it changes code that ships to users, for example
`api/`, `core/`, `pkg/`, `gui/` or `packaging/`.

These paths do not need a bullet:

- documentation: `docs/`, `wiki/`, and any `.md` file
- tests: `tests/`
- tooling and metadata: `scripts/`, `.github/`, `.agents/`, `.jules/`,
  `.vscode/`, `plans/`, `node_modules/`
- the files `.env.example`, `.gitignore` and `LICENSE`

## How to add the bullet

Open the `[Unreleased]` section at the top of `CHANGELOG.md` and add one line
under the right heading (`Added`, `Changed`, `Fixed` or `Removed`):

```markdown
- Plugin catalog loading verifies `catalog.json` against a pinned public key.
```

Write one bullet for each change that users can see. Keep it short and start
with a verb.

## Skip the check

Some pull requests change nothing user-facing but still touch a code path, for
example a comment-only edit or a refactor with no behavior change. Add the
`skip-changelog` label to such a pull request. The check then passes, and the
run posts a notice that it skipped.

Only users with write or triage access can add labels. Remove the label to make
the check run again.

## If the check stays Expected

A pull request can show `changelog` as "Expected" with no run, when no run has
started for its latest commit. This happens to pull requests that were already
open when the workflow or the required rule was added.

To start a run, push a commit to the branch, or use the "Update branch" button
to bring in `main`. Either action triggers the workflow, and the check then
reports.

## Where it lives

- `scripts/check_changelog.py` compares the merge base of the pull request with
  its head, lists the changed paths, and looks for a new `[Unreleased]` bullet.
- `.github/workflows/changelog-check.yml` runs the script on every pull request
  against `main`. It checks out the base branch and reads the head as git
  objects, so a pull request cannot change the script that judges it.

Run the check locally:

```bash
python3 scripts/check_changelog.py origin/main HEAD
```

Exit status: `0` pass, `1` missing bullet, `2` usage or git error.
