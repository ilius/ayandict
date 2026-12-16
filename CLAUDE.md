# Development instructions

## Build and test constraints

- Do not automatically build or test the whole application. It pulls in MiQt, whose first build is long-running, CPU-intensive and RAM-intensive.
- Build the complete application only when the user explicitly requests it.
- When a Qt-related change needs a build, use `./build-agent`. This avoids an unnecessary MiQt rebuild by copying only existing MiQt artifacts into the sandbox-writable Go build cache before building.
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
