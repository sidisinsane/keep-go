# AGENTS.md

`keep` is a Go CLI that validates a personal Markdown wiki. The user guide is in `README.md`.

## Where things are

- `TODO.md`: the checklist, with the reason for each item, the decisions and the closed items. Work it in milestone order.
- `README.md`: user-facing behaviour. Update it when a config key or command changes.

## Method

- Use the `go-git-workflow` skill for every branch, commit and pull request.
- For each item, commit in this order:
  1. A failing test, as a `test:` commit. The red test is the proof that the bug exists.
  2. The fix, as a `fix:` or `feat:` commit. Tick the item's checkbox in `TODO.md` in this commit.
- An item is done when its acceptance criterion holds and its test passes.
- Before each commit, run `go vet ./...`, `go test ./...`, `go mod tidy` with a clean diff, and `golangci-lint run ./...`.
- Add the attribution trailers the session requires to every commit message.

## Decisions and blocked items

- The decisions in `TODO.md` are settled. Implement them as written.
- If an item conflicts with the code or with another item, stop that item, leave it unticked, and report the conflict.
- If a milestone has nothing left that you can finish, stop and report.

## Boundaries

- `keep` never changes a document. It writes only `.keep/` and the index.
- Don't add a dependency without asking. Changing `go.mod` is a decision.
- Don't reintroduce anything listed under "Closed or superseded" in `TODO.md`.
- Items under "Outside this repo" in `TODO.md` belong to another project. Leave them alone.
- The schema version is the repo release tag. `keep.yml`'s `schema_version` names the release a workspace was written for. Schema files carry no version of their own. See the schema version decision in `TODO.md`.

## Reporting

When a milestone's pull request is open, report:

- the PR URL and its CI status;
- which items you ticked;
- which items are blocked, and why;
- any deviation from `TODO.md`, with the reason.
