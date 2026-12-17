# Piggy — Agent Working Rules

- Port upstream `earendil-works/pi` `apps/p4` (pinned at `v1.10.0`, commit `23b38e60d3506a7fefc2b31db65e680f4d7a8350`) cleanly into Go using `PiG`'s `chord`, `durable`, `coding`, and `ai` packages. **No designing out `apps/p4` features.**
- Native desktop shell uses official upstream `github.com/egoist/mygo` (`v1.0.0-beta.13`) directly in `cmd/piggy-desktop` (`Pi-in-Go/mygo-pig` is undifferentiated with 0 commits ahead and 1,588 behind upstream).
- Keep the web UI **embeddable and multi-harness-ready** (works standalone at `localhost:8799`, inside the `mygo` desktop window, and as a hosted web portal inside MainstAI replacing the `chat` nav tab without dropping multi-harness selection, durable session trees, credential/MCP OAuth slots, or mobile responsiveness).
- **CSP `#30` compliance:** Zero inline `style="..."` HTML attributes anywhere under `internal/` (including `internal/server/static/`), zero `'unsafe-inline'` styles, zero `'wasm-unsafe-eval'`, and zero `eval`/`new Function`. Dynamic colors must be validated (e.g. `/^#[0-9a-fA-F]{3,8}$/`) and applied via DOM CSSOM after element creation.
- **`PiG`-consistent parity bookkeeping:**
  - `docs/parity/PORT_MAP.md` is the canonical file-level parity ledger covering every non-test `apps/p4` file at `v1.10.0` (`23b38e60d3506a7fefc2b31db65e680f4d7a8350`) in `| \`apps/p4/...\` | \`internal/...\` | ✅ / 🟡 / ⬜ / n/a |` format. Never put mutable line numbers in `PORT_MAP.md` targets, never mark `✅` without real existing repo files, and never add duplicate rows.
  - `docs/parity/DIVERGENCES.md` documents all intentional `n/a` divergences.
  - `docs/parity/ported-baseline.txt` is shrink-only: never lower the `✅` baseline count. Only bump it upward when new `✅` rows land.
  - Follow red -> green testing: write or extend failing unit/integration tests before implementing fixes or new ports, and run `make portmap-check`, `porter portmap-check --repo . --file proof/portmap.json`, 3-OS `go vet`, and `go test -race -count=1 ./...` (root + `cmd/piggy-desktop`).
  - Whenever Piggy lands parity or remediation commits, expect a corresponding `apps/piggy` submodule pointer bump and `PORT_MAP_P4.md` regeneration in `PiG`.
- Sign every commit with Michael Kinsy's SSH key and DCO (`git commit -S -s`).
