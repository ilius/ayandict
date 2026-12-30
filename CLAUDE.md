# Development instructions

## Build and test constraints

- Do not automatically build or test the whole application. It pulls in MiQt, whose first build is long-running, CPU-intensive and RAM-intensive.
- Build the complete application only when the user explicitly requests it.
- For a full build, use `GOCACHE="$PWD/.cache/go-build" CGO_ENABLED=1 go build -o /tmp/ayandict-...`. Do not use `./build-dev`.
- Run all `go build` and `go test` commands from the project directory; do not change directory.
- Use `GOCACHE="$PWD/.cache/go-build"` for all `go` commands, especially `go build` and `go test`.
- Never clean up `.cache/go-build` when done.
- Do not automatically run `copy-miqt-cache`; that must be run by the user only.
- Do not run `go test` on packages that have no `_test.go` files.
- When asked to commit, never run `go fmt`, `gofmt` or `go test`.

## Diagram maintenance (`*.drawio`)

- Keep each architecture diagram in its own `.drawio` file.
- Always inspect and preserve the user's current `.drawio` content (box positions, text, extra edges, formatting) before editing; never overwrite it with a stale or regenerated copy.
- Every connector must reference `source` and `target` vertex IDs and use relative `exitX`/`exitY`/`entryX`/`entryY` constraints so endpoints follow boxes when moved.
- Never add fixed connector waypoints (`<Array as="points">`), `sourcePoint`, or `targetPoint`: they stay at absolute coordinates and create broken bends when boxes move.
- Prevent connectors crossing boxes or overlapping by arranging boxes and choosing relative connection points, not by adding waypoints.
- After editing, validate XML and visually check rendered output, e.g. `drawio -x -f png -o /tmp/check.png doc/arch/<file>.drawio`, then read the PNG. Regenerate previews with `make -C doc/arch avif`.

## Workflow maintenance

- When the Go version in `go.mod` changes, automatically update every `go-version` value in `.github/workflows/` to match it.
- When a task is finished, notify the user with `notify-send`.
- When Markdown files are added or modified, run `go run cmd/doc-compile/main.go` to ensure there is no error.
