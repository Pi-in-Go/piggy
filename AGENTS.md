# Piggy — Agent Working Rules

- Port upstream `earendil-works/pi` `apps/p4` (the single active generation; `apps/p3` was deleted upstream and `apps/p2` is legacy) cleanly into Go using `PiG`'s `chord`, `durable`, `coding`, and `ai` packages. **No designing out `apps/p4` features.**
- Native desktop shell uses `mygo` (`github.com/egoist/mygo` first; test if `Pi-in-Go/mygo-pig` needs any custom WebView / floating-caption / `host-bridge` hooks before deciding whether to drop the fork).
- Keep the web UI **embeddable and multi-harness-ready** (works standalone at `localhost:8799`, inside the `mygo` desktop window, and as a hosted web portal inside MainstAI replacing the `chat` nav tab without dropping multi-harness selection, durable session trees, credential/MCP OAuth slots, or mobile responsiveness).
- Sign every commit with Michael Kinsy's SSH key and DCO (`git commit -S -s`).
