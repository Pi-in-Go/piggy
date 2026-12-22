# Pi-in-Go/piggy — Archived (Moved to Pi-in-Go/PiG)

> **This repository is archived and read-only.**
>
>  has been renamed to **PiG Roam** and consolidated directly into the  monorepo at:
> **[github.com/Pi-in-Go/PiG/tree/main/apps/pig-roam](https://github.com/Pi-in-Go/PiG/tree/main/apps/pig-roam)** (via  and ).
>
> Please open issues, pull requests, and releases there.

---

<h1 align="center">Piggy</h1>

<p align="center">
  Native Go desktop and web GUI for PiG, porting upstream Pi apps/p4 with dynamic harness skins.
</p>

<p align="center">
  <a href="https://github.com/Pi-in-Go/piggy/actions/workflows/ci.yml"><img src="https://github.com/Pi-in-Go/piggy/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <img src="https://img.shields.io/badge/Go-1.27+-00ADD8" alt="Go: 1.27+">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue" alt="License: MIT"></a>
  <br>
  <a href="https://github.com/earendil-works/pi"><img src="https://img.shields.io/badge/Upstream-pi%20apps/p4-8A2BE2" alt="Upstream: pi apps/p4"></a>
  <a href="https://pi-in-go.dev"><img src="https://img.shields.io/badge/PiG-pi--in--go.dev-25c99b" alt="PiG: pi-in-go.dev"></a>
</p>

---

Piggy is a single Go codebase that runs as a standalone web UI, a responsive mobile web UI, and a native desktop app (macOS, Windows, Linux via WebView) on top of [PiG](https://github.com/MichaelKinsy/PiG)'s `chord`, `durable`, `coding`, `ai`, and `env` packages.

## Quick start

```sh
go build ./cmd/piggy
./piggy
```

For the native desktop shell:

```sh
go -C cmd/piggy-desktop build .
```

## Layout

```text
cmd/piggy/             HTTP server and web UI entry point
cmd/piggy-desktop/     native desktop shell (mygo WebView)
internal/              Chord runtime, Durable sessions, Things world, HTTP API, web entry
skins/                 dynamic GUI skins (Hermes, OpenCode, DSH)
docs/parity/           machine-readable upstream inventory (*.jsonl) and handover
```

## Development

```sh
go test -count=1 ./...
```

## Upstream and license

Ported from [earendil-works/pi](https://github.com/earendil-works/pi) `apps/p4`. See [`provenance.json`](provenance.json) and [`docs/parity/inventory/`](docs/parity/inventory/) for pinned scope and parity status.
