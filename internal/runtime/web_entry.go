package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	nodesurfaces "github.com/MichaelKinsy/PiG/chord/nextnode/surfaces"
)

type webBaseFiles struct {
	Dir       string
	EntryPath string
	APIPath   string
	CSSPath   string
}

func ensureWebBaseFiles(dataDir string) (webBaseFiles, error) {
	dir := filepath.Join(dataDir, "web-base")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return webBaseFiles{}, fmt.Errorf("create web-base dir: %w", err)
	}
	files := webBaseFiles{
		Dir:       dir,
		EntryPath: filepath.Join(dir, "entry.ts"),
		APIPath:   filepath.Join(dir, "piggy-web-api.ts"),
		CSSPath:   filepath.Join(dir, "tokens.css"),
	}
	toWrite := []struct {
		path string
		body string
	}{
		{files.CSSPath, piggyWebTokensCSS},
		{files.APIPath, piggyWebAPITS},
		{files.EntryPath, piggyWebEntryTS},
	}
	for _, f := range toWrite {
		if err := writeFileIfChanged(f.path, []byte(f.body), 0o644); err != nil {
			return webBaseFiles{}, fmt.Errorf("write %s: %w", filepath.Base(f.path), err)
		}
	}
	return files, nil
}

func writeFileIfChanged(path string, data []byte, perm os.FileMode) error {
	if existing, err := os.ReadFile(path); err == nil && string(existing) == string(data) {
		return nil
	}
	return os.WriteFile(path, data, perm)
}

func renderPiggyWebPage(nonce string, assets nodesurfaces.PageAssets) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en" data-theme="dark"><head>`)
	b.WriteString(`<meta charset="utf-8">`)
	b.WriteString(`<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">`)
	b.WriteString(`<meta name="theme-color" content="#101c1a">`)
	b.WriteString(`<title>Piggy</title>`)
	b.WriteString(`<link rel="icon" type="image/png" href="/logo.png">`)
	b.WriteString(`<!-- PiG Brand Tokens: #101c1a / #25c99b -->`)
	b.WriteString(nodesurfaces.PageScripts(assets, nonce))
	b.WriteString(`</head><body><div id="piggy-root"></div></body></html>`)
	return b.String()
}

const defaultPiggyCoreWebTS = `import { defineFacet, escapeHtml } from "@piggy/app/v1/web";

export default defineFacet(({ registerView }) => {
	registerView({
		id: "piggy-core-status",
		slot: "chrome",
		title: "Runtime Status",
		order: 90,
		render(el, { state }) {
			const active = state.runtime?.chordActive ? "Chord Live" : "Standby";
			const plugins = Array.isArray(state.runtime?.plugins) ? state.runtime.plugins.length : 0;
			const dirty = Array.isArray(state.runtime?.dirtyPlugins) ? state.runtime.dirtyPlugins.length : 0;
			el.innerHTML = '<span class="pg-pill pg-pill-accent">' + escapeHtml(active) + '</span>' +
				'<span class="pg-pill">' + plugins + ' plugins' + (dirty > 0 ? ' · ' + dirty + ' dirty' : '') + '</span>';
		},
	});
});
`

const piggyWebTokensCSS = `/* Official PiG Brand Tokens (pig.dark / pig.light) */
:root,
[data-theme="dark"] {
  color-scheme: dark;
  --pg-bg: #101c1a;
  --pg-surface: #172824;
  --pg-surface-2: #1d342b;
  --pg-border: #30463e;
  --pg-text: #e8f4f0;
  --pg-text-muted: #a0b5ac;
  --pg-accent: #25c99b;
  --pg-accent-fg: #101c1a;
  --pg-danger: #f4948c;
  --pg-warn: #f0c674;
  --pg-radius: 10px;
  --pg-font-sans: -apple-system, BlinkMacSystemFont, "Inter", "Segoe UI", Roboto, sans-serif;
  --pg-font-mono: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
  --sans: var(--pg-font-sans);
  --mono: var(--pg-font-mono);
  /* Standard aliases used by @piggy/* apps/p4 plugins */
  --bg: #101c1a;
  --bg-elev: #172824;
  --bg-panel: #172824;
  --bg-hover: #1d342b;
  --border: #30463e;
  --text: #e8f4f0;
  --text-muted: #a0b5ac;
  --text-dim: #7f958c;
  --accent: #25c99b;
  --on-accent: #101c1a;
  --accent-soft: rgba(37, 201, 155, 0.16);
  --ok: #7fe0bf;
  --warn: #f0c674;
  --err: #f4948c;
  --diff-add-bg: #12342a;
  --diff-add-fg: #7fe0bf;
  --diff-del-bg: #3a2220;
  --diff-del-fg: #f4a19a;
  --diff-hunk-fg: #8fbaff;
}

[data-theme="light"] {
  color-scheme: light;
  --pg-bg: #ffffff;
  --pg-surface: #eef4f1;
  --pg-surface-2: #e2ede8;
  --pg-border: #dce5e0;
  --pg-text: #18302c;
  --pg-text-muted: #52645e;
  --pg-accent: #008567;
  --pg-accent-fg: #ffffff;
  --pg-danger: #b3261e;
  --pg-warn: #8a5a00;
  --bg: #ffffff;
  --bg-elev: #eef4f1;
  --bg-panel: #f3f7f5;
  --bg-hover: #e4eee9;
  --border: #dce5e0;
  --text: #18302c;
  --text-muted: #52645e;
  --text-dim: #6f827b;
  --sans: var(--pg-font-sans);
  --mono: var(--pg-font-mono);
  --accent: #008567;
  --on-accent: #ffffff;
  --accent-soft: rgba(0, 133, 103, 0.12);
  --ok: #0b6b50;
  --warn: #8a5a00;
  --err: #b3261e;
  --diff-add-bg: #e1f4ec;
  --diff-add-fg: #0b6b50;
  --diff-del-bg: #fde7e6;
  --diff-del-fg: #a8302a;
  --diff-hunk-fg: #1f55b3;
}
* { box-sizing: border-box; }
html, body {
  margin: 0;
  padding: 0;
  height: 100%;
  background: var(--pg-bg);
  color: var(--pg-text);
  font-family: var(--pg-font-sans);
  font-size: 14px;
  line-height: 1.45;
  -webkit-font-smoothing: antialiased;
}

#piggy-root {
  height: 100vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.pg-shell {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}
.pg-layout-host > .pg-slot-view,
.pg-layout-host .piggy-app-frame {
  height: 100% !important;
  min-height: 0;
}
.pg-chrome-host > .pg-slot-view[data-view-id="piggy-core-status"] {
  display: none;
}
.pg-chrome {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 14px;
  background: var(--pg-surface);
  border-bottom: 1px solid var(--pg-border);
  min-height: 48px;
  flex-shrink: 0;
}

.pg-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  font-weight: 700;
  letter-spacing: -0.01em;
}

.pg-brand img {
  width: 24px;
  height: 24px;
  border-radius: 6px;
}

.pg-nav {
  display: flex;
  align-items: center;
  gap: 6px;
}

.pg-chrome-slot {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.pg-body {
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr) 320px;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.pg-sidebar,
.pg-inspector {
  background: var(--pg-surface);
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: auto;
  padding: 12px;
  gap: 12px;
}

.pg-sidebar { border-right: 1px solid var(--pg-border); }
.pg-inspector { border-left: 1px solid var(--pg-border); }

.pg-main {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
  background: var(--pg-bg);
}

.pg-slot-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 0;
}

.pg-main-scroll {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.pg-composer-wrap {
  border-top: 1px solid var(--pg-border);
  background: var(--pg-surface);
  padding: 12px 16px;
  flex-shrink: 0;
}

.pg-btn {
  appearance: none;
  border: 1px solid var(--pg-border);
  background: var(--pg-surface-2);
  color: var(--pg-text);
  border-radius: 8px;
  padding: 6px 11px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color 120ms ease, background 120ms ease;
}
.pg-btn:hover { border-color: var(--pg-accent); }
.pg-btn-primary {
  background: var(--pg-accent);
  color: var(--pg-accent-fg);
  border-color: transparent;
  font-weight: 600;
}
.pg-btn-active {
  border-color: var(--pg-accent);
  color: var(--pg-accent);
}

.pg-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  background: var(--pg-surface-2);
  border: 1px solid var(--pg-border);
  color: var(--pg-text-muted);
}
.pg-pill-accent {
  color: var(--pg-accent);
  border-color: var(--pg-accent);
}

.pg-card {
  background: var(--pg-surface);
  border: 1px solid var(--pg-border);
  border-radius: var(--pg-radius);
  padding: 12px;
}

.pg-msg {
  padding: 10px 12px;
  border-radius: var(--pg-radius);
  border: 1px solid var(--pg-border);
  background: var(--pg-surface);
  white-space: pre-wrap;
  word-break: break-word;
}
.pg-msg-user {
  background: var(--pg-surface-2);
  border-color: var(--pg-accent);
}

.pg-input,
.pg-textarea,
.pg-select {
  width: 100%;
  background: var(--pg-bg);
  color: var(--pg-text);
  border: 1px solid var(--pg-border);
  border-radius: 8px;
  padding: 8px 10px;
  font: inherit;
}
.pg-textarea {
  resize: vertical;
  min-height: 68px;
}

.pg-pre {
  margin: 0;
  font-family: var(--pg-font-mono);
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-word;
  background: var(--pg-bg);
  border: 1px solid var(--pg-border);
  border-radius: 8px;
  padding: 10px;
  overflow: auto;
}

.pg-list-item {
  width: 100%;
  text-align: left;
  border: 1px solid transparent;
  background: transparent;
  color: var(--pg-text);
  padding: 7px 9px;
  border-radius: 8px;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.pg-list-item:hover,
.pg-list-item.active {
  background: var(--pg-surface-2);
  border-color: var(--pg-border);
}
.pg-muted { color: var(--pg-text-muted); font-size: 12px; }
@keyframes pg-pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.45; transform: scale(0.85); }
}
.pg-prose {
  font-size: 16px;
  line-height: 24px;
  overflow-wrap: anywhere;
}
.pg-prose p {
  margin: 0 0 16px;
  text-wrap: wrap;
}
.pg-prose p:last-child {
  margin-bottom: 0;
}
.pg-prose pre {
  margin: 24px 0;
  padding: 8px 14px;
  border-radius: 8px;
  background: var(--bg-elev);
  border: 0;
  font-family: var(--pg-font-mono);
  font-size: 14px;
  line-height: 20px;
  overflow-x: auto;
}
.pg-prose code {
  font-family: var(--pg-font-mono);
  font-size: 15px;
  line-height: 22.5px;
  background: var(--bg-elev);
  border: 0;
  border-radius: 5px;
  padding: 1px 5px;
}
.pg-prose pre code {
  background: transparent;
  border: 0;
  padding: 0;
  font-size: 14px;
  line-height: 20px;
}
.pg-prose h1, .pg-prose h2, .pg-prose h3, .pg-prose h4 {
  margin: 12px 0 8px;
  line-height: 1.3;
  color: var(--text);
  text-wrap: wrap;
}
.pg-prose h1:first-child, .pg-prose h2:first-child, .pg-prose h3:first-child, .pg-prose h4:first-child {
  margin-top: 0;
}
.pg-prose h2 { font-size: 21px; font-weight: 700; }
.pg-prose h3 { font-size: 18px; font-weight: 700; line-height: 24px; margin: 12px 0 12px; }
.pg-prose h4 { font-size: 17px; font-weight: 600; }
.pg-prose ul, .pg-prose ol {
  margin: 16px 0 24px;
  padding-left: 24px;
  font-size: 16px;
  line-height: 24px;
}
.pg-prose li { margin: 7px 0; }
.pg-prose blockquote {
  margin: 8px 0;
  padding: 4px 12px;
  border-left: 3px solid var(--accent);
  color: var(--text-muted);
  background: var(--bg-elev);
  border-radius: 0 6px 6px 0;
}
.pg-prose a {
  color: var(--accent);
  text-decoration: underline;
}
.pg-code {
  position: relative;
}
.pg-code-copy {
  position: absolute;
  top: 6px;
  right: 8px;
  background: var(--bg);
  color: var(--text-muted);
  border: 1px solid var(--border);
  border-radius: 5px;
  padding: 2px 7px;
  font-size: 10.5px;
  font-weight: 600;
  cursor: pointer;
  line-height: 1.3;
  opacity: 0;
  transition: opacity 120ms ease;
}
.pg-code:hover .pg-code-copy,
.pg-code:focus-within .pg-code-copy {
  opacity: 1;
}
.pg-code-copy:hover {
  color: var(--text);
  border-color: var(--accent);
}
.pg-view-error {
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid var(--err);
  background: rgba(244, 148, 140, 0.12);
  color: var(--err);
  font-size: 12.5px;
}
.pg-view-error details {
  margin-top: 6px;
}
.pg-view-error pre {
  margin: 6px 0 0;
  font-family: var(--mono);
  font-size: 11px;
  white-space: pre-wrap;
}
.piggy-home-tile {
  transition: border-color 140ms ease, background 140ms ease, transform 140ms ease;
}
.piggy-home-tile:hover {
  border-color: var(--accent) !important;
  background: var(--bg-hover) !important;
  transform: translateY(-1px);
}
.piggy-recent-row {
  transition: border-color 120ms ease, background 120ms ease;
}
.piggy-recent-row:hover {
  border-color: var(--border) !important;
  background: var(--bg-hover) !important;
}
.pg-prose table {
  width: 100%;
  border-collapse: collapse;
  margin: 24px 0 12px;
  font-size: 16px;
  line-height: 24px;
}
.pg-prose th, .pg-prose td {
  border: 0;
  border-bottom: 1px solid var(--border);
  padding: 8px 10px;
  vertical-align: top;
}
.pg-prose th {
  background: transparent;
  font-weight: 600;
  color: var(--text);
}
.pg-prose td[data-align="left"], .pg-prose th[data-align="left"] { text-align: left; }
.pg-prose td[data-align="center"], .pg-prose th[data-align="center"] { text-align: center; }
.pg-prose td[data-align="right"], .pg-prose th[data-align="right"] { text-align: right; }
.pg-prose th:not([data-align]), .pg-prose td:not([data-align]) { text-align: left; }
.pg-prose hr {
  border: 0;
  border-top: 1px solid var(--border);
  margin: 14px 0;
}
.pg-prose del {
  opacity: 0.72;
}
.pg-thought-details {
  align-self: flex-start;
  max-width: 100%;
  font-size: 14px;
  line-height: 20px;
  color: var(--text-muted);
}
.pg-thought-details > summary {
  list-style: none;
  cursor: pointer;
  color: var(--text-muted);
  font-size: 14px;
  line-height: 20px;
  font-weight: 500;
  user-select: none;
}
.pg-thought-details > summary::-webkit-details-marker { display: none; }
.pg-activity-ticker {
  align-self: flex-start;
  width: 100%;
  border: 0;
  background: transparent;
  padding: 0;
}
.pg-activity-ticker > summary {
  list-style: none;
  cursor: pointer;
  font-size: 14px;
  line-height: 20px;
  font-weight: 500;
  color: var(--text-muted);
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  padding: 2px 0;
  user-select: none;
}
.pg-activity-ticker > summary::-webkit-details-marker { display: none; }
.pg-ticker-icon {
  display: inline-flex;
  flex: none;
  width: 16px;
  height: 16px;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
.pg-ticker-words {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pg-ticker-failures {
  color: var(--err);
  flex: none;
}
.pg-ticker-chevron {
  display: inline-flex;
  flex: none;
  width: 16px;
  height: 16px;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
  transition: transform 120ms ease;
}
.pg-activity-ticker[open] > summary .pg-ticker-chevron {
  transform: rotate(180deg);
}
.pg-activity-ticker-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 6px;
}
.pg-call-card {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding-left: 12px;
  min-width: 0;
}
.pg-call-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  font-size: 14px;
  line-height: 20px;
}
.pg-call-words {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--pg-font-mono);
  color: var(--text);
}
.pg-call-status {
  flex: none;
  color: var(--text-muted);
  font-size: 13px;
}
.pg-call-card[data-status="error"] .pg-call-status,
.pg-call-card[data-status="interrupted"] .pg-call-status {
  color: var(--err);
}
.pg-call-detail {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.pg-call-caption {
  margin: 0;
  color: var(--text-muted);
  font-size: 12px;
  line-height: 16px;
}
.pg-call-snippet {
  margin: 0;
  padding: 8px 10px;
  border-radius: 8px;
  background: var(--bg-elev);
  color: var(--text);
  font-family: var(--pg-font-mono);
  font-size: 12.5px;
  line-height: 1.45;
  max-height: 220px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
}
.pg-call-diff {
  border-radius: 8px;
  background: var(--bg-elev);
  padding: 6px 0;
  font-family: var(--pg-font-mono);
  font-size: 12px;
  line-height: 1.45;
  max-height: 240px;
  overflow: auto;
}
.pg-diff-line {
  display: flex;
  align-items: flex-start;
  padding: 0 10px;
  color: var(--text-muted);
}
.pg-diff-line.add {
  background: var(--diff-add-bg);
  color: var(--diff-add-fg);
}
.pg-diff-line.del {
  background: var(--diff-del-bg);
  color: var(--diff-del-fg);
}
.pg-diff-line.hunk {
  color: var(--diff-hunk-fg);
  font-weight: 600;
}
.pg-composer-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 6px;
}
.pg-composer-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 100%;
  padding: 3px 8px;
  border-radius: 8px;
  background: var(--bg-hover);
  border: 1px solid var(--border);
  color: var(--text);
  font-size: 12px;
  line-height: 16px;
}
.pg-composer-chip-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 240px;
}
.pg-composer-chip-x {
  border: 0;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
  padding: 0 2px;
  font-size: 13px;
  line-height: 1;
}
.pg-composer-notice {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 7px 10px;
  border-radius: 8px;
  background: rgba(244, 148, 140, 0.14);
  border: 1px solid var(--err);
  color: var(--err);
  font-size: 12.5px;
  line-height: 18px;
}
.pg-user-quote {
  margin: 0 0 6px;
  padding: 4px 10px;
  border-left: 2px solid var(--accent);
  color: var(--text-muted);
  font-size: 13.5px;
  line-height: 1.45;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.pg-skeleton-row {
  height: 14px;
  border-radius: 6px;
  background: var(--bg-elev);
  animation: pg-pulse 1.2s ease-in-out infinite;
}
.pg-rail-row-actions {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  opacity: 0;
  flex-shrink: 0;
  transition: opacity 100ms ease;
}
.pg-rail-row-wrap:hover .pg-rail-row-actions,
.pg-rail-row-wrap:focus-within .pg-rail-row-actions,
.pg-rail-row-wrap[data-pinned="true"] .pg-rail-row-actions {
  opacity: 1;
}
.pg-rail-icon-btn {
  border: 0;
  background: transparent;
  color: var(--text-dim);
  border-radius: 5px;
  padding: 2px 4px;
  font-size: 11px;
  cursor: pointer;
  line-height: 1;
}
.pg-rail-icon-btn:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.pg-rail-icon-btn.pinned {
  color: var(--accent);
}
.pg-rail-icon-btn.danger:hover {
  color: var(--err);
}
.pg-answer-icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
  padding: 0;
}
.pg-answer-icon-btn:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.pg-marker-row {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;
  color: var(--text-dim);
  margin: 4px 0;
}
.pg-marker-row[data-rules="true"]::before,
.pg-marker-row[data-rules="true"]::after {
  content: "";
  flex: 1;
  height: 1px;
  background: var(--border);
}
.pg-streaming-cursor::after {
  content: "▍";
  display: inline-block;
  margin-left: 2px;
  color: var(--accent);
  animation: pg-pulse 0.9s ease-in-out infinite;
}
.pg-approval-dock {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 16px;
  border-top: 1px solid var(--border);
  background: var(--bg-elev);
}
.pg-approval-card {
  max-width: 780px;
  width: 100%;
  margin: 0 auto;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--accent);
  background: var(--bg);
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.pg-approval-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.pg-approval-btn {
  border-radius: 7px;
  padding: 4px 10px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  border: 1px solid var(--border);
  background: var(--bg-elev);
  color: var(--text);
}
.pg-approval-btn-primary {
  background: var(--accent);
  color: var(--on-accent);
  border-color: var(--accent);
}
.pg-approval-btn-danger {
  color: var(--err);
  border-color: var(--err);
}

@media (max-width: 980px) {
  .pg-body { grid-template-columns: 1fr; }
  .pg-sidebar, .pg-inspector { display: none; }
}
@media (max-width: 768px) {
  .piggy-chrome-bar {
    min-height: 64px !important;
    height: 64px !important;
    padding-left: 12px !important;
    padding-right: 12px !important;
    gap: 6px !important;
  }
  .piggy-chrome-bar [data-connection="connected"],
  .piggy-chrome-bar [data-piggy-apply-pill],
  .piggy-chrome-bar [data-piggy-inspector-btn],
  .piggy-chrome-bar .piggy-chrome-toolbar-slot,
  .piggy-chrome-bar .piggy-mobile-toggle,
  .piggy-chrome-bar .piggy-breadcrumb > *:not(.piggy-session-badge) {
    display: none !important;
  }
  .piggy-chrome-bar .piggy-breadcrumb {
    display: flex !important;
    flex: 1 !important;
    min-width: 0 !important;
  }
  .piggy-chrome-bar .piggy-session-badge {
    max-width: 100% !important;
    font-size: 15px !important;
    min-height: 44px !important;
  }
  .piggy-chrome-bar nav[aria-label="App switcher"] {
    display: none !important;
  }
  .piggy-chrome-bar [data-piggy-brand] {
    flex-shrink: 0 !important;
  }
  .piggy-chrome-bar [data-piggy-brand] span {
    font-size: 14px !important;
  }
  .pg-prose th, .pg-prose td {
    padding: 8px 6px !important;
  }
  .pg-prose th {
    padding-block: 20px !important;
  }
  .piggy-session-header {
    padding: 8px 16px 4px !important;
    border-bottom: 0 !important;
  }
  .piggy-session-header .pg-mobile-rail-btn {
    display: inline-flex !important;
    width: 32px !important;
    height: 32px !important;
  }
  .piggy-session-header [data-piggy-pill],
  .piggy-session-header [data-piggy-inspector-toggle],
  .piggy-session-header .piggy-transcript-header-ext {
    display: none !important;
  }
  .pg-transcript-timeline {
    padding: 4px 28px 0 !important;
    gap: 16px !important;
  }
  .pg-answer-icon-btn {
    width: 44px !important;
    height: 44px !important;
  }
  .pg-composer-outer {
    padding: 8px 28px 16px !important;
  }
  .pg-composer-box {
    min-height: 82px !important;
    align-items: flex-end !important;
    padding: 12px 14px !important;
  }
  .pg-composer-toolbar {
    flex-wrap: nowrap !important;
    overflow-x: auto !important;
  }
  .pg-composer-toolbar select {
    max-width: 145px !important;
    font-size: 11.5px !important;
    padding: 2px 6px !important;
  }
  .pg-composer-toolbar span {
    display: none !important;
  }
}
.pg-state-box,
.pg-transcript-denied {
  display: flex;
  flex-direction: column;
  gap: 12px;
  inline-size: 100%;
  max-inline-size: 744px;
  margin: 0 auto;
  padding: 24px;
  box-sizing: border-box;
}
.pg-transcript-denied {
  color: var(--text-muted);
  font-size: 14px;
}
.pg-failed-notice {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px solid var(--err);
  background: rgba(244, 148, 140, 0.12);
  color: var(--err);
  font-size: 13px;
}
.pg-failed-notice-detail {
  color: var(--text-muted);
  overflow-wrap: anywhere;
}
.pg-mobile-rail-btn {
  display: none;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--text);
  cursor: pointer;
  font-size: 18px;
  flex-shrink: 0;
}
.pg-mobile-rail-btn:hover {
  background: var(--bg-hover);
}
/* Shared Things UI Primitives (upstream apps/p4/plugins/things/) */
.pg-sheet-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  background: rgba(0, 0, 0, 0.55);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.pg-sheet-backdrop[data-narrow="true"] {
  align-items: flex-end;
  padding: 0;
}
.pg-sheet-frame {
  display: flex;
  flex-direction: column;
  gap: 12px;
  background: var(--bg-elev);
  color: var(--text);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 16px;
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.45);
  outline: none;
}
.pg-sheet-frame[data-sheet-frame="modal"] {
  inline-size: min(40rem, 100%);
  max-block-size: 85dvh;
}
.pg-sheet-frame[data-sheet-frame="drawer"] {
  --drawer-top: max(
    var(--safe-area-inset-top, 0px),
    calc(var(--titlebar-area-y, 0px) + var(--titlebar-area-height, 0px))
  );
  inline-size: 100%;
  block-size: calc(100dvh - var(--drawer-top));
  border: none;
  border-radius: 0;
}
.pg-sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-shrink: 0;
}
.pg-sheet-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text);
}
.pg-sheet-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}
.pg-sheet-close:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.pg-sheet-body {
  flex: 1;
  min-block-size: 0;
  overflow: auto;
  margin-inline: -16px;
  padding-inline: 16px;
}
.pg-things-empty {
  margin: auto;
  max-width: 400px;
  width: 100%;
  padding: 28px 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 10px;
  color: var(--text-muted);
}
.pg-things-empty-icon {
  color: var(--text-dim);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.pg-things-empty-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text);
}
.pg-things-empty-desc {
  margin: 0;
  font-size: 13.5px;
  color: var(--text-muted);
}
.pg-things-rename {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.pg-things-rename-row {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  flex-wrap: wrap;
}
.pg-things-rename-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
  min-width: 140px;
}
.pg-things-rename-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-muted);
}
.pg-things-rename-input {
  width: 100%;
  box-sizing: border-box;
  padding: 6px 9px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
  font-size: 13px;
  outline: none;
}
.pg-things-rename-input:focus {
  border-color: var(--accent);
}
.pg-things-rename-btn {
  padding: 6px 12px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  flex-shrink: 0;
}
.pg-things-rename-btn:disabled {
  opacity: 0.5;
  cursor: default;
}
.pg-things-error {
  margin: 0;
  color: var(--err);
  font: var(--semantic-typography-ui-secondary, 400 13px/1.4 var(--pg-font-ui, system-ui, sans-serif));
}
.pg-sender-line {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-muted);
  margin-bottom: 2px;
}
.pg-queued-row {
  opacity: 0.68;
}
.pg-queued-footer {
  font-size: 11.5px;
  color: var(--text-dim);
  margin-top: 2px;
}
.pg-rail-level-row {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 2px 4px;
}
.pg-rail-fold-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: var(--text-dim);
  cursor: pointer;
  padding: 0;
  flex-shrink: 0;
}
.pg-rail-fold-btn:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.pg-rail-plus-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--text-dim);
  cursor: pointer;
  padding: 0;
  flex-shrink: 0;
}
.pg-rail-plus-btn:hover {
  background: var(--bg-hover);
  color: var(--accent);
}
/* PaneLayout phone chips, pointer drag ghost & drop preview (apps/p4/plugins/layout/pane-chips.module.css:4-38, pane-drag.ts) */
.pg-pane-chips-form {
  flex: 1 1 auto;
  min-block-size: 0;
  min-inline-size: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.pg-pane-chips-bar {
  display: flex;
  flex: none;
  align-items: center;
  gap: 6px;
  overflow-x: auto;
  padding: 4px 8px;
  border-block-end: 1px solid var(--border);
  scrollbar-width: none;
}
.pg-pane-chips-bar::-webkit-scrollbar {
  display: none;
}
.pg-pane-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 9px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-muted);
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
  flex-shrink: 0;
}
.pg-pane-chip[data-active] {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 600;
}
.pg-pane-chip-btn {
  border: 0;
  background: transparent;
  color: inherit;
  font: inherit;
  cursor: pointer;
  padding: 1px 0;
}
.pg-pane-chip-close {
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
  padding: 0 2px;
  font-size: 12px;
  line-height: 1;
  opacity: 0.75;
}
.pg-pane-chips-body {
  container-type: inline-size;
  flex: 1 1 auto;
  min-block-size: 0;
  overflow: auto;
  display: flex;
  flex-direction: column;
  touch-action: pan-y pinch-zoom;
  background: var(--bg);
}
.pg-pane-chips-body * {
  touch-action: pan-y pinch-zoom;
}
.pg-pane-ghost {
  position: fixed;
  z-index: 80;
  pointer-events: none;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--accent);
  background: var(--bg-elev);
  color: var(--accent);
  font-size: 12px;
  font-weight: 600;
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.35);
  transform: translate(10px, 10px);
}
.pg-pane-drop-overlay {
  position: absolute;
  pointer-events: none;
  z-index: 20;
  background: var(--accent-soft);
  border: 2px solid var(--accent);
  border-radius: 6px;
}
.pg-pane-tab-insert {
  width: 2px;
  height: 22px;
  background: var(--accent);
  border-radius: 1px;
  flex-shrink: 0;
}
/* Coding project screen & New project form (apps/p4/plugins/coding/project-screen.tsx, new-project.tsx) */
.pg-project-screen {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 22px;
  max-width: 720px;
}
.pg-project-header {
  display: flex;
  align-items: center;
  gap: 10px;
}
.pg-project-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: var(--text);
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pg-project-folder {
  margin: 0;
  font-size: 13px;
  color: var(--text-muted);
  font-family: var(--mono);
}
.pg-project-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.pg-form-stack {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.pg-form-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.pg-form-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-muted);
}
.pg-form-input {
  width: 100%;
  box-sizing: border-box;
  padding: 7px 10px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
  font-size: 13px;
  outline: none;
}
.pg-form-input:focus {
  border-color: var(--accent);
}
.pg-form-desc {
  font-size: 11.5px;
  color: var(--text-dim);
}
.pg-btn-primary {
  padding: 7px 14px;
  border-radius: 7px;
  border: 0;
  background: var(--accent);
  color: var(--on-accent);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}
.pg-btn-primary:disabled {
  opacity: 0.45;
  cursor: default;
}
.pg-btn-secondary {
  padding: 6px 12px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}
.pg-btn-danger {
  padding: 6px 12px;
  border-radius: 7px;
  border: 1px solid var(--err);
  background: transparent;
  color: var(--err);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}
.pg-sign-out-error {
  margin: 4px 0 0;
  color: var(--err);
  font-size: 11.5px;
}
.pg-move-dialog {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.pg-move-level {
  display: flex;
  flex-direction: column;
  gap: 6px;
  align-self: stretch;
}
.pg-move-level-bar {
  display: flex;
  align-items: center;
  gap: 6px;
}
.pg-move-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.pg-move-row {
  display: flex;
  align-items: center;
  gap: 6px;
}
.pg-move-destination {
  flex: 1 1 auto;
  justify-content: flex-start;
  text-align: left;
}
.pg-move-confirm {
  align-self: flex-start;
}
.pg-move-report {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: var(--text);
}
.pg-move-option {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--text);
  cursor: pointer;
}
.pg-move-dialog[data-narrow] li,
.pg-move-dialog[data-narrow] button {
  min-block-size: 48px;
}
.pg-moved-notice {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--bg-elev);
  color: var(--text);
  font-size: 13px;
}
[data-things-drop="allowed"] {
  outline: 1px dashed var(--accent);
}
[data-things-drop="refused"] {
  opacity: 0.5;
}
[data-things-drop-over] {
  outline: 2px solid var(--accent);
  background: var(--accent-soft);
}
.pg-transcript-images {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
  margin-top: 6px;
}
.pg-transcript-images[data-lone="true"] {
  grid-template-columns: minmax(0, 1fr);
}
.pg-transcript-image-cell {
  position: relative;
  overflow: hidden;
  border-radius: 8px;
  background: var(--bg-elev);
  aspect-ratio: 1 / 1;
}
.pg-transcript-images[data-lone="true"] .pg-transcript-image-cell {
  aspect-ratio: auto;
}
.pg-transcript-image-cell img {
  width: 100%;
  height: 100%;
  max-height: 480px;
  object-fit: cover;
  display: block;
}
.pg-transcript-image-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.55);
  color: #fff;
  font-size: 16px;
  font-weight: 600;
}
.pg-transcript-gap {
  text-align: center;
  padding: 8px 0;
  font-size: 12px;
  color: var(--text-muted);
}
.pg-admin-body {
  flex: 1;
  min-height: 0;
  display: flex;
  gap: 12px;
  overflow: hidden;
}
.pg-admin-tree {
  width: 228px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg-elev);
  overflow-y: auto;
}
.pg-admin-tree-title {
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-dim);
}
.pg-admin-tree-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.pg-admin-tree-children {
  list-style: none;
  margin: 2px 0 0 14px;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.pg-admin-tree-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 5px 8px;
  border-radius: 7px;
  font-size: 12.5px;
  color: var(--text);
  cursor: grab;
  user-select: none;
}
.pg-admin-tree-row:hover {
  background: var(--bg-hover);
}
.pg-admin-tree-err {
  margin: 0;
  font-size: 12px;
  color: var(--err);
}
/* Things SettingsView, AddThing, PartyPicker, PersonView, GroupView */
/* Upstream: apps/p4/plugins/things/{page-parts.module.css,people-pages.module.css} */
.pg-things-part {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.pg-things-section {
  border-bottom: 1px solid var(--border);
  padding: 8px 0;
}
.pg-things-section-toggle {
  cursor: pointer;
  font-size: 14px;
  font-weight: 600;
  color: var(--text);
  list-style: none;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 2px;
}
.pg-things-section-fields {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 8px 2px 4px;
}
.pg-things-fields {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.pg-things-seg {
  display: inline-flex;
  gap: 4px;
  padding: 3px;
  border-radius: 8px;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  width: fit-content;
}
.pg-things-seg-btn {
  border: 0;
  background: transparent;
  color: var(--text-muted);
  border-radius: 6px;
  padding: 4px 12px;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}
.pg-things-seg-btn[aria-pressed="true"] {
  background: var(--accent-soft);
  color: var(--accent);
}
.pg-things-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.pg-things-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.pg-things-row-btn {
  width: 100%;
  text-align: left;
  padding: 6px 10px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--bg-elev);
  color: var(--text);
  font-size: 13px;
  cursor: pointer;
}
.pg-things-row-btn:hover:not(:disabled) {
  background: var(--bg-hover);
  border-color: var(--accent);
}
.pg-things-row-btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.pg-things-faded {
  margin: 0;
  font-size: 13px;
  color: var(--text-muted);
}
.pg-things-fixed {
  margin: 0;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--text-muted);
}
.pg-things-btn-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.pg-things-btn-danger {
  padding: 6px 12px;
  border-radius: 7px;
  border: 1px solid var(--err);
  background: transparent;
  color: var(--err);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}
.pg-things-btn-danger:hover:not(:disabled) {
  background: rgba(244, 148, 140, 0.14);
}
.pg-things-btn-danger:disabled {
  opacity: 0.55;
  cursor: default;
}
.pg-things-group-head {
  margin: 4px 0 2px;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--text-muted);
}
.pg-things-plugin-head {
  margin: 2px 0;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--text-dim);
}
.pg-things-check-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--text);
  cursor: pointer;
}
.pg-things-person-page,
.pg-things-group-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.pg-things-page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: var(--text);
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.pg-things-page-desc {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 13px;
  color: var(--text-muted);
}
.pg-things-members-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.pg-things-link-btn {
  border: 0;
  background: transparent;
  color: var(--accent);
  font: inherit;
  font-weight: 600;
  cursor: pointer;
  padding: 2px 0;
  text-align: left;
}
.pg-things-link-btn:hover {
  text-decoration: underline;
}
.pg-things-touch {
  min-height: 48px;
  display: inline-flex;
  align-items: center;
}
.pg-things-gear-btn {
  border: 0;
  background: transparent;
  color: var(--text-muted);
  border-radius: 6px;
  padding: 2px 6px;
  font-size: 12px;
  cursor: pointer;
  flex-shrink: 0;
}
.pg-things-gear-btn:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.pg-things-cell[data-look="inherited"] {
  color: var(--text-muted);
}
.pg-things-cell[data-look="withheld"] {
  color: var(--err);
}
.pg-things-cell[data-look="locked"] {
  color: var(--text-muted);
}
.pg-things-nested {
  padding-inline-start: 16px;
}
.pg-things-make-popover {
  position: fixed;
  z-index: 950;
  min-width: 240px;
  max-width: min(360px, 92vw);
  max-height: 70vh;
  overflow-y: auto;
  padding: 12px;
  border-radius: 10px;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.35);
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.pg-things-make-title {
  margin: 0;
  font-size: 13px;
  font-weight: 700;
  color: var(--text);
}
.pg-things-fold-summary {
  cursor: pointer;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-muted);
  list-style: none;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 2px;
}
.pg-things-fold-chev {
  display: inline-block;
  transition: transform 0.15s ease;
}
details[open] > .pg-things-fold-summary .pg-things-fold-chev {
  transform: rotate(90deg);
}
.pg-things-row[data-narrow] {
  flex-wrap: wrap;
  min-height: 48px;
}
`

const piggyWebAPITS = `// @piggy/app/v1/web — Browser Plugin API for Piggy Chord AppWeb.
export type SlotName =
  | "chrome"
  | "layout"
  | "home"
  | "sidebar"
  | "main"
  | "inspector"
  | "transcript"
  | "composer";

export interface HarnessInfo {
  id: string;
  name: string;
  binaryPath: string;
  available?: boolean;
  version?: string;
  thinkingLevels?: string[];
}

export interface SessionInfo {
  id: string;
  harness: string;
  cwd: string;
  path?: string;
  filePath?: string;
  title?: string;
  project?: string;
  updatedAt?: string;
  messageCount?: number;
}

export interface ModelInfo {
  id: string;
  provider?: string;
  model?: string;
  context?: string;
  contextWindow?: number;
  maxOut?: string;
  thinking?: boolean;
  images?: boolean;
}
export interface DurableConversation {
  id: string;
  parentId?: string;
  forkEntryId?: string;
  cwd?: string;
  entryCount: number;
  createdAt?: string;
  updatedAt?: string;
  title?: string;
  active?: boolean;
  archived?: boolean;
  pinned?: boolean;
}

export interface TerminalInfo {
  id: string;
  cwd: string;
  shell?: string;
  cols: number;
  rows: number;
  createdAt: string;
}
export interface OpenTerminalResult {
  id: string;
  wsUrl: string;
  terminal: TerminalInfo;
}
export interface TokenUsage {
  input?: number;
  output?: number;
  cacheRead?: number;
  cacheWrite?: number;
}

export interface RetryInfo {
  attempt: number;
  nextAt?: string;
  message?: string;
}

export interface DiffStats {
  additions: number;
  deletions: number;
  files?: number;
}

export interface ToolDiagnostic {
  file?: string;
  line?: number;
  message: string;
  severity?: string;
}

export interface ToolCallItem {
  id?: string;
  name: string;
  input?: string;
  inputParts?: any[];
  output?: string;
  outputParts?: any[];
  status?: string;
  metadata?: Record<string, any>;
  diffStats?: DiffStats;
  diagnostics?: ToolDiagnostic[];
  childSessionId?: string;
  startedAt?: string;
  endedAt?: string;
}
export interface InteractiveOption {
  id: string;
  label: string;
  description?: string;
}

export interface PendingRequest {
  id: string;
  runId: string;
  kind: "approval" | "clarify" | "question" | "form" | "elicitation";
  title?: string;
  prompt?: string;
  toolName?: string;
  toolArgs?: string;
  options?: InteractiveOption[];
  schema?: Record<string, any>;
  allowCustom?: boolean;
  createdAt?: string;
}

export interface ContextUsage {
  used: number;
  window: number;
}

export interface ChatMessage {
  id: string;
  entryId?: string;
  kind?: "user" | "assistant" | "shell" | "notice" | "compaction" | "error" | "retry";
  role: "user" | "assistant" | "system";
  content: string;
  harness?: string;
  timestamp: string;
  streaming?: boolean;
  thinking?: string;
  tokens?: TokenUsage;
  cost?: number;
  durationMs?: number;
  retry?: RetryInfo;
  toolCalls?: ToolCallItem[];
}

export interface ShellState {
  theme: "dark" | "light";
  activeRoute: string;
  activeHarness: string;
  models: ModelInfo[];
  activeModel: string;
  thinkingLevels?: string[];
  thinkingLevel?: string;
  contextUsage?: ContextUsage;
  sessionTokens?: TokenUsage;
  cwd: string;
  harnesses: HarnessInfo[];
  sessions: SessionInfo[];
  durableConversations: DurableConversation[];
  activeDurableId: string | null;
  activeSessionId: string | null;
  activeSessionPath: string | null;
  activeSessionTitle: string | null;
  messages: ChatMessage[];
  streaming: boolean;
  loadingSession?: boolean;
  sessionStartedAt?: string;
  parentSessionId?: string;
  activeRunId: string | null;
  pendingRequests: PendingRequest[];
  runtime: any | null;
  workspaceFiles: string[];
  selectedFile: string | null;
  selectedFileContent: string | null;
  gitDiff: string;
  inspectorTab: "files" | "diff" | "plugins";
  applying: boolean;
  lastApplyMessage: string;
  lastApplySteps: string[];
  hotReloadCount: number;
  loadedPlugins: string[];
  activeSkin: string | null;
  missingHarness: string | null;
}
export interface ViewContext {
  shell: PiggyShell;
  state: ShellState;
  slot: SlotName;
  pluginName: string;
}

export interface ViewSpec {
  id: string;
  slot: SlotName;
  title: string;
  order?: number;
  render(el: HTMLElement, ctx: ViewContext): void | (() => void);
}
export interface ToolCardSpec {
  id: string;
  match: (toolName: string) => boolean;
  order?: number;
  render: (
    el: HTMLElement,
    tool: { id: string; name: string; args: string; result: string; status: "running" | "ok" | "err" }
  ) => void | (() => void);
}
export interface PaletteActionSpec {
  id: string;
  label: string;
  category: string;
  shortcut?: string;
  keywords?: string;
  run: () => void;
}

export interface ShortcutHelpSpec {
  group: string;
  keys: string;
  description: string;
}

export interface ChromeToolbarItemSpec {
  id: string;
  order?: number;
  render: (el: HTMLElement, shell: PiggyShell) => void | (() => void);
}

export interface CodingInspectorTabSpec {
  id: string;
  label: string;
  order?: number;
  render: (el: HTMLElement, ctx: { shell: PiggyShell; cwd: string }) => void | (() => void);
}

export interface SessionSidebarExtSpec {
  id: string;
  order?: number;
  decorateRow?: (rowEl: HTMLElement, session: { id: string; kind: "session" | "durable" }, onChange: () => void) => void;
  sortPriority?: (sessionId: string) => number;
  isPinned?: (sessionId: string) => boolean;
  decorateSearch?: (searchWrap: HTMLElement, searchInput: HTMLInputElement, onChange: () => void) => {
    updateCount?: (shown: number, total: number, query: string) => void;
    dispose?: () => void;
  } | void;
  onSidebarKeydown?: (ev: KeyboardEvent, searchInput: HTMLInputElement, onChange: () => void) => boolean | void;
}

export interface ComposerSuggestionItem {
  kind: string;
  label: string;
  detail: string;
  instant?: boolean;
  run?: () => void;
  insertText?: string;
  replaceStart?: number;
  replaceEnd?: number;
}

export interface ComposerExtSpec {
  id: string;
  order?: number;
  getSuggestions?: (
    val: string,
    cursor: number,
    ctx: { shell: PiggyShell; refresh: () => void }
  ) => { header: string; items: ComposerSuggestionItem[] } | null;
  onBeforeSubmit?: (text: string, ctx: { shell: PiggyShell }) => boolean | void;
  onSubmitted?: (text: string) => void;
  onKeyDown?: (ev: KeyboardEvent, textarea: HTMLTextAreaElement, resize: () => void) => boolean | void;
}

export interface TranscriptHeaderExtSpec {
  id: string;
  order?: number;
  mountHeader?: (
    rightContainer: HTMLElement,
    bannerContainer: HTMLElement,
    ctx: { shell: PiggyShell; onFilterChange: (query: string) => void }
  ) => {
    setActive?: (hasActive: boolean) => void;
    updateMatchCount?: (count: number, query: string) => void;
    dispose?: () => void;
  } | void;
  mountSettings?: (
    settingsContainer: HTMLElement,
    ctx: { shell: PiggyShell; getDurableId: () => string; showMessage: (msg: string) => void }
  ) => void | (() => void);
}
export interface SkinRouteSpec {
  id: string;
  label: string;
  render(el: HTMLElement, ctx: ViewContext): void | (() => void);
}

export interface SkinSpec {
  id: string;
  label: string;
  description?: string;
  harnessId?: string;
  tokens?: {
    dark?: Record<string, string>;
    light?: Record<string, string>;
  };
  css?: string;
  slots?: Partial<Record<SlotName, (el: HTMLElement, ctx: ViewContext) => void | (() => void)>>;
  routes?: SkinRouteSpec[];
}

export interface SkinInfo {
  id: string;
  label: string;
  description?: string;
  harnessId?: string;
  pluginName: string;
  slots: SlotName[];
  routes: Array<{ id: string; label: string }>;
}

export interface BrandMarkOptions {
  compact?: boolean;
  onClick?: () => void;
}


export interface FacetHost {
  shell: PiggyShell;
  registerView: (spec: ViewSpec) => () => void;
  registerTheme: (tokens: Record<string, string>) => () => void;
  registerToolCard: (spec: ToolCardSpec) => () => void;
  registerPaletteAction: (action: PaletteActionSpec) => () => void;
  registerShortcutHelp: (group: string, keys: string, description: string) => () => void;
  registerChromeToolbarItem: (spec: ChromeToolbarItemSpec) => () => void;
  registerCodingInspectorTab: (spec: CodingInspectorTabSpec) => () => void;
  registerSessionSidebarExt: (spec: SessionSidebarExtSpec) => () => void;
  registerComposerExt: (spec: ComposerExtSpec) => () => void;
  registerTranscriptHeaderExt: (spec: TranscriptHeaderExtSpec) => () => void;
  registerSkin: (spec: SkinSpec) => () => void;
  onDispose: (fn: () => void) => void;
}

export interface PiggyShell {
  hotReloadCount: number;
  registerView(spec: ViewSpec): () => void;
  registerTheme(tokens: Record<string, string>): () => void;
  registerToolCard(spec: ToolCardSpec): () => void;
  getToolCard(toolName: string): ToolCardSpec | null;
  registerEntryRenderer(spec: { kind: string; render: (el: HTMLElement, entry: any) => void }): () => void;
  getEntryRenderer(kind: string): ((el: HTMLElement, entry: any) => void) | null;
  registerPaletteAction(action: PaletteActionSpec): () => void;
  getPaletteActions(): Array<PaletteActionSpec & { pluginName: string }>;
  registerShortcutHelp(group: string, keys: string, description: string): () => void;
  getShortcutHelps(): Array<ShortcutHelpSpec & { pluginName: string }>;
  registerChromeToolbarItem(spec: ChromeToolbarItemSpec): () => void;
  getChromeToolbarItems(): Array<ChromeToolbarItemSpec & { pluginName: string }>;
  registerCodingInspectorTab(spec: CodingInspectorTabSpec): () => void;
  getCodingInspectorTabs(): Array<CodingInspectorTabSpec & { pluginName: string }>;
  registerSessionSidebarExt(spec: SessionSidebarExtSpec): () => void;
  getSessionSidebarExts(): Array<SessionSidebarExtSpec & { pluginName: string }>;
  registerComposerExt(spec: ComposerExtSpec): () => void;
  getComposerExts(): Array<ComposerExtSpec & { pluginName: string }>;
  registerTranscriptHeaderExt(spec: TranscriptHeaderExtSpec): () => void;
  getTranscriptHeaderExts(): Array<TranscriptHeaderExtSpec & { pluginName: string }>;
  registerSkin(spec: SkinSpec): () => void;
  listSkins(): SkinInfo[];
  getActiveSkin(): SkinInfo | null;
  setActiveSkin(skinId: string | null): void;
  renderBrandMark(container?: HTMLElement, opts?: BrandMarkOptions): HTMLElement;
  getViews(slot?: SlotName): Array<ViewSpec & { pluginName: string }>;
  getState(): ShellState;
  setState(patch: Partial<ShellState> | ((prev: ShellState) => Partial<ShellState>)): void;
  subscribe(fn: (state: ShellState) => void): () => void;
  apiFetch<T = any>(path: string, opts?: RequestInit): Promise<T>;
  applyPlugins(): Promise<any>;
  refreshData(): Promise<void>;
  refreshDurableConversations(): Promise<DurableConversation[]>;
  selectDurableConversation(conv: DurableConversation | string): Promise<void>;
  createDurableConversation(opts?: { title?: string; model?: string; cwd?: string }): Promise<DurableConversation | null>;
  forkDurableConversation(conversationId: string, entryId: string): Promise<DurableConversation | null>;
  renameSession(id: string, title: string): Promise<DurableConversation | null>;
  archiveSession(id: string, archived?: boolean): Promise<DurableConversation | null>;
  pinSession(id: string, pinned?: boolean): Promise<DurableConversation | null>;
  deleteSession(id: string): Promise<void>;
  compactSession(id: string, summary?: string): Promise<any>;
  revertTurn(id: string, entryId: string): Promise<DurableConversation | null>;
  forkSession(sessionId: string, entryId?: string): Promise<DurableConversation | null>;
  exportSession(sessionId: string, format?: "markdown" | "json"): Promise<string>;
  uploadAttachment(file: File, opts?: { onProgress?: (pct: number) => void }): Promise<{ id: string; name: string; path: string; mime: string; size: number; createdAt: string }>;
  runShellCommand(cmd: string, opts?: { cwd?: string }): Promise<{ command: string; cwd: string; output: string; exitCode: number }>;
  createFile(relPath: string, content?: string, opts?: { overwrite?: boolean }): Promise<{ ok: boolean; path: string }>;
  renameFile(fromPath: string, toPath: string, opts?: { overwrite?: boolean }): Promise<{ ok: boolean; path: string }>;
  deleteFile(relPath: string): Promise<void>;
  listWorktrees(cwd?: string): Promise<Array<{ path: string; head?: string; branch?: string; bare?: boolean }>>;
  createWorktree(opts: { path: string; branch?: string; base?: string; cwd?: string }): Promise<{ path: string; worktrees: Array<{ path: string; head?: string; branch?: string; bare?: boolean }> }>;
  removeWorktree(path: string, opts?: { force?: boolean; cwd?: string }): Promise<void>;
  listProjects(): Promise<Array<{ path: string; name: string; lastUsed?: string }>>;
  selectProject(path: string): Promise<string>;
  removeProject(path: string): Promise<void>;
  connectProvider(secretKey: string, apiKey: string): Promise<void>;
  reloadServer(): Promise<any>;
  sendPrompt(prompt: string, opts?: { harness?: string; cwd?: string; sessionPath?: string; model?: string; thinkingLevel?: string; durableConversationId?: string; interactive?: boolean; attachments?: Array<{ id?: string; name?: string; path?: string; mime?: string }>; contextSnippets?: Array<{ path: string; startLine?: number; endLine?: number; text: string }>; quote?: { messageId?: string; text: string } }): Promise<void>;
  steerRun(runId: string, text: string, mode?: "steer" | "queue" | "interrupt"): Promise<void>;
  stopRun(runId?: string): Promise<void>;
  getPendingRequests(): PendingRequest[];
  respondApproval(id: string, choice: "once" | "session" | "always" | "deny" | "reject", reason?: string): Promise<void>;
  respondClarify(id: string, answer: unknown): Promise<void>;
  respondForm(id: string, values: Record<string, unknown>): Promise<void>;
  cancelRequest(id: string): Promise<void>;
  gitStage(paths: string | string[]): Promise<any>;
  gitUnstage(paths: string | string[]): Promise<any>;
  gitDiscard(paths: string | string[]): Promise<any>;
  gitCommit(message: string, opts?: { stageAll?: boolean }): Promise<any>;
  openTerminal(opts?: { cwd?: string; cols?: number; rows?: number }): Promise<OpenTerminalResult>;
  closeTerminal(id: string): Promise<void>;
  resizeTerminal(id: string, cols: number, rows: number): Promise<void>;
  listTerminals(): Promise<{ supported: boolean; reason?: string; terminals: TerminalInfo[]; max: number }>;
  pluginAssetUrl(pluginName: string, assetPath: string): string;
  selectSession(session: SessionInfo): Promise<void>;
  selectFile(relPath: string): Promise<void>;
  toggleTheme(): void;
  setRoute(route: ShellState["activeRoute"]): void;
  setHarness(harnessId: string): void;
  setModel(modelId: string): void;
  setThinkingLevel(level: string): Promise<void>;
}

export function getShell(): PiggyShell {
  const shell = (globalThis as any).__piggyShell as PiggyShell | undefined;
  if (!shell) {
    throw new Error("Piggy shell is not initialized");
  }
  return shell;
}

export function defineFacet(fn: (host: FacetHost) => void | (() => void)) {
  return { __piggyFacet: true, setup: fn };
}

export function registerView(spec: ViewSpec): () => void {
  return getShell().registerView(spec);
}

export function registerTheme(tokens: Record<string, string>): () => void {
  return getShell().registerTheme(tokens);
}

export function registerToolCard(spec: ToolCardSpec): () => void {
  return getShell().registerToolCard(spec);
}

export function getToolCard(toolName: string): ToolCardSpec | null {
  return getShell().getToolCard(toolName);
}

export function registerPaletteAction(action: PaletteActionSpec): () => void {
  return getShell().registerPaletteAction(action);
}

export function registerShortcutHelp(group: string, keys: string, description: string): () => void {
  return getShell().registerShortcutHelp(group, keys, description);
}

export function registerChromeToolbarItem(spec: ChromeToolbarItemSpec): () => void {
  return getShell().registerChromeToolbarItem(spec);
}

export function registerCodingInspectorTab(spec: CodingInspectorTabSpec): () => void {
  return getShell().registerCodingInspectorTab(spec);
}

export function registerSessionSidebarExt(spec: SessionSidebarExtSpec): () => void {
  return getShell().registerSessionSidebarExt(spec);
}

export function registerComposerExt(spec: ComposerExtSpec): () => void {
  return getShell().registerComposerExt(spec);
}

export function registerTranscriptHeaderExt(spec: TranscriptHeaderExtSpec): () => void {
  return getShell().registerTranscriptHeaderExt(spec);
}
export function registerSkin(spec: SkinSpec): () => void {
  return getShell().registerSkin(spec);
}

export function listSkins(): SkinInfo[] {
  return getShell().listSkins();
}

export function getActiveSkin(): SkinInfo | null {
  return getShell().getActiveSkin();
}

export function setActiveSkin(skinId: string | null): void {
  return getShell().setActiveSkin(skinId);
}

export function renderBrandMark(container?: HTMLElement, opts?: BrandMarkOptions): HTMLElement {
  return getShell().renderBrandMark(container, opts);
}


export function getState(): ShellState {
  return getShell().getState();
}

export function setState(patch: Partial<ShellState> | ((prev: ShellState) => Partial<ShellState>)): void {
  return getShell().setState(patch);
}

export function subscribe(fn: (state: ShellState) => void): () => void {
  return getShell().subscribe(fn);
}

export function apiFetch<T = any>(path: string, opts?: RequestInit): Promise<T> {
  return getShell().apiFetch<T>(path, opts);
}

export function applyPlugins(): Promise<any> {
  return getShell().applyPlugins();
}

// Shared Things UI Primitives (upstream apps/p4/plugins/things/: sheet-frame.tsx, not-available.tsx, rename-field.tsx, action-error.tsx)
export interface ActionErrorHandle {
  readonly el: HTMLElement;
  set(text?: string | null): void;
  clear(): void;
}

export function createActionError(initialText?: string): ActionErrorHandle {
  const p = document.createElement("p");
  p.className = "pg-things-error";
  p.dataset.thingsError = "";
  const set = (text?: string | null) => {
    const clean = text === undefined || text === null ? "" : String(text).trim();
    if (!clean) {
      p.textContent = "";
      p.hidden = true;
    } else {
      p.textContent = "That didn't work: " + clean;
      p.hidden = false;
    }
  };
  set(initialText);
  return { el: p, set, clear: () => set(null) };
}

export function createNotAvailable(): HTMLElement {
  const root = document.createElement("div");
  root.className = "pg-things-empty";
  root.dataset.thingsNotAvailable = "";
  const ill = document.createElement("div");
  ill.className = "pg-things-empty-icon";
  ill.setAttribute("aria-hidden", "true");
  ill.innerHTML = '<svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>';
  const title = document.createElement("h2");
  title.className = "pg-things-empty-title";
  title.textContent = "Not available";
  root.append(ill, title);
  return root;
}

export function createNoView(): HTMLElement {
  const root = document.createElement("div");
  root.className = "pg-things-empty";
  root.dataset.thingsNoView = "";
  const desc = document.createElement("p");
  desc.className = "pg-things-empty-desc";
  desc.textContent = "Nothing here shows this yet.";
  root.append(desc);
  return root;
}

export interface RenameFieldOptions {
  name: string;
  onRename: (nextName: string) => Promise<unknown>;
  onCancel?: () => void;
  compact?: boolean;
}

export interface RenameFieldHandle {
  readonly el: HTMLElement;
  readonly input: HTMLInputElement;
  setName(name: string): void;
}

export function createRenameField(opts: RenameFieldOptions): RenameFieldHandle {
  let committedName = String(opts.name ?? "");
  let draft: string | undefined = undefined;
  let pending = false;

  const root = document.createElement("div");
  root.className = "pg-things-rename";

  const row = document.createElement("div");
  row.className = "pg-things-rename-row";

  const field = document.createElement("div");
  field.className = "pg-things-rename-field";

  const inputId = "pg-rename-" + Math.random().toString(36).slice(2, 8);
  if (!opts.compact) {
    const label = document.createElement("label");
    label.className = "pg-things-rename-label";
    label.htmlFor = inputId;
    label.textContent = "Name";
    field.append(label);
  }

  const input = document.createElement("input");
  input.id = inputId;
  input.type = "text";
  input.className = "pg-things-rename-input";
  input.dataset.thingsRenameInput = "";
  input.setAttribute("aria-label", "Name");
  input.value = committedName;
  field.append(input);

  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "pg-things-rename-btn";
  btn.dataset.thingsRename = "";
  btn.textContent = "Rename";

  const errView = createActionError();

  const syncDisabled = () => {
    const next = draft === undefined ? undefined : draft.trim();
    btn.disabled = next === undefined || next === "" || next === committedName || pending;
  };

  const runRename = async () => {
    const saved = draft;
    const next = saved === undefined ? undefined : saved.trim();
    if (next === undefined || next === "" || next === committedName || pending) return;
    pending = true;
    errView.clear();
    syncDisabled();
    try {
      await opts.onRename(next);
      committedName = next;
      if (draft === saved) {
        draft = undefined;
        input.value = committedName;
      }
    } catch (err: any) {
      errView.set(err?.message ? String(err.message) : String(err));
    } finally {
      pending = false;
      syncDisabled();
    }
  };

  input.oninput = () => {
    draft = input.value;
    syncDisabled();
  };
  input.onkeydown = (ev: KeyboardEvent) => {
    if (ev.key === "Enter") {
      ev.preventDefault();
      void runRename();
    } else if (ev.key === "Escape" && opts.onCancel) {
      ev.preventDefault();
      opts.onCancel();
    }
  };
  btn.onclick = () => {
    void runRename();
  };

  row.append(field, btn);
  root.append(row, errView.el);
  syncDisabled();

  return {
    el: root,
    input,
    setName(name: string) {
      committedName = String(name ?? "");
      if (draft === undefined) {
        input.value = committedName;
      }
      syncDisabled();
    },
  };
}

export interface SheetFrameOptions {
  title: string;
  onClose: () => void;
  children: HTMLElement | DocumentFragment;
  triggerEl?: HTMLElement | null;
}

export interface SheetFrameHandle {
  readonly backdrop: HTMLElement;
  readonly frame: HTMLElement;
  readonly body: HTMLElement;
  close(): void;
}

export function openSheetFrame(opts: SheetFrameOptions): SheetFrameHandle {
  const returnFocusTo = opts.triggerEl || (document.activeElement instanceof HTMLElement ? document.activeElement : null);
  const mq = typeof window.matchMedia === "function" ? window.matchMedia("(max-width: 47.99rem)") : null;

  const backdrop = document.createElement("div");
  backdrop.className = "pg-sheet-backdrop";

  const frame = document.createElement("div");
  frame.className = "pg-sheet-frame";
  frame.setAttribute("role", "dialog");
  frame.setAttribute("aria-modal", "true");
  frame.tabIndex = -1;

  const titleId = "pg-sheet-title-" + Math.random().toString(36).slice(2, 8);
  frame.setAttribute("aria-labelledby", titleId);

  const head = document.createElement("div");
  head.className = "pg-sheet-head";

  const titleEl = document.createElement("h2");
  titleEl.id = titleId;
  titleEl.className = "pg-sheet-title";
  titleEl.textContent = opts.title;

  const closeBtn = document.createElement("button");
  closeBtn.type = "button";
  closeBtn.className = "pg-sheet-close";
  closeBtn.dataset.sheetClose = "";
  closeBtn.setAttribute("aria-label", "Close");
  closeBtn.innerHTML = '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>';

  const body = document.createElement("div");
  body.className = "pg-sheet-body";
  body.append(opts.children);

  head.append(titleEl, closeBtn);
  frame.append(head, body);
  backdrop.append(frame);

  const syncMode = () => {
    const narrow = mq ? mq.matches : window.innerWidth < 768;
    backdrop.dataset.narrow = narrow ? "true" : "false";
    frame.dataset.sheetFrame = narrow ? "drawer" : "modal";
  };
  syncMode();

  let closed = false;
  const cleanup = () => {
    if (closed) return;
    closed = true;
    window.removeEventListener("keydown", onKeyDown, true);
    if (mq && typeof mq.removeEventListener === "function") {
      mq.removeEventListener("change", syncMode);
    }
    backdrop.remove();
    if (returnFocusTo && returnFocusTo.isConnected) {
      try { returnFocusTo.focus(); } catch {}
    }
  };
  const requestClose = () => {
    if (closed) return;
    cleanup();
    opts.onClose();
  };
  const onKeyDown = (ev: KeyboardEvent) => {
    if (ev.key === "Escape") {
      ev.preventDefault();
      ev.stopPropagation();
      requestClose();
    }
  };

  closeBtn.onclick = () => requestClose();
  backdrop.onclick = (ev: MouseEvent) => {
    if (ev.target === backdrop) requestClose();
  };
  window.addEventListener("keydown", onKeyDown, true);
  if (mq && typeof mq.addEventListener === "function") {
    mq.addEventListener("change", syncMode);
  }
  document.body.append(backdrop);
  const firstFocus = frame.querySelector<HTMLElement>("input, select, textarea, button:not([data-sheet-close])") || frame;
  try { firstFocus.focus(); } catch {}

  return { backdrop, frame, body, close: cleanup };
}

export function escapeHtml(s: string): string {
  return String(s ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

// Pane tree model (upstream apps/p4/plugins/layout/tree.ts:8-330).
export type PaneEdge = "left" | "right" | "top" | "bottom";
export interface PaneSplit {
  readonly kind: "split";
  readonly direction: "row" | "column";
  readonly children: readonly PaneNode[];
  readonly sizes: readonly number[];
}
export interface PaneGroup {
  readonly kind: "group";
  readonly id: string;
  readonly tabs: readonly string[];
  readonly active: string | null;
}
export type PaneNode = PaneSplit | PaneGroup;
export const PANE_MIN_SHARE = 0.1;

export function paneTree(panes: readonly string[]): PaneGroup {
  return { kind: "group", id: "g1", tabs: [...panes], active: panes[0] ?? null };
}
export function panesOf(tree: PaneNode): string[] {
  return tree.kind === "group" ? [...tree.tabs] : tree.children.flatMap(panesOf);
}
export function groupsOf(tree: PaneNode): PaneGroup[] {
  return tree.kind === "group" ? [tree] : tree.children.flatMap(groupsOf);
}
export function groupOf(tree: PaneNode, pane: string): PaneGroup | undefined {
  return groupsOf(tree).find((g) => g.tabs.includes(pane));
}
function mapPaneGroups(tree: PaneNode, fn: (g: PaneGroup) => PaneGroup): PaneNode {
  if (tree.kind === "group") return fn(tree);
  return { ...tree, children: tree.children.map((c) => mapPaneGroups(c, fn)) };
}
function nextPaneGroupId(tree: PaneNode): string {
  const used = new Set(groupsOf(tree).map((g) => g.id));
  let n = 1;
  while (used.has("g" + n)) n++;
  return "g" + n;
}
function tidyPaneTree(node: PaneNode): PaneNode | undefined {
  if (node.kind === "group") return node.tabs.length === 0 ? undefined : node;
  const children: PaneNode[] = [];
  const sizes: number[] = [];
  for (let i = 0; i < node.children.length; i++) {
    const kept = tidyPaneTree(node.children[i]);
    if (!kept) continue;
    const share = node.sizes[i] ?? 1 / node.children.length;
    if (kept.kind === "split" && kept.direction === node.direction) {
      for (let j = 0; j < kept.children.length; j++) {
        children.push(kept.children[j]);
        sizes.push(share * (kept.sizes[j] ?? 1 / kept.children.length));
      }
    } else {
      children.push(kept);
      sizes.push(share);
    }
  }
  if (children.length === 0) return undefined;
  if (children.length === 1) return children[0];
  const total = sizes.reduce((a, b) => a + b, 0) || 1;
  return { kind: "split", direction: node.direction, children, sizes: sizes.map((s) => s / total) };
}
function removePaneTab(tree: PaneNode, pane: string): PaneNode {
  return mapPaneGroups(tree, (g) => {
    const idx = g.tabs.indexOf(pane);
    if (idx === -1) return g;
    const tabs = g.tabs.filter((t) => t !== pane);
    const active = g.active === pane ? (tabs[idx] ?? tabs[idx - 1] ?? null) : g.active;
    return { ...g, tabs, active };
  });
}
function insertPaneTab(tree: PaneNode, groupId: string, pane: string, index: number): PaneNode {
  return mapPaneGroups(tree, (g) => {
    if (g.id !== groupId) return g;
    const tabs = [...g.tabs];
    const at = Math.max(0, Math.min(index, tabs.length));
    tabs.splice(at, 0, pane);
    return { ...g, tabs, active: pane };
  });
}
function splitPaneGroup(tree: PaneNode, groupId: string, pane: string, edge: PaneEdge): PaneNode {
  const newGroup: PaneGroup = { kind: "group", id: nextPaneGroupId(tree), tabs: [pane], active: pane };
  const direction: "row" | "column" = edge === "left" || edge === "right" ? "row" : "column";
  const first = edge === "left" || edge === "top";
  const replace = (n: PaneNode): PaneNode => {
    if (n.kind === "group") {
      if (n.id !== groupId) return n;
      return { kind: "split", direction, children: first ? [newGroup, n] : [n, newGroup], sizes: [0.5, 0.5] };
    }
    return { ...n, children: n.children.map(replace) };
  };
  return tidyPaneTree(replace(tree)) ?? newGroup;
}
export function activatePane(tree: PaneNode, pane: string): PaneNode {
  return mapPaneGroups(tree, (g) => (g.tabs.includes(pane) ? { ...g, active: pane } : g));
}
export function openPane(tree: PaneNode, pane: string, anchor: string): PaneNode {
  if (groupOf(tree, pane) !== undefined) return activatePane(tree, pane);
  const beside = groupsOf(tree).find((g) => !g.tabs.includes(anchor));
  if (beside !== undefined) return insertPaneTab(tree, beside.id, pane, beside.tabs.length);
  const target = groupOf(tree, anchor) ?? groupsOf(tree)[0];
  if (target === undefined) return paneTree([pane]);
  return splitPaneGroup(tree, target.id, pane, "right");
}
export function closePane(tree: PaneNode, pane: string): PaneNode {
  return tidyPaneTree(removePaneTab(tree, pane)) ?? { kind: "group", id: "g1", tabs: [], active: null };
}
export function movePane(tree: PaneNode, pane: string, groupId: string, index: number): PaneNode {
  const source = groupOf(tree, pane);
  if (!source || groupsOf(tree).every((g) => g.id !== groupId)) return tree;
  if (source.id === groupId) {
    const tabs = source.tabs.filter((t) => t !== pane);
    const at = Math.max(0, Math.min(index > source.tabs.indexOf(pane) ? index - 1 : index, tabs.length));
    tabs.splice(at, 0, pane);
    return mapPaneGroups(tree, (g) => (g.id === groupId ? { ...g, tabs, active: pane } : g));
  }
  const without = tidyPaneTree(removePaneTab(tree, pane));
  return without === undefined ? paneTree([pane]) : insertPaneTab(without, groupId, pane, index);
}
export function splitPane(tree: PaneNode, pane: string, groupId: string, edge: PaneEdge): PaneNode {
  const source = groupOf(tree, pane);
  if (!source || (source.id === groupId && source.tabs.length === 1)) return tree;
  if (groupsOf(tree).every((g) => g.id !== groupId)) return tree;
  const without = tidyPaneTree(removePaneTab(tree, pane));
  return without === undefined ? paneTree([pane]) : splitPaneGroup(without, groupId, pane, edge);
}
export function resizeSplit(tree: PaneNode, path: readonly number[], index: number, delta: number): PaneNode {
  const atPath = (n: PaneNode, p: readonly number[]): PaneNode => {
    if (p.length === 0) {
      if (n.kind !== "split" || index < 0 || index + 1 >= n.sizes.length) return n;
      const before = n.sizes[index];
      const after = n.sizes[index + 1];
      const least = Math.min(PANE_MIN_SHARE, before, after);
      let nextBefore = before;
      let nextAfter = after;
      if (delta > 0) {
        const room = after - least;
        if (room <= 0) return n;
        const move = Math.min(delta, room);
        nextBefore = before + move;
        nextAfter = move >= room ? least : after - move;
      } else if (delta < 0) {
        const room = before - least;
        if (room <= 0) return n;
        const move = Math.min(-delta, room);
        nextAfter = after + move;
        nextBefore = move >= room ? least : before - move;
      } else {
        return n;
      }
      const sizes = [...n.sizes];
      sizes[index] = nextBefore;
      sizes[index + 1] = nextAfter;
      return { ...n, sizes };
    }
    if (n.kind !== "split") return n;
    const idx = p[0];
    if (idx < 0 || idx >= n.children.length) return n;
    const nextChild = atPath(n.children[idx], p.slice(1));
    if (nextChild === n.children[idx]) return n;
    const children = [...n.children];
    children[idx] = nextChild;
    return { ...n, children };
  };
  return atPath(tree, path);
}
export function keepPanes(tree: PaneNode, keep: (pane: string) => boolean): PaneNode | null {
  const pruned = mapPaneGroups(tree, (g) => {
    const tabs = g.tabs.filter(keep);
    if (tabs.length === g.tabs.length) return g;
    const active = g.active !== null && tabs.includes(g.active) ? g.active : (tabs[0] ?? null);
    return { ...g, tabs, active };
  });
  return tidyPaneTree(pruned) ?? null;
}
export function samePaneTree(a: PaneNode, b: PaneNode): boolean {
  if (a === b) return true;
  if (a.kind === "group" || b.kind === "group") {
    return a.kind === "group" && b.kind === "group" && a.id === b.id && a.active === b.active &&
      a.tabs.length === b.tabs.length && a.tabs.every((t, i) => t === b.tabs[i]);
  }
  return a.direction === b.direction && a.children.length === b.children.length &&
    a.sizes.every((s, i) => s === b.sizes[i]) &&
    a.children.every((c, i) => samePaneTree(c, b.children[i]));
}

// Per-person LRU GridStore (upstream apps/p4/plugins/layout/grid-store.ts:24-132).
export class GridStore {
  private storage: Storage | undefined;
  private now: () => number;
  private pageOnly = new Map<string, { lastUse: number; grid: any }>();
  constructor(storage?: Storage, now: () => number = () => Date.now()) {
    this.storage = storage;
    this.now = now;
  }
  private recordName(person: string, key: string): string {
    return "p4.grid." + person + "." + key;
  }
  private stored(name: string): { lastUse: number; grid: any } | undefined {
    try {
      const text = this.storage?.getItem(name);
      if (!text) return undefined;
      const rec = JSON.parse(text);
      if (typeof rec !== "object" || rec === null) return undefined;
      return typeof rec.lastUse === "number" && rec.grid !== undefined ? { lastUse: rec.lastUse, grid: rec.grid } : undefined;
    } catch {
      return undefined;
    }
  }
  peek(person: string, key: string): any {
    const name = this.recordName(person, key);
    return (this.pageOnly.get(name) ?? this.stored(name))?.grid;
  }
  read(person: string, key: string): any {
    const grid = this.peek(person, key);
    if (grid !== undefined) this.write(person, key, grid);
    return grid;
  }
  write(person: string, key: string, grid: any): void {
    const name = this.recordName(person, key);
    const text = JSON.stringify({ lastUse: this.now(), grid });
    if (this.storage && this.fits(person, name, text)) {
      this.pageOnly.delete(name);
    } else {
      this.pageOnly.set(name, { lastUse: this.now(), grid });
    }
  }
  drop(person: string, key: string): void {
    const name = this.recordName(person, key);
    this.pageOnly.delete(name);
    try { this.storage?.removeItem(name); } catch {}
  }
  private tryWrite(name: string, text: string): "written" | "full" | "refused" {
    try {
      this.storage!.setItem(name, text);
      return "written";
    } catch (err: any) {
      return err && err.name === "QuotaExceededError" ? "full" : "refused";
    }
  }
  private fits(person: string, name: string, text: string): boolean {
    const first = this.tryWrite(name, text);
    if (first !== "full") return first === "written";
    const prefix = "p4.grid." + person + ".";
    const victims: Array<{ name: string; lastUse: number }> = [];
    for (let i = 0; i < this.storage!.length; i++) {
      const k = this.storage!.key(i);
      if (!k || k === name || !k.startsWith(prefix)) continue;
      victims.push({ name: k, lastUse: this.stored(k)?.lastUse ?? 0 });
    }
    victims.sort((a, b) => a.lastUse - b.lastUse);
    const evicted: Array<[string, string]> = [];
    for (const v of victims) {
      const old = this.storage!.getItem(v.name);
      if (old === null) continue;
      this.storage!.removeItem(v.name);
      evicted.push([v.name, old]);
      if (this.tryWrite(name, text) === "written") return true;
    }
    for (const [k, old] of evicted) this.tryWrite(k, old);
    return false;
  }
}

// ── Locate, ViewOrder, AppOrder, ShownTargets, HostedRoute & PageView (upstream apps/p4/plugins/things/) ──

export interface LocatePathRow {
  readonly id: string;
  readonly kind: string;
  readonly name: string;
  readonly present: boolean;
}

export type LocateTarget =
  | { readonly kind: "workspace"; readonly workspace: string }
  | { readonly kind: "thing"; readonly workspace: string; readonly thing: string }
  | { readonly kind: "person"; readonly workspace: string; readonly person: string }
  | { readonly kind: "group"; readonly workspace: string; readonly group: string };

export type RouteFace =
  | { readonly kind: "none" }
  | { readonly kind: "settings" }
  | { readonly kind: "app"; readonly app: string }
  | { readonly kind: "view"; readonly view: string };

export type LocateAnswer =
  | { readonly kind: "denied" }
  | {
      readonly kind: "ready";
      readonly path: readonly LocatePathRow[];
      readonly end?: string;
      readonly workspace?: string;
      readonly here?: boolean;
      readonly hidden?: boolean;
    };

// Upstream: apps/p4/plugins/things/lists-page.ts:209 (useLocate).
export async function locateTarget(target: Partial<LocateTarget> & { workspace?: string; under?: string }): Promise<LocateAnswer> {
  const params = new URLSearchParams();
  if (target.workspace) params.set("workspace", target.workspace);
  if (target.kind === "thing" && target.thing) params.set("thing", target.thing);
  if (target.kind === "person" && target.person) params.set("person", target.person);
  if (target.kind === "group" && target.group) params.set("group", target.group);
  if (target.under) params.set("under", target.under);
  const qs = params.toString();
  try {
    const res = await apiFetch<LocateAnswer>("/api/things/locate" + (qs ? "?" + qs : ""));
    return res && res.kind === "ready" ? res : { kind: "denied" };
  } catch {
    return { kind: "denied" };
  }
}

// Upstream: apps/p4/plugins/things/path-rows.ts:21-54 (isPathOf).
export function isPathOf(rows: readonly LocatePathRow[], ids: readonly string[]): boolean {
  if (rows.length !== ids.length) return false;
  for (let i = 0; i < rows.length; i++) {
    if (rows[i]!.id !== ids[i]) return false;
  }
  return true;
}

// Upstream: apps/p4/plugins/things/shown-targets.ts:12-39 (showedAt, wasShownAt).
const _shownTargets = new Map<string, Set<string>>();
function _shownTargetKey(target: LocateTarget): string {
  switch (target.kind) {
    case "workspace": return "w/" + target.workspace;
    case "thing": return "t/" + target.workspace + "/" + target.thing;
    case "person": return "p/" + target.workspace + "/" + target.person;
    case "group": return "g/" + target.workspace + "/" + target.group;
  }
}
export function showedAt(target: LocateTarget, path: readonly string[]): void {
  const k = _shownTargetKey(target);
  let set = _shownTargets.get(k);
  if (!set) { set = new Set<string>(); _shownTargets.set(k, set); }
  set.add(path.join("/"));
}
export function wasShownAt(target: LocateTarget, path: readonly string[]): boolean {
  return _shownTargets.get(_shownTargetKey(target))?.has(path.join("/")) === true;
}

// Upstream: apps/p4/plugins/things/apps.ts:78, app-order.ts:23-78 (pickApp, pickHomeApp, keepsApp).
export interface RegisteredAppView {
  readonly id: string;
  readonly plugin: string;
  readonly title: string;
  readonly root?: string;
}
export interface RegisteredAppsTable {
  readonly byId: Map<string, RegisteredAppView>;
  readonly byRoot: Map<string, RegisteredAppView>;
  readonly firstGlobal?: RegisteredAppView;
}
export type AppPick =
  | { readonly kind: "loading" }
  | { readonly kind: "app"; readonly app: RegisteredAppView; readonly root: string | null }
  | { readonly kind: "none" };

export function composeApps(entries: readonly RegisteredAppView[]): RegisteredAppsTable {
  const sorted = [...entries].sort((a, b) => a.plugin.localeCompare(b.plugin));
  const byId = new Map<string, RegisteredAppView>();
  const byRoot = new Map<string, RegisteredAppView>();
  let firstGlobal: RegisteredAppView | undefined;
  for (const e of sorted) {
    if (!byId.has(e.id)) byId.set(e.id, e);
    if (e.root) {
      if (!byRoot.has(e.root)) byRoot.set(e.root, e);
    } else if (!firstGlobal) {
      firstGlobal = e;
    }
  }
  return { byId, byRoot, firstGlobal };
}
export function keepsApp(app: RegisteredAppView, path: readonly Pick<LocatePathRow, "kind">[]): boolean {
  return app.root === undefined || path.some((r) => r.kind === app.root);
}
function _rootOfApp(app: RegisteredAppView, path: readonly LocatePathRow[]): string | null {
  if (app.root === undefined) return null;
  for (let i = path.length - 1; i >= 0; i--) {
    if (path[i]!.kind === app.root) return path[i]!.id;
  }
  return null;
}
export function pickApp(face: Exclude<RouteFace, { kind: "settings" }>, path: readonly LocatePathRow[], apps?: RegisteredAppsTable): AppPick {
  if (!apps) return { kind: "loading" };
  if (face.kind === "view") return { kind: "none" };
  const asked = face.kind === "app" ? apps.byId.get(face.app) : undefined;
  if (asked) return { kind: "app", app: asked, root: _rootOfApp(asked, path) };
  for (let i = path.length - 1; i >= 0; i--) {
    const anchored = apps.byRoot.get(path[i]!.kind);
    if (anchored) return { kind: "app", app: anchored, root: path[i]!.id };
  }
  return { kind: "none" };
}
export function pickHomeApp(asked: string | undefined, installDefault: string | null | undefined, apps?: RegisteredAppsTable): AppPick {
  if (!apps) return { kind: "loading" };
  if (asked && apps.byId.has(asked)) return { kind: "app", app: apps.byId.get(asked)!, root: null };
  if (installDefault === undefined) return { kind: "loading" };
  const app = (installDefault ? apps.byId.get(installDefault) : undefined) ?? apps.firstGlobal;
  return app ? { kind: "app", app, root: null } : { kind: "none" };
}

// Upstream: apps/p4/plugins/things/view-order.ts:49-101 (orderWorkspace, workspaceChoices, orderThing, thingChoices, orderParty).
export type ViewWhere = "page" | "tab";
export interface ViewOrderEntry {
  readonly id: string;
  readonly title: string;
  readonly nests: boolean;
  readonly area: "main" | "page";
}
export type OrderedView<E> =
  | { readonly kind: "view"; readonly entry: E }
  | { readonly kind: "settings" }
  | { readonly kind: "none" };

export function workspaceChoices(
  facts: { kindOwn: readonly ViewOrderEntry[]; forKind: readonly ViewOrderEntry[]; forEvery: readonly ViewOrderEntry[] },
  where: ViewWhere
): readonly ViewOrderEntry[] {
  const seen = new Set<string>();
  const out: ViewOrderEntry[] = [];
  for (const list of [facts.kindOwn, facts.forKind, facts.forEvery]) {
    for (const e of list) {
      if (where === "tab" && !e.nests) continue;
      if (seen.has(e.id)) continue;
      seen.add(e.id);
      out.push(e);
    }
  }
  return out;
}
export function orderWorkspace(
  facts: {
    asked?: string;
    opensWith?: string;
    kindOwn: readonly ViewOrderEntry[];
    forKind: readonly ViewOrderEntry[];
    forEvery: readonly ViewOrderEntry[];
  },
  where: ViewWhere
): OrderedView<ViewOrderEntry> {
  const choices = workspaceChoices(facts, where);
  const byId = new Map(choices.map((e) => [e.id, e]));
  if (facts.asked && byId.has(facts.asked)) return { kind: "view", entry: byId.get(facts.asked)! };
  if (facts.opensWith && byId.has(facts.opensWith)) return { kind: "view", entry: byId.get(facts.opensWith)! };
  return choices.length > 0 ? { kind: "view", entry: choices[0]! } : { kind: "settings" };
}
export function thingChoices(facts: { kindOwn: readonly ViewOrderEntry[]; ifaceOwn: readonly ViewOrderEntry[] }): readonly ViewOrderEntry[] {
  const seen = new Set<string>();
  const out: ViewOrderEntry[] = [];
  for (const list of [facts.kindOwn, facts.ifaceOwn]) {
    for (const e of list) {
      if (seen.has(e.id)) continue;
      seen.add(e.id);
      out.push(e);
    }
  }
  return out;
}
export function orderThing(facts: { asked?: string; opensWith?: string; kindOwn: readonly ViewOrderEntry[]; ifaceOwn: readonly ViewOrderEntry[] }): OrderedView<ViewOrderEntry> {
  const choices = thingChoices(facts);
  const byId = new Map(choices.map((e) => [e.id, e]));
  if (facts.asked && byId.has(facts.asked)) return { kind: "view", entry: byId.get(facts.asked)! };
  if (facts.opensWith && byId.has(facts.opensWith)) return { kind: "view", entry: byId.get(facts.opensWith)! };
  return choices.length > 0 ? { kind: "view", entry: choices[0]! } : { kind: "settings" };
}
export function orderParty<E extends { readonly id: string }>(facts: { asked?: string; views: readonly E[] }): OrderedView<E> {
  if (facts.asked) {
    const found = facts.views.find((e) => e.id === facts.asked);
    if (found) return { kind: "view", entry: found };
  }
  return facts.views.length > 0 ? { kind: "view", entry: facts.views[0]! } : { kind: "none" };
}

// Upstream: apps/p4/plugins/things/hosted-route.ts:45-65 (parsePiece, sameSegments).
export interface RouteShape<R> {
  parse(piece: readonly string[]): { readonly value: R; readonly inner: readonly string[] } | undefined;
  format(value: R): readonly string[];
}
export function sameSegments(a: readonly string[], b: readonly string[]): boolean {
  return a === b || (a.length === b.length && a.every((s, i) => s === b[i]));
}
export function parsePiece<R>(shape: RouteShape<R> | undefined, piece: readonly string[]): { readonly value: R; readonly inner: readonly string[]; readonly malformed?: readonly string[] } {
  if (!shape) return { value: undefined as R, inner: [], malformed: piece.length === 0 ? undefined : [] };
  const read = shape.parse(piece);
  if (read) return { ...read, malformed: undefined };
  const start = shape.parse([])!;
  return { ...start, malformed: [...shape.format(start.value), ...start.inner] };
}

// Upstream: apps/p4/plugins/coding/app-route.ts:14 (codingRoute).
export const codingRouteShape: RouteShape<"main" | "settings"> = {
  parse(piece) {
    if (piece.length === 0) return { value: "main", inner: [] };
    if (piece[0] === "~settings") {
      if (piece.length > 1) return undefined;
      return { value: "settings", inner: [] };
    }
    return { value: "main", inner: piece };
  },
  format(value) {
    return value === "settings" ? ["~settings"] : [];
  },
};

// Upstream: apps/p4/plugins/things/page-view.ts:96-230 (canonicalizeTargetAddress).
export function targetPathOf(pathIds: readonly string[], target: LocateTarget, face: RouteFace, piece: readonly string[] = []): string {
  const base = "/w/" + pathIds.map(encodeURIComponent).join("/");
  let suffix = "";
  if (target.kind === "thing") suffix = "/t/" + encodeURIComponent(target.thing);
  else if (target.kind === "person") suffix = "/p/" + encodeURIComponent(target.person);
  else if (target.kind === "group") suffix = "/g/" + encodeURIComponent(target.group);
  let tail = "";
  let qs = "";
  if (face.kind === "settings") {
    tail = "/settings";
  } else {
    if (piece.length > 0) tail = "/-/" + piece.map(encodeURIComponent).join("/");
    if (face.kind === "app") qs = "?app=" + encodeURIComponent(face.app);
    else if (face.kind === "view") qs = "?view=" + encodeURIComponent(face.view);
  }
  return base + suffix + tail + qs;
}

// ─────────────────────────────────────────────────────────────────────────────
// Things View Registries, HostedView, PageView, ViewHostProvider, useViewOrder,
// useOpenThing, names/partyLabel, FoldedRows, ManageDialog(part="what")
// Upstream: apps/p4/plugins/things/{views.ts,hosted-view-scope.ts,hosted-view.tsx,
//   use-view-order.ts,view-host.ts,page-view.tsx,names.ts,party-label.ts,
//   folded-rows.tsx,manage-dialog.tsx}
// ─────────────────────────────────────────────────────────────────────────────

export interface ViewRoute<R = unknown> {
  readonly value: R;
  readonly inner: readonly string[];
  readonly go: (next: R, inner?: readonly string[]) => void;
  readonly replace: (next: R, inner?: readonly string[]) => void;
}
export type OnPiece = (piece: readonly string[], how: "push" | "replace") => void;

export function createHostedRoute<R>(
  shape: RouteShape<R> | undefined,
  piece: readonly string[],
  onPiece: OnPiece
): ViewRoute<R> {
  const parsed = parsePiece(shape, piece);
  if (parsed.malformed !== undefined) {
    onPiece(parsed.malformed, "replace");
  }
  const format = (next: R, inner: readonly string[] = []): readonly string[] =>
    shape ? [...shape.format(next), ...inner] : [];
  return {
    value: parsed.value,
    inner: parsed.inner,
    go: (next, inner) => onPiece(format(next, inner), "push"),
    replace: (next, inner) => onPiece(format(next, inner), "replace"),
  };
}

export interface HostedViewRenderProps {
  readonly workspace: string;
  readonly thing?: string;
  readonly person?: string;
  readonly group?: string;
  readonly route: ViewRoute<unknown>;
}
export interface HostedEntry {
  readonly id: string;
  readonly view: string;
  readonly title: string;
  readonly area: "main" | "page";
  readonly nests: boolean;
  readonly plugin: string;
  readonly route?: RouteShape<unknown>;
  readonly render: (container: HTMLElement, props: HostedViewRenderProps) => void | (() => void);
}
export interface WorkspaceViewEntry extends HostedEntry {
  readonly kinds?: readonly string[];
}

export function hostedEntry(spec: {
  view: string;
  title: string;
  area?: "main" | "page";
  nests?: boolean;
  plugin?: string;
  route?: RouteShape<unknown>;
  render: (container: HTMLElement, props: HostedViewRenderProps) => void | (() => void);
}): HostedEntry {
  return {
    id: spec.view,
    view: spec.view,
    title: spec.title,
    area: spec.area ?? "main",
    nests: spec.nests ?? true,
    plugin: spec.plugin ?? "p4.things",
    route: spec.route,
    render: spec.render,
  };
}

const _workspaceViewList: WorkspaceViewEntry[] = [];
const _thingViewMap = new Map<string, HostedEntry[]>();
const _ifaceViewMap = new Map<string, HostedEntry[]>();
const _personViewMap = new Map<string, HostedEntry>();
const _groupViewMap = new Map<string, HostedEntry>();
const _kindTitleMap = new Map<string, string>();

export function registerWorkspaceView(spec: {
  view: string;
  title: string;
  area?: "main" | "page";
  nests?: boolean;
  plugin?: string;
  kinds?: readonly string[];
  route?: RouteShape<unknown>;
  render: (container: HTMLElement, props: HostedViewRenderProps) => void | (() => void);
}): void {
  if (_workspaceViewList.some((e) => e.view === spec.view)) return;
  _workspaceViewList.push({ ...hostedEntry(spec), kinds: spec.kinds });
}
export function registerThingKindView(kind: string, spec: Parameters<typeof hostedEntry>[0], title?: string): void {
  if (title) _kindTitleMap.set(kind, title);
  const list = _thingViewMap.get(kind) ?? [];
  if (!list.some((e) => e.view === spec.view)) list.push(hostedEntry(spec));
  _thingViewMap.set(kind, list);
}
export function registerInterfaceView(iface: string, spec: Parameters<typeof hostedEntry>[0]): void {
  const list = _ifaceViewMap.get(iface) ?? [];
  if (!list.some((e) => e.view === spec.view)) list.push(hostedEntry(spec));
  _ifaceViewMap.set(iface, list);
}
export function registerPersonView(spec: Parameters<typeof hostedEntry>[0]): void {
  if (!_personViewMap.has(spec.view)) _personViewMap.set(spec.view, hostedEntry(spec));
}
export function registerGroupView(spec: Parameters<typeof hostedEntry>[0]): void {
  if (!_groupViewMap.has(spec.view)) _groupViewMap.set(spec.view, hostedEntry(spec));
}
export function getRegisteredWorkspaceViews(): {
  byId: Map<string, WorkspaceViewEntry>;
  byKind: Map<string, WorkspaceViewEntry[]>;
  every: WorkspaceViewEntry[];
} {
  const byId = new Map<string, WorkspaceViewEntry>();
  const byKind = new Map<string, WorkspaceViewEntry[]>();
  const every: WorkspaceViewEntry[] = [];
  for (const e of _workspaceViewList) {
    if (!byId.has(e.view)) byId.set(e.view, e);
    if (!e.kinds) {
      every.push(e);
    } else {
      for (const k of e.kinds) {
        const arr = byKind.get(k) ?? [];
        arr.push(e);
        byKind.set(k, arr);
      }
    }
  }
  return { byId, byKind, every };
}

// Upstream: apps/p4/plugins/things/names.ts:22-41 & party-label.ts:11-25.
export function nameOfKind(kind: string): string {
  return _kindTitleMap.get(kind) || (kind ? kind : "A thing");
}
export function nameOfThing(kind: string, name: string | undefined | null): string {
  const clean = (name || "").trim();
  return clean || nameOfKind(kind);
}
export function partyLabelOf(party: { kind?: string } | undefined | null, label: string | undefined | null): string {
  const clean = (label || "").trim();
  if (clean) return clean;
  if (party?.kind === "everyone") return "Everyone here";
  if (party?.kind === "agents") return "Agents";
  return "an agent";
}

// Upstream: apps/p4/plugins/things/hosted-view-scope.ts:12-19.
let _inHostedViewDepth = 0;
export function isInHostedView(): boolean {
  return _inHostedViewDepth > 0;
}
export function runInHostedView<T>(fn: () => T): T {
  _inHostedViewDepth++;
  try {
    return fn();
  } finally {
    _inHostedViewDepth--;
  }
}

// Upstream: apps/p4/plugins/things/use-view-order.ts:74-240 (resolveViewOrder, resolveViewChoices, openThingFromRow).
export type ResolvedViewPick =
  | { readonly kind: "denied" }
  | { readonly kind: "settings" }
  | { readonly kind: "none" }
  | { readonly kind: "view"; readonly of: LocateTarget["kind"]; readonly entry: HostedEntry };

export type ViewChoiceItem =
  | { readonly kind: "view"; readonly view: string; readonly title: string }
  | { readonly kind: "settings" };

export async function resolveViewOrder(
  target: LocateTarget,
  options: { readonly where: ViewWhere; readonly asked?: string }
): Promise<ResolvedViewPick> {
  const wsReg = getRegisteredWorkspaceViews();
  if (target.kind === "workspace") {
    try {
      const snap = await apiFetch<any>("/api/things/workspaces?workspace=" + encodeURIComponent(target.workspace || ""));
      const info = snap?.info;
      if (!info || info.present === false) return { kind: "denied" };
      const kindOwn: WorkspaceViewEntry[] = [];
      const forKind = wsReg.byKind.get(info.kind || "") ?? [];
      const ordered = orderWorkspace(
        {
          asked: options.asked,
          opensWith: info.view || undefined,
          kindOwn,
          forKind,
          forEvery: wsReg.every,
        },
        options.where
      );
      if (ordered.kind === "view") return { kind: "view", of: "workspace", entry: ordered.entry as HostedEntry };
      return { kind: "settings" };
    } catch {
      return { kind: "denied" };
    }
  }
  const loc = await locateTarget(target);
  if (loc.kind !== "ready") return { kind: "denied" };
  if (target.kind === "thing") {
    const row: any = loc.row;
    if (!row) return { kind: "denied" };
    if (row.letIn === false) {
      try {
        const wm = await apiFetch<any>("/api/things/who-may?workspace=" + encodeURIComponent(target.workspace) + "&thing=" + encodeURIComponent(target.thing));
        return wm?.canManage ? { kind: "settings" } : { kind: "denied" };
      } catch {
        return { kind: "denied" };
      }
    }
    const kindOwn = _thingViewMap.get(row.kind || "") ?? [];
    const ifaceOwn = row.implements ? (_ifaceViewMap.get(row.implements) ?? []) : [];
    const ordered = orderThing({ asked: options.asked, opensWith: row.view || undefined, kindOwn, ifaceOwn });
    if (ordered.kind === "view") return { kind: "view", of: "thing", entry: ordered.entry as HostedEntry };
    return { kind: "settings" };
  }
  if (target.kind === "person") {
    const ordered = orderParty({ asked: options.asked, views: Array.from(_personViewMap.values()) });
    return ordered.kind === "view" ? { kind: "view", of: "person", entry: ordered.entry } : { kind: "none" };
  }
  const ordered = orderParty({ asked: options.asked, views: Array.from(_groupViewMap.values()) });
  return ordered.kind === "view" ? { kind: "view", of: "group", entry: ordered.entry } : { kind: "none" };
}

export async function resolveViewChoices(target: LocateTarget, where: ViewWhere): Promise<readonly ViewChoiceItem[] | undefined> {
  const wsReg = getRegisteredWorkspaceViews();
  if (target.kind === "workspace") {
    try {
      const snap = await apiFetch<any>("/api/things/workspaces?workspace=" + encodeURIComponent(target.workspace || ""));
      const info = snap?.info;
      if (!info || info.present === false) return undefined;
      const choices = workspaceChoices({ kindOwn: [], forKind: wsReg.byKind.get(info.kind || "") ?? [], forEvery: wsReg.every }, where);
      return [...choices.map((e) => ({ kind: "view" as const, view: e.id, title: e.title })), { kind: "settings" as const }];
    } catch {
      return undefined;
    }
  }
  const loc = await locateTarget(target);
  if (loc.kind !== "ready") return undefined;
  if (target.kind === "thing") {
    const row: any = loc.row;
    if (!row) return undefined;
    if (row.letIn === false) {
      try {
        const wm = await apiFetch<any>("/api/things/who-may?workspace=" + encodeURIComponent(target.workspace) + "&thing=" + encodeURIComponent(target.thing));
        return wm?.canManage ? [{ kind: "settings" as const }] : undefined;
      } catch {
        return undefined;
      }
    }
    const choices = thingChoices({
      kindOwn: _thingViewMap.get(row.kind || "") ?? [],
      ifaceOwn: row.implements ? (_ifaceViewMap.get(row.implements) ?? []) : [],
    });
    return [...choices.map((e) => ({ kind: "view" as const, view: e.id, title: e.title })), { kind: "settings" as const }];
  }
  if (target.kind === "person") {
    return Array.from(_personViewMap.values()).map((e) => ({ kind: "view" as const, view: e.view, title: e.title }));
  }
  return Array.from(_groupViewMap.values()).map((e) => ({ kind: "view" as const, view: e.view, title: e.title }));
}

// Upstream: apps/p4/plugins/things/hosted-view.tsx:19-71 (HostedViewPart, HostedShown, Picked).
export function mountHostedView(
  container: HTMLElement,
  props: {
    readonly target: LocateTarget;
    readonly view: string;
    readonly piece: readonly string[];
    readonly onPiece: OnPiece;
  }
): () => void {
  let disposed = false;
  let innerCleanup: (() => void) | undefined;
  container.innerHTML = "";
  container.dataset.thingsHostedView = props.view;
  void (async () => {
    const pick = await resolveViewOrder(props.target, { where: "tab", asked: props.view });
    if (disposed) return;
    container.innerHTML = "";
    if (pick.kind === "view" && pick.entry.view === props.view) {
      const route = createHostedRoute(pick.entry.route, props.piece, props.onPiece);
      const renderProps: HostedViewRenderProps = {
        workspace: props.target.workspace,
        thing: props.target.kind === "thing" ? props.target.thing : undefined,
        person: props.target.kind === "person" ? props.target.person : undefined,
        group: props.target.kind === "group" ? props.target.group : undefined,
        route,
      };
      runInHostedView(() => {
        const c = pick.entry.render(container, renderProps);
        if (typeof c === "function") innerCleanup = c;
      });
    } else if (pick.kind === "none") {
      container.append(createNoView());
    } else {
      container.append(createNotAvailable());
    }
  })();
  return () => {
    disposed = true;
    try { innerCleanup?.(); } catch {}
  };
}

// Upstream: apps/p4/plugins/things/view-host.ts:45-240 (ViewHostProvider, PageHost, openTarget, openWorkspace, cancel, refuse).
export interface ViewHost {
  openTarget(target: LocateTarget, face?: RouteFace): void;
}
const _viewHostStack: ViewHost[] = [];

export class PageViewHost implements ViewHost {
  private _shownPath: readonly LocatePathRow[] = [];
  private _shownApp: RegisteredAppView | undefined;
  private _screen = "";
  private _pending: AbortController | null = null;
  private _refusedScreen: string | undefined;
  private _listeners = new Set<() => void>();
  private _navigate: (url: string) => void;

  constructor(navigateFn?: (url: string) => void) {
    this._navigate = navigateFn ?? ((url: string) => {
      try { window.history.pushState({}, "", url); } catch {}
      window.dispatchEvent(new PopStateEvent("popstate"));
    });
  }

  bindShown(path: readonly LocatePathRow[], app: RegisteredAppView | undefined, screen: string): void {
    if (screen !== this._screen) this._cancel();
    this._shownPath = path;
    this._shownApp = app;
    this._screen = screen;
    if (this._refusedScreen !== undefined && this._refusedScreen !== screen) {
      this._setRefused(undefined);
    }
  }

  isRefused(): boolean {
    return this._refusedScreen !== undefined && this._refusedScreen === this._screen;
  }

  subscribe(fn: () => void): () => void {
    this._listeners.add(fn);
    return () => { this._listeners.delete(fn); };
  }

  openTarget = (target: LocateTarget, face?: RouteFace): void => {
    this._open(target, { kind: "face", face: face ?? { kind: "none" } });
  };

  openWorkspace = (workspace: string): void => {
    this._open({ kind: "workspace", workspace }, { kind: "leave" });
  };

  private _open(target: LocateTarget, opening: { kind: "face"; face: RouteFace } | { kind: "leave" }): void {
    this._cancel();
    const at = this._shownPath.findIndex((r) => r.id === target.workspace);
    if (at !== -1) {
      const sub = this._shownPath.slice(0, at + 1);
      this._navigate(targetPathOf(sub.map((r) => r.id), target, this._faceOf(target, sub, opening)));
      return;
    }
    const stop = new AbortController();
    this._pending = stop;
    const screenAtStart = this._screen;
    const onPop = () => { if (this._pending === stop) this._cancel(); };
    window.addEventListener("popstate", onPop, { once: true, signal: stop.signal });
    void locateTarget(target).then((loc) => {
      if (stop.signal.aborted) return;
      this._pending = null;
      stop.abort();
      if (loc.kind !== "ready" || !loc.path || loc.path.length === 0) {
        this._setRefused(screenAtStart);
      } else {
        this._navigate(targetPathOf(loc.path.map((r) => r.id), target, this._faceOf(target, loc.path, opening)));
      }
    }).catch(() => {
      if (stop.signal.aborted) return;
      this._pending = null;
      stop.abort();
    });
  }

  private _faceOf(target: LocateTarget, path: readonly LocatePathRow[], opening: { kind: "face"; face: RouteFace } | { kind: "leave" }): RouteFace {
    if (opening.kind === "leave") return { kind: "none" };
    const f = opening.face;
    if (f.kind === "settings") {
      return target.kind === "workspace" || target.kind === "thing" ? { kind: "settings" } : { kind: "none" };
    }
    if (f.kind === "app") return f;
    return this._shownApp && keepsApp(this._shownApp, path) ? { kind: "app", app: this._shownApp.id } : f;
  }

  private _setRefused(screen: string | undefined): void {
    this._refusedScreen = screen;
    for (const fn of this._listeners) fn();
  }

  private _cancel(): void {
    this._pending?.abort();
    this._pending = null;
  }
}

export const pageViewHost = new PageViewHost();
export function getViewHost(): ViewHost {
  return _viewHostStack.length > 0 ? _viewHostStack[_viewHostStack.length - 1]! : pageViewHost;
}
export function withViewHost<T>(host: ViewHost, fn: () => T): T {
  _viewHostStack.push(host);
  try {
    return fn();
  } finally {
    _viewHostStack.pop();
  }
}

// Upstream: apps/p4/plugins/things/use-view-order.ts:226-239 (useOpenThing).
export function openThingViaViewHost(
  workspace: string,
  thing: string,
  row: { readonly kind: string; readonly implements?: string; readonly view?: string | null }
): void {
  const kindOwn = _thingViewMap.get(row.kind || "") ?? [];
  const ifaceOwn = row.implements ? (_ifaceViewMap.get(row.implements) ?? []) : [];
  const ordered = orderThing({ opensWith: row.view || undefined, kindOwn, ifaceOwn });
  getViewHost().openTarget(
    { kind: "thing", workspace, thing },
    ordered.kind === "view" ? { kind: "view", view: ordered.entry.id } : { kind: "settings" }
  );
}

// Upstream: apps/p4/plugins/things/page-view.tsx:32-139 (PageViewPart with app keep-alive & denied-in-app retention).
export interface PageViewAppState {
  readonly kind: "app";
  readonly app: RegisteredAppView;
  readonly target?: LocateTarget;
  readonly path: readonly LocatePathRow[];
  readonly piece: readonly string[];
  readonly render: (container: HTMLElement, route: ViewRoute<unknown>) => void | (() => void);
}
export type PageViewState =
  | { readonly kind: "loading" }
  | { readonly kind: "denied"; readonly refused?: boolean; readonly routeTarget?: LocateTarget; readonly routePath?: readonly string[]; readonly routeApp?: string; readonly routePiece?: readonly string[] }
  | { readonly kind: "me" | "unknown" | "nothing" }
  | PageViewAppState
  | { readonly kind: "target"; readonly target: LocateTarget; readonly path: readonly LocatePathRow[]; readonly face: RouteFace; readonly pick: ResolvedViewPick; readonly piece: readonly string[] };

export class PageViewController {
  private _kept: PageViewAppState | undefined;
  private _keptKey = "";
  private _cleanup: (() => void) | undefined;
  private _apps: RegisteredAppsTable = composeApps([]);
  private _container: HTMLElement;
  private _onStep: (url: string, how: "push" | "replace") => void;

  constructor(container: HTMLElement, onStep?: (url: string, how: "push" | "replace") => void) {
    this._container = container;
    this._onStep = onStep ?? ((url, how) => {
      try {
        if (how === "push") window.history.pushState({}, "", url);
        else window.history.replaceState({}, "", url);
      } catch {}
      if (how === "push") window.dispatchEvent(new PopStateEvent("popstate"));
    });
  }

  setApps(apps: RegisteredAppsTable): void {
    this._apps = apps;
  }

  render(page: PageViewState): void {
    const sameTarget = (a?: LocateTarget, b?: LocateTarget): boolean => {
      if (!a || !b || a.kind !== b.kind || a.workspace !== b.workspace) return false;
      if (a.kind === "thing" && b.kind === "thing") return a.thing === b.thing;
      if (a.kind === "person" && b.kind === "person") return a.person === b.person;
      if (a.kind === "group" && b.kind === "group") return a.group === b.group;
      return true;
    };
    const inApp =
      page.kind === "denied" &&
      !page.refused &&
      this._kept !== undefined &&
      page.routeApp === this._kept.app.id &&
      sameTarget(this._kept.target, page.routeTarget) &&
      sameSegments(this._kept.path.map((r) => r.id), page.routePath ?? []) &&
      sameSegments(this._kept.piece, page.routePiece ?? []);

    if (page.kind === "app") this._kept = page;
    else if (page.kind !== "loading" && !inApp) this._kept = undefined;

    const still = this._kept !== undefined && this._apps.byId.get(this._kept.app.id) === this._kept.app;

    if (page.kind === "loading") {
      if (still && this._kept) {
        this._mountApp(this._kept);
      } else {
        this._clear();
      }
      return;
    }
    if (page.kind === "me" || page.kind === "unknown" || page.kind === "nothing") {
      this._clear();
      return;
    }
    if (page.kind === "denied") {
      if (inApp && still && this._kept) {
        this._mountApp(this._kept);
      } else {
        this._clear();
        this._container.append(createNotAvailable());
      }
      return;
    }
    if (page.kind === "app") {
      this._mountApp(page);
      return;
    }
    // target
    this._clear();
    if (page.pick.kind === "view") {
      const ids = page.path.map((r) => r.id);
      const viewId = page.face.kind === "view" ? page.face.view : page.pick.entry.view;
      const route = createHostedRoute(page.pick.entry.route, page.piece, (nextPiece, how) => {
        this._onStep(targetPathOf(ids, page.target, { kind: "view", view: viewId }, nextPiece), how);
      });
      const c = page.pick.entry.render(this._container, {
        workspace: page.target.workspace,
        thing: page.target.kind === "thing" ? page.target.thing : undefined,
        person: page.target.kind === "person" ? page.target.person : undefined,
        group: page.target.kind === "group" ? page.target.group : undefined,
        route,
      });
      if (typeof c === "function") this._cleanup = c;
    } else if (page.pick.kind === "settings" && (page.target.kind === "workspace" || page.target.kind === "thing")) {
      openSettingsSheet({ target: page.target });
    } else if (page.pick.kind === "none") {
      this._container.append(createNoView());
    } else {
      this._container.append(createNotAvailable());
    }
  }

  dispose(): void {
    this._clear();
    this._kept = undefined;
  }

  private _mountApp(appPage: PageViewAppState): void {
    const key = appPage.app.id + "::" + appPage.path.map((r) => r.id).join("/") + "::" + appPage.piece.join("/");
    if (this._keptKey === key && this._container.childElementCount > 0) return;
    this._clear();
    this._keptKey = key;
    const ids = appPage.path.map((r) => r.id);
    const route = createHostedRoute(undefined, appPage.piece, (nextPiece, how) => {
      const url = appPage.target
        ? targetPathOf(ids, appPage.target, { kind: "app", app: appPage.app.id }, nextPiece)
        : "/?app=" + encodeURIComponent(appPage.app.id);
      this._onStep(url, how);
    });
    const c = appPage.render(this._container, route);
    if (typeof c === "function") this._cleanup = c;
  }

  private _clear(): void {
    this._keptKey = "";
    try { this._cleanup?.(); } catch {}
    this._cleanup = undefined;
    this._container.innerHTML = "";
  }
}

// Upstream: apps/p4/plugins/things/folded-rows.tsx:20-76 (FoldedRows with comparator sort, Hidden fold, More button, loading/failed/empty states).
export type FoldedRowsHold<R> =
  | { readonly kind: "loading" }
  | { readonly kind: "denied" }
  | { readonly kind: "failed"; readonly error: string }
  | { readonly kind: "ready"; readonly rows: readonly R[] };

export function createFoldedRows<R>(opts: {
  readonly hold: FoldedRowsHold<R>;
  readonly order?: (a: R, b: R) => number;
  readonly hidden: (row: R) => boolean;
  readonly render: (row: R) => HTMLElement;
  readonly empty?: string;
  readonly marker: string;
  readonly more?: { readonly moreAfter: boolean; more: () => Promise<void> };
}): HTMLElement | null {
  if (opts.hold.kind === "failed") {
    const err = createActionError();
    err.set(opts.hold.error || "Something went wrong.");
    return err.el;
  }
  if (opts.hold.kind !== "ready") return null;
  const sorted = opts.order ? [...opts.hold.rows].sort(opts.order) : [...opts.hold.rows];
  if (sorted.length === 0) {
    if (!opts.empty) return null;
    const p = document.createElement("p");
    p.className = "pg-things-faded";
    p.textContent = opts.empty;
    return p;
  }
  const wrap = document.createElement("div");
  wrap.className = "pg-things-fields";
  wrap.dataset.thingsRows = opts.marker;

  const shownUl = document.createElement("ul");
  shownUl.className = "pg-things-rows";
  const folded: R[] = [];
  for (const row of sorted) {
    if (opts.hidden(row)) folded.push(row);
    else shownUl.append(opts.render(row));
  }
  wrap.append(shownUl);

  if (folded.length > 0) {
    const det = document.createElement("details");
    det.dataset.thingsHiddenFold = opts.marker;
    const sum = document.createElement("summary");
    sum.className = "pg-things-fold-summary";
    const chev = document.createElement("span");
    chev.className = "pg-things-fold-chev";
    chev.textContent = "▸";
    sum.append(chev, "Hidden");
    const hidUl = document.createElement("ul");
    hidUl.className = "pg-things-rows";
    for (const row of folded) hidUl.append(opts.render(row));
    det.append(sum, hidUl);
    wrap.append(det);
  }

  const moreErr = createActionError();
  if (opts.more?.moreAfter) {
    const moreBtn = document.createElement("button");
    moreBtn.type = "button";
    moreBtn.className = "pg-btn-secondary";
    moreBtn.dataset.thingsMore = opts.marker;
    moreBtn.textContent = "More";
    moreBtn.onclick = async () => {
      moreBtn.disabled = true;
      moreErr.clear();
      try {
        await opts.more!.more();
      } catch (e: any) {
        moreErr.set(e?.message || "Could not load more.");
        moreBtn.disabled = false;
      }
    };
    wrap.append(moreBtn);
  }
  wrap.append(moreErr.el);
  return wrap;
}

// Upstream: apps/p4/plugins/things/manage-dialog.tsx:11-31 (ManageDialog part="what" & part="share").
export function openManageDialog(opts: {
  readonly workspace: string;
  readonly part: "what" | "share";
  readonly thing?: string;
  readonly triggerEl?: HTMLElement | null;
  readonly onChanged?: () => void;
}): void {
  if (opts.part === "share") {
    openWhoMaySheet(opts.workspace, opts.thing || opts.workspace, "Who may", opts.triggerEl);
    return;
  }
  const narrow = typeof window.matchMedia === "function" ? window.matchMedia("(max-width: 47.99rem)").matches : window.innerWidth < 768;
  const wrap = document.createElement("div");
  wrap.className = "pg-things-part";
  wrap.dataset.thingsManage = "what";
  const body = document.createElement("div");
  body.className = "pg-things-fields";
  const errHandle = createActionError();
  wrap.append(errHandle.el, body);
  let disposed = false;

  const load = async () => {
    errHandle.clear();
    try {
      const qs = opts.workspace ? "?workspace=" + encodeURIComponent(opts.workspace) : "";
      const snap = await apiFetch<any>("/api/things/managed" + qs);
      if (disposed) return;
      body.innerHTML = "";
      const head = document.createElement("div");
      head.className = "pg-things-btn-row";
      if (snap.canHide) {
        const lbl = document.createElement("label");
        lbl.className = "pg-things-check-row";
        const cb = document.createElement("input");
        cb.type = "checkbox";
        cb.dataset.thingsShowsThings = "";
        cb.checked = Boolean(snap.showsThings);
        cb.onchange = async () => {
          cb.disabled = true;
          errHandle.clear();
          try {
            await apiFetch("/api/things/managed", {
              method: "PATCH",
              body: JSON.stringify({ workspace: snap.workspace, showsThings: cb.checked }),
            });
            opts.onChanged?.();
            await load();
          } catch (e: any) {
            cb.checked = !cb.checked;
            errHandle.set(e?.message || "Failed to update.");
            cb.disabled = false;
          }
        };
        lbl.append(cb, "Show things from above");
        head.append(lbl);
      }
      if (snap.canAdd) {
        const addBtn = document.createElement("button");
        addBtn.type = "button";
        addBtn.className = "pg-btn-secondary";
        addBtn.dataset.thingsAdd = "";
        addBtn.textContent = "Add";
        addBtn.onclick = () => openAddThingSheet({
          workspace: snap.workspace,
          workspaceName: snap.name,
          triggerEl: addBtn,
          onAdded: () => { opts.onChanged?.(); void load(); },
        });
        head.append(addBtn);
      }
      body.append(head);

      const renderThingRow = (row: any): HTMLElement => {
        const li = document.createElement("li");
        li.className = "pg-things-row";
        if (narrow) li.dataset.narrow = "";
        li.dataset.thingsRow = row.id;
        if (row.letIn === false) li.dataset.thingsBare = "";
        if (row.hidden) li.dataset.thingsHidden = "";

        const label = nameOfThing(row.kind, row.name);
        const canOpen = row.letIn !== false;
        const canShare = row.letIn === false && snap.canManage;
        if (canOpen || canShare) {
          const btn = document.createElement("button");
          btn.type = "button";
          btn.className = "pg-things-link-btn";
          btn.dataset.thingsOpen = row.id;
          btn.textContent = label;
          btn.onclick = () => {
            if (canShare) {
              openManageDialog({ workspace: snap.workspace, part: "share", thing: row.id, triggerEl: btn });
            } else {
              openThingViaViewHost(snap.workspace, row.id, { kind: row.kind, view: row.view });
            }
          };
          li.append(btn);
        } else {
          const span = document.createElement("span");
          span.className = "pg-things-faded";
          span.textContent = label;
          li.append(span);
        }
        if (row.fixed) {
          const lock = document.createElement("span");
          lock.dataset.thingsFixed = row.id;
          lock.setAttribute("aria-label", "Fixed");
          lock.textContent = "🔒";
          li.append(lock);
        }
        if (row.letIn === false) {
          const tag = document.createElement("span");
          tag.className = "pg-things-faded";
          tag.textContent = "Not let in";
          li.append(tag);
        }
        if (row.from) {
          const from = document.createElement("span");
          from.className = "pg-things-faded";
          from.dataset.thingsFrom = "above";
          from.textContent = "from " + row.from;
          li.append(from);
        }
        if (!row.here && snap.canHide) {
          const hideCb = document.createElement("input");
          hideCb.type = "checkbox";
          hideCb.dataset.thingsHide = row.id;
          hideCb.setAttribute("aria-label", "Shown here");
          hideCb.checked = !row.hidden;
          hideCb.onchange = async () => {
            hideCb.disabled = true;
            try {
              await apiFetch("/api/things/managed", {
                method: "PATCH",
                body: JSON.stringify({ workspace: snap.workspace, thingId: row.id, shown: hideCb.checked }),
              });
              opts.onChanged?.();
              await load();
            } catch (e: any) {
              hideCb.checked = !hideCb.checked;
              errHandle.set(e?.message || "Failed to update.");
              hideCb.disabled = false;
            }
          };
          li.append(hideCb);
        }
        return li;
      };

      const hereRows = createFoldedRows({
        hold: { kind: "ready", rows: Array.isArray(snap.here) ? snap.here : [] },
        order: (a: any, b: any) => String(a.name || a.id).localeCompare(String(b.name || b.id)),
        hidden: (r: any) => Boolean(r.hidden),
        render: renderThingRow,
        empty: "Nothing here yet.",
        marker: "here",
      });
      if (hereRows) body.append(hereRows);

      const aboveRows = createFoldedRows({
        hold: { kind: "ready", rows: Array.isArray(snap.above) ? snap.above : [] },
        order: (a: any, b: any) => String(a.name || a.id).localeCompare(String(b.name || b.id)),
        hidden: (r: any) => Boolean(r.hidden),
        render: renderThingRow,
        marker: "above",
      });
      if (aboveRows) body.append(aboveRows);
    } catch (e: any) {
      if (disposed) return;
      body.innerHTML = "";
      if (e?.status === 403 || e?.status === 404) {
        body.append(createNotAvailable());
      } else {
        const failed = createFoldedRows({
          hold: { kind: "failed", error: e?.message || "Failed to load things." },
          hidden: () => false,
          render: () => document.createElement("li"),
          marker: "here",
        });
        if (failed) body.append(failed);
      }
    }
  };
  openSheetFrame({ title: "What is here", children: wrap, triggerEl: opts.triggerEl, onClose: () => { disposed = true; } });
  void load();
}

// Upstream: apps/p4/plugins/things/who-may.ts:95-98 (toggled).
export function toggledCellValue(local: "none" | "given" | "withheld", others: boolean, on: boolean): "none" | "given" | "withheld" {
  if (on) return local === "withheld" && others ? "none" : "given";
  return others ? "withheld" : "none";
}

// Upstream: apps/p4/plugins/chrome/me-page.tsx:32-144 (MePage).
export function renderMePage(container: HTMLElement): () => void {
  container.innerHTML = "";
  const root = document.createElement("div");
  root.className = "pg-me-page";
  root.dataset.me = "";
  let disposed = false;
  let nextCursor = "";
  let loading = true;
  let pageData: any = null;
  let personData: any = null;
  const errHandle = createActionError();

  const render = () => {
    if (disposed) return;
    root.innerHTML = "";
    const me = pageData?.me;
    const head = document.createElement("header");
    head.className = "pg-me-head";
    const h1 = document.createElement("h1");
    h1.className = "pg-me-title";
    h1.textContent = me?.name || "Your page";
    if (me?.owner) {
      const chip = document.createElement("span");
      chip.className = "pg-chip";
      chip.dataset.meOwner = "";
      chip.textContent = "Owner";
      h1.append(" ", chip);
    }
    const hint = document.createElement("p");
    hint.className = "pg-me-hint";
    hint.textContent = "Only you see this page.";
    head.append(h1, hint);
    root.append(head);

    // PersonDetails (upstream apps/p4/plugins/things/person-details.tsx:17-68).
    if (me?.person && personData) {
      const detailsSec = document.createElement("section");
      detailsSec.className = "pg-me-section";
      detailsSec.dataset.personDetails = me.person;
      if (personData.canRename) {
        const renameField = createRenameField({
          label: "Name",
          value: personData.person?.name || me.name || "",
          onRename: async (nextName: string) => {
            const res = await apiFetch<any>("/api/things/persons/" + encodeURIComponent(me.person), {
              method: "PATCH",
              body: JSON.stringify({ name: nextName }),
            });
            if (res?.person) {
              personData.person = res.person;
              if (pageData?.me) pageData.me.name = res.person.name;
              render();
            }
          },
        });
        detailsSec.append(renameField.el);
      }
      const gHead = document.createElement("h2");
      gHead.className = "pg-me-sec-title";
      gHead.textContent = "Groups";
      detailsSec.append(gHead);
      const groups: any[] = Array.isArray(personData.groups) ? personData.groups : [];
      if (groups.length === 0) {
        const empty = document.createElement("p");
        empty.className = "pg-me-hint";
        empty.textContent = "Not in any group.";
        detailsSec.append(empty);
      } else {
        const tbl = document.createElement("table");
        tbl.className = "pg-me-table";
        for (const g of groups) {
          const tr = document.createElement("tr");
          const td1 = document.createElement("td");
          td1.textContent = g.name || g.group;
          const td2 = document.createElement("td");
          td2.textContent = g.source?.kind || "manual";
          tr.append(td1, td2);
          tbl.append(tr);
        }
        detailsSec.append(tbl);
      }
      root.append(detailsSec);
    }

    // Your sign-ins (upstream apps/p4/plugins/chrome/me-page.tsx:56-144).
    const sec = document.createElement("section");
    sec.className = "pg-me-section";
    sec.dataset.signIns = "";
    const sh = document.createElement("h2");
    sh.className = "pg-me-sec-title";
    sh.textContent = "Your sign-ins";
    const sd = document.createElement("p");
    sd.className = "pg-me-hint";
    sd.textContent = "Every browser and device signed in as you. End one you no longer use.";
    sec.append(sh, sd, errHandle.el);

    const rows: any[] = Array.isArray(pageData?.rows) ? pageData.rows : [];
    const own = String(pageData?.ownSignIn || "");
    if (!loading) {
      const tbl = document.createElement("table");
      tbl.className = "pg-me-table";
      tbl.dataset.signInList = "";
      const tbody = document.createElement("tbody");
      const fmtWhen = (ms: number) => {
        if (!ms) return "";
        try { return new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" }).format(new Date(ms)); }
        catch { return new Date(ms).toISOString(); }
      };
      for (const row of rows) {
        const tr = document.createElement("tr");
        tr.dataset.signIn = row.id;
        const tdInfo = document.createElement("td");
        const nameEl = document.createElement("div");
        nameEl.className = "pg-me-signin-name";
        nameEl.textContent = row.label ? row.label : "A browser";
        if (own && row.id === own) {
          const badge = document.createElement("span");
          badge.className = "pg-chip";
          badge.dataset.thisBrowser = "";
          badge.textContent = "This browser";
          nameEl.append(" ", badge);
        }
        const metaEl = document.createElement("div");
        metaEl.className = "pg-me-signin-meta";
        const parts: string[] = [];
        if (row.via) parts.push(row.via);
        if (row.created) parts.push("since " + fmtWhen(row.created));
        if (row.lastUsed) parts.push("last used " + fmtWhen(row.lastUsed));
        metaEl.textContent = parts.join(" · ");
        tdInfo.append(nameEl, metaEl);

        const tdAct = document.createElement("td");
        tdAct.className = "pg-me-signin-act";
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "pg-btn-secondary";
        if (own && row.id === own) {
          btn.dataset.signInOut = "";
          btn.textContent = "Sign out";
          btn.onclick = async () => {
            btn.disabled = true;
            errHandle.clear();
            try {
              const tok = (() => { try { return (localStorage.getItem("p4.sign-in") || "").trim(); } catch { return ""; } })();
              if (tok) {
                const resp = await fetch("/_p4/sign-out", { method: "POST", headers: { Authorization: "Bearer " + tok } });
                if (!resp.ok && resp.status !== 401) {
                  errHandle.set(resp.status === 403
                    ? "This sign-in can't be ended here: another sign-in provider made it."
                    : "Signing out didn't work. Check the connection and try again.");
                  btn.disabled = false;
                  return;
                }
              }
              try { localStorage.removeItem("p4.sign-in"); } catch {}
              window.location.replace("/_p4/sign-in/owner/");
            } catch (e: any) {
              errHandle.set(e?.message || "Signing out didn't work. Check the connection and try again.");
              btn.disabled = false;
            }
          };
        } else {
          btn.dataset.signInEnd = row.id;
          btn.textContent = "End";
          btn.onclick = async () => {
            btn.disabled = true;
            errHandle.clear();
            try {
              await apiFetch("/api/me/sign-ins/" + encodeURIComponent(row.id), { method: "DELETE" });
              pageData.rows = rows.filter((r: any) => r.id !== row.id);
              render();
            } catch (e: any) {
              errHandle.set(e?.message || "Could not end sign-in.");
              btn.disabled = false;
            }
          };
        }
        tdAct.append(btn);
        tr.append(tdInfo, tdAct);
        tbody.append(tr);
      }
      tbl.append(tbody);
      sec.append(tbl);
      if (pageData?.moreAfter && nextCursor) {
        const moreBtn = document.createElement("button");
        moreBtn.type = "button";
        moreBtn.className = "pg-btn-secondary";
        moreBtn.dataset.signInsMore = "";
        moreBtn.textContent = "More";
        moreBtn.onclick = () => void load(true);
        sec.append(moreBtn);
      }
    }
    root.append(sec);
  };

  const load = async (append = false) => {
    errHandle.clear();
    try {
      const q = append && nextCursor ? "?after=" + encodeURIComponent(nextCursor) : "";
      const res = await apiFetch<any>("/api/me/sign-ins" + q);
      if (disposed) return;
      if (append && pageData) {
        pageData.rows = [...(pageData.rows || []), ...(res.rows || [])];
        pageData.moreAfter = Boolean(res.moreAfter);
      } else {
        pageData = res;
      }
      nextCursor = String(res.next || "");
      loading = false;
      if (!append && res?.me?.person) {
        apiFetch<any>("/api/things/persons/" + encodeURIComponent(res.me.person))
          .then((pd) => { if (!disposed) { personData = pd; render(); } })
          .catch(() => {});
      }
      render();
    } catch (e: any) {
      loading = false;
      errHandle.set(e?.message || "Failed to load sign-ins.");
      render();
    }
  };

  container.append(root);
  render();
  void load(false);
  return () => { disposed = true; };
}

// ─────────────────────────────────────────────────────────────────────────────
// Shared Things helpers: QUERY_MAX, matchesWords, compareNames, joinedById,
// peopleTexts, PartyPicker, PersonView, GroupView, AddThing, SettingsView, SettingsButton
// Upstream: apps/p4/plugins/things/{party-picker.tsx,person-view.tsx,group-view.tsx,
//           add-thing.tsx,settings-view.tsx,settings-button.tsx,people-lines.ts}
// ─────────────────────────────────────────────────────────────────────────────

export const QUERY_MAX = 200;

// Upstream: apps/p4/plugins/things/fold.ts (matchesWords, compareNames).
export function matchesWords(text: string, query: string): boolean {
  const words = String(query || "").trim().toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return true;
  const tokens = String(text || "").toLowerCase().split(/[^a-z0-9]+/i).filter(Boolean);
  return words.every((w) => tokens.some((t) => t.startsWith(w)));
}

export function compareNames(a: { name?: string; id?: string }, b: { name?: string; id?: string }): number {
  const na = String(a.name || "").toLowerCase();
  const nb = String(b.name || "").toLowerCase();
  if (na !== nb) return na < nb ? -1 : 1;
  const ia = String(a.id || "");
  const ib = String(b.id || "");
  return ia < ib ? -1 : (ia > ib ? 1 : 0);
}

// Upstream: apps/p4/plugins/things/people-lines.ts:26-106 (joinedById, peopleTexts).
export interface PeopleSource {
  readonly kind: string;
  readonly person?: string;
  readonly session?: string;
  readonly thing?: string;
  readonly name?: string;
  readonly plugin?: string;
}

export interface JoinedRow<R> {
  readonly row: R;
  readonly sources: PeopleSource[];
}

export function joinedById<R extends { readonly id: string; readonly name: string; readonly source: PeopleSource }>(
  rows: readonly R[]
): JoinedRow<R>[] {
  const map = new Map<string, JoinedRow<R>>();
  for (const r of rows) {
    const existing = map.get(r.id);
    if (existing) existing.sources.push(r.source);
    else map.set(r.id, { row: r, sources: [r.source] });
  }
  return Array.from(map.values()).sort((a, b) => compareNames(a.row, b.row));
}

export function formatPeopleSources(sources: readonly PeopleSource[]): string {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const s of sources) {
    let text = "Added by hand";
    if (s.kind === "manual" || s.kind === "person" || s.kind === "agent") text = "Added by hand";
    else if (s.kind === "share") text = "Through a share";
    else if (s.kind === "provider") text = "From " + (s.name || "provider");
    else if (s.kind === "plugin") text = "From " + (s.plugin || "plugin");
    else if (s.kind === "thing") text = "From " + (s.thing || "thing");
    if (!seen.has(text)) {
      seen.add(text);
      out.push(text);
    }
  }
  return out.join(", ");
}

export function formatGroupManager(managedBy: any, wsName?: string): string {
  if (!managedBy || typeof managedBy !== "object") return "Managed by the owners";
  switch (managedBy.kind) {
    case "workspace":
      return wsName ? ("Managed by " + wsName) : "Managed by a workspace elsewhere";
    case "people":
      return "Managed by the owners";
    case "share":
      return "A share's guests";
    case "provider":
      return "From " + (managedBy.name || "provider");
    case "plugin":
      return "From " + (managedBy.plugin || "plugin");
    default:
      return "Managed by the owners";
  }
}

// Upstream: apps/p4/plugins/things/party-picker.tsx:21-130 (PartyPicker).
export interface PartyPickerRow {
  readonly id: string;
  readonly partyKey: string;
  readonly party: { readonly kind: string; readonly person?: string; readonly group?: string; readonly session?: string };
  readonly name: string;
  readonly unnamed?: boolean;
}

export interface PartyPickerHandle {
  readonly el: HTMLElement;
  setDisabled(disabled: boolean): void;
  dispose(): void;
}

export function createPartyPicker(opts: {
  workspace: string;
  purpose: "people" | "agents" | "inviteGroup";
  parties?: "persons";
  label?: string;
  disabled?: boolean;
  onPick: (row: PartyPickerRow) => void | Promise<void>;
}): PartyPickerHandle {
  const root = document.createElement("div");
  root.className = "pg-things-fields";
  root.dataset.thingsPicker = opts.purpose;

  const lbl = document.createElement("label");
  lbl.className = "pg-things-rename-label";
  lbl.textContent = opts.label || "Search";
  const input = document.createElement("input");
  input.type = "search";
  input.className = "pg-form-input";
  input.dataset.thingsPickerQuery = "";
  input.maxLength = QUERY_MAX;
  input.placeholder = "Search...";
  lbl.append(input);

  const errHandle = createActionError();
  const listHost = document.createElement("div");
  root.append(lbl, errHandle.el, listHost);

  let disabled = Boolean(opts.disabled);
  let disposed = false;
  let allRows: PartyPickerRow[] = [];
  let agentRows: PartyPickerRow[] = [];
  let agentNext: any = null;
  let agentMore = false;
  let debounceTimer: number | undefined;
  let abortCtrl: AbortController | null = null;

  const normalizeRow = (r: any): PartyPickerRow => ({
    id: String(r?.partyKey || r?.id || ""),
    partyKey: String(r?.partyKey || r?.id || ""),
    party: r?.party || { kind: "everyone" },
    name: r?.unnamed ? "an agent" : String(r?.name || r?.partyKey || ""),
    unnamed: Boolean(r?.unnamed),
  });

  const renderRows = (rows: readonly PartyPickerRow[], showMore: boolean) => {
    listHost.innerHTML = "";
    const ul = document.createElement("ul");
    ul.className = "pg-things-rows";
    ul.dataset.thingsRows = "picker-" + opts.purpose;
    for (const row of rows) {
      const li = document.createElement("li");
      li.className = "pg-things-row";
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "pg-things-row-btn";
      btn.dataset.thingsPick = row.id;
      btn.disabled = disabled;
      btn.textContent = row.name || row.partyKey;
      btn.onclick = () => {
        if (disabled) return;
        void opts.onPick(row);
      };
      li.append(btn);
      ul.append(li);
    }
    listHost.append(ul);
    if (showMore) {
      const moreBtn = document.createElement("button");
      moreBtn.type = "button";
      moreBtn.className = "pg-btn-secondary";
      moreBtn.dataset.thingsMore = "";
      moreBtn.textContent = "More";
      moreBtn.onclick = () => void fetchAgents(input.value, true);
      listHost.append(moreBtn);
    }
  };

  const renderWhole = () => {
    const q = input.value;
    const filtered = allRows
      .filter((r) => (!opts.parties || r.party.kind === "person") && matchesWords(r.name, q))
      .sort(compareNames);
    renderRows(filtered, false);
  };

  const fetchWhole = async () => {
    errHandle.clear();
    try {
      const qs = new URLSearchParams();
      if (opts.workspace) qs.set("workspace", opts.workspace);
      qs.set("purpose", opts.purpose);
      const res = await apiFetch<any>("/api/things/picker?" + qs.toString());
      if (disposed) return;
      allRows = (Array.isArray(res?.rows) ? res.rows : []).map(normalizeRow);
      renderWhole();
    } catch (e: any) {
      if (!disposed) errHandle.set(e?.message || "Failed to load list.");
    }
  };

  const fetchAgents = async (q: string, append: boolean) => {
    if (abortCtrl) abortCtrl.abort();
    abortCtrl = new AbortController();
    errHandle.clear();
    try {
      const qs = new URLSearchParams();
      if (opts.workspace) qs.set("workspace", opts.workspace);
      qs.set("purpose", "agents");
      if (q.trim()) qs.set("query", q.trim().slice(0, QUERY_MAX));
      if (append && agentNext) qs.set("after", JSON.stringify(agentNext));
      const res = await apiFetch<any>("/api/things/picker?" + qs.toString(), { signal: abortCtrl.signal });
      if (disposed) return;
      const incoming = (Array.isArray(res?.rows) ? res.rows : []).map(normalizeRow);
      if (append) {
        const seen = new Set(agentRows.map((r) => r.partyKey));
        for (const r of incoming) {
          if (!seen.has(r.partyKey)) {
            seen.add(r.partyKey);
            agentRows.push(r);
          }
        }
      } else {
        agentRows = incoming;
      }
      agentNext = res?.next || null;
      agentMore = Boolean(res?.moreAfter && agentNext);
      renderRows(agentRows, agentMore);
    } catch (e: any) {
      if (!disposed && e?.name !== "AbortError") errHandle.set(e?.message || "Failed to load agents.");
    }
  };

  input.addEventListener("input", () => {
    if (opts.purpose === "agents") {
      if (debounceTimer !== undefined) window.clearTimeout(debounceTimer);
      debounceTimer = window.setTimeout(() => { void fetchAgents(input.value, false); }, 300);
    } else {
      renderWhole();
    }
  });

  if (opts.purpose === "agents") void fetchAgents("", false);
  else void fetchWhole();

  return {
    el: root,
    setDisabled(next: boolean) {
      disabled = Boolean(next);
      root.querySelectorAll<HTMLButtonElement>("[data-things-pick]").forEach((b) => { b.disabled = disabled; });
    },
    dispose() {
      disposed = true;
      if (debounceTimer !== undefined) window.clearTimeout(debounceTimer);
      if (abortCtrl) abortCtrl.abort();
    },
  };
}

// Upstream: apps/p4/plugins/things/person-view.tsx:24-85 (PersonView).
export function openPersonViewSheet(workspace: string, person: string, triggerEl?: HTMLElement | null): void {
  const wrap = document.createElement("div");
  wrap.className = "pg-things-person-page";
  wrap.dataset.thingsPerson = person;
  const errHandle = createActionError();
  wrap.append(errHandle.el);
  let disposed = false;
  let sheet: SheetFrameHandle | null = null;

  const load = async () => {
    errHandle.clear();
    try {
      const qs = new URLSearchParams({ person });
      if (workspace) qs.set("workspace", workspace);
      const [loc, meRes] = await Promise.all([
        apiFetch<any>("/api/things/locate?" + qs.toString()),
        apiFetch<any>("/api/me/sign-ins").catch(() => null),
      ]);
      if (disposed) return;
      wrap.innerHTML = "";
      if (!loc || loc.kind !== "ready" || loc.placement !== "people" || !loc.partyRow) {
        wrap.append(createNotAvailable());
        return;
      }
      const row = loc.partyRow;
      const through: string | null = loc.through || null;
      const me = meRes?.me;
      const own = me?.person === person;

      const head = document.createElement("header");
      const h1 = document.createElement("h1");
      h1.className = "pg-things-page-title";
      h1.append(document.createTextNode(row.name || person));
      const addMark = (marker: string, text: string) => {
        const chip = document.createElement("span");
        chip.className = "pg-chip";
        chip.dataset.thingsPersonMark = marker;
        chip.textContent = text;
        h1.append(chip);
      };
      if (own) addMark("you", "You");
      if (row.owner) addMark("owner", "Owner");
      if (row.hidden) addMark("hidden", "Hidden here");
      head.append(h1);

      if (row.from || through) {
        const desc = document.createElement("div");
        desc.className = "pg-things-page-desc";
        if (through) {
          const throughSpan = document.createElement("span");
          throughSpan.dataset.thingsPersonThrough = through;
          throughSpan.textContent = "through " + through;
          desc.append(throughSpan);
          const gQs = new URLSearchParams({ group: through });
          if (workspace) gQs.set("workspace", workspace);
          apiFetch<any>("/api/things/locate?" + gQs.toString())
            .then((gl) => { if (!disposed && gl?.kind === "ready" && gl?.partyRow?.name) throughSpan.textContent = "through " + gl.partyRow.name; })
            .catch(() => {});
        }
        if (row.from) {
          const fromEl = document.createElement("span");
          fromEl.dataset.thingsFrom = "above";
          fromEl.textContent = "from " + row.from;
          desc.append(fromEl);
        }
        head.append(desc);
      }
      wrap.append(head);

      // PersonDetails (shown for self or owner; upstream person-details.tsx:17-68).
      if (own || me?.owner) {
        try {
          const pd = await apiFetch<any>("/api/things/persons/" + encodeURIComponent(person));
          if (!disposed && pd) {
            const det = document.createElement("section");
            det.className = "pg-me-section";
            det.dataset.personDetails = person;
            if (pd.canRename) {
              const rf = createRenameField({
                label: "Name",
                value: pd.person?.name || row.name || "",
                onRename: async (nextName: string) => {
                  await apiFetch("/api/things/persons/" + encodeURIComponent(person), {
                    method: "PATCH",
                    body: JSON.stringify({ name: nextName }),
                  });
                  await load();
                },
              });
              det.append(rf.el);
            }
            const gh = document.createElement("h2");
            gh.className = "pg-me-sec-title";
            gh.textContent = "Groups";
            det.append(gh);
            const rawGroups: any[] = Array.isArray(pd.groups) ? pd.groups : [];
            const joined = joinedById(rawGroups.map((g: any) => ({
              id: String(g.group || ""),
              name: String(g.name || g.group || ""),
              source: g.source || { kind: "manual" },
              managedBy: g.managedBy,
            })));
            if (joined.length === 0) {
              const emp = document.createElement("p");
              emp.className = "pg-things-faded";
              emp.textContent = "Not in any group.";
              det.append(emp);
            } else {
              const tbl = document.createElement("table");
              tbl.className = "pg-me-table";
              for (const j of joined) {
                const tr = document.createElement("tr");
                const td1 = document.createElement("td");
                td1.textContent = j.row.name;
                const td2 = document.createElement("td");
                td2.textContent = formatPeopleSources(j.sources);
                tr.append(td1, td2);
                tbl.append(tr);
              }
              det.append(tbl);
            }
            wrap.append(det);
          }
        } catch {}
      }

      if (own) {
        const acctRow = document.createElement("div");
        const acctLink = document.createElement("a");
        acctLink.className = "pg-btn-secondary";
        acctLink.dataset.thingsPersonAccount = "";
        acctLink.href = "/me";
        acctLink.textContent = "Sign-ins and account";
        acctLink.onclick = (ev: MouseEvent) => {
          if (ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey || ev.button !== 0) return;
          ev.preventDefault();
          sheet?.close();
          getShell().setRoute("me");
        };
        acctRow.append(acctLink);
        wrap.append(acctRow);
      }
    } catch (e: any) {
      if (!disposed) errHandle.set(e?.message || "Failed to load person.");
    }
  };

  sheet = openSheetFrame({ title: "Person", children: wrap, triggerEl, onClose: () => { disposed = true; } });
  void load();
}

// Upstream: apps/p4/plugins/things/group-view.tsx:42-253 (GroupView).
export function openGroupViewSheet(workspace: string, group: string, triggerEl?: HTMLElement | null): void {
  const wrap = document.createElement("div");
  wrap.className = "pg-things-group-page";
  wrap.dataset.thingsGroup = group;
  const errHandle = createActionError();
  wrap.append(errHandle.el);
  let disposed = false;
  const narrow = typeof window.matchMedia === "function" ? window.matchMedia("(max-width: 47.99rem)").matches : window.innerWidth < 768;

  const load = async () => {
    errHandle.clear();
    try {
      const qs = new URLSearchParams({ group });
      if (workspace) qs.set("workspace", workspace);
      const loc = await apiFetch<any>("/api/things/locate?" + qs.toString());
      if (disposed) return;
      wrap.innerHTML = "";
      if (!loc || loc.kind !== "ready" || loc.placement !== "people" || !loc.partyRow) {
        wrap.append(createNotAvailable());
        return;
      }
      const row = loc.partyRow;
      let groupInfo: any = null;
      let groupDenied = false;
      try {
        const gRes = await apiFetch<any>("/api/things/groups/" + encodeURIComponent(group));
        groupInfo = gRes?.group || null;
      } catch (e: any) {
        if (e?.status === 403 || e?.status === 404) groupDenied = true;
        else throw e;
      }
      if (disposed) return;

      const head = document.createElement("header");
      const h1 = document.createElement("h1");
      h1.className = "pg-things-page-title";
      h1.append(document.createTextNode(row.name || group));
      if (row.hidden) {
        const chip = document.createElement("span");
        chip.className = "pg-chip";
        chip.dataset.thingsGroupMark = "hidden";
        chip.textContent = "Hidden here";
        h1.append(chip);
      }
      head.append(h1);

      const desc = document.createElement("div");
      desc.className = "pg-things-page-desc";
      if (row.from) {
        const fromEl = document.createElement("span");
        fromEl.dataset.thingsFrom = "above";
        fromEl.textContent = "from " + row.from;
        desc.append(fromEl);
      }
      if (groupInfo?.managedBy) {
        const mgrEl = document.createElement("span");
        mgrEl.dataset.thingsGroupManager = "";
        mgrEl.textContent = formatGroupManager(groupInfo.managedBy);
        desc.append(mgrEl);
        if (groupInfo.managedBy.kind === "workspace" && groupInfo.managedBy.workspace) {
          apiFetch<any>("/api/things/workspaces?workspace=" + encodeURIComponent(groupInfo.managedBy.workspace))
            .then((ws) => { if (!disposed && ws?.info?.name) mgrEl.textContent = formatGroupManager(groupInfo.managedBy, ws.info.name); })
            .catch(() => {});
        }
      }
      if (desc.childNodes.length > 0) head.append(desc);
      wrap.append(head);

      if (groupDenied) {
        const p = document.createElement("p");
        p.className = "pg-things-faded";
        p.dataset.thingsMembersHidden = "";
        p.textContent = "You can't see who is in this group.";
        wrap.append(p);
        return;
      }
      if (!groupInfo) return;

      const canChange = groupInfo.access === "change";
      const pickerAt = groupInfo.managedBy?.kind === "workspace" && groupInfo.managedBy?.workspace
        ? String(groupInfo.managedBy.workspace)
        : workspace;

      const sec = document.createElement("section");
      sec.className = "pg-things-part";
      sec.dataset.thingsMembers = "";
      const mh = document.createElement("div");
      mh.className = "pg-things-members-head";
      const h2 = document.createElement("h2");
      h2.className = "pg-me-sec-title";
      h2.textContent = "Members";
      mh.append(h2);

      const memErr = createActionError();
      if (canChange) {
        const addBtn = document.createElement("button");
        addBtn.type = "button";
        addBtn.className = "pg-btn-secondary";
        addBtn.dataset.thingsAddMember = "";
        addBtn.textContent = "Add member";
        addBtn.onclick = () => {
          const aWrap = document.createElement("div");
          aWrap.className = "pg-things-fields";
          aWrap.dataset.thingsAddMemberSheet = "";
          const aErr = createActionError();
          let aSheet: SheetFrameHandle | null = null;
          const picker = createPartyPicker({
            workspace: pickerAt,
            purpose: "people",
            parties: "persons",
            label: "Search",
            onPick: async (picked) => {
              if (picked.party.kind !== "person" || !picked.party.person) return;
              picker.setDisabled(true);
              aErr.clear();
              try {
                await apiFetch("/api/things/groups/" + encodeURIComponent(group) + "/members", {
                  method: "POST",
                  body: JSON.stringify({ person: picked.party.person }),
                });
                aSheet?.close();
                await load();
              } catch (e: any) {
                aErr.set(e?.message || "Could not add member.");
                picker.setDisabled(false);
              }
            },
          });
          aWrap.append(picker.el, aErr.el);
          aSheet = openSheetFrame({ title: "Add member", children: aWrap, triggerEl: addBtn, onClose: () => picker.dispose() });
        };
        mh.append(addBtn);
      }
      sec.append(mh, memErr.el);

      const rawMembers: any[] = Array.isArray(groupInfo.members) ? groupInfo.members : [];
      const joined = joinedById(rawMembers.map((m: any) => ({
        id: String(m.person || ""),
        name: String(m.name || m.person || ""),
        source: m.source || { kind: "manual" },
        removable: Boolean(m.removable),
      })));

      if (joined.length === 0) {
        const emp = document.createElement("p");
        emp.className = "pg-things-faded";
        emp.textContent = "Nobody in this group yet.";
        sec.append(emp);
      } else {
        const tbl = document.createElement("table");
        tbl.className = "pg-me-table";
        const tbody = document.createElement("tbody");
        for (const j of joined) {
          const pid = j.row.id;
          const tr = document.createElement("tr");
          tr.dataset.thingsMember = pid;
          const td1 = document.createElement("td");
          const openBtn = document.createElement("button");
          openBtn.type = "button";
          openBtn.className = narrow ? "pg-things-link-btn pg-things-touch" : "pg-things-link-btn";
          openBtn.dataset.thingsMemberOpen = pid;
          openBtn.textContent = j.row.name;
          openBtn.onclick = () => openPersonViewSheet(workspace, pid, openBtn);
          const srcEl = document.createElement("div");
          srcEl.className = "pg-me-hint";
          srcEl.textContent = formatPeopleSources(j.sources);
          td1.append(openBtn, srcEl);

          const removable = canChange && rawMembers.some((m: any) => m.person === pid && m.removable);
          let rmBtn: HTMLButtonElement | null = null;
          if (removable) {
            rmBtn = document.createElement("button");
            rmBtn.type = "button";
            rmBtn.className = narrow ? "pg-btn-secondary pg-things-touch" : "pg-btn-secondary";
            rmBtn.dataset.thingsMemberRemove = pid;
            rmBtn.textContent = "Remove";
            rmBtn.onclick = async () => {
              rmBtn!.disabled = true;
              memErr.clear();
              try {
                await apiFetch("/api/things/groups/" + encodeURIComponent(group) + "/members?person=" + encodeURIComponent(pid), {
                  method: "DELETE",
                });
                await load();
              } catch (e: any) {
                memErr.set(e?.message || "Could not remove member.");
                rmBtn!.disabled = false;
              }
            };
          }
          if (narrow && rmBtn) {
            td1.append(rmBtn);
            tr.append(td1);
          } else {
            tr.append(td1);
            if (rmBtn) {
              const td2 = document.createElement("td");
              td2.append(rmBtn);
              tr.append(td2);
            }
          }
          tbody.append(tr);
        }
        tbl.append(tbody);
        sec.append(tbl);
      }
      wrap.append(sec);
    } catch (e: any) {
      if (!disposed) errHandle.set(e?.message || "Failed to load group.");
    }
  };

  openSheetFrame({ title: "Group", children: wrap, triggerEl, onClose: () => { disposed = true; } });
  void load();
}

// Upstream: apps/p4/plugins/things/add-thing.tsx:60-491 (AddThing).
export function openAddThingSheet(opts: {
  workspace?: string;
  of?: string;
  part?: "make" | "link";
  triggerEl?: HTMLElement | null;
  onAdded?: (id: string, what: "thing" | "workspace") => void;
  onClose?: () => void;
}): void {
  const wrap = document.createElement("div");
  wrap.className = "pg-things-fields";
  wrap.dataset.thingsAddThing = opts.workspace || "";
  const errHandle = createActionError();
  const body = document.createElement("div");
  body.className = "pg-things-fields";
  wrap.append(errHandle.el, body);

  let disposed = false;
  let wsData: any = null;
  let linkableRows: any[] | null = null;
  let linkableErr = "";
  let part: "make" | "link" = opts.part === "link" ? "link" : "make";
  let query = "";
  let step: { kind: "choose" } | { kind: "make"; offer: any } | { kind: "link"; row: any } = { kind: "choose" };
  let sheet: SheetFrameHandle | null = null;
  let madeResult: { id: string; what: "thing" | "workspace" } | null = null;

  const kindTitle = (kind: string): string => {
    if (kind === "p4.things.plain") return "Workspace";
    if (kind === "p4.things.pi") return "Pi";
    if (kind === "p4.coding.coding") return "Coding";
    if (kind === "p4.coding.project") return "Project";
    const dot = kind.lastIndexOf(".");
    const raw = dot >= 0 ? kind.slice(dot + 1) : kind;
    return raw ? raw.charAt(0).toUpperCase() + raw.slice(1) : kind;
  };

  const pluginTitle = (plugin: string): string => {
    if (plugin === "p4.things") return "Workspaces";
    if (plugin === "p4.coding") return "Coding";
    return plugin;
  };

  const buildDefaultsUI = (kindName: string, title: string, unticked: Set<string>, onToggle: () => void): HTMLElement | null => {
    const thingKind = wsData?.kinds?.[kindName];
    const wsKind = wsData?.workspaceKinds?.[kindName];
    const dt = thingKind?.defaultTicks || wsKind?.defaultTicks || {};
    const entries: Array<{ party: "everyone" | "agents"; label: string; ticks: string[] }> = [];
    if (Array.isArray(dt.everyone) && dt.everyone.length > 0) {
      entries.push({ party: "everyone", label: "Everyone here", ticks: dt.everyone });
    }
    if (Array.isArray(dt.agents) && dt.agents.length > 0) {
      entries.push({ party: "agents", label: "Agents", ticks: dt.agents });
    }
    if (entries.length === 0) return null;
    const box = document.createElement("div");
    box.className = "pg-things-fields";
    box.dataset.thingsDefaults = kindName;
    const lead = document.createElement("p");
    lead.className = "pg-things-faded";
    lead.textContent = title + " starts with:";
    box.append(lead);
    for (const e of entries) {
      const lbl = document.createElement("label");
      lbl.className = "pg-things-check-row";
      const cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = !unticked.has(e.party);
      cb.dataset.thingsDefault = e.party;
      cb.onchange = () => {
        if (cb.checked) unticked.delete(e.party);
        else unticked.add(e.party);
        onToggle();
      };
      const tickText = e.ticks.join(" and ");
      lbl.append(cb, document.createTextNode(e.label + " may " + tickText));
      box.append(lbl);
    }
    return box;
  };

  const withoutFrom = (unticked: Set<string>): Record<string, string> | undefined => {
    if (unticked.size === 0) return undefined;
    const out: Record<string, string> = {};
    for (const p of unticked) out[p] = "all";
    return out;
  };

  const render = () => {
    if (disposed) return;
    body.innerHTML = "";
    if (!wsData) return;
    const wsId = String(wsData.info?.workspace || opts.workspace || "");
    const hasLink = Boolean(wsData.link);
    const makes: string[] = Array.isArray(wsData.makes) ? wsData.makes : [];
    const kindsMap = wsData.kinds || {};
    const wsKindsMap = wsData.workspaceKinds || {};

    if (step.kind === "choose") {
      if (hasLink) {
        const seg = document.createElement("div");
        seg.className = "pg-things-seg";
        for (const mode of ["make", "link"] as const) {
          const b = document.createElement("button");
          b.type = "button";
          b.className = "pg-things-seg-btn";
          b.dataset.thingsAddPart = mode;
          b.setAttribute("aria-pressed", part === mode ? "true" : "false");
          b.textContent = mode === "make" ? "Make" : "Link";
          b.onclick = () => {
            part = mode;
            if (mode === "link" && linkableRows === null) void loadLinkable(wsId);
            render();
          };
          seg.append(b);
        }
        body.append(seg);
      }

      const searchLbl = document.createElement("label");
      searchLbl.className = "pg-things-rename-label";
      searchLbl.textContent = "Search";
      const searchIn = document.createElement("input");
      searchIn.type = "search";
      searchIn.className = "pg-form-input";
      searchIn.dataset.thingsAddQuery = "";
      searchIn.maxLength = QUERY_MAX;
      searchIn.value = query;
      searchIn.placeholder = "Search...";
      searchIn.oninput = () => {
        query = searchIn.value;
        renderChoices(choicesHost, wsId, makes, kindsMap, wsKindsMap, hasLink);
      };
      searchLbl.append(searchIn);
      body.append(searchLbl);

      const choicesHost = document.createElement("div");
      choicesHost.className = "pg-things-fields";
      body.append(choicesHost);
      renderChoices(choicesHost, wsId, makes, kindsMap, wsKindsMap, hasLink);
      return;
    }

    if (step.kind === "make") {
      const offer = step.offer;
      const sWrap = document.createElement("div");
      sWrap.className = "pg-things-fields";
      sWrap.dataset.thingsMakeStep = offer.kind;
      const nameLbl = document.createElement("label");
      nameLbl.className = "pg-things-rename-label";
      nameLbl.textContent = "Name";
      const nameIn = document.createElement("input");
      nameIn.type = "text";
      nameIn.className = "pg-form-input";
      nameIn.dataset.thingsMakeName = "";
      nameIn.value = offer.title;
      nameLbl.append(nameIn);
      sWrap.append(nameLbl);

      const unticked = new Set<string>();
      const defUI = buildDefaultsUI(offer.kind, offer.title, unticked, () => {});
      if (defUI) sWrap.append(defUI);

      const stepErr = createActionError();
      sWrap.append(stepErr.el);

      const btnRow = document.createElement("div");
      btnRow.className = "pg-things-btn-row";
      const goBtn = document.createElement("button");
      goBtn.type = "button";
      goBtn.className = "pg-btn-primary";
      goBtn.dataset.thingsMakeGo = "";
      goBtn.textContent = "Make";
      const syncGo = () => { goBtn.disabled = nameIn.value.trim() === ""; };
      nameIn.oninput = syncGo;
      syncGo();
      goBtn.onclick = async () => {
        const trimmed = nameIn.value.trim();
        if (!trimmed) return;
        goBtn.disabled = true;
        stepErr.clear();
        try {
          if (offer.of === "workspace") {
            const res = await apiFetch<any>("/api/things/workspaces", {
              method: "POST",
              body: JSON.stringify({ parent: wsId, kind: offer.kind, name: trimmed, without: withoutFrom(unticked) }),
            });
            madeResult = { id: String(res?.workspace || ""), what: "workspace" };
          } else {
            const res = await apiFetch<any>("/api/things/workspaces/make-thing", {
              method: "POST",
              body: JSON.stringify({ workspace: wsId, kind: offer.kind, name: trimmed, without: withoutFrom(unticked) }),
            });
            madeResult = { id: String(res?.thing || ""), what: "thing" };
          }
          sheet?.close();
        } catch (e: any) {
          stepErr.set(e?.message || "Could not create.");
          goBtn.disabled = false;
        }
      };
      const backBtn = document.createElement("button");
      backBtn.type = "button";
      backBtn.className = "pg-btn-secondary";
      backBtn.textContent = "Cancel";
      backBtn.onclick = () => { step = { kind: "choose" }; render(); };
      btnRow.append(goBtn, backBtn);
      sWrap.append(btnRow);
      body.append(sWrap);
      return;
    }

    if (step.kind === "link") {
      const row = step.row;
      const sWrap = document.createElement("div");
      sWrap.className = "pg-things-fields";
      sWrap.dataset.thingsLinkStep = row.thing;
      const h4 = document.createElement("h4");
      h4.className = "pg-me-sec-title";
      h4.textContent = row.name || kindTitle(row.kind);
      sWrap.append(h4);

      const unticked = new Set<string>();
      const defUI = buildDefaultsUI(row.kind, row.name || kindTitle(row.kind), unticked, () => {});
      if (defUI) sWrap.append(defUI);

      const stepErr = createActionError();
      sWrap.append(stepErr.el);

      const btnRow = document.createElement("div");
      btnRow.className = "pg-things-btn-row";
      const goBtn = document.createElement("button");
      goBtn.type = "button";
      goBtn.className = "pg-btn-primary";
      goBtn.dataset.thingsLinkGo = "";
      goBtn.textContent = "Link";
      goBtn.onclick = async () => {
        goBtn.disabled = true;
        stepErr.clear();
        try {
          await apiFetch("/api/things/workspaces/link-thing", {
            method: "POST",
            body: JSON.stringify({ workspace: wsId, thing: row.thing, without: withoutFrom(unticked) }),
          });
          madeResult = { id: String(row.thing), what: "thing" };
          sheet?.close();
        } catch (e: any) {
          stepErr.set(e?.message || "Could not link.");
          goBtn.disabled = false;
        }
      };
      const backBtn = document.createElement("button");
      backBtn.type = "button";
      backBtn.className = "pg-btn-secondary";
      backBtn.textContent = "Cancel";
      backBtn.onclick = () => { step = { kind: "choose" }; render(); };
      btnRow.append(goBtn, backBtn);
      sWrap.append(btnRow);
      body.append(sWrap);
    }
  };

  const renderChoices = (
    host: HTMLElement,
    wsId: string,
    makes: string[],
    kindsMap: Record<string, any>,
    wsKindsMap: Record<string, any>,
    hasLink: boolean
  ) => {
    host.innerHTML = "";
    if (part === "link" && hasLink) {
      if (linkableErr) {
        const e = createActionError(linkableErr);
        host.append(e.el);
        return;
      }
      if (linkableRows === null) return;
      const shown = linkableRows
        .filter((r) => matchesWords(r.name || "", query))
        .sort((a, b) => compareNames({ name: a.name, id: a.thing }, { name: b.name, id: b.thing }));
      if (shown.length === 0) {
        const p = document.createElement("p");
        p.className = "pg-things-faded";
        p.textContent = "Nothing to add here.";
        host.append(p);
        return;
      }
      const box = document.createElement("div");
      box.className = "pg-things-fields";
      box.dataset.thingsLinkChoices = "";
      const ul = document.createElement("ul");
      ul.className = "pg-things-rows";
      for (const r of shown) {
        const li = document.createElement("li");
        li.className = "pg-things-row";
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "pg-things-row-btn";
        btn.dataset.thingsLink = r.thing;
        btn.textContent = r.name || kindTitle(r.kind);
        btn.onclick = () => { step = { kind: "link", row: r }; render(); };
        li.append(btn);
        ul.append(li);
      }
      box.append(ul);
      host.append(box);
      return;
    }

    // Make choices grouped by interface then plugin (upstream add-thing.tsx:166-258).
    const offers: Array<{ kind: string; of: "thing" | "workspace"; plugin: string; iface: string; title: string }> = [];
    for (const k of makes) {
      if (opts.of && k !== opts.of && kindsMap[k]?.implements !== opts.of) continue;
      if (wsKindsMap[k]) {
        offers.push({ kind: k, of: "workspace", plugin: wsKindsMap[k].plugin || "", iface: "", title: kindTitle(k) });
      } else if (kindsMap[k]) {
        offers.push({ kind: k, of: "thing", plugin: kindsMap[k].plugin || "", iface: kindsMap[k].implements || "", title: kindTitle(k) });
      }
    }
    const matched = offers.filter((o) => matchesWords(o.title, query) || matchesWords(o.kind, query));
    if (matched.length === 0) {
      const p = document.createElement("p");
      p.className = "pg-things-faded";
      p.textContent = "Nothing to add here.";
      host.append(p);
      return;
    }
    const box = document.createElement("div");
    box.className = "pg-things-fields";
    box.dataset.thingsMakeChoices = "";

    const byIface = new Map<string, typeof matched>();
    const plain: typeof matched = [];
    for (const o of matched) {
      if (o.iface) {
        const arr = byIface.get(o.iface) || [];
        arr.push(o);
        byIface.set(o.iface, arr);
      } else {
        plain.push(o);
      }
    }

    const renderPluginGroups = (container: HTMLElement, list: typeof matched) => {
      const byPlugin = new Map<string, typeof matched>();
      for (const o of list) {
        const arr = byPlugin.get(o.plugin) || [];
        arr.push(o);
        byPlugin.set(o.plugin, arr);
      }
      for (const [pl, items] of byPlugin.entries()) {
        const sec = document.createElement("div");
        sec.className = "pg-things-fields";
        sec.dataset.thingsPlugin = pl;
        if (items.length > 1 && pl) {
          const h5 = document.createElement("h5");
          h5.className = "pg-things-plugin-head";
          h5.textContent = pluginTitle(pl);
          sec.append(h5);
        }
        const ul = document.createElement("ul");
        ul.className = "pg-things-rows";
        for (const o of items.sort((a, b) => compareNames({ name: a.title, id: a.kind }, { name: b.title, id: b.kind }))) {
          const li = document.createElement("li");
          li.className = "pg-things-row";
          const btn = document.createElement("button");
          btn.type = "button";
          btn.className = "pg-things-row-btn";
          btn.dataset.thingsMake = o.kind;
          btn.textContent = o.title;
          btn.onclick = () => { step = { kind: "make", offer: o }; render(); };
          li.append(btn);
          ul.append(li);
        }
        sec.append(ul);
        container.append(sec);
      }
    };

    for (const [iface, items] of byIface.entries()) {
      const sec = document.createElement("div");
      sec.className = "pg-things-fields";
      sec.dataset.thingsInterface = iface;
      const h4 = document.createElement("h4");
      h4.className = "pg-things-group-head";
      h4.textContent = kindTitle(iface);
      sec.append(h4);
      renderPluginGroups(sec, items);
      box.append(sec);
    }
    if (plain.length > 0) renderPluginGroups(box, plain);
    host.append(box);
  };

  const loadLinkable = async (wsId: string) => {
    linkableErr = "";
    try {
      const qs = new URLSearchParams({ workspace: wsId });
      if (opts.of) qs.set("of", opts.of);
      const res = await apiFetch<any>("/api/things/workspaces/linkable?" + qs.toString());
      if (disposed) return;
      linkableRows = Array.isArray(res?.rows) ? res.rows : [];
      render();
    } catch (e: any) {
      if (!disposed) {
        linkableErr = e?.message || "Failed to load linkable things.";
        render();
      }
    }
  };

  sheet = openSheetFrame({
    title: "Add to Workspace",
    children: wrap,
    triggerEl: opts.triggerEl,
    onClose: () => {
      disposed = true;
      if (madeResult) opts.onAdded?.(madeResult.id, madeResult.what);
      else opts.onClose?.();
    },
  });

  const loadWs = async () => {
    errHandle.clear();
    try {
      const qs = opts.workspace ? "?workspace=" + encodeURIComponent(opts.workspace) : "";
      const res = await apiFetch<any>("/api/things/workspaces" + qs);
      if (disposed) return;
      wsData = res;
      wrap.dataset.thingsAddThing = String(res?.info?.workspace || "");
      wrap.dataset.thingsHeld = "";
      const titleEl = wrap.closest("[data-sheet-frame]")?.querySelector(".pg-sheet-title");
      if (titleEl && res?.info?.name) titleEl.textContent = "Add to " + res.info.name;
      if (part === "link" && res?.link) void loadLinkable(String(res?.info?.workspace || ""));
      render();
    } catch (e: any) {
      if (!disposed) errHandle.set(e?.message || "Failed to load workspace.");
    }
  };
  void loadWs();
}

// Upstream: apps/p4/plugins/things/settings-view.tsx:53-479 (Settings, WorkspaceSettings, ThingSettings,
//           FixedLine, GeneralView, ArchiveButton, Unlink, Confirm).
export type SettingsTarget =
  | { readonly kind: "workspace"; readonly workspace: string }
  | { readonly kind: "thing"; readonly workspace: string; readonly thing: string };

export function openSettingsSheet(opts: {
  target: SettingsTarget;
  triggerEl?: HTMLElement | null;
  onChanged?: () => void;
}): void {
  const narrow = typeof window.matchMedia === "function" ? window.matchMedia("(max-width: 47.99rem)").matches : window.innerWidth < 768;
  const root = document.createElement("div");
  root.className = "pg-things-part";
  root.dataset.thingsSettings = opts.target.kind;
  if (narrow) root.dataset.narrow = "";
  const errHandle = createActionError();
  root.append(errHandle.el);
  let disposed = false;
  let sheet: SheetFrameHandle | null = null;

  const makeSection = (title: string, marker: string, first: boolean, mount: (body: HTMLElement) => void): HTMLElement => {
    const det = document.createElement("details");
    det.className = "pg-things-section";
    det.dataset.thingsSection = marker;
    det.open = !narrow || first;
    const sum = document.createElement("summary");
    sum.className = "pg-things-section-toggle";
    sum.dataset.thingsSectionToggle = marker;
    sum.textContent = title;
    const fields = document.createElement("div");
    fields.className = "pg-things-section-fields";
    fields.dataset.thingsSectionFields = marker;
    det.append(sum, fields);
    const sync = () => {
      if (det.open) {
        if (fields.childElementCount === 0) mount(fields);
      } else {
        fields.innerHTML = "";
      }
    };
    sync();
    det.addEventListener("toggle", sync);
    return det;
  };

  const openUnlinkConfirm = (
    workspace: string,
    thing: string,
    name: string,
    initialExpect: "remove" | "delete",
    trigger: HTMLElement
  ) => {
    let expect: "remove" | "delete" = initialExpect;
    const cWrap = document.createElement("div");
    cWrap.className = "pg-things-fields";
    let cSheet: SheetFrameHandle | null = null;
    const renderConfirm = () => {
      cWrap.innerHTML = "";
      cWrap.dataset.thingsConfirm = expect;
      const titleEl = cWrap.closest("[data-sheet-frame]")?.querySelector(".pg-sheet-title");
      if (titleEl) titleEl.textContent = expect === "delete" ? "Delete" : "Remove from here";
      const p = document.createElement("p");
      p.className = "pg-things-faded";
      p.textContent = expect === "delete"
        ? ("Delete " + name + "? This was its last place: it goes for everyone.")
        : ("Remove " + name + " from here? It stays where else it is linked.");
      const cErr = createActionError();
      const row = document.createElement("div");
      row.className = "pg-things-btn-row";
      const yesBtn = document.createElement("button");
      yesBtn.type = "button";
      yesBtn.className = "pg-things-btn-danger";
      yesBtn.dataset.thingsConfirmYes = "";
      yesBtn.textContent = expect === "delete" ? "Delete" : "Remove from here";
      yesBtn.onclick = async () => {
        yesBtn.disabled = true;
        cErr.clear();
        try {
          await apiFetch("/api/things/workspaces/unlink-thing", {
            method: "POST",
            body: JSON.stringify({ workspace, thing, expect }),
          });
          cSheet?.close();
          sheet?.close();
          opts.onChanged?.();
          openSettingsSheet({ target: { kind: "workspace", workspace }, onChanged: opts.onChanged });
        } catch (e: any) {
          if (expect === "remove" && e?.messageKey === "lastLink") {
            expect = "delete";
            renderConfirm();
            return;
          }
          cErr.set(e?.message || "Could not update.");
          yesBtn.disabled = false;
        }
      };
      const cancelBtn = document.createElement("button");
      cancelBtn.type = "button";
      cancelBtn.className = "pg-btn-secondary";
      cancelBtn.textContent = "Cancel";
      cancelBtn.onclick = () => cSheet?.close();
      row.append(yesBtn, cancelBtn);
      cWrap.append(p, cErr.el, row);
    };
    cSheet = openSheetFrame({
      title: expect === "delete" ? "Delete" : "Remove from here",
      children: cWrap,
      triggerEl: trigger,
      onClose: () => {},
    });
    renderConfirm();
  };

  const load = async () => {
    errHandle.clear();
    try {
      if (opts.target.kind === "workspace") {
        const wsId = opts.target.workspace;
        const qs = wsId ? "?workspace=" + encodeURIComponent(wsId) : "";
        const res = await apiFetch<any>("/api/things/workspaces" + qs);
        if (disposed) return;
        root.innerHTML = "";
        const info = res?.info;
        if (!info || info.present !== true) {
          root.append(createNotAvailable());
          return;
        }
        const parent = info.parent ? String(info.parent) : "";
        const canRename = Boolean(parent && res.parentRename);
        const canArchive = Boolean(parent && res.parentLink);

        root.append(
          makeSection("General", "general", true, (body) => {
            const gBox = document.createElement("div");
            gBox.className = "pg-things-fields";
            gBox.dataset.thingsGeneral = "held";
            const gErr = createActionError();
            if (canRename) {
              const rf = createRenameField({
                label: "Name",
                value: info.name || "",
                onRename: async (nextName: string) => {
                  await apiFetch("/api/things/workspaces", {
                    method: "PATCH",
                    body: JSON.stringify({ parent, workspace: info.workspace, name: nextName }),
                  });
                  opts.onChanged?.();
                  await load();
                },
              });
              gBox.append(rf.el);

              const owLbl = document.createElement("label");
              owLbl.className = "pg-things-rename-label";
              owLbl.textContent = "Opens with";
              const sel = document.createElement("select");
              sel.className = "pg-form-input";
              sel.dataset.thingsOpensWith = "";
              const viewOptions: Array<{ value: string; label: string }> = [
                { value: "", label: "Its default view" },
                { value: "coding", label: "Coding" },
                { value: "admin", label: "Super Admin" },
              ];
              const populateOptions = (extra: Array<{ value: string; label: string }>) => {
                sel.innerHTML = "";
                const seen = new Set<string>();
                for (const vo of [...viewOptions, ...extra]) {
                  if (seen.has(vo.value)) continue;
                  seen.add(vo.value);
                  const opt = document.createElement("option");
                  opt.value = vo.value;
                  opt.textContent = vo.label;
                  opt.dataset.thingsView = vo.value;
                  if ((info.view || "") === vo.value) opt.selected = true;
                  sel.append(opt);
                }
              };
              populateOptions([]);
              void resolveViewChoices({ kind: "workspace", workspace: info.workspace }, "page").then((choices) => {
                if (disposed || !choices) return;
                const extra = choices
                  .filter((c): c is { readonly kind: "view"; readonly view: string; readonly title: string } => c.kind === "view")
                  .map((c) => ({ value: c.view, label: c.title }));
                populateOptions(extra);
              });
              sel.onchange = async () => {
                gErr.clear();
                try {
                  await apiFetch("/api/things/workspaces", {
                    method: "PATCH",
                    body: JSON.stringify({ parent, workspace: info.workspace, view: sel.value }),
                  });
                  opts.onChanged?.();
                } catch (e: any) {
                  gErr.set(e?.message || "Could not update default view.");
                }
              };
              owLbl.append(sel);
              gBox.append(owLbl);
            } else {
              const h4 = document.createElement("h4");
              h4.className = "pg-me-sec-title";
              h4.dataset.thingsName = "";
              h4.textContent = info.name || info.workspace;
              gBox.append(h4);
            }
            gBox.append(gErr.el);
            body.append(gBox);

            if (canArchive) {
              const aErr = createActionError();
              const aBtn = document.createElement("button");
              aBtn.type = "button";
              aBtn.className = "pg-btn-secondary";
              aBtn.dataset.thingsArchive = "archive";
              aBtn.textContent = "Archive";
              aBtn.onclick = async () => {
                aBtn.disabled = true;
                aErr.clear();
                try {
                  await apiFetch("/api/things/workspaces/archive", {
                    method: "POST",
                    body: JSON.stringify({ parent, workspace: info.workspace, archived: true }),
                  });
                  opts.onChanged?.();
                  sheet?.close();
                } catch (e: any) {
                  aErr.set(e?.message || "Could not archive workspace.");
                  aBtn.disabled = false;
                }
              };
              body.append(aBtn, aErr.el);
            }
          }),
          makeSection("What is here", "what", false, (body) => {
            const addBtn = document.createElement("button");
            addBtn.type = "button";
            addBtn.className = "pg-btn-secondary";
            addBtn.dataset.thingsAdd = "";
            addBtn.textContent = "Add";
            addBtn.onclick = () => openAddThingSheet({
              workspace: info.workspace,
              triggerEl: addBtn,
              onAdded: () => { opts.onChanged?.(); void load(); },
            });
            body.append(addBtn);
          }),
          makeSection("Who is here", "who", false, (body) => {
            const btn = document.createElement("button");
            btn.type = "button";
            btn.className = "pg-btn-secondary";
            btn.textContent = "Open Who is here";
            btn.onclick = () => openWhoIsHereSheet(info.workspace, btn);
            body.append(btn);
          }),
          makeSection("Who may", "who-may", false, (body) => {
            const btn = document.createElement("button");
            btn.type = "button";
            btn.className = "pg-btn-secondary";
            btn.textContent = "Open Who may";
            btn.onclick = () => openWhoMaySheet(info.workspace, info.workspace, "Who may", btn);
            body.append(btn);
          })
        );
        return;
      }

      // ThingSettings (upstream apps/p4/plugins/things/settings-view.tsx:100-175).
      const { workspace, thing } = opts.target;
      const qs = new URLSearchParams({ thing });
      if (workspace) qs.set("workspace", workspace);
      const [loc, wsRes] = await Promise.all([
        apiFetch<any>("/api/things/locate?" + qs.toString()),
        apiFetch<any>("/api/things/workspaces" + (workspace ? "?workspace=" + encodeURIComponent(workspace) : "")),
      ]);
      if (disposed) return;
      root.innerHTML = "";
      if (!loc || loc.kind !== "ready" || !loc.thingRow) {
        root.append(createNotAvailable());
        return;
      }
      const row = loc.thingRow;
      const wsId = String(wsRes?.info?.workspace || workspace || "");
      const whoMaySec = makeSection("Who may", "who-may", !row.letIn, (body) => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "pg-btn-secondary";
        btn.textContent = "Open Who may";
        btn.onclick = () => openWhoMaySheet(wsId, thing, "Who may", btn);
        body.append(btn);
      });
      if (!row.letIn) {
        root.append(whoMaySec);
        return;
      }

      const generalSec = makeSection("General", "general", true, (body) => {
        if (row.here) {
          const gBox = document.createElement("div");
          gBox.className = "pg-things-fields";
          gBox.dataset.thingsGeneral = "held";
          const gErr = createActionError();
          if (wsRes?.rename) {
            const rf = createRenameField({
              label: "Name",
              value: row.name || "",
              onRename: async (nextName: string) => {
                await apiFetch("/api/things/workspaces/thing", {
                  method: "PATCH",
                  body: JSON.stringify({ workspace: wsId, thing, name: nextName }),
                });
                opts.onChanged?.();
                await load();
              },
            });
            gBox.append(rf.el);

            const owLbl = document.createElement("label");
            owLbl.className = "pg-things-rename-label";
            owLbl.textContent = "Opens with";
            const sel = document.createElement("select");
            sel.className = "pg-form-input";
            sel.dataset.thingsOpensWith = "";
            for (const vo of [{ value: "", label: "Its default view" }]) {
              const opt = document.createElement("option");
              opt.value = vo.value;
              opt.textContent = vo.label;
              opt.dataset.thingsView = vo.value;
              sel.append(opt);
            }
            sel.onchange = async () => {
              gErr.clear();
              try {
                await apiFetch("/api/things/workspaces/thing", {
                  method: "PATCH",
                  body: JSON.stringify({ workspace: wsId, thing, view: sel.value }),
                });
                opts.onChanged?.();
              } catch (e: any) { gErr.set(e?.message || "Could not update default view."); }
            };
            owLbl.append(sel);
            gBox.append(owLbl);
          } else {
            const h4 = document.createElement("h4");
            h4.className = "pg-me-sec-title";
            h4.dataset.thingsName = "";
            h4.textContent = row.name || thing;
            gBox.append(h4);
          }
          gBox.append(gErr.el);
          body.append(gBox);

          if (row.fixed) {
            const fp = document.createElement("p");
            fp.className = "pg-things-fixed";
            fp.dataset.thingsFixedLine = String(wsRes?.info?.kind || "");
            fp.textContent = "Part of this workspace: it can't be removed, moved or linked elsewhere.";
            body.append(fp);
          } else if (wsRes?.link) {
            const expect: "remove" | "delete" = row.onlyHere ? "delete" : "remove";
            const uBtn = document.createElement("button");
            uBtn.type = "button";
            uBtn.className = "pg-things-btn-danger";
            uBtn.dataset.thingsUnlink = expect;
            uBtn.textContent = expect === "delete" ? "Delete" : "Remove from here";
            uBtn.onclick = () => openUnlinkConfirm(wsId, thing, row.name || thing, expect, uBtn);
            body.append(uBtn);
          }
        } else {
          const h4 = document.createElement("h4");
          h4.className = "pg-me-sec-title";
          h4.textContent = row.name || thing;
          const fromEl = document.createElement("span");
          fromEl.dataset.thingsFrom = "above";
          fromEl.textContent = row.from ? ("from " + row.from) : "from above";
          body.append(h4, fromEl);
          if (wsRes?.hide) {
            const hErr = createActionError();
            const lbl = document.createElement("label");
            lbl.className = "pg-things-check-row";
            const cb = document.createElement("input");
            cb.type = "checkbox";
            cb.checked = !row.hidden;
            cb.dataset.thingsHide = thing;
            cb.onchange = async () => {
              hErr.clear();
              try {
                await apiFetch("/api/things/workspaces/thing", {
                  method: "PATCH",
                  body: JSON.stringify({ workspace: wsId, thing, shown: cb.checked }),
                });
                opts.onChanged?.();
              } catch (e: any) {
                cb.checked = !cb.checked;
                hErr.set(e?.message || "Could not update visibility.");
              }
            };
            lbl.append(cb, document.createTextNode("Shown here"));
            body.append(lbl, hErr.el);
          }
        }
      });
      root.append(generalSec, whoMaySec);
    } catch (e: any) {
      if (!disposed) errHandle.set(e?.message || "Failed to load settings.");
    }
  };

  sheet = openSheetFrame({
    title: "Settings",
    children: root,
    triggerEl: opts.triggerEl,
    onClose: () => { disposed = true; },
  });
  void load();
}

// Upstream: apps/p4/plugins/things/settings-button.tsx:12-26 (SettingsButton).
export function createSettingsButton(workspace: string, name?: string, onChanged?: () => void): HTMLButtonElement {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "pg-things-gear-btn";
  btn.dataset.thingsSettingsButton = workspace;
  btn.setAttribute("aria-label", name ? ("Settings of " + name) : "Settings");
  btn.title = name ? ("Settings of " + name) : "Settings";
  btn.textContent = "⚙";
  btn.onclick = (ev: MouseEvent) => {
    ev.stopPropagation();
    openSettingsSheet({ target: { kind: "workspace", workspace }, triggerEl: btn, onChanged });
  };
  return btn;
}

// Upstream: apps/p4/plugins/things/share-and-ticks.tsx:62-450 (ShareAndTicks / WhoMay + AddParty).
export function openWhoMaySheet(workspace: string, thing: string, title: string, triggerEl?: HTMLElement | null): void {
  const wrap = document.createElement("div");
  wrap.className = "pg-things-fields";
  wrap.dataset.thingsManage = "share";
  const errHandle = createActionError();
  const body = document.createElement("div");
  body.className = "pg-things-fields";
  wrap.append(errHandle.el, body);
  let disposed = false;
  const pendingRows: Array<{ party: any; partyKey: string; name: string }> = [];

  const load = async () => {
    errHandle.clear();
    try {
      const qs = new URLSearchParams();
      if (workspace) qs.set("workspace", workspace);
      if (thing) qs.set("thing", thing);
      const snap = await apiFetch<any>("/api/things/who-may?" + qs.toString());
      if (disposed) return;
      body.innerHTML = "";
      const cols: any[] = Array.isArray(snap?.columns) ? snap.columns : [];
      const lines: any[] = Array.isArray(snap?.lines) ? snap.lines : [];
      const liveKeys = new Set(lines.map((l: any) => String(l.partyKey || "")));
      for (let i = pendingRows.length - 1; i >= 0; i--) {
        if (liveKeys.has(pendingRows[i].partyKey)) pendingRows.splice(i, 1);
      }
      const allLines = [
        ...lines,
        ...pendingRows.map((pr) => ({
          party: pr.party,
          partyKey: pr.partyKey,
          name: pr.name,
          cells: cols.map((c: any) => ({ tick: c.tick, local: "none", effective: false })),
        })),
      ];

      if (snap.canManage) {
        const addPartyBtn = document.createElement("button");
        addPartyBtn.type = "button";
        addPartyBtn.className = "pg-btn-secondary";
        addPartyBtn.dataset.thingsAddParty = "";
        addPartyBtn.textContent = "Add a person or group";
        addPartyBtn.onclick = () => {
          const pWrap = document.createElement("div");
          pWrap.className = "pg-things-fields";
          pWrap.dataset.thingsAddPartySheet = "";
          let pSheet: SheetFrameHandle | null = null;
          const picker = createPartyPicker({
            workspace: snap.workspace || workspace,
            purpose: "people",
            label: "Search",
            onPick: (picked) => {
              if (!liveKeys.has(picked.partyKey) && !pendingRows.some((r) => r.partyKey === picked.partyKey)) {
                pendingRows.push({ party: picked.party, partyKey: picked.partyKey, name: picked.name });
              }
              pSheet?.close();
              void load();
            },
          });
          pWrap.append(picker.el);
          pSheet = openSheetFrame({ title: "Add a person or group", children: pWrap, triggerEl: addPartyBtn, onClose: () => picker.dispose() });
        };
        body.append(addPartyBtn);
      }

      const narrow = typeof window.matchMedia === "function" ? window.matchMedia("(max-width: 47.99rem)").matches : window.innerWidth < 768;
      const regularCols = cols.filter((c: any) => c.kind !== "make");
      const makeCols = cols.filter((c: any) => c.kind === "make");
      let activePopover: HTMLElement | null = null;
      const closePopover = () => {
        if (activePopover) {
          activePopover.remove();
          activePopover = null;
        }
      };

      const makeCellBtn = (line: any, cell: any, label: string): HTMLButtonElement => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "pg-btn-secondary pg-things-cell";
        btn.setAttribute("aria-label", label);
        btn.dataset.look = cell.local === "withheld" ? "withheld" : cell.local === "given" ? "given" : (cell.effective ? "inherited" : "empty");
        btn.textContent = cell.local === "withheld" ? "✕" : (cell.effective ? "✓" : "·");
        btn.disabled = !snap.canManage;
        btn.onclick = async () => {
          btn.disabled = true;
          errHandle.clear();
          const nextVal = cell.local === "none" ? "given" : (cell.local === "given" ? "withheld" : "none");
          try {
            await apiFetch("/api/things/who-may", {
              method: "PUT",
              body: JSON.stringify({ workspace: snap.workspace, thing: snap.thing, party: line.party, tick: cell.tick, value: nextVal }),
            });
            closePopover();
            await load();
          } catch (e: any) {
            errHandle.set(e?.message || "Could not update permission.");
            btn.disabled = false;
          }
        };
        return btn;
      };

      const buildMakeGrants = (line: any): HTMLElement => {
        const grants = document.createElement("div");
        grants.className = "pg-things-fields";
        const cellByTick = new Map<string, any>();
        for (const c of (line.cells || [])) cellByTick.set(c.tick, c);
        const interfaces: Record<string, any> = snap.interfaces || {};
        const kinds: Record<string, any> = snap.kinds || {};
        const titleOf = (of: string) => of === "" ? "Anything" : nameOfKind(of);
        const faces = makeCols.filter((c: any) => c.of && interfaces[c.of] !== undefined);
        const under = (face: string) => makeCols.filter((c: any) => c.of && kinds[c.of]?.implements === face);
        const placed = new Set<string>();
        for (const f of faces) {
          placed.add(f.tick);
          for (const u of under(f.of)) placed.add(u.tick);
        }
        const rest = makeCols.filter((c: any) => c.of !== "" && !placed.has(c.tick));
        const addGrantRow = (col: any, nested: boolean) => {
          const row = document.createElement("div");
          row.className = "pg-things-row";
          row.dataset.thingsMakeGrant = col.tick;
          const lbl = document.createElement("span");
          lbl.className = nested ? "pg-things-nested" : "";
          lbl.textContent = titleOf(col.of || "");
          const cell = cellByTick.get(col.tick) || { tick: col.tick, local: "none", effective: false };
          row.append(lbl, makeCellBtn(line, cell, titleOf(col.of || "")));
          grants.append(row);
        };
        for (const col of makeCols.filter((c: any) => !c.of)) addGrantRow(col, false);
        for (const f of faces) {
          addGrantRow(f, false);
          for (const u of under(f.of)) addGrantRow(u, true);
        }
        for (const col of rest) addGrantRow(col, false);
        return grants;
      };

      const tbl = document.createElement("table");
      tbl.className = "pg-me-table";
      const thead = document.createElement("thead");
      const hr = document.createElement("tr");
      const h0 = document.createElement("th");
      h0.textContent = "Party";
      hr.append(h0);
      for (const c of regularCols) {
        const th = document.createElement("th");
        th.textContent = c.tick;
        hr.append(th);
      }
      if (makeCols.length > 0) {
        const thM = document.createElement("th");
        thM.textContent = "Make";
        hr.append(thM);
      }
      thead.append(hr);
      const tbody = document.createElement("tbody");
      for (const line of allLines) {
        const tr = document.createElement("tr");
        const tdP = document.createElement("td");
        const partyLabel = partyLabelOf(line.party, line.name || "");
        tdP.textContent = partyLabel;
        tr.append(tdP);
        const cellByTick = new Map<string, any>();
        for (const c of (line.cells || [])) cellByTick.set(c.tick, c);
        for (const col of regularCols) {
          const td = document.createElement("td");
          const cell = cellByTick.get(col.tick) || { tick: col.tick, local: "none", effective: false };
          td.append(makeCellBtn(line, cell, col.tick));
          tr.append(td);
        }
        if (makeCols.length > 0) {
          const tdM = document.createElement("td");
          const anyCol = makeCols.find((c: any) => !c.of);
          const allOn = Boolean(anyCol && cellByTick.get(anyCol.tick)?.effective);
          const someOn = makeCols.some((c: any) => Boolean(cellByTick.get(c.tick)?.effective));
          const summary = allOn ? "All" : someOn ? "Some" : "None";
          const mBtn = document.createElement("button");
          mBtn.type = "button";
          mBtn.className = "pg-btn-secondary";
          mBtn.dataset.thingsMake = line.partyKey;
          mBtn.textContent = summary + " ▸";
          mBtn.onclick = () => {
            closePopover();
            const grantsEl = buildMakeGrants(line);
            if (narrow) {
              const sWrap = document.createElement("div");
              sWrap.dataset.thingsMakeGrants = line.partyKey;
              sWrap.append(grantsEl);
              openSheetFrame({ title: "Make for " + partyLabel, children: sWrap, triggerEl: mBtn, onClose: () => {} });
            } else {
              const pop = document.createElement("div");
              pop.className = "pg-things-make-popover";
              pop.dataset.thingsMakeGrants = line.partyKey;
              const pTitle = document.createElement("h4");
              pTitle.className = "pg-things-make-title";
              pTitle.textContent = "Make for " + partyLabel;
              const closeBtn = document.createElement("button");
              closeBtn.type = "button";
              closeBtn.className = "pg-btn-secondary";
              closeBtn.textContent = "Done";
              closeBtn.onclick = closePopover;
              pop.append(pTitle, grantsEl, closeBtn);
              const rect = mBtn.getBoundingClientRect();
              pop.style.left = Math.max(8, Math.min(window.innerWidth - 280, rect.left)) + "px";
              pop.style.top = Math.max(8, Math.min(window.innerHeight - 260, rect.bottom + 4)) + "px";
              document.body.append(pop);
              activePopover = pop;
            }
          };
          tdM.append(mBtn);
          tr.append(tdM);
        }
        tbody.append(tr);
      }
      tbl.append(thead, tbody);
      body.append(tbl);
    } catch (e: any) {
      if (e?.status === 403 || e?.status === 404) {
        body.innerHTML = "";
        body.append(createNotAvailable());
      } else {
        errHandle.set(e?.message || "Failed to load permissions.");
      }
    }
  };
  openSheetFrame({
    title: title || "Who may",
    children: wrap,
    triggerEl,
    onClose: () => {
      disposed = true;
      document.querySelectorAll(".pg-things-make-popover").forEach((el) => el.remove());
    },
  });
  void load();
}

// Upstream: apps/p4/plugins/things/invite-dialog.tsx:28-190 (Invite dialog + GroupField PartyPicker).
export function openInviteSheet(workspace: string, workspaceName: string, triggerEl?: HTMLElement | null): void {
  const wrap = document.createElement("div");
  wrap.className = "pg-things-fields";
  wrap.dataset.thingsInvite = workspace || "";
  const errHandle = createActionError();
  let role: "member" | "guest" = "member";
  let uses: "one" | "several" = "one";
  let days = 7;
  let guestsOut = false;
  let pending = false;
  let chosenGroup: { group: string; label: string } | null = null;

  const noteInput = document.createElement("input");
  noteInput.type = "text";
  noteInput.className = "pg-form-input";
  noteInput.dataset.thingsInviteNote = "";
  noteInput.placeholder = "Optional note (e.g. for Leo)";

  const roleSel = document.createElement("select");
  roleSel.className = "pg-form-input";
  roleSel.innerHTML = '<option value="member">Member</option><option value="guest">Guest</option>';
  roleSel.onchange = () => { role = roleSel.value === "guest" ? "guest" : "member"; guestsOut = false; syncBtn(); };

  const usesSel = document.createElement("select");
  usesSel.className = "pg-form-input";
  usesSel.innerHTML = '<option value="one">One use</option><option value="several">Several uses</option>';
  usesSel.onchange = () => { uses = usesSel.value === "several" ? "several" : "one"; };

  const daysSel = document.createElement("select");
  daysSel.className = "pg-form-input";
  daysSel.innerHTML = '<option value="1">1 day</option><option value="7" selected>7 days</option><option value="30">30 days</option>';
  daysSel.onchange = () => { days = Number(daysSel.value) || 7; };

  // Optional GroupField using PartyPicker(purpose="inviteGroup") (upstream invite-dialog.tsx:159-190).
  const groupBox = document.createElement("div");
  groupBox.className = "pg-things-fields";
  groupBox.dataset.thingsInviteGroup = "";
  const chosenRow = document.createElement("div");
  chosenRow.className = "pg-things-btn-row";
  const renderChosenGroup = () => {
    chosenRow.innerHTML = "";
    if (!chosenGroup) return;
    const span = document.createElement("span");
    span.dataset.thingsInviteGroupChosen = chosenGroup.group;
    span.textContent = chosenGroup.label;
    const clearBtn = document.createElement("button");
    clearBtn.type = "button";
    clearBtn.className = "pg-btn-secondary";
    clearBtn.textContent = "No group";
    clearBtn.onclick = () => { chosenGroup = null; renderChosenGroup(); };
    chosenRow.append(span, clearBtn);
  };
  const groupPicker = createPartyPicker({
    workspace,
    purpose: "inviteGroup",
    label: "Also into a group",
    onPick: (picked) => {
      if (picked.party.kind === "group" && picked.party.group) {
        chosenGroup = { group: picked.party.group, label: picked.name };
        renderChosenGroup();
      }
    },
  });
  groupBox.append(groupPicker.el, chosenRow);

  const guestsNotice = document.createElement("div");
  guestsNotice.dataset.thingsInviteGuestsOut = "";
  guestsNotice.hidden = true;
  guestsNotice.textContent = "Guests were taken out of this workspace. Put Guests back to make a guest link.";

  const goBtn = document.createElement("button");
  goBtn.type = "button";
  goBtn.className = "pg-btn-primary";
  goBtn.dataset.thingsInviteGo = "";
  const syncBtn = () => {
    guestsNotice.hidden = !(guestsOut && role === "guest");
    goBtn.textContent = guestsOut && role === "guest" ? "Put Guests back and make the link" : "Make link";
    goBtn.disabled = pending;
  };
  syncBtn();

  const outBox = document.createElement("div");
  outBox.hidden = true;

  goBtn.onclick = async () => {
    pending = true;
    errHandle.clear();
    syncBtn();
    try {
      if (guestsOut && role === "guest") {
        await apiFetch("/api/things/people", { method: "POST", body: JSON.stringify({ workspace, action: "putGuestsBack" }) });
        guestsOut = false;
      }
      const res = await apiFetch<any>("/api/things/invites", {
        method: "POST",
        body: JSON.stringify({
          workspace,
          role,
          uses,
          note: noteInput.value.trim(),
          expires: days * 24 * 60 * 60 * 1000,
          group: chosenGroup ? chosenGroup.group : "",
        }),
      });
      const fullUrl = new URL(res.url, window.location.origin).href;
      outBox.innerHTML = "";
      const lbl = document.createElement("p");
      lbl.dataset.thingsInviteFor = "";
      lbl.textContent = res.note ? ("Invite link for " + res.note) : "Invite link";
      const urlInput = document.createElement("input");
      urlInput.type = "text";
      urlInput.readOnly = true;
      urlInput.className = "pg-form-input";
      urlInput.dataset.thingsInviteUrl = "";
      urlInput.value = fullUrl;
      const copyBtn = document.createElement("button");
      copyBtn.type = "button";
      copyBtn.className = "pg-btn-secondary";
      copyBtn.dataset.thingsInviteCopy = "";
      copyBtn.textContent = "Copy";
      copyBtn.onclick = () => { void navigator.clipboard?.writeText(fullUrl).catch(() => {}); };
      outBox.append(lbl, urlInput, copyBtn);
      outBox.hidden = false;
    } catch (e: any) {
      if (role === "guest" && String(e?.message || "").toLowerCase().includes("guests")) {
        guestsOut = true;
      } else {
        errHandle.set(e?.message || "Could not create invite link.");
      }
    } finally {
      pending = false;
      syncBtn();
    }
  };

  wrap.append(noteInput, roleSel, usesSel, daysSel, groupBox, guestsNotice, errHandle.el, goBtn, outBox);
  openSheetFrame({ title: "Invite to " + (workspaceName || "Pi"), children: wrap, triggerEl, onClose: () => groupPicker.dispose() });
}

// Upstream: apps/p4/plugins/things/who-is-here.tsx:57-330 (WhoIsHere + AddPerson + PersonView/GroupView links).
export function openWhoIsHereSheet(workspace: string, triggerEl?: HTMLElement | null): void {
  const wrap = document.createElement("div");
  wrap.className = "pg-things-fields";
  wrap.dataset.thingsWhoIsHere = workspace || "";
  const errHandle = createActionError();
  const body = document.createElement("div");
  body.className = "pg-things-fields";
  wrap.append(errHandle.el, body);
  let disposed = false;

  const load = async () => {
    errHandle.clear();
    try {
      const qs = workspace ? "?workspace=" + encodeURIComponent(workspace) : "";
      const snap = await apiFetch<any>("/api/things/people" + qs);
      if (disposed) return;
      body.innerHTML = "";

      const bar = document.createElement("div");
      bar.className = "pg-me-bar";
      const showsLbl = document.createElement("label");
      const showsCb = document.createElement("input");
      showsCb.type = "checkbox";
      showsCb.dataset.thingsShowsPeople = "";
      showsCb.checked = Boolean(snap.showsPeople);
      showsCb.disabled = !snap.canHide;
      showsCb.onchange = async () => {
        try {
          await apiFetch("/api/things/people", { method: "PATCH", body: JSON.stringify({ workspace: snap.workspace, showsPeople: showsCb.checked }) });
          await load();
        } catch (e: any) { errHandle.set(e?.message || "Failed to update."); }
      };
      showsLbl.append(showsCb, " Show people from above");
      bar.append(showsLbl);

      if (snap.canManage) {
        const addBtn = document.createElement("button");
        addBtn.type = "button";
        addBtn.className = "pg-btn-secondary";
        addBtn.dataset.thingsAddPerson = "";
        addBtn.textContent = "Add someone";
        addBtn.onclick = () => {
          const aWrap = document.createElement("div");
          aWrap.className = "pg-things-fields";
          aWrap.dataset.thingsAddPersonSheet = "";
          const aErr = createActionError();
          let aSheet: SheetFrameHandle | null = null;
          const picker = createPartyPicker({
            workspace: snap.workspace,
            purpose: "people",
            label: "Search",
            onPick: async (picked) => {
              picker.setDisabled(true);
              aErr.clear();
              try {
                await apiFetch("/api/things/people", {
                  method: "POST",
                  body: JSON.stringify({ workspace: snap.workspace, action: "putIn", party: picked.party }),
                });
                aSheet?.close();
                await load();
              } catch (e: any) {
                aErr.set(e?.message || "Could not add.");
                picker.setDisabled(false);
              }
            },
          });
          aWrap.append(picker.el, aErr.el);
          aSheet = openSheetFrame({ title: "Add someone", children: aWrap, triggerEl: addBtn, onClose: () => picker.dispose() });
        };

        const invBtn = document.createElement("button");
        invBtn.type = "button";
        invBtn.className = "pg-btn-secondary";
        invBtn.textContent = "Invite";
        invBtn.onclick = () => openInviteSheet(snap.workspace, snap.name, invBtn);

        const grpBtn = document.createElement("button");
        grpBtn.type = "button";
        grpBtn.className = "pg-btn-secondary";
        grpBtn.textContent = "Make group";
        grpBtn.onclick = () => {
          const gWrap = document.createElement("div");
          gWrap.className = "pg-things-fields";
          gWrap.dataset.thingsMakeGroupSheet = "";
          const gIn = document.createElement("input");
          gIn.type = "text";
          gIn.className = "pg-form-input";
          gIn.dataset.thingsGroupName = "";
          gIn.placeholder = "Group name";
          const gGo = document.createElement("button");
          gGo.type = "button";
          gGo.className = "pg-btn-primary";
          gGo.textContent = "Make group";
          gGo.disabled = true;
          gIn.oninput = () => { gGo.disabled = gIn.value.trim() === ""; };
          const gErr = createActionError();
          gWrap.append(gIn, gGo, gErr.el);
          const gSheet = openSheetFrame({ title: "Make group", children: gWrap, triggerEl: grpBtn, onClose: () => {} });
          gGo.onclick = async () => {
            const name = gIn.value.trim();
            if (!name) return;
            gGo.disabled = true;
            try {
              await apiFetch("/api/things/groups", { method: "POST", body: JSON.stringify({ workspace: snap.workspace, name }) });
              gSheet.close();
              await load();
            } catch (e: any) { gErr.set(e?.message || "Could not make group."); gGo.disabled = false; }
          };
        };

        const wmBtn = document.createElement("button");
        wmBtn.type = "button";
        wmBtn.className = "pg-btn-secondary";
        wmBtn.textContent = "Who may";
        wmBtn.onclick = () => openWhoMaySheet(snap.workspace, snap.workspace, "Who may", wmBtn);

        bar.append(addBtn, invBtn, grpBtn, wmBtn);
      }
      body.append(bar);

      const people: any[] = Array.isArray(snap.people) ? snap.people : [];
      if (people.length === 0) {
        const emp = document.createElement("p");
        emp.className = "pg-me-hint";
        emp.textContent = "Nobody here yet.";
        body.append(emp);
      } else {
        const tbl = document.createElement("table");
        tbl.className = "pg-me-table";
        for (const p of people) {
          const tr = document.createElement("tr");
          const td1 = document.createElement("td");
          if (p.party?.kind === "person" && p.party?.person) {
            const pBtn = document.createElement("button");
            pBtn.type = "button";
            pBtn.className = "pg-things-link-btn";
            pBtn.dataset.thingsOpenPerson = p.party.person;
            pBtn.textContent = p.name || p.partyKey;
            pBtn.onclick = () => openPersonViewSheet(snap.workspace, p.party.person, pBtn);
            td1.append(pBtn);
          } else if (p.party?.kind === "group" && p.party?.group) {
            const gBtn = document.createElement("button");
            gBtn.type = "button";
            gBtn.className = "pg-things-link-btn";
            gBtn.dataset.thingsOpenGroup = p.party.group;
            gBtn.textContent = p.name || p.partyKey;
            gBtn.onclick = () => openGroupViewSheet(snap.workspace, p.party.group, gBtn);
            td1.append(gBtn);
          } else {
            td1.textContent = p.name || p.partyKey;
          }
          if (p.owner) {
            const chip = document.createElement("span");
            chip.className = "pg-chip";
            chip.textContent = "Owner";
            td1.append(" ", chip);
          }
          if (p.guests) {
            const desc = document.createElement("div");
            desc.className = "pg-me-hint";
            desc.textContent = "Everyone who joined by a guest link";
            td1.append(desc);
          }
          const td2 = document.createElement("td");
          if (snap.canManage && !p.owner) {
            const rm = document.createElement("button");
            rm.type = "button";
            rm.className = "pg-btn-secondary";
            rm.dataset.thingsTakeOut = p.partyKey;
            rm.textContent = "Take out";
            const doTakeOut = async () => {
              await apiFetch("/api/things/people", { method: "POST", body: JSON.stringify({ workspace: snap.workspace, action: "takeOut", party: p.party }) });
              await load();
            };
            rm.onclick = async () => {
              if (p.guests && p.party?.kind === "group" && p.party?.group) {
                // Upstream: apps/p4/plugins/things/who-is-here.tsx:309-342 (TakeOutGuests confirm SheetFrame).
                const gWrap = document.createElement("div");
                gWrap.className = "pg-things-fields";
                gWrap.dataset.thingsTakeOutGuests = "";
                const countP = document.createElement("p");
                countP.className = "pg-things-faded";
                const gErr = createActionError();
                const row = document.createElement("div");
                row.className = "pg-things-btn-row";
                const goBtn = document.createElement("button");
                goBtn.type = "button";
                goBtn.className = "pg-things-btn-danger";
                goBtn.dataset.thingsTakeOutGuestsGo = "";
                goBtn.textContent = "Take out";
                goBtn.disabled = true;
                const cancelBtn = document.createElement("button");
                cancelBtn.type = "button";
                cancelBtn.className = "pg-btn-secondary";
                cancelBtn.dataset.thingsTakeOutGuestsCancel = "";
                cancelBtn.textContent = "Cancel";
                row.append(goBtn, cancelBtn);
                gWrap.append(countP, gErr.el, row);
                let gSheet: SheetFrameHandle | null = null;
                cancelBtn.onclick = () => gSheet?.close();
                goBtn.onclick = async () => {
                  goBtn.disabled = true;
                  gErr.clear();
                  try {
                    await doTakeOut();
                    gSheet?.close();
                  } catch (e: any) {
                    gErr.set(e?.message || "Could not remove Guests.");
                    goBtn.disabled = false;
                  }
                };
                gSheet = openSheetFrame({ title: "Take out Guests", children: gWrap, triggerEl: rm, onClose: () => {} });
                try {
                  const gInfo = await apiFetch<any>("/api/things/groups/" + encodeURIComponent(p.party.group));
                  const members: any[] = Array.isArray(gInfo?.group?.members) ? gInfo.group.members : (Array.isArray(gInfo?.members) ? gInfo.members : []);
                  const distinct = new Set(members.map((m: any) => String(m.person || m.id || ""))).size;
                  countP.dataset.thingsTakeOutGuestsCount = String(distinct);
                  countP.textContent = distinct === 1
                    ? "1 guest is in this group. Taking out Guests removes their access here and guest links stop working."
                    : (distinct + " guests are in this group. Taking out Guests removes their access here and guest links stop working.");
                  goBtn.disabled = false;
                } catch (e: any) {
                  if (e?.status === 403 || e?.status === 404) {
                    gErr.set("You can't see who is in this group.");
                  } else {
                    gErr.set(e?.message || "Could not load Guests.");
                  }
                }
                return;
              }
              try {
                await doTakeOut();
              } catch (e: any) { errHandle.set(e?.message || "Could not remove."); }
            };
            td2.append(rm);
          }
          tr.append(td1, td2);
          tbl.append(tr);
        }
        body.append(tbl);
      }
    } catch (e: any) {
      errHandle.set(e?.message || "Failed to load people.");
    }
  };
  openSheetFrame({ title: "Who is here", children: wrap, triggerEl, onClose: () => { disposed = true; } });
  void load();
}
// ─────────────────────────────────────────────────────────────────────────────
// Workspace MoveReport, MoveDialog, MovedNotice, MoveOptions, Drag-and-Drop
// Upstream: apps/p4/plugins/things/{move-read.ts,move-options.ts,move-dialog.tsx,
//           moved-notice.tsx,move-drop.ts,move-drag.ts}
// ─────────────────────────────────────────────────────────────────────────────

export interface MoveWorkspaceKindView {
  readonly leaf: boolean;
  readonly madeIn?: readonly string[];
}

export interface MoveReportLostThing {
  readonly thing?: string;
  readonly id?: string;
  readonly kind: string;
  readonly name: string;
}

export interface MoveReportLostParty {
  readonly partyKey?: string;
  readonly name: string;
  readonly unnamed?: boolean;
}

export interface MoveReportChoice {
  readonly thing: string;
  readonly what: string | { readonly key: string; readonly text?: string };
  readonly count: number;
}

export interface MoveReportData {
  readonly things: readonly MoveReportLostThing[];
  readonly unseenThings: number;
  readonly parties: readonly MoveReportLostParty[];
  readonly unseenParties: number;
  readonly groupUses: { readonly members: number; readonly ticks: number; readonly invites: number };
  readonly choices?: readonly MoveReportChoice[];
  readonly references?: readonly MoveReportChoice[];
  readonly archivedLeftOut: boolean;
}

export interface MoveOffer {
  readonly key: string;
  readonly label: string;
  readonly byDefault: boolean;
  run(signal?: AbortSignal): Promise<unknown>;
}

export interface MoveOfferArgs {
  readonly workspace: string;
  readonly kind: string;
  readonly to: string;
}

export interface MoveOption {
  readonly plugin?: string;
  readonly kinds: readonly string[];
  offer(args: MoveOfferArgs, signal?: AbortSignal): Promise<MoveOffer | undefined>;
}

const _moveOptions: MoveOption[] = [];

// Upstream: apps/p4/plugins/things/move-options.ts:43-61 (moveOption, offersOf).
export function registerMoveOption(option: MoveOption): () => void {
  _moveOptions.push(option);
  return () => {
    const idx = _moveOptions.indexOf(option);
    if (idx !== -1) _moveOptions.splice(idx, 1);
  };
}

export function getMoveOptions(): readonly MoveOption[] {
  return [..._moveOptions].sort((a, b) => (a.plugin || "").localeCompare(b.plugin || ""));
}

export async function offersOf(
  options: readonly MoveOption[],
  args: MoveOfferArgs,
  signal?: AbortSignal
): Promise<MoveOffer[]> {
  const offers: MoveOffer[] = [];
  for (const option of options) {
    if (signal?.aborted) break;
    if (!option.kinds.includes(args.kind)) continue;
    const offer = await option.offer(args, signal);
    if (offer !== undefined) offers.push(offer);
  }
  return offers;
}

// Upstream: apps/p4/plugins/things/move-read.ts:63-101 (mayGo, takesNothing, readMove, moveFrom).
export function mayGo(
  kinds: Readonly<Record<string, MoveWorkspaceKindView>>,
  moved: { readonly kind: string; readonly parent: string },
  destination: { readonly workspace: string; readonly kind: string; readonly link: boolean }
): boolean {
  const holds = kinds[destination.kind];
  const madeIn = kinds[moved.kind]?.madeIn;
  return (
    destination.link &&
    destination.workspace !== moved.parent &&
    holds !== undefined &&
    !holds.leaf &&
    (madeIn === undefined || madeIn.length === 0 || madeIn.includes(destination.kind))
  );
}

export function takesNothing(report: MoveReportData): boolean {
  const choices = report.choices ?? report.references ?? [];
  const uses = report.groupUses
    ? report.groupUses.members + report.groupUses.ticks + report.groupUses.invites
    : 0;
  return (
    (report.things?.length ?? 0) === 0 &&
    (report.unseenThings ?? 0) === 0 &&
    (report.parties?.length ?? 0) === 0 &&
    (report.unseenParties ?? 0) === 0 &&
    uses === 0 &&
    choices.length === 0
  );
}

export interface MoveTarget {
  readonly parent: string;
  readonly workspace: string;
  readonly kind: string;
  readonly to: string;
}

export interface ReadMoveResult {
  readonly kind: "ready";
  readonly report: MoveReportData;
  readonly offers: readonly MoveOffer[];
}

export async function readMove(
  target: MoveTarget,
  options: readonly MoveOption[] = getMoveOptions(),
  signal?: AbortSignal
): Promise<ReadMoveResult> {
  const res = await apiFetch("/api/things/workspaces/move-report", {
    method: "POST",
    body: JSON.stringify({ parent: target.parent, workspace: target.workspace, to: target.to }),
    signal,
  });
  const report: MoveReportData = res?.report ?? {
    things: [],
    unseenThings: 0,
    parties: [],
    unseenParties: 0,
    groupUses: { members: 0, ticks: 0, invites: 0 },
    choices: [],
    archivedLeftOut: false,
  };
  const offers = await offersOf(options, { workspace: target.workspace, kind: target.kind, to: target.to }, signal);
  return { kind: "ready", report, offers };
}

export async function moveFrom(
  args: { readonly parent: string; readonly workspace: string; readonly to: string },
  signal?: AbortSignal
): Promise<void> {
  await apiFetch("/api/things/workspaces/move", {
    method: "POST",
    body: JSON.stringify({ parent: args.parent, workspace: args.workspace, to: args.to }),
    signal,
  });
}

// Upstream: apps/p4/plugins/things/moved-notice.tsx:16-60 (MovedNotice).
export function createMovedNotice(opts: {
  name: string;
  toName: string;
  onUndo: () => void | Promise<void>;
  onDone: () => void;
  durationMs?: number;
}): { el: HTMLElement; dismiss: () => void } {
  const card = document.createElement("div");
  card.className = "pg-moved-notice";
  card.dataset.thingsMoved = "";
  card.setAttribute("role", "status");
  card.setAttribute("aria-live", "polite");

  const msg = document.createElement("span");
  msg.textContent = opts.name + " moved to " + opts.toName;

  const undoBtn = document.createElement("button");
  undoBtn.type = "button";
  undoBtn.className = "pg-btn-secondary";
  undoBtn.dataset.thingsMovedUndo = "";
  undoBtn.textContent = "Undo";

  let finished = false;
  const startPath = typeof location !== "undefined" ? location.pathname + location.search : "";
  let timer: number | undefined;

  const dismiss = () => {
    if (finished) return;
    finished = true;
    if (timer !== undefined) clearTimeout(timer);
    window.removeEventListener("popstate", onRoute);
    window.removeEventListener("piggy:route-changed", onRoute);
    card.remove();
    opts.onDone();
  };

  const onRoute = () => {
    const nowPath = typeof location !== "undefined" ? location.pathname + location.search : "";
    if (nowPath !== startPath) dismiss();
  };

  undoBtn.onclick = () => {
    void Promise.resolve(opts.onUndo());
    dismiss();
  };

  card.append(msg, undoBtn);
  timer = window.setTimeout(dismiss, opts.durationMs ?? 8000);
  window.addEventListener("popstate", onRoute);
  window.addEventListener("piggy:route-changed", onRoute);
  return { el: card, dismiss };
}

// Upstream: apps/p4/plugins/things/move-dialog.tsx:44-330 (MoveDialog).
export function openMoveDialog(opts: {
  parent: string;
  workspace: string;
  kind: string;
  name?: string;
  to?: string;
  onMoved?: (destination: string) => void;
  onClose?: () => void;
  triggerEl?: HTMLElement | null;
}): { close: () => void } {
  let disposed = false;
  let currentTo: string | undefined = opts.to;
  let currentLevel: string = opts.to ?? opts.parent;
  let moved = false;
  let pending = false;
  let wsName = opts.name || "";
  let currentRead: { kind: "none" } | { kind: "loading" } | { kind: "failed"; error: string } | ReadMoveResult = { kind: "none" };
  let chosen = new Set<MoveOffer>();
  let readAbort: AbortController | null = null;

  const wrap = document.createElement("div");
  wrap.className = "pg-move-dialog";
  wrap.dataset.thingsMove = opts.workspace;
  const isNarrow = () => typeof window !== "undefined" && typeof window.matchMedia === "function" && window.matchMedia("(max-width: 47.99rem)").matches;
  const syncNarrow = () => {
    if (isNarrow()) wrap.dataset.narrow = "";
    else delete wrap.dataset.narrow;
  };
  syncNarrow();

  const destSection = document.createElement("div");
  destSection.className = "pg-move-level";
  const destLabel = document.createElement("span");
  destLabel.className = "pg-form-label";
  destLabel.textContent = "Where it goes";
  const levelHost = document.createElement("div");
  levelHost.className = "pg-move-level";
  destSection.append(destLabel, levelHost);

  const reportHost = document.createElement("div");
  const confirmBtn = document.createElement("button");
  confirmBtn.type = "button";
  confirmBtn.className = "pg-btn-primary pg-move-confirm";
  confirmBtn.dataset.thingsMoveConfirm = "";
  confirmBtn.textContent = "Move";
  confirmBtn.disabled = true;

  const actionErr = createActionError();
  wrap.append(destSection, reportHost, confirmBtn, actionErr.el);

  const syncConfirm = () => {
    confirmBtn.disabled = currentTo === undefined || currentRead.kind !== "ready" || moved || pending;
  };

  const renderReport = () => {
    reportHost.innerHTML = "";
    syncConfirm();
    if (currentTo === undefined) return;
    if (currentRead.kind === "failed") {
      const errEl = createActionError();
      errEl.set(currentRead.error);
      reportHost.append(errEl.el);
      return;
    }
    if (currentRead.kind !== "ready") return;
    const { report, offers } = currentRead;
    const stack = document.createElement("div");
    stack.className = "pg-move-report";
    stack.dataset.thingsMoveReport = "";

    const names = new Map<string, string>();
    for (const t of report.things || []) {
      const tid = t.id || t.thing || "";
      if (tid) names.set(tid, t.name);
    }
    const uses = report.groupUses
      ? report.groupUses.members + report.groupUses.ticks + report.groupUses.invites
      : 0;
    const people = (report.parties || []).map((row) => (row.unnamed ? "an agent" : row.name));

    if (takesNothing(report)) {
      const p = document.createElement("div");
      p.textContent = "What comes here from above and who is here stay as they are.";
      stack.append(p);
    }
    if ((report.things?.length ?? 0) > 0) {
      const p = document.createElement("div");
      p.dataset.thingsMoveLost = "";
      p.textContent = "Stops coming here: " + report.things.map((t) => t.name).join(", ");
      stack.append(p);
    }
    if ((report.unseenThings ?? 0) > 0) {
      const p = document.createElement("div");
      p.textContent = report.unseenThings === 1
        ? "1 more thing you can't see"
        : report.unseenThings + " more things you can't see";
      stack.append(p);
    }
    if (people.length > 0) {
      const p = document.createElement("div");
      p.dataset.thingsMovePeople = "";
      p.textContent = "No longer here: " + people.join(", ");
      stack.append(p);
    }
    if ((report.unseenParties ?? 0) > 0) {
      const p = document.createElement("div");
      p.textContent = report.unseenParties === 1
        ? "1 more person"
        : report.unseenParties + " more people";
      stack.append(p);
    }
    if (uses > 0) {
      const p = document.createElement("div");
      p.dataset.thingsMoveUses = "";
      p.textContent = uses === 1
        ? "1 use of a group that can't be used there is removed"
        : uses + " uses of groups that can't be used there are removed";
      stack.append(p);
    }
    const choices = report.choices ?? report.references ?? [];
    for (const ch of choices) {
      const p = document.createElement("div");
      p.dataset.thingsMoveChoice = ch.thing;
      const whatText = typeof ch.what === "string" ? ch.what : (ch.what?.text || ch.what?.key || "Choices");
      const thingName = names.get(ch.thing) || "a thing you can't see";
      p.textContent = whatText + ": " + ch.count + " here use " + thingName;
      stack.append(p);
    }
    if (report.archivedLeftOut) {
      const p = document.createElement("div");
      p.textContent = "Archived sessions below aren't counted.";
      stack.append(p);
    }
    for (const offer of offers) {
      const lbl = document.createElement("label");
      lbl.className = "pg-move-option";
      const cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = chosen.has(offer);
      cb.dataset.thingsMoveOption = offer.key;
      cb.onchange = () => {
        if (cb.checked) chosen.add(offer);
        else chosen.delete(offer);
      };
      const span = document.createElement("span");
      span.textContent = offer.label;
      lbl.append(cb, span);
      stack.append(lbl);
    }
    reportHost.append(stack);
  };

  const loadReport = async (dest: string | undefined) => {
    if (readAbort) {
      readAbort.abort();
      readAbort = null;
    }
    if (dest === undefined) {
      currentRead = { kind: "none" };
      chosen = new Set();
      renderReport();
      return;
    }
    const abort = new AbortController();
    readAbort = abort;
    currentRead = { kind: "loading" };
    chosen = new Set();
    renderReport();
    try {
      const ready = await readMove(
        { parent: opts.parent, workspace: opts.workspace, kind: opts.kind, to: dest },
        getMoveOptions(),
        abort.signal
      );
      if (disposed || abort.signal.aborted) return;
      currentRead = ready;
      chosen = new Set(ready.offers.filter((o) => o.byDefault));
      renderReport();
    } catch (e: any) {
      if (disposed || abort.signal.aborted) return;
      currentRead = { kind: "failed", error: e?.message || "Could not check move." };
      renderReport();
    }
  };

  const loadLevel = async (at: string) => {
    levelHost.innerHTML = "";
    try {
      const data = await apiFetch("/api/things/workspaces?workspace=" + encodeURIComponent(at));
      if (disposed || !data?.info) return;
      const info = data.info;
      const kinds: Record<string, MoveWorkspaceKindView> = data.workspaceKinds || {};
      const children: Array<{ workspace: string; kind: string; name: string; link: boolean }> = Array.isArray(data.children) ? data.children : [];
      const sorted = [...children].sort((a, b) => (a.name || "").localeCompare(b.name || ""));

      const bar = document.createElement("div");
      bar.className = "pg-move-level-bar";
      if (info.parent) {
        const upBtn = document.createElement("button");
        upBtn.type = "button";
        upBtn.className = "pg-btn-secondary";
        upBtn.dataset.thingsMoveUp = "";
        upBtn.setAttribute("aria-label", "Up");
        upBtn.textContent = "↑";
        upBtn.onclick = () => {
          currentLevel = info.parent;
          void loadLevel(currentLevel);
        };
        bar.append(upBtn);
      }
      const hereBtn = document.createElement("button");
      hereBtn.type = "button";
      hereBtn.dataset.thingsMoveHere = info.workspace;
      hereBtn.className = currentTo === info.workspace ? "pg-btn-primary" : "pg-btn-secondary";
      hereBtn.textContent = "Move here";
      const canHere = info.workspace !== opts.workspace && mayGo(
        kinds,
        { kind: opts.kind, parent: opts.parent },
        { workspace: info.workspace, kind: info.kind, link: Boolean(data.link) }
      );
      hereBtn.disabled = !canHere;
      hereBtn.onclick = () => {
        currentTo = info.workspace;
        void loadLevel(currentLevel);
        void loadReport(currentTo);
      };
      bar.append(hereBtn);
      levelHost.append(bar);

      const ul = document.createElement("ul");
      ul.className = "pg-move-rows";
      for (const row of sorted) {
        const li = document.createElement("li");
        li.className = "pg-move-row";
        const isSelf = row.workspace === opts.workspace;
        const allowed = !isSelf && mayGo(
          kinds,
          { kind: opts.kind, parent: opts.parent },
          { workspace: row.workspace, kind: row.kind, link: Boolean(row.link) }
        );
        const destBtn = document.createElement("button");
        destBtn.type = "button";
        destBtn.className = (currentTo === row.workspace ? "pg-btn-primary" : "pg-btn-secondary") + " pg-move-destination";
        destBtn.dataset.thingsMoveDestination = row.workspace;
        destBtn.disabled = !allowed;
        destBtn.textContent = row.name || row.workspace;
        destBtn.onclick = () => {
          currentTo = row.workspace;
          void loadLevel(currentLevel);
          void loadReport(currentTo);
        };
        li.append(destBtn);

        const isContainer = kinds[row.kind]?.leaf === false;
        if (isContainer && !isSelf) {
          const intoBtn = document.createElement("button");
          intoBtn.type = "button";
          intoBtn.className = "pg-btn-secondary";
          intoBtn.dataset.thingsMoveInto = row.workspace;
          intoBtn.setAttribute("aria-label", "Into " + (row.name || row.workspace));
          intoBtn.textContent = "›";
          intoBtn.onclick = () => {
            currentLevel = row.workspace;
            void loadLevel(currentLevel);
          };
          li.append(intoBtn);
        }
        ul.append(li);
      }
      levelHost.append(ul);
    } catch (e: any) {
      actionErr.set(e?.message || "Failed to load workspace level.");
    }
  };

  const sheet = openSheetFrame({
    title: "Move " + (wsName || opts.workspace),
    children: wrap,
    triggerEl: opts.triggerEl,
    onClose: () => {
      disposed = true;
      if (readAbort) readAbort.abort();
      opts.onClose?.();
    },
  });

  confirmBtn.onclick = async () => {
    if (currentTo === undefined || currentRead.kind !== "ready" || moved || pending) return;
    const dest = currentTo;
    const offersToRun = currentRead.offers.filter((o) => chosen.has(o));
    pending = true;
    actionErr.clear();
    syncConfirm();
    try {
      await moveFrom({ parent: opts.parent, workspace: opts.workspace, to: dest });
      moved = true;
      for (const offer of offersToRun) {
        await offer.run();
      }
      opts.onMoved?.(dest);
      sheet.close();
    } catch (e: any) {
      actionErr.set(e?.message || "Move failed.");
    } finally {
      pending = false;
      syncConfirm();
    }
  };

  void loadLevel(currentLevel);
  if (currentTo !== undefined) void loadReport(currentTo);
  return sheet;
}

// Upstream: apps/p4/plugins/things/move-drop.ts:29-71 (useMoveDrop).
export async function handleMoveDrop(
  args: MoveTarget & { readonly name: string; readonly toName: string },
  opts: {
    noticeHost?: HTMLElement | null;
    onMoved?: (destination: string) => void;
    onError?: (msg: string) => void;
  } = {}
): Promise<"moved" | "dialog" | "error"> {
  try {
    const read = await readMove(args, getMoveOptions());
    if (!takesNothing(read.report) || read.offers.some((o) => o.byDefault)) {
      openMoveDialog({
        parent: args.parent,
        workspace: args.workspace,
        kind: args.kind,
        name: args.name,
        to: args.to,
        onMoved: opts.onMoved,
      });
      return "dialog";
    }
    await moveFrom(args);
    opts.onMoved?.(args.to);
    if (opts.noticeHost) {
      const notice = createMovedNotice({
        name: args.name,
        toName: args.toName,
        onUndo: async () => {
          try {
            await moveFrom({ parent: args.to, workspace: args.workspace, to: args.parent });
            opts.onMoved?.(args.parent);
          } catch (e: any) {
            opts.onError?.(e?.message || "Undo failed.");
          }
        },
        onDone: () => {},
      });
      opts.noticeHost.prepend(notice.el);
    }
    return "moved";
  } catch (e: any) {
    opts.onError?.(e?.message || "Move failed.");
    return "error";
  }
}

// Upstream: apps/p4/plugins/things/move-drag.ts:62-154 (useWorkspaceDrag).
export interface DraggedWorkspace {
  readonly workspace: string;
  readonly kind: string;
  readonly parent: string;
  readonly name: string;
}

export interface WorkspaceDropTarget {
  readonly workspace: string;
  readonly kind: string;
  readonly name: string;
  readonly link: boolean;
  readonly path: readonly string[];
  readonly onHover?: () => void;
}

export function createWorkspaceDrag(
  getKinds: () => Readonly<Record<string, MoveWorkspaceKindView>>,
  onDrop: (item: DraggedWorkspace, target: WorkspaceDropTarget) => void
) {
  const DRAG_START = 5;
  const HOVER_MS = 600;
  const targets = new Map<string, { target: WorkspaceDropTarget; el: HTMLElement }>();
  let activeItem: DraggedWorkspace | undefined;
  let overId: string | undefined;

  const allowed = (item: DraggedWorkspace, target: WorkspaceDropTarget): boolean =>
    mayGo(getKinds(), item, target) && !target.path.includes(item.workspace);

  const syncAttrs = () => {
    for (const [id, entry] of targets) {
      entry.el.dataset.thingsDropTarget = id;
      if (!activeItem) {
        delete entry.el.dataset.thingsDrop;
        delete entry.el.dataset.thingsDropOver;
      } else {
        entry.el.dataset.thingsDrop = allowed(activeItem, entry.target) ? "allowed" : "refused";
        if (overId === id) entry.el.dataset.thingsDropOver = "";
        else delete entry.el.dataset.thingsDropOver;
      }
    }
  };

  const swallowClick = (ev: MouseEvent) => {
    ev.stopPropagation();
    ev.preventDefault();
  };

  const start = (item: DraggedWorkspace, ev: PointerEvent) => {
    if (ev.button !== 0 || ev.pointerType === "touch") return;
    const { pointerId, clientX, clientY } = ev;
    let moving = false;
    let at: WorkspaceDropTarget | undefined;
    let hoverTimer: number | undefined;

    const targetAt = (x: number, y: number): WorkspaceDropTarget | undefined => {
      const hit = document.elementFromPoint(x, y)?.closest<HTMLElement>("[data-things-drop-target]");
      const id = hit?.getAttribute("data-things-drop-target") ?? "";
      const entry = targets.get(id);
      return entry && allowed(item, entry.target) ? entry.target : undefined;
    };

    const onMove = (next: PointerEvent) => {
      if (next.pointerId !== pointerId) return;
      if (!moving && Math.hypot(next.clientX - clientX, next.clientY - clientY) < DRAG_START) return;
      if (!moving) {
        moving = true;
        activeItem = item;
        syncAttrs();
      }
      const t = targetAt(next.clientX, next.clientY);
      if (t?.workspace === at?.workspace) return;
      at = t;
      overId = t?.workspace;
      syncAttrs();
      if (hoverTimer !== undefined) { clearTimeout(hoverTimer); hoverTimer = undefined; }
      if (t?.onHover) hoverTimer = window.setTimeout(t.onHover, HOVER_MS);
    };

    const stop = (drop: boolean) => {
      window.removeEventListener("pointermove", onMove, true);
      window.removeEventListener("pointerup", onUp, true);
      window.removeEventListener("pointercancel", onCancel, true);
      window.removeEventListener("keydown", onKey, true);
      if (hoverTimer !== undefined) { clearTimeout(hoverTimer); hoverTimer = undefined; }
      activeItem = undefined;
      overId = undefined;
      syncAttrs();
      if (!moving) return;
      window.addEventListener("click", swallowClick, { capture: true, once: true });
      window.setTimeout(() => window.removeEventListener("click", swallowClick, true), 0);
      if (drop && at) onDrop(item, at);
    };

    const onUp = (next: PointerEvent) => {
      if (next.pointerId !== pointerId) return;
      if (moving) at = targetAt(next.clientX, next.clientY);
      stop(true);
    };
    const onCancel = (next: PointerEvent) => {
      if (next.pointerId === pointerId) stop(false);
    };
    const onKey = (next: KeyboardEvent) => {
      if (next.key === "Escape") stop(false);
    };

    window.addEventListener("pointermove", onMove, true);
    window.addEventListener("pointerup", onUp, true);
    window.addEventListener("pointercancel", onCancel, true);
    window.addEventListener("keydown", onKey, true);
  };

  return {
    bindSource(el: HTMLElement, item: DraggedWorkspace): () => void {
      const handler = (ev: PointerEvent) => start(item, ev);
      el.addEventListener("pointerdown", handler);
      return () => el.removeEventListener("pointerdown", handler);
    },
    registerTarget(el: HTMLElement, target: WorkspaceDropTarget): () => void {
      el.dataset.thingsDropTarget = target.workspace;
      targets.set(target.workspace, { target, el });
      syncAttrs();
      return () => {
        if (targets.get(target.workspace)?.el === el) targets.delete(target.workspace);
      };
    },
  };
}

// ─────────────────────────────────────────────────────────────────────────────
// ConversationTranscript primitives: RowCache, VirtualLayout, KeptHeights,
// RowEstimator, ShownTracker, markRead, Senders, TranscriptMessages, ImageGrid
// Upstream: apps/p4/plugins/transcript/{row-cache.ts,list/layout.ts,
//           list/heights.ts,list/estimate.ts,shown.ts,mark-read.ts,senders.ts,
//           messages.ts,rows/images.tsx,conversation-model.ts}
// ─────────────────────────────────────────────────────────────────────────────

// Upstream: apps/p4/plugins/transcript/row-cache.ts:7-29 (RowCache).
export class RowCache<R> {
  private _rows = new Map<string, { readonly inputs: readonly unknown[]; readonly row: R }>();
  private _seen = new Map<string, { readonly inputs: readonly unknown[]; readonly row: R }>();

  row(key: string, inputs: readonly unknown[], build: () => R): R {
    const kept = this._rows.get(key) ?? this._seen.get(key);
    const row =
      kept !== undefined &&
      kept.inputs.length === inputs.length &&
      kept.inputs.every((input, i) => input === inputs[i])
        ? kept.row
        : build();
    this._seen.set(key, row === kept?.row ? kept : { inputs, row });
    return row;
  }

  sweep(): void {
    this._rows = this._seen;
    this._seen = new Map();
  }
}

// Upstream: apps/p4/plugins/transcript/list/layout.ts:6-87 (Layout).
export class VirtualLayout {
  readonly keys: readonly string[];
  private readonly _heights: Float64Array;
  private readonly _offsets: Float64Array;
  private readonly _index = new Map<string, number>();
  private _stale: number;

  constructor(keys: readonly string[], heightOf: (key: string, index: number) => number) {
    this.keys = keys;
    this._heights = new Float64Array(keys.length);
    this._offsets = new Float64Array(keys.length + 1);
    for (let i = 0; i < keys.length; i++) {
      this._heights[i] = heightOf(keys[i]!, i);
      this._offsets[i + 1] = this._offsets[i]! + this._heights[i]!;
      this._index.set(keys[i]!, i);
    }
    this._stale = keys.length + 1;
  }

  get length(): number { return this.keys.length; }
  get total(): number { this._refresh(); return this._offsets[this.keys.length]!; }
  indexOf(key: string): number | undefined { return this._index.get(key); }
  offset(index: number): number { this._refresh(); return this._offsets[index]!; }
  height(index: number): number { return this._heights[index]!; }

  setHeight(index: number, height: number): boolean {
    if (this._heights[index] === height) return false;
    this._heights[index] = height;
    this._stale = Math.min(this._stale, index + 1);
    return true;
  }

  rowAt(y: number): number {
    this._refresh();
    let low = 0;
    let high = this.keys.length - 1;
    while (low < high) {
      const middle = (low + high + 1) >> 1;
      if (this._offsets[middle]! <= y) low = middle;
      else high = middle - 1;
    }
    return Math.max(low, 0);
  }

  range(top: number, bottom: number): readonly [number, number] {
    if (this.keys.length === 0) return [0, 0];
    return [this.rowAt(top), Math.min(this.rowAt(bottom) + 1, this.keys.length)];
  }

  private _refresh(): void {
    if (this._stale > this.keys.length) return;
    for (let i = this._stale; i <= this.keys.length; i++) {
      this._offsets[i] = this._offsets[i - 1]! + this._heights[i - 1]!;
    }
    this._stale = this.keys.length + 1;
  }
}

// Upstream: apps/p4/plugins/transcript/list/heights.ts:6-29 (KeptHeights).
export const KEPT_CONVERSATIONS = 8;
export class KeptHeights {
  private readonly _conversations = new Map<string, Map<string, number>>();

  of(id: string): Map<string, number> {
    let heights = this._conversations.get(id);
    if (heights === undefined) heights = new Map();
    else this._conversations.delete(id);
    this._conversations.set(id, heights);
    if (this._conversations.size > KEPT_CONVERSATIONS) {
      const oldest = this._conversations.keys().next().value;
      if (oldest !== undefined) this._conversations.delete(oldest);
    }
    return heights;
  }

  has(id: string): boolean { return this._conversations.has(id); }
}

// Upstream: apps/p4/plugins/transcript/list/estimate.ts:39-73 (RowEstimator).
export interface EstimableRow {
  readonly kind: string;
  readonly chars: number;
  readonly images: readonly { readonly width: number | null; readonly height: number | null }[];
}

const _EST_BASE: Readonly<Record<string, number>> = {
  edge: 40, gap: 40, user: 48, answer: 56, streaming: 56, activity: 40,
  call: 44, thought: 32, entry: 48, marker: 32, failed: 56, queued: 48,
  compacting: 32, "run-failed": 56,
};

export class RowEstimator {
  private _width = 600;
  private readonly _learned = new Map<string, { measured: number; estimated: number }>();

  resize(width: number): void { if (width > 0) this._width = width; }

  estimate(row: EstimableRow): number {
    const learned = this._learned.get(row.kind);
    const scale = learned === undefined || learned.estimated === 0 ? 1 : learned.measured / learned.estimated;
    return Math.round(this._raw(row) * scale);
  }

  learn(row: EstimableRow, height: number): void {
    const learned = this._learned.get(row.kind) ?? { measured: 0, estimated: 0 };
    learned.measured += height;
    learned.estimated += this._raw(row);
    this._learned.set(row.kind, learned);
  }

  private _raw(row: EstimableRow): number {
    const perLine = Math.max(Math.floor(this._width / 7.5), 20);
    const lines = row.chars === 0 ? 0 : Math.ceil(row.chars / perLine);
    const images = row.images.reduce((sum, { width, height }) => {
      if (width === null || height === null || width === 0) return sum + 240;
      return sum + Math.min((height * Math.min(width, this._width)) / width, 480);
    }, 0);
    return (_EST_BASE[row.kind] ?? 40) + lines * 24 + images;
  }
}

// Upstream: apps/p4/plugins/transcript/shown.ts:7-63 (ShownTracker) + mark-read.ts:9-20 (markRead).
export class ShownTracker {
  private readonly _report: (answeredAt: number) => void;
  private readonly _rows = new Map<Element, number>();
  private readonly _onScreen = new Set<Element>();
  private _observer: IntersectionObserver | undefined;
  private _reported = 0;
  private readonly _check = (): void => {
    if (typeof document !== "undefined" && document.visibilityState !== "visible") return;
    let newest = this._reported;
    for (const el of this._onScreen) newest = Math.max(newest, this._rows.get(el) ?? 0);
    if (newest === this._reported) return;
    this._reported = newest;
    this._report(newest);
  };

  constructor(report: (answeredAt: number) => void) {
    this._report = report;
    if (typeof document !== "undefined") {
      document.addEventListener("visibilitychange", this._check);
    }
  }

  root(rootEl: Element | null): void {
    this._observer?.disconnect();
    this._observer = undefined;
    this._onScreen.clear();
    if (rootEl === null || typeof IntersectionObserver === "undefined") return;
    this._observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) this._onScreen.add(entry.target);
          else this._onScreen.delete(entry.target);
        }
        this._check();
      },
      { root: rootEl }
    );
    for (const el of this._rows.keys()) this._observer.observe(el);
  }

  watch(el: Element, answeredAt: number): () => void {
    this._rows.set(el, answeredAt);
    this._observer?.observe(el);
    return () => {
      this._rows.delete(el);
      this._onScreen.delete(el);
      this._observer?.unobserve(el);
    };
  }

  close(): void {
    this._observer?.disconnect();
    if (typeof document !== "undefined") {
      document.removeEventListener("visibilitychange", this._check);
    }
  }
}

export async function markConversationRead(sessionId: string, answeredAt: number): Promise<void> {
  if (!sessionId || answeredAt <= 0) return;
  try {
    await apiFetch("/api/coding/read-at", {
      method: "POST",
      body: JSON.stringify({ conversationId: sessionId, answeredAt }),
    });
  } catch {}
}

// Upstream: apps/p4/plugins/transcript/senders.ts:13-88 (Senders, senderOf, sameAuthor).
export type InputAuthor =
  | { readonly kind: "person"; readonly id: string; readonly name?: string }
  | { readonly kind: "agent"; readonly session: string; readonly name?: string }
  | { readonly kind: "subagent"; readonly conversation: string; readonly name: string; readonly outcome: "answered" | "failed" };

export type ResolvedSender =
  | { readonly kind: "reader" }
  | { readonly kind: "person"; readonly name?: string }
  | { readonly kind: "agent"; readonly title?: string }
  | { readonly kind: "subagent"; readonly name: string; readonly intent: "answered" | "failed" };

export interface SendersTable {
  readonly reader: string | undefined;
  readonly nameOf: (person: string) => string | undefined;
}

export const SOMEONE_SENDER: ResolvedSender = { kind: "person", name: undefined };

export function senderOf(author: InputAuthor | undefined, senders: SendersTable): ResolvedSender {
  switch (author?.kind) {
    case undefined:
      return { kind: "agent", title: undefined };
    case "person":
      return senders.reader === undefined || author.id === senders.reader
        ? { kind: "reader" }
        : { kind: "person", name: senders.nameOf(author.id) ?? author.name };
    case "agent":
      return { kind: "agent", title: author.name };
    case "subagent":
      return { kind: "subagent", name: author.name, intent: author.outcome };
    default:
      return SOMEONE_SENDER;
  }
}

export function sameAuthor(one: InputAuthor | undefined, other: InputAuthor | undefined): boolean {
  switch (one?.kind) {
    case undefined:
      return other === undefined;
    case "person":
      return other?.kind === "person" && other.id === one.id;
    case "agent":
      return other?.kind === "agent" && other.session === one.session;
    case "subagent":
      return other?.kind === "subagent" && other.conversation === one.conversation;
  }
}

// Upstream: apps/p4/plugins/transcript/conversation-model.ts:44-201 (ConversationModel, ConversationModels).
export type TranscriptItem =
  | { readonly kind: "earlier" }
  | { readonly kind: "gap"; readonly minEntryId?: number; readonly maxEntryId?: number }
  | { readonly kind: "entry"; readonly entry: { readonly id: number | string; [k: string]: any } };

export type ConversationModelState = "waiting" | "missing" | "ready";
export type EarlierState = "more" | "loading" | "start";

export class ConversationTranscriptModel {
  private _items: readonly TranscriptItem[] = [];
  private _byId = new Map<string, TranscriptItem>();
  private _earlier: EarlierState = "start";
  private _state: ConversationModelState = "waiting";
  private readonly _listeners = new Set<() => void>();

  items(): readonly TranscriptItem[] { return this._items; }
  state(): ConversationModelState { return this._state; }
  earlier(): EarlierState { return this._earlier; }

  subscribe(listener: () => void): () => void {
    this._listeners.add(listener);
    return () => { this._listeners.delete(listener); };
  }

  merge(entries: readonly any[] | null, opts?: { hasEarlier?: boolean; gap?: { minEntryId?: number; maxEntryId?: number } }): void {
    if (entries === null) {
      if (this._state !== "missing") {
        this._state = "missing";
        this._notify();
      }
      return;
    }
    let changed = this._state !== "ready";
    for (const e of entries) {
      const key = String(e.id ?? e.entryId ?? "");
      if (!key) continue;
      if (!this._byId.has(key)) {
        this._byId.set(key, { kind: "entry", entry: e });
        changed = true;
      }
    }
    const nextEarlier: EarlierState = opts?.hasEarlier ? (this._earlier === "loading" ? "loading" : "more") : "start";
    if (nextEarlier !== this._earlier) changed = true;
    if (!changed) return;
    this._state = "ready";
    this._earlier = nextEarlier;
    const nextItems: TranscriptItem[] = [];
    if (opts?.hasEarlier) nextItems.push({ kind: "earlier" });
    if (opts?.gap) nextItems.push({ kind: "gap", ...opts.gap });
    for (const item of this._byId.values()) nextItems.push(item);
    this._items = nextItems;
    this._notify();
  }

  setEarlier(state: EarlierState): void {
    if (this._earlier === state) return;
    this._earlier = state;
    this._notify();
  }

  private _notify(): void {
    for (const fn of this._listeners) fn();
  }
}

// Upstream: apps/p4/plugins/transcript/rows/images.tsx:21-84 (ImageGrid).
export interface TranscriptImageRef {
  readonly url?: string;
  readonly ref?: string;
  readonly mimeType: string;
  readonly width?: number | null;
  readonly height?: number | null;
}

export function createTranscriptImageGrid(
  images: readonly TranscriptImageRef[],
  fetchBytes?: (ref: string, signal: AbortSignal) => Promise<Uint8Array>
): { el: HTMLElement | null; dispose: () => void } {
  if (!images || images.length === 0) return { el: null, dispose: () => {} };
  const CELLS = 4;
  const shown = images.slice(0, CELLS);
  const more = images.length - shown.length;
  const lone = images.length === 1;
  const grid = document.createElement("div");
  grid.className = "pg-transcript-images";
  grid.dataset.transcriptImages = "";
  if (lone) grid.dataset.lone = "true";

  const aborts: AbortController[] = [];
  const objectUrls: string[] = [];

  shown.forEach((image, idx) => {
    const cell = document.createElement("div");
    cell.className = "pg-transcript-image-cell";
    const img = document.createElement("img");
    img.alt = "Image " + (idx + 1) + " of " + images.length;
    img.loading = "lazy";
    if (lone && image.width) img.width = image.width;
    if (lone && image.height) img.height = image.height;
    if (image.url) {
      img.src = image.url;
      img.dataset.transcriptImage = "loaded";
    } else if (image.ref && fetchBytes) {
      img.dataset.transcriptImage = "loading";
      const abort = new AbortController();
      aborts.push(abort);
      fetchBytes(image.ref, abort.signal).then((bytes) => {
        if (abort.signal.aborted) return;
        const url = URL.createObjectURL(new Blob([bytes as Uint8Array<ArrayBuffer>], { type: image.mimeType }));
        objectUrls.push(url);
        img.src = url;
        img.dataset.transcriptImage = "loaded";
      }).catch(() => {});
    }
    cell.append(img);
    if (idx === shown.length - 1 && more > 0) {
      const ov = document.createElement("div");
      ov.className = "pg-transcript-image-overlay";
      ov.textContent = "+" + more;
      cell.append(ov);
    }
    grid.append(cell);
  });

  return {
    el: grid,
    dispose: () => {
      for (const a of aborts) a.abort();
      for (const u of objectUrls) URL.revokeObjectURL(u);
    },
  };
}

// Upstream: apps/p4/plugins/transcript/messages.ts:16-110 (Transcript English message catalog).
export const TRANSCRIPT_MESSAGES = {
  sessionView: "Conversation",
  denied: "You can't read this conversation.",
  missing: "This conversation isn't here.",
  loading: "Loading…",
  loadingConversation: "Loading the conversation",
  earlier: "Earlier messages",
  loadingEarlier: "Loading earlier messages…",
  start: "Start of conversation",
  gap: "Load more",
  jump: "Jump to latest",
  copyAnswer: "Copy answer",
  copied: "Copied",
  thought: "Thought",
  compacted: "Context compacted",
  handoff: "Context handed off",
  reset: "New context",
  compacting: "Compacting context…",
  stopped: "Stopped",
  answerFailed: "The answer failed",
  runFailed: "The run ended without an answer",
  used: (count: number) => (count === 1 ? "Used a tool" : "Used " + count + " tools"),
  failures: (count: number) => (count === 1 ? "1 failed" : count + " failed"),
  joined: (parts: readonly string[]) => parts.join(", "),
  running: (tool: string) => "Running " + tool,
  statusRunning: "Running",
  statusParked: "Waiting",
  statusError: "Failed",
  statusInterrupted: "Interrupted",
  statusCancelled: "Cancelled",
  arguments: "Arguments",
  ranScript: "Ran a script",
  runningScript: "Running a script",
  ranScripts: (count: number) => (count === 1 ? "Ran a script" : "Ran " + count + " scripts"),
  scriptCalls: (count: number, failed: number) =>
    (count === 1 ? "1 call" : count + " calls") + (failed === 0 ? "" : ", " + failed + " failed"),
  script: "Script",
  output: "Output",
  message: "Message",
  placeholder: "Message the agent…",
  send: "Send",
  stop: "Stop",
  close: "Close",
  draftNotSaved: "This draft can't be saved on this device: the browser's storage is full or turned off.",
  suggestions: "Suggestions",
  peopleAndAgents: "People and agents",
  nobodyFound: "Nobody found",
  person: "person",
  agent: "agent",
  mentionedPerson: (name: string) => name + " · person",
  mentionedAgent: (name: string) => name + " · agent",
  pasted: "Pasted",
  pastedText: "pasted text",
  lines: (count: number) => count + " lines",
  quoted: "Quoted response:",
  quotedShort: "Quote:",
  quotedResponse: "quoted response",
  chipSelected: (name: string, description: string, key: string) =>
    name + ", " + description + ", selected. Press " + key + " to remove it",
  chipRemoved: (name: string) => "Removed " + name,
  quote: "Quote",
  model: "Model",
  defaultModel: "Default model",
  chooseModel: "Choose a model",
  searchModels: "Search models",
  noModels: "No models found.",
  thinkingLevel: "Thinking level",
  thinkingPlaceholder: "Thinking",
  pickedModel: (name: string, provider: string) => "Model: " + name + " (" + provider + ")",
  pickedLevel: (level: string) => "Thinking level: " + level,
  modelRefused: (name: string, reason: string) => name + " wasn't chosen: " + reason,
  levelRefused: (level: string, reason: string) => "Thinking level " + level + " wasn't set: " + reason,
  you: "You",
  messageRole: "message",
  someone: "Someone",
  anAgent: "Agent",
  subagentFailed: (name: string) => name + " · failed",
  showMore: "Show more",
  showLess: "Show less",
  imageOf: (index: number, count: number) => "Image " + index + " of " + count,
  morePictures: (count: number) => "+" + count,
  queuedSteer: "Queued (steer)",
  queuedFollowUp: "Queued (follow-up)",
} as const;
`

const piggyWebEntryTS = `import "./tokens.css";
import * as piggyWebAPI from "./piggy-web-api.ts";
import type {
  ChatMessage,
  DurableConversation,
  FacetHost,
  ModelInfo,
  PiggyShell,
  PaletteActionSpec,
  ShortcutHelpSpec,
  ChromeToolbarItemSpec,
  CodingInspectorTabSpec,
  SessionSidebarExtSpec,
  ComposerExtSpec,
  TranscriptHeaderExtSpec,
  SessionInfo,
  ShellState,
  SlotName,
  ToolCardSpec,
  BrandMarkOptions,
  SkinInfo,
  SkinRouteSpec,
  SkinSpec,
  ViewSpec,
} from "./piggy-web-api.ts";

interface RegisteredView extends ViewSpec {
  pluginName: string;
}

interface RegisteredToolCard extends ToolCardSpec {
  pluginName: string;
}
interface RegisteredPaletteAction extends PaletteActionSpec {
  pluginName: string;
}
interface RegisteredShortcutHelp extends ShortcutHelpSpec {
  pluginName: string;
}
interface RegisteredChromeToolbarItem extends ChromeToolbarItemSpec {
  pluginName: string;
}
interface RegisteredCodingInspectorTab extends CodingInspectorTabSpec {
  pluginName: string;
}
interface RegisteredSessionSidebarExt extends SessionSidebarExtSpec {
  pluginName: string;
}
interface RegisteredComposerExt extends ComposerExtSpec {
  pluginName: string;
}
interface RegisteredTranscriptHeaderExt extends TranscriptHeaderExtSpec {
  pluginName: string;
}
interface RegisteredSkin extends SkinSpec {
  pluginName: string;
}
interface PluginRecord {
  name: string;
  digest: string;
  disposers: Array<() => void>;
}

interface WebScriptEntry {
  name: string;
  digest: string;
  url: string;
  css?: string;
}

interface WebScriptSet {
  base: string;
  combined: string;
  plugins: WebScriptEntry[];
}

function createPiggyShell(): PiggyShell & {
  loadPluginFacet: (pluginName: string, digest: string, factory: any) => void;
  syncWebScripts: (set?: WebScriptSet | null) => Promise<void>;
  mount: (root: HTMLElement) => void;
} {
  const savedModel = (() => {
    try { return localStorage.getItem("piggy.model") || ""; } catch { return ""; }
  })();
  const SKIN_KEY = "piggy.skin";
  let desiredSkinId: string | null = (() => {
    try { return localStorage.getItem(SKIN_KEY) || null; } catch { return null; }
  })();
  let state: ShellState = {
    theme: (localStorage.getItem("piggy.theme") === "light" ? "light" : "dark"),
    activeRoute: "coding",
    activeHarness: "pig",
    models: [],
    activeModel: savedModel,
    cwd: "",
    harnesses: [],
    sessions: [],
    durableConversations: [],
    activeDurableId: null,
    activeSessionId: null,
    activeSessionPath: null,
    activeSessionTitle: null,
    messages: [],
    streaming: false,
    activeRunId: null,
    pendingRequests: [],
    runtime: null,
    selectedFile: null,
    selectedFileContent: null,
    gitDiff: "",
    inspectorTab: "files",
    applying: false,
    lastApplyMessage: "",
    lastApplySteps: [],
    hotReloadCount: 0,
    loadedPlugins: [],
    activeSkin: null,
    missingHarness: null,
  };
  let harnessesLoaded = false;
  const listeners = new Set<(s: ShellState) => void>();
  const views = new Map<string, RegisteredView>();
  const toolCards = new Map<string, RegisteredToolCard>();
  const entryRenderers = new Map<string, { kind: string; pluginName: string; render: (el: HTMLElement, entry: any) => void }>();
  const paletteActions = new Map<string, RegisteredPaletteAction>();
  const shortcutHelps = new Map<string, RegisteredShortcutHelp>();
  let shortcutHelpSeq = 0;
  const chromeToolbarItems = new Map<string, RegisteredChromeToolbarItem>();
  const codingInspectorTabs = new Map<string, RegisteredCodingInspectorTab>();
  const sessionSidebarExts = new Map<string, RegisteredSessionSidebarExt>();
  const composerExts = new Map<string, RegisteredComposerExt>();
  const transcriptHeaderExts = new Map<string, RegisteredTranscriptHeaderExt>();
  const plugins = new Map<string, PluginRecord>();
  const skins = new Map<string, RegisteredSkin>();
  let appliedSkinTokenBackup: Map<string, string> | null = null;
  let activeSkinStyleEl: HTMLStyleElement | null = null;
  let activeSkinSheet: CSSStyleSheet | null = null;
  let skinRouteCleanup: (() => void) | null = null;
  const renderCleanups = new Map<string, () => void>();
  let currentPluginName = "core";
  let currentPluginDisposers: Array<() => void> | null = null;
  let rootEl: HTMLElement | null = null;
  let renderScheduled = false;
  const slotVersions = new Map<SlotName, number>();
  let abortController: AbortController | null = null;
  let knownStyles = new Map<string, HTMLLinkElement>();

  function applyThemeAttr() {
    document.documentElement.setAttribute("data-theme", state.theme);
  }
  applyThemeAttr();
  function applyActiveSkinVisuals() {
    const rootStyle = document.documentElement.style;
    if (appliedSkinTokenBackup) {
      for (const [prop, oldVal] of appliedSkinTokenBackup.entries()) {
        if (oldVal) rootStyle.setProperty(prop, oldVal);
        else rootStyle.removeProperty(prop);
      }
      appliedSkinTokenBackup = null;
    }
    if (activeSkinStyleEl) {
      activeSkinStyleEl.remove();
      activeSkinStyleEl = null;
    }
    if (activeSkinSheet && "adoptedStyleSheets" in document) {
      try {
        document.adoptedStyleSheets = document.adoptedStyleSheets.filter((s) => s !== activeSkinSheet);
      } catch {}
      activeSkinSheet = null;
    }
    const skin = state.activeSkin ? skins.get(state.activeSkin) : undefined;
    if (!skin) {
      document.documentElement.removeAttribute("data-skin");
      return;
    }
    document.documentElement.setAttribute("data-skin", skin.id);
    const tokenMap = state.theme === "light"
      ? (skin.tokens?.light || skin.tokens?.dark)
      : (skin.tokens?.dark || skin.tokens?.light);
    if (tokenMap && Object.keys(tokenMap).length > 0) {
      const backup = new Map<string, string>();
      for (const [k, v] of Object.entries(tokenMap)) {
        const prop = k.startsWith("--") ? k : "--" + k;
        backup.set(prop, rootStyle.getPropertyValue(prop));
        rootStyle.setProperty(prop, String(v));
      }
      appliedSkinTokenBackup = backup;
    }
    if (skin.css && skin.css.trim()) {
      // Prefer constructable CSSStyleSheet (adoptedStyleSheets) which works under strict style-src CSP
      // without inline <style> tags; fall back to <style nonce=...> copying the page script nonce.
      let adopted = false;
      if (typeof CSSStyleSheet !== "undefined" && "adoptedStyleSheets" in document) {
        try {
          const sheet = new CSSStyleSheet();
          sheet.replaceSync(skin.css);
          document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
          activeSkinSheet = sheet;
          adopted = true;
        } catch {}
      }
      if (!adopted) {
        const styleEl = document.createElement("style");
        styleEl.id = "piggy-skin-stylesheet";
        styleEl.dataset.skinId = skin.id;
        const pageNonce =
          (document.querySelector("script[nonce]") as HTMLScriptElement | null)?.nonce ||
          document.querySelector("script[nonce]")?.getAttribute("nonce") ||
          "";
        if (pageNonce) styleEl.nonce = pageNonce;
        styleEl.textContent = skin.css;
        document.head.appendChild(styleEl);
        activeSkinStyleEl = styleEl;
      }
    }
  }

  function resolveSkinHarness(skin: RegisteredSkin | undefined, harnesses: Array<{ id: string }>, loaded = harnessesLoaded): { activeHarness?: string; missingHarness: string | null } {
    if (!skin || !skin.harnessId) {
      return { missingHarness: null };
    }
    const wanted = skin.harnessId.trim();
    if (!wanted) return { missingHarness: null };
    if (harnesses.some((h) => h.id === wanted)) {
      return { activeHarness: wanted, missingHarness: null };
    }
    if (!loaded) {
      return { missingHarness: null };
    }
    return { missingHarness: wanted };
  }

  function bumpAllSlotVersions() {
    const allSlots: SlotName[] = ["chrome", "layout", "home", "sidebar", "main", "inspector", "transcript", "composer"];
    for (const sl of allSlots) bumpSlotVersion(sl);
  }

  function skinInfoOf(skin: RegisteredSkin): SkinInfo {
    return {
      id: skin.id,
      label: skin.label,
      description: skin.description,
      harnessId: skin.harnessId,
      pluginName: skin.pluginName,
      slots: skin.slots ? (Object.keys(skin.slots) as SlotName[]) : [],
      routes: Array.isArray(skin.routes) ? skin.routes.map((r) => ({ id: r.id, label: r.label })) : [],
    };
  }

  function listSkins(): SkinInfo[] {
    return Array.from(skins.values())
      .map(skinInfoOf)
      .sort((a, b) => a.label.localeCompare(b.label) || a.id.localeCompare(b.id));
  }

  function getActiveSkin(): SkinInfo | null {
    if (!state.activeSkin) return null;
    const skin = skins.get(state.activeSkin);
    return skin ? skinInfoOf(skin) : null;
  }

  function setActiveSkin(skinId: string | null) {
    const nextId = skinId && String(skinId).trim() ? String(skinId).trim() : null;
    desiredSkinId = nextId;
    try {
      if (nextId) localStorage.setItem(SKIN_KEY, nextId);
      else localStorage.removeItem(SKIN_KEY);
    } catch {}
    const nextSkin = nextId ? skins.get(nextId) : undefined;
    const resolvedId = nextSkin ? nextSkin.id : null;
    const hRes = resolveSkinHarness(nextSkin, state.harnesses);
    const patch: Partial<ShellState> = {
      activeSkin: resolvedId,
      missingHarness: hRes.missingHarness,
    };
    if (hRes.activeHarness) {
      patch.activeHarness = hRes.activeHarness;
    }
    // If current route belonged to a previous skin and is not built-in or in the new skin, fall back to coding.
    const builtinRoutes = ["home", "coding", "admin", "sessions", "plugins"];
    if (!builtinRoutes.includes(state.activeRoute)) {
      const stillValid = Boolean(nextSkin?.routes?.some((r) => r.id === state.activeRoute));
      if (!stillValid) {
        patch.activeRoute = "coding";
      }
    }
    state = { ...state, ...patch };
    applyThemeAttr();
    applyActiveSkinVisuals();
    bumpAllSlotVersions();
    notifyRegistryChange("skins");
    emit(true);
  }

  function registerSkin(spec: SkinSpec): () => void {
    const pluginName = currentPluginName;
    const id = String(spec?.id || "").trim();
    if (!id) throw new Error("registerSkin requires a non-empty id");
    const rec: RegisteredSkin = { ...spec, id, pluginName };
    skins.set(id, rec);
    const shouldActivate = desiredSkinId === id || state.activeSkin === id;
    if (shouldActivate) {
      const hRes = resolveSkinHarness(rec, state.harnesses);
      const patch: Partial<ShellState> = {
        activeSkin: id,
        missingHarness: hRes.missingHarness,
      };
      if (hRes.activeHarness) {
        patch.activeHarness = hRes.activeHarness;
        const ts = computeThinkingState(state.harnesses, state.models, hRes.activeHarness, state.activeModel, state.thinkingLevel);
        patch.thinkingLevels = ts.thinkingLevels;
        patch.thinkingLevel = ts.thinkingLevel;
      }
      state = { ...state, ...patch };
      applyActiveSkinVisuals();
      bumpAllSlotVersions();
      emit(true);
    }
    notifyRegistryChange("skins");
    const dispose = () => {
      if (skins.get(id) === rec) {
        skins.delete(id);
      }
      if (state.activeSkin === id) {
        const builtinRoutes = ["home", "coding", "admin", "sessions", "plugins"];
        const nextRoute = builtinRoutes.includes(state.activeRoute) ? state.activeRoute : "coding";
        state = {
          ...state,
          activeSkin: null,
          missingHarness: null,
          activeRoute: nextRoute,
        };
        applyActiveSkinVisuals();
        bumpAllSlotVersions();
        emit(true);
      }
      notifyRegistryChange("skins");
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    return dispose;
  }

  function renderBrandMark(container?: HTMLElement, opts?: BrandMarkOptions): HTMLElement {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "piggy-brand-mark";
    btn.setAttribute("data-piggy-brand", "1");
    btn.title = "PiG · Piggy";
    btn.style.cssText =
      "display:inline-flex;align-items:center;gap:7px;cursor:pointer;flex-shrink:0;" +
      "background:transparent;border:0;padding:2px 4px;border-radius:7px;color:var(--text);";
    btn.onclick = () => {
      if (opts && typeof opts.onClick === "function") {
        opts.onClick();
      } else {
        setRoute("home");
      }
    };
    const logo = document.createElement("img");
    logo.src = "/logo.png";
    logo.alt = "PiG";
    logo.width = opts?.compact ? 18 : 22;
    logo.height = opts?.compact ? 18 : 22;
    logo.style.cssText = "image-rendering:pixelated;border-radius:5px;display:block;";
    const label = document.createElement("span");
    label.textContent = "Piggy";
    label.style.cssText =
      "font-weight:700;font-size:" + (opts?.compact ? "13px" : "14.5px") + ";letter-spacing:-0.015em;color:var(--text);";
    btn.append(logo, label);
    if (container) {
      container.appendChild(btn);
    }
    return btn;
  }


  function emit(structural = false) {
    for (const fn of Array.from(listeners)) {
      try { fn(state); } catch (err) { console.error("[piggy] listener error:", err); }
    }
    if (structural) {
      scheduleRender();
    }
  }

  function setState(patch: Partial<ShellState> | ((prev: ShellState) => Partial<ShellState>)) {
    const delta = typeof patch === "function" ? patch(state) : patch;
    if (!delta) return;
    const prevRoute = state.activeRoute;
    const prevTheme = state.theme;
    state = { ...state, ...delta };
    applyThemeAttr();
    if (state.theme !== prevTheme && state.activeSkin) {
      applyActiveSkinVisuals();
    }
    const routeChanged = state.activeRoute !== prevRoute;
    const fallbackActive = mountedShellMode === "fallback";
    emit(routeChanged || fallbackActive);
  }

  function bumpSlotVersion(slot: SlotName) {
    slotVersions.set(slot, (slotVersions.get(slot) ?? 0) + 1);
  }

  function registerView(spec: ViewSpec): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + spec.id;
    views.set(key, { ...spec, pluginName });
    bumpSlotVersion(spec.slot);
    const dispose = () => {
      views.delete(key);
      bumpSlotVersion(spec.slot);
      const cleanup = renderCleanups.get(key);
      if (cleanup) {
        renderCleanups.delete(key);
        try { cleanup(); } catch (_) {}
      }
      scheduleRender();
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    scheduleRender();
    return dispose;
  }

  function registerToolCard(spec: ToolCardSpec): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + spec.id;
    toolCards.set(key, { ...spec, pluginName });
    const dispose = () => {
      toolCards.delete(key);
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    return dispose;
  }

  function getToolCard(toolName: string): ToolCardSpec | null {
    const list: RegisteredToolCard[] = [];
    for (const c of toolCards.values()) list.push(c);
    list.sort((a, b) => (a.order ?? 50) - (b.order ?? 50) || a.id.localeCompare(b.id));
    for (const c of list) {
      try {
        if (c.match(toolName)) return c;
      } catch (_) {}
    }
    return null;
  }

  function registerEntryRenderer(spec: { kind: string; render: (el: HTMLElement, entry: any) => void }): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + spec.kind;
    entryRenderers.set(key, { kind: spec.kind, pluginName, render: spec.render });
    const dispose = () => { entryRenderers.delete(key); };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    return dispose;
  }

  function getEntryRenderer(kind: string): ((el: HTMLElement, entry: any) => void) | null {
    const matches = Array.from(entryRenderers.values())
      .filter((r) => r.kind === kind)
      .sort((a, b) => a.pluginName.localeCompare(b.pluginName));
    return matches.length > 0 ? matches[0].render : null;
  }

  function registerPaletteAction(action: PaletteActionSpec): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + action.id;
    paletteActions.set(key, { ...action, pluginName });
    const dispose = () => {
      paletteActions.delete(key);
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    return dispose;
  }

  function getPaletteActions(): RegisteredPaletteAction[] {
    return Array.from(paletteActions.values());
  }

  function registerShortcutHelp(group: string, keys: string, description: string): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + group + "::" + keys + "::" + String(++shortcutHelpSeq);
    shortcutHelps.set(key, { group, keys, description, pluginName });
    const dispose = () => {
      shortcutHelps.delete(key);
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    return dispose;
  }

  function getShortcutHelps(): RegisteredShortcutHelp[] {
    return Array.from(shortcutHelps.values());
  }

  function notifyRegistryChange(kind: string) {
    window.dispatchEvent(new CustomEvent("piggy:registry-changed", { detail: { kind } }));
  }

  function registerChromeToolbarItem(spec: ChromeToolbarItemSpec): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + spec.id;
    chromeToolbarItems.set(key, { ...spec, pluginName });
    const dispose = () => {
      chromeToolbarItems.delete(key);
      notifyRegistryChange("chromeToolbar");
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    notifyRegistryChange("chromeToolbar");
    return dispose;
  }

  function getChromeToolbarItems(): RegisteredChromeToolbarItem[] {
    return Array.from(chromeToolbarItems.values()).sort((a, b) => (a.order ?? 50) - (b.order ?? 50) || a.id.localeCompare(b.id));
  }

  function registerCodingInspectorTab(spec: CodingInspectorTabSpec): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + spec.id;
    codingInspectorTabs.set(key, { ...spec, pluginName });
    const dispose = () => {
      codingInspectorTabs.delete(key);
      notifyRegistryChange("codingInspectorTabs");
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    notifyRegistryChange("codingInspectorTabs");
    return dispose;
  }

  function getCodingInspectorTabs(): RegisteredCodingInspectorTab[] {
    return Array.from(codingInspectorTabs.values()).sort((a, b) => (a.order ?? 50) - (b.order ?? 50) || a.id.localeCompare(b.id));
  }

  function registerSessionSidebarExt(spec: SessionSidebarExtSpec): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + spec.id;
    sessionSidebarExts.set(key, { ...spec, pluginName });
    const dispose = () => {
      sessionSidebarExts.delete(key);
      notifyRegistryChange("sessionSidebar");
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    notifyRegistryChange("sessionSidebar");
    return dispose;
  }

  function getSessionSidebarExts(): RegisteredSessionSidebarExt[] {
    return Array.from(sessionSidebarExts.values()).sort((a, b) => (a.order ?? 50) - (b.order ?? 50) || a.id.localeCompare(b.id));
  }

  function registerComposerExt(spec: ComposerExtSpec): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + spec.id;
    composerExts.set(key, { ...spec, pluginName });
    const dispose = () => {
      composerExts.delete(key);
      notifyRegistryChange("composer");
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    notifyRegistryChange("composer");
    return dispose;
  }

  function getComposerExts(): RegisteredComposerExt[] {
    return Array.from(composerExts.values()).sort((a, b) => (a.order ?? 50) - (b.order ?? 50) || a.id.localeCompare(b.id));
  }

  function registerTranscriptHeaderExt(spec: TranscriptHeaderExtSpec): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + spec.id;
    transcriptHeaderExts.set(key, { ...spec, pluginName });
    const dispose = () => {
      transcriptHeaderExts.delete(key);
      notifyRegistryChange("transcriptHeader");
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    notifyRegistryChange("transcriptHeader");
    return dispose;
  }

  function getTranscriptHeaderExts(): RegisteredTranscriptHeaderExt[] {
    return Array.from(transcriptHeaderExts.values()).sort((a, b) => (a.order ?? 50) - (b.order ?? 50) || a.id.localeCompare(b.id));
  }

  function registerTheme(tokens: Record<string, string>): () => void {
    const rootStyle = document.documentElement.style;
    const prev = new Map<string, string>();
    for (const [k, v] of Object.entries(tokens || {})) {
      const prop = k.startsWith("--") ? k : "--" + k;
      prev.set(prop, rootStyle.getPropertyValue(prop));
      rootStyle.setProperty(prop, String(v));
    }
    const dispose = () => {
      for (const [prop, oldVal] of prev.entries()) {
        if (oldVal) rootStyle.setProperty(prop, oldVal);
        else rootStyle.removeProperty(prop);
      }
    };
    if (currentPluginDisposers) currentPluginDisposers.push(dispose);
    return dispose;
  }

  function getViews(slot?: SlotName): RegisteredView[] {
    if (slot && state.activeSkin) {
      const skin = skins.get(state.activeSkin);
      const skinRender = skin?.slots?.[slot];
      if (skin && typeof skinRender === "function") {
        return [{
          id: "skin::" + skin.id + "::" + slot,
          slot,
          title: skin.label,
          order: 0,
          pluginName: skin.pluginName,
          render: skinRender,
        }];
      }
    }
    const out: RegisteredView[] = [];
    for (const v of views.values()) {
      if (!slot || v.slot === slot) out.push(v);
    }
    out.sort((a, b) => (a.order ?? 50) - (b.order ?? 50) || a.id.localeCompare(b.id));
    return out;
  }
  const SIGN_IN_STORAGE_KEY = "p4.sign-in";
  const SIGN_IN_RETURN_KEY = "p4.sign-in.return";

  function isLoopbackPageHost(): boolean {
    const h = (window.location.hostname || "").toLowerCase();
    return h === "localhost" || h === "127.0.0.1" || h === "::1" || h === "[::1]";
  }

  function isSameOriginURL(input: string): boolean {
    try {
      const resolved = new URL(input, window.location.href);
      return resolved.origin === window.location.origin;
    } catch {
      return false;
    }
  }

  function readSignInToken(): string {
    try {
      return (localStorage.getItem(SIGN_IN_STORAGE_KEY) || "").trim();
    } catch {
      return "";
    }
  }

  let signInRedirectPending = false;
  function handleUnauthorized(status: number) {
    if (status !== 401 || isLoopbackPageHost()) return;
    try { localStorage.removeItem(SIGN_IN_STORAGE_KEY); } catch {}
    if (signInRedirectPending) return;
    if (window.location.pathname.startsWith("/_p4/sign-in/")) return;
    signInRedirectPending = true;
    try {
      const back = window.location.pathname + window.location.search + window.location.hash;
      if (back.startsWith("/") && !back.startsWith("//")) {
        sessionStorage.setItem(SIGN_IN_RETURN_KEY, back);
      }
    } catch {}
    window.location.replace("/_p4/sign-in/owner/");
  }

  function buildSameOriginHeaders(path: string, base?: HeadersInit, extra?: Record<string, string>): Headers {
    const h = new Headers(base || undefined);
    if (extra) {
      for (const [k, v] of Object.entries(extra)) {
        if (!h.has(k)) h.set(k, v);
      }
    }
    // Never send the bearer token to any other origin.
    if (isSameOriginURL(path) && !h.has("Authorization")) {
      const tok = readSignInToken();
      if (tok) h.set("Authorization", "Bearer " + tok);
    }
    return h;
  }

  async function authFetch(path: string, opts?: RequestInit, extraHeaders?: Record<string, string>): Promise<Response> {
    const res = await fetch(path, {
      ...opts,
      headers: buildSameOriginHeaders(path, opts?.headers, extraHeaders),
    });
    if (res.status === 401) {
      handleUnauthorized(401);
    }
    return res;
  }

  async function apiFetch<T = any>(path: string, opts?: RequestInit): Promise<T> {
    const extra: Record<string, string> = { "Accept": "application/json" };
    if (opts?.body && !(opts.body instanceof FormData)) {
      extra["Content-Type"] = "application/json";
    }
    const res = await authFetch(path, opts, extra);
    const text = await res.text();
    let data: any = null;
    try { data = text ? JSON.parse(text) : null; } catch (_) { data = text; }
    if (!res.ok) {
      const err: any = new Error((data && data.error) || ("HTTP " + res.status));
      err.status = res.status;
      if (data && typeof data.messageKey === "string") err.messageKey = data.messageKey;
      if (data && typeof data.messageNamespace === "string") err.messageNamespace = data.messageNamespace;
      throw err;
    }
    return data as T;
  }

  function disposePlugin(pluginName: string) {
    const rec = plugins.get(pluginName);
    if (!rec) return;
    for (const d of rec.disposers.splice(0)) {
      try { d(); } catch (err) { console.error("[piggy] dispose error for", pluginName, err); }
    }
    plugins.delete(pluginName);
  }

  function loadPluginFacet(pluginName: string, digest: string, factory: any) {
    const existed = plugins.has(pluginName);
    const prevDigest = plugins.get(pluginName)?.digest;
    if (existed && prevDigest === digest) return;
    if (existed) disposePlugin(pluginName);

    const disposers: Array<() => void> = [];
    const rec: PluginRecord = { name: pluginName, digest, disposers };
    plugins.set(pluginName, rec);

    const mod: { exports: any } = { exports: {} };
    const reqShim = (specifier: string) => {
      if (specifier === "@piggy/app/v1" || specifier === "@piggy/app/v1/web") {
        return piggyWebAPI;
      }
      throw new Error("Unsupported browser module: " + specifier);
    };

    const prevName = currentPluginName;
    const prevDisposers = currentPluginDisposers;
    currentPluginName = pluginName;
    currentPluginDisposers = disposers;
    try {
      if (typeof factory === "function") {
        factory(reqShim, mod, mod.exports);
      }
      const exported = mod.exports?.default ?? mod.exports;
      const host: FacetHost = {
        shell,
        registerView,
        registerTheme,
        registerToolCard,
        registerPaletteAction,
        registerShortcutHelp,
        registerChromeToolbarItem,
        registerCodingInspectorTab,
        registerSessionSidebarExt,
        registerComposerExt,
        registerTranscriptHeaderExt,
        registerSkin,
        onDispose(fn: () => void) { disposers.push(fn); },
      };
      if (exported && typeof exported.setup === "function") {
        ret = exported.setup(host);
      } else if (typeof exported === "function") {
        ret = exported(host);
      }
      if (typeof ret === "function") disposers.push(ret);
    } catch (err) {
      console.error("[piggy] failed to load web plugin", pluginName, err);
    } finally {
      currentPluginName = prevName;
      currentPluginDisposers = prevDisposers;
    }

    const nextCount = existed ? shell.hotReloadCount + 1 : shell.hotReloadCount;
    shell.hotReloadCount = nextCount;
    setState({
      hotReloadCount: nextCount,
      loadedPlugins: Array.from(plugins.keys()).sort(),
    });
  }

  function loadScriptTag(url: string): Promise<void> {
    return new Promise((resolve, reject) => {
      const s = document.createElement("script");
      s.src = url;
      s.async = true;
      s.onload = () => { s.remove(); resolve(); };
      s.onerror = () => { s.remove(); reject(new Error("failed to load " + url)); };
      document.head.appendChild(s);
    });
  }

  function syncPluginCSS(entry: WebScriptEntry) {
    const existing = knownStyles.get(entry.name);
    if (!entry.css) {
      if (existing) { existing.remove(); knownStyles.delete(entry.name); }
      return;
    }
    if (existing && existing.getAttribute("href") === entry.css) return;
    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.href = entry.css;
    document.head.appendChild(link);
    if (existing) existing.remove();
    knownStyles.set(entry.name, link);
  }

  async function syncWebScripts(set?: WebScriptSet | null) {
    if (!set || !Array.isArray(set.plugins)) return;
    const activeNames = new Set(set.plugins.map((p) => p.name));
    let removedAny = false;
    for (const name of Array.from(plugins.keys())) {
      if (!activeNames.has(name)) {
        disposePlugin(name);
        const css = knownStyles.get(name);
        if (css) { css.remove(); knownStyles.delete(name); }
        removedAny = true;
      }
    }
    if (removedAny) {
      shell.hotReloadCount += 1;
      setState({
        hotReloadCount: shell.hotReloadCount,
        loadedPlugins: Array.from(plugins.keys()).sort(),
      });
    }
    for (const entry of set.plugins) {
      syncPluginCSS(entry);
      const loaded = plugins.get(entry.name);
      if (!loaded || loaded.digest !== entry.digest) {
        try {
          await loadScriptTag(entry.url);
        } catch (err) {
          console.error("[piggy] hot reload script error:", entry.name, err);
        }
      }
    }
  }

  async function refreshDurableConversations(): Promise<DurableConversation[]> {
    try {
      const res = await apiFetch<any>("/api/durable/conversations");
      const list: DurableConversation[] = Array.isArray(res?.conversations) ? res.conversations : [];
      setState({ durableConversations: list });
      return list;
    } catch (err) {
      console.error("[piggy] refreshDurableConversations failed:", err);
      return state.durableConversations;
    }
  }

  function computeThinkingState(
    harnesses: HarnessInfo[],
    models: ModelInfo[],
    activeHarnessId: string,
    activeModelId: string,
    preferredLevel?: string
  ): { thinkingLevels?: string[]; thinkingLevel?: string } {
    const h = harnesses.find((item) => item.id === activeHarnessId);
    const rawLevels = Array.isArray(h?.thinkingLevels) ? h!.thinkingLevels.filter(Boolean) : [];
    if (rawLevels.length === 0) {
      return { thinkingLevels: undefined, thinkingLevel: undefined };
    }
    const m = models.find((item) => item.id === activeModelId);
    if (m && m.thinking === false) {
      return { thinkingLevels: undefined, thinkingLevel: undefined };
    }
    const wanted = (preferredLevel || state.thinkingLevel || "").trim().toLowerCase();
    const matched = rawLevels.find((l) => l.toLowerCase() === wanted);
    return {
      thinkingLevels: rawLevels,
      thinkingLevel: matched || rawLevels[0],
    };
  }

  async function refreshData() {
    try {
      const [rt, fl, sess, mdl, dur, prov] = await Promise.all([
        apiFetch<any>("/api/runtime").catch(() => null),
        apiFetch<any>("/api/fleet").catch(() => null),
        apiFetch<any>("/api/sessions").catch(() => null),
        apiFetch<any>("/api/models").catch(() => null),
        apiFetch<any>("/api/durable/conversations").catch(() => null),
        apiFetch<any>("/api/providers").catch(() => null),
      ]);
      const harnesses = Array.isArray(fl?.harnesses) ? fl.harnesses : state.harnesses;
      if (Array.isArray(fl?.harnesses)) {
        harnessesLoaded = true;
      }
      let activeHarness = state.activeHarness;
      let missingHarness: string | null = state.missingHarness;
      const activeSkinObj = state.activeSkin ? skins.get(state.activeSkin) : undefined;
      if (activeSkinObj && activeSkinObj.harnessId) {
        const hRes = resolveSkinHarness(activeSkinObj, harnesses, harnessesLoaded);
        missingHarness = hRes.missingHarness;
        if (hRes.activeHarness) {
          activeHarness = hRes.activeHarness;
        }
      }
      if (harnesses.length > 0 && !harnesses.some((h: any) => h.id === activeHarness)) {
        const pig = harnesses.find((h: any) => h.id === "pig");
        activeHarness = pig ? pig.id : harnesses[0].id;
      }
      const models: ModelInfo[] = Array.isArray(mdl?.models) ? mdl.models : state.models;
      let activeModel = state.activeModel;
      if (!activeModel && typeof mdl?.defaultModel === "string" && mdl.defaultModel) {
        activeModel = mdl.defaultModel;
      }
      const preferredThinking =
        state.thinkingLevel ||
        (typeof prov?.defaultThinking === "string" ? prov.defaultThinking : "");
      const thinkingState = computeThinkingState(harnesses, models, activeHarness, activeModel, preferredThinking);
      const cwd = state.cwd || rt?.cwd || "";
      const flatSessions: SessionInfo[] = Array.isArray(sess?.sessions)
        ? sess.sessions
        : Array.isArray(sess?.groups)
          ? sess.groups.flatMap((g: any) => Array.isArray(g?.sessions) ? g.sessions : [])
          : state.sessions;
      const durableConversations: DurableConversation[] = Array.isArray(dur?.conversations)
        ? dur.conversations
        : state.durableConversations;
      setState({
        runtime: rt ?? state.runtime,
        harnesses,
        activeHarness,
        missingHarness,
        models,
        activeModel,
        thinkingLevels: thinkingState.thinkingLevels,
        thinkingLevel: thinkingState.thinkingLevel,
        cwd,
        sessions: flatSessions,
        durableConversations,
      });
      if (rt?.webScripts) {
        await syncWebScripts(rt.webScripts);
        const postSkin = (state.activeSkin ? skins.get(state.activeSkin) : undefined) || (desiredSkinId ? skins.get(desiredSkinId) : undefined);
        if (postSkin && postSkin.harnessId && harnessesLoaded) {
          const hRes = resolveSkinHarness(postSkin, state.harnesses, true);
          const patch: Partial<ShellState> = { missingHarness: hRes.missingHarness };
          if (hRes.activeHarness) {
            patch.activeHarness = hRes.activeHarness;
            const ts = computeThinkingState(state.harnesses, state.models, hRes.activeHarness, state.activeModel, state.thinkingLevel);
            patch.thinkingLevels = ts.thinkingLevels;
            patch.thinkingLevel = ts.thinkingLevel;
          }
          setState(patch);
        }
      }
      const [filesRes, diffRes] = await Promise.all([
        apiFetch<any>("/api/workspace/files" + (cwd ? "?cwd=" + encodeURIComponent(cwd) : "")).catch(() => null),
        apiFetch<any>("/api/workspace/diff" + (cwd ? "?cwd=" + encodeURIComponent(cwd) : "")).catch(() => null),
      ]);
      setState({
        workspaceFiles: Array.isArray(filesRes?.files) ? filesRes.files : state.workspaceFiles,
        cwd: filesRes?.cwd || state.cwd,
        gitDiff: typeof diffRes?.diff === "string" ? diffRes.diff : state.gitDiff,
      });
    } catch (err) {
      console.error("[piggy] refreshData failed:", err);
    }
  }

  async function applyPlugins() {
    setState({ applying: true, lastApplyMessage: "Applying plugins (server → session → web)..." });
    try {
      const res = await apiFetch<any>("/api/plugins/apply", { method: "POST" });
      if (res?.webScripts) {
        await syncWebScripts(res.webScripts);
      }
      const rt = await apiFetch<any>("/api/runtime").catch(() => null);
      if (rt?.webScripts) {
        await syncWebScripts(rt.webScripts);
      }
      const steps: string[] = Array.isArray(res?.steps) ? res.steps.map(String) : [];
      const stepSummary = steps.length > 0 ? (" (" + steps.join(" → ") + ")") : "";
      setState({
        applying: false,
        runtime: rt ?? state.runtime,
        lastApplySteps: steps,
        lastApplyMessage: res?.ok ? ("Applied #" + res.applyCount + stepSummary) : (res?.error || "Apply failed"),
      });
      return res;
    } catch (err: any) {
      setState({ applying: false, lastApplyMessage: err?.message || "Apply failed" });
      throw err;
    }
  }

  async function sendPrompt(prompt: string, opts?: { harness?: string; cwd?: string; sessionPath?: string; model?: string; thinkingLevel?: string; durableConversationId?: string; interactive?: boolean; attachments?: Array<{ id?: string; name?: string; path?: string; mime?: string }>; contextSnippets?: Array<{ path: string; startLine?: number; endLine?: number; text: string }>; quote?: { messageId?: string; text: string } }) {
    const text = (prompt || "").trim();
    if (!text || state.streaming) return;
    const harness = opts?.harness || state.activeHarness || "pig";
    const model = opts?.model !== undefined ? opts.model : state.activeModel;
    const durableConversationId = opts?.durableConversationId !== undefined
      ? opts.durableConversationId
      : (state.activeDurableId || "");
    const userMsg: ChatMessage = {
      id: "u-" + Date.now(),
      role: "user",
      content: text,
      harness,
      timestamp: new Date().toISOString(),
    };
    const asstId = "a-" + (Date.now() + 1);
    const asstMsg: ChatMessage = {
      id: asstId,
      role: "assistant",
      content: "",
      harness,
      timestamp: new Date().toISOString(),
      streaming: true,
    };
    setState({
      streaming: true,
      activeRoute: "coding",
      messages: [...state.messages, userMsg, asstMsg],
    });

    abortController = new AbortController();
    try {
      const res = await authFetch("/api/chat/stream", {
        method: "POST",
        signal: abortController.signal,
        body: JSON.stringify({
          harness,
          prompt: text,
          cwd: opts?.cwd || state.cwd,
          sessionPath: opts?.sessionPath || state.activeSessionPath || "",
          model: model || "",
          thinkingLevel: opts?.thinkingLevel !== undefined ? opts.thinkingLevel : (state.thinkingLevel || ""),
          durableConversationId: durableConversationId || "",
          interactive: Boolean(opts?.interactive),
          attachments: Array.isArray(opts?.attachments) ? opts!.attachments : undefined,
          contextSnippets: Array.isArray(opts?.contextSnippets) ? opts!.contextSnippets : undefined,
          quote: opts?.quote || undefined,
        }),
      }, { "Content-Type": "application/json" });
      // (request sent via authFetch above)
      const runId = res.headers.get("X-Piggy-Run-ID");
      if (runId) setState({ activeRunId: runId });
      if (!res.ok || !res.body) {
        throw new Error("Stream HTTP " + res.status);
      }
      const reader = res.body.getReader();
      const decoder = new TextDecoder();
      let buf = "";
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buf += decoder.decode(value, { stream: true });
        const parts = buf.split("\n\n");
        buf = parts.pop() || "";
        for (const frame of parts) {
          const dataLine = frame.split("\n").find((l) => l.startsWith("data:"));
          if (!dataLine) continue;
          try {
            const ev = JSON.parse(dataLine.slice(5).trim());
            if (ev.type === "interactive_request" && ev.request && ev.request.id) {
              const reqItem: PendingRequest = ev.request;
              setState((prev) => ({
                pendingRequests: [...prev.pendingRequests.filter((p) => p.id !== reqItem.id), reqItem],
              }));
              window.dispatchEvent(new CustomEvent("piggy:interactive-request", { detail: reqItem }));
              continue;
            }
            if (ev.type === "interactive_resolved" && ev.requestId) {
              const rid = String(ev.requestId);
              setState((prev) => ({
                pendingRequests: prev.pendingRequests.filter((p) => p.id !== rid),
              }));
              window.dispatchEvent(new CustomEvent("piggy:interactive-resolved", { detail: { id: rid } }));
              continue;
            }
            if (ev.type === "thinking_delta" && ev.text) {
              setState((prev) => ({
                messages: prev.messages.map((m) =>
                  m.id === asstId ? { ...m, thinking: (m.thinking || "") + String(ev.text) } : m
                ),
              }));
              continue;
            }
            if (ev.type === "tool_start") {
              const tc: ToolCallItem = {
                id: ev.toolId || undefined,
                name: String(ev.toolName || "tool"),
                input: ev.args ? String(ev.args) : "",
                inputParts: Array.isArray(ev.inputParts) ? ev.inputParts : undefined,
                status: "running",
                metadata: ev.metadata || undefined,
                childSessionId: ev.childSessionId || undefined,
                startedAt: typeof ev.startedAt === "string" && ev.startedAt ? ev.startedAt : undefined,
              };
              setState((prev) => ({
                messages: prev.messages.map((m) =>
                  m.id === asstId ? { ...m, toolCalls: [...(m.toolCalls || []), tc] } : m
                ),
              }));
              continue;
            }
            if (ev.type === "tool_end") {
              setState((prev) => ({
                messages: prev.messages.map((m) => {
                  if (m.id !== asstId) return m;
                  const list = [...(m.toolCalls || [])];
                  const idx = ev.toolId ? list.findIndex((t) => t.id === ev.toolId) : list.length - 1;
                  const updated: ToolCallItem = {
                    ...(idx >= 0 ? list[idx] : { name: String(ev.toolName || "tool") }),
                    id: ev.toolId || (idx >= 0 ? list[idx].id : undefined),
                    output: ev.result ? String(ev.result) : "",
                    outputParts: Array.isArray(ev.outputParts) ? ev.outputParts : undefined,
                    status: ev.isError ? "error" : "done",
                    metadata: ev.metadata || (idx >= 0 ? list[idx].metadata : undefined),
                    diffStats: ev.diffStats || undefined,
                    diagnostics: Array.isArray(ev.diagnostics) ? ev.diagnostics : undefined,
                    childSessionId: ev.childSessionId || (idx >= 0 ? list[idx].childSessionId : undefined),
                    endedAt: typeof ev.endedAt === "string" && ev.endedAt ? ev.endedAt : undefined,
                  };
                  if (idx >= 0) list[idx] = updated;
                  else list.push(updated);
                  return { ...m, toolCalls: list };
                }),
              }));
              continue;
            }
            if (ev.type === "context_usage" && ev.contextUsage && typeof ev.contextUsage.window === "number" && ev.contextUsage.window > 0) {
              setState({ contextUsage: { used: Number(ev.contextUsage.used || 0), window: Number(ev.contextUsage.window) } });
              continue;
            }
            if (ev.type === "message_end") {
              setState((prev) => {
                let nextSessionTokens = prev.sessionTokens;
                if (ev.tokens && typeof ev.tokens === "object") {
                  const cur = prev.sessionTokens || {};
                  nextSessionTokens = {
                    input: (cur.input || 0) + (Number(ev.tokens.input) || 0),
                    output: (cur.output || 0) + (Number(ev.tokens.output) || 0),
                    cacheRead: (cur.cacheRead || 0) + (Number(ev.tokens.cacheRead) || 0),
                    cacheWrite: (cur.cacheWrite || 0) + (Number(ev.tokens.cacheWrite) || 0),
                  };
                }
                return {
                  contextUsage:
                    ev.contextUsage && typeof ev.contextUsage.window === "number" && ev.contextUsage.window > 0
                      ? { used: Number(ev.contextUsage.used || 0), window: Number(ev.contextUsage.window) }
                      : prev.contextUsage,
                  sessionTokens: nextSessionTokens,
                  messages: prev.messages.map((m) =>
                    m.id === asstId
                      ? {
                          ...m,
                          kind: ev.entryKind || m.kind || "assistant",
                          tokens: ev.tokens || m.tokens,
                          cost: typeof ev.cost === "number" ? ev.cost : m.cost,
                          durationMs: typeof ev.durationMs === "number" ? ev.durationMs : m.durationMs,
                        }
                      : m
                  ),
                };
              });
              continue;
            }
            if (ev.type === "retry" && ev.retry) {
              setState((prev) => ({
                messages: prev.messages.map((m) =>
                  m.id === asstId ? { ...m, kind: "retry", retry: ev.retry } : m
                ),
              }));
              continue;
            }
            if (ev.type === "compaction" || ev.type === "notice") {
              const noticeMsg: ChatMessage = {
                id: ev.type + "-" + Date.now(),
                kind: ev.type,
                role: "system",
                content: String(ev.text || ""),
                harness,
                timestamp: new Date().toISOString(),
              };
              setState((prev) => ({ messages: [...prev.messages, noticeMsg] }));
              continue;
            }
            const deltaText = ev.text ?? ev.delta ?? ev.content ?? ev.error ?? "";
            if (deltaText) {
              setState((prev) => ({
                messages: prev.messages.map((m) =>
                  m.id === asstId
                    ? {
                        ...m,
                        kind: ev.type === "error" ? "error" : m.kind,
                        content: m.content + String(deltaText),
                      }
                    : m
                ),
              }));
            }
          } catch (_) {}
        }
      }
    } catch (err: any) {
      if (err?.name !== "AbortError") {
        setState((prev) => ({
          messages: prev.messages.map((m) =>
            m.id === asstId ? { ...m, kind: "error", content: m.content || ("Error: " + (err?.message || err)) } : m
          ),
        }));
      }
    } finally {
      abortController = null;
      setState((prev) => ({
        streaming: false,
        activeRunId: null,
        pendingRequests: [],
        messages: prev.messages.map((m) => (m.id === asstId ? { ...m, streaming: false } : m)),
      }));
    }
  }

  async function steerRun(runId: string, text: string, mode: "steer" | "queue" | "interrupt" = "steer") {
    const id = runId || state.activeRunId || "";
    if (!id) throw new Error("No active run to steer");
    await apiFetch("/api/chat/steer", {
      method: "POST",
      body: JSON.stringify({ runId: id, text, mode }),
    });
  }

  async function stopRun(runId?: string) {
    const id = runId || state.activeRunId || "";
    if (abortController) {
      abortController.abort();
      abortController = null;
    }
    try {
      await apiFetch("/api/chat/stop", { method: "POST", body: JSON.stringify({ runId: id }) });
    } catch (_) {}
    setState({ streaming: false, activeRunId: null, pendingRequests: [] });
  }

  function getPendingRequests(): PendingRequest[] {
    return state.pendingRequests;
  }

  async function respondInteractive(id: string, payload: Record<string, any>) {
    const cleanId = String(id || "").trim();
    if (!cleanId) throw new Error("Interactive request id is required");
    const req = state.pendingRequests.find((p) => p.id === cleanId);
    const runId = req?.runId || state.activeRunId || "";
    await apiFetch("/api/chat/respond", {
      method: "POST",
      body: JSON.stringify({ runId, id: cleanId, ...payload }),
    });
    setState((prev) => ({
      pendingRequests: prev.pendingRequests.filter((p) => p.id !== cleanId),
    }));
  }

  async function respondApproval(id: string, choice: "once" | "session" | "always" | "deny" | "reject", reason?: string) {
    await respondInteractive(id, { choice, reason: reason || "" });
  }

  async function respondClarify(id: string, answer: unknown) {
    await respondInteractive(id, { answer });
  }

  async function respondForm(id: string, values: Record<string, unknown>) {
    await respondInteractive(id, { values });
  }

  async function cancelRequest(id: string) {
    await respondInteractive(id, { choice: "cancel", cancel: true });
  }

  async function renameSession(id: string, title: string): Promise<DurableConversation | null> {
    const cleanId = String(id || "").trim();
    const cleanTitle = String(title || "").trim();
    if (!cleanId) throw new Error("Session id is required");
    if (!cleanTitle) throw new Error("Session title is required");
    const res = await apiFetch<any>("/api/durable/conversations/" + encodeURIComponent(cleanId), {
      method: "PATCH",
      body: JSON.stringify({ title: cleanTitle }),
    });
    await refreshDurableConversations();
    if (state.activeDurableId === cleanId) {
      setState({ activeSessionTitle: cleanTitle });
    }
    return res?.conversation || null;
  }

  async function archiveSession(id: string, archived = true): Promise<DurableConversation | null> {
    const cleanId = String(id || "").trim();
    if (!cleanId) throw new Error("Session id is required");
    const res = await apiFetch<any>("/api/durable/conversations/" + encodeURIComponent(cleanId) + "/archive", {
      method: "POST",
      body: JSON.stringify({ archived }),
    });
    await refreshDurableConversations();
    return res?.conversation || null;
  }

  async function pinSession(id: string, pinned = true): Promise<DurableConversation | null> {
    const cleanId = String(id || "").trim();
    if (!cleanId) throw new Error("Session id is required");
    const res = await apiFetch<any>("/api/durable/conversations/" + encodeURIComponent(cleanId) + "/pin", {
      method: "POST",
      body: JSON.stringify({ pinned }),
    });
    await refreshDurableConversations();
    return res?.conversation || null;
  }

  async function openTerminal(opts?: { cwd?: string; cols?: number; rows?: number }): Promise<OpenTerminalResult> {
    const res = await apiFetch<any>("/api/terminals", {
      method: "POST",
      body: JSON.stringify({
        cwd: opts?.cwd || "",
        cols: opts?.cols || 80,
        rows: opts?.rows || 24,
      }),
    });
    const wsPath = String(res?.wsUrl || "");
    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl = wsPath.startsWith("ws") ? wsPath : (proto + "//" + window.location.host + wsPath);
    return {
      id: String(res?.id || ""),
      wsUrl,
      terminal: res?.terminal,
    };
  }

  async function closeTerminal(id: string): Promise<void> {
    const cleanId = String(id || "").trim();
    if (!cleanId) throw new Error("Terminal id is required");
    await apiFetch("/api/terminals/" + encodeURIComponent(cleanId), { method: "DELETE" });
  }

  async function resizeTerminal(id: string, cols: number, rows: number): Promise<void> {
    const cleanId = String(id || "").trim();
    if (!cleanId) throw new Error("Terminal id is required");
    await apiFetch("/api/terminals/" + encodeURIComponent(cleanId) + "/resize", {
      method: "POST",
      body: JSON.stringify({ cols, rows }),
    });
  }

  async function listTerminals(): Promise<{ supported: boolean; reason?: string; terminals: TerminalInfo[]; max: number }> {
    try {
      const res = await apiFetch<any>("/api/terminals");
      return {
        supported: Boolean(res?.supported),
        reason: typeof res?.reason === "string" ? res.reason : undefined,
        terminals: Array.isArray(res?.terminals) ? res.terminals : [],
        max: typeof res?.max === "number" ? res.max : 8,
      };
    } catch (err: any) {
      return {
        supported: false,
        reason: String(err?.message || err || "terminal unavailable"),
        terminals: [],
        max: 0,
      };
    }
  }
  async function deleteSession(id: string): Promise<void> {
    const cleanId = String(id || "").trim();
    if (!cleanId) throw new Error("Session id is required");
    await apiFetch("/api/durable/conversations/" + encodeURIComponent(cleanId), { method: "DELETE" });
    if (state.activeDurableId === cleanId) {
      setState({ activeDurableId: null, activeSessionId: null, activeSessionTitle: null, messages: [] });
    }
    await refreshDurableConversations();
  }

  async function compactSession(id: string, summary?: string): Promise<any> {
    if (!id) return null;
    const res = await apiFetch<any>("/api/durable/conversations/" + encodeURIComponent(id) + "/compact", {
      method: "POST",
      body: JSON.stringify({ summary: summary || "" }),
    });
    if (state.activeDurableId === id) {
      await selectDurableConversation(id);
    }
    return res?.entry || null;
  }

  async function revertTurn(id: string, entryId: string): Promise<DurableConversation | null> {
    return forkDurableConversation(id, entryId);
  }

  async function refreshGitDiff() {
    try {
      const cwd = state.cwd || "";
      const diffRes = await apiFetch<any>("/api/workspace/diff" + (cwd ? "?cwd=" + encodeURIComponent(cwd) : ""));
      if (typeof diffRes?.diff === "string") {
        setState({ gitDiff: diffRes.diff });
      }
    } catch (_) {}
  }

  async function gitStage(paths: string | string[]) {
    const list = Array.isArray(paths) ? paths : [paths];
    let last: any = null;
    for (const p of list) {
      last = await apiFetch("/api/workspace/git/stage", {
        method: "POST",
        body: JSON.stringify({ path: p, cwd: state.cwd }),
      });
    }
    await refreshGitDiff();
    return last;
  }

  async function gitUnstage(paths: string | string[]) {
    const list = Array.isArray(paths) ? paths : [paths];
    let last: any = null;
    for (const p of list) {
      last = await apiFetch("/api/workspace/git/unstage", {
        method: "POST",
        body: JSON.stringify({ path: p, cwd: state.cwd }),
      });
    }
    await refreshGitDiff();
    return last;
  }

  async function gitDiscard(paths: string | string[]) {
    const list = Array.isArray(paths) ? paths : [paths];
    let last: any = null;
    for (const p of list) {
      last = await apiFetch("/api/workspace/git/discard", {
        method: "POST",
        body: JSON.stringify({ path: p, cwd: state.cwd }),
      });
    }
    await refreshGitDiff();
    return last;
  }

  async function gitCommit(message: string, opts?: { stageAll?: boolean }) {
    const res = await apiFetch("/api/workspace/git/commit", {
      method: "POST",
      body: JSON.stringify({ message, stageAll: Boolean(opts?.stageAll), cwd: state.cwd }),
    });
    await refreshGitDiff();
    return res;
  }

  function pluginAssetUrl(pluginName: string, assetPath: string): string {
    const cleanName = String(pluginName || "").trim().replace(/^\/+|\/+$/g, "");
    const cleanRel = String(assetPath || "").trim().replace(/^\/+/, "");
    return "/plugins/" + cleanName + "/assets/" + cleanRel;
  }

  async function selectDurableConversation(convOrId: DurableConversation | string) {
    const id = typeof convOrId === "string" ? convOrId : convOrId.id;
    if (!id) return;
    const existing = typeof convOrId === "string"
      ? state.durableConversations.find((c) => c.id === id)
      : convOrId;
    const title = (existing?.title && existing.title.trim())
      ? existing.title.trim()
      : ("Durable " + id.slice(0, 8));
    setState({
      activeDurableId: id,
      activeSessionId: id,
      activeSessionPath: null,
      activeSessionTitle: title,
      ...(existing?.cwd ? { cwd: existing.cwd } : {}),
      loadingSession: true,
      sessionStartedAt: existing?.createdAt ? new Date(existing.createdAt).toISOString() : undefined,
      parentSessionId: existing?.parentId ? String(existing.parentId) : undefined,
      activeRoute: "coding",
    });
    window.dispatchEvent(new CustomEvent("piggy:session-loading", { detail: { id } }));
    let entries: any[] = [];
    let loadStatus: "ready" | "denied" | "missing" = "ready";
    try {
      const res = await apiFetch<any>("/api/durable/conversations/" + encodeURIComponent(id) + "/entries");
      if (Array.isArray(res?.entries)) {
        entries = res.entries;
      }
    } catch (err: any) {
      const status = typeof err?.status === "number" ? err.status : 0;
      if (status === 401 || status === 403) loadStatus = "denied";
      else if (status === 404) loadStatus = "missing";
      console.error("[piggy] failed to load durable entries:", err);
    }
    const normalized: ChatMessage[] = entries.map((e: any, idx: number) => ({
      id: String(e.id || ("dur-" + idx)),
      entryId: e.id ? String(e.id) : undefined,
      role: (e.role === "user" || e.role === "system" ? e.role : "assistant"),
      content: String(e.text ?? e.content ?? ""),
      thinking: e.thinking ? String(e.thinking) : undefined,
      toolCalls: Array.isArray(e.tools) ? e.tools : undefined,
      error: e.error ? String(e.error) : undefined,
      harness: String(e.harness || state.activeHarness || "pig"),
      timestamp: e.timestamp ? String(e.timestamp) : "",
    }));
    setState({
      activeDurableId: id,
      loadingSession: false,
      messages: normalized,
      sessionTokens: undefined,
      contextUsage: undefined,
      activeRoute: "coding",
    });
    window.dispatchEvent(new CustomEvent("piggy:session-loaded", {
      detail: {
        session: { id, harness: state.activeHarness || "pig", title, durable: true },
        durableConversationId: id,
        loadState: loadStatus,
        messages: entries.map((e: any) => ({ ...e, entryId: e.id })),
      },
    }));
  }

  async function createDurableConversation(opts?: { title?: string; model?: string; cwd?: string }): Promise<DurableConversation | null> {
    const res = await apiFetch<any>("/api/durable/conversations", {
      method: "POST",
      body: JSON.stringify({
        title: opts?.title || "",
        model: opts?.model || state.activeModel || "",
        cwd: opts?.cwd || state.cwd || "",
      }),
    });
    const conv: DurableConversation | null = res?.conversation || (res?.id ? res : null);
    await refreshDurableConversations();
    if (conv && conv.id) {
      await selectDurableConversation(conv);
    }
    return conv;
  }

  async function forkDurableConversation(conversationId: string, entryId: string): Promise<DurableConversation | null> {
    if (!conversationId || !entryId) return null;
    const res = await apiFetch<any>(
      "/api/durable/conversations/" + encodeURIComponent(conversationId) + "/fork",
      {
        method: "POST",
        body: JSON.stringify({ entryId }),
      }
    );
    const conv: DurableConversation | null = res?.conversation || (res?.id ? res : null);
    await refreshDurableConversations();
    if (conv && conv.id) {
      await selectDurableConversation(conv);
    }
    return conv;
  }

  async function forkSession(sessionId: string, entryId?: string): Promise<DurableConversation | null> {
    const cleanId = String(sessionId || "").trim();
    if (!cleanId) throw new Error("Session id is required");
    let targetEntry = String(entryId || "").trim();
    if (!targetEntry) {
      const res = await apiFetch<any>("/api/durable/conversations/" + encodeURIComponent(cleanId) + "/entries");
      const entries = Array.isArray(res?.entries) ? res.entries : [];
      if (entries.length === 0) throw new Error("Conversation has no entries to fork from");
      targetEntry = String(entries[entries.length - 1].id || "");
    }
    if (!targetEntry) throw new Error("Entry id is required to fork");
    return forkDurableConversation(cleanId, targetEntry);
  }

  async function exportSession(sessionId: string, format: "markdown" | "json" = "markdown"): Promise<string> {
    const cleanId = String(sessionId || "").trim();
    if (!cleanId) throw new Error("Session id is required");
    const fmt = format === "json" ? "json" : "md";
    const resp = await authFetch("/api/durable/conversations/" + encodeURIComponent(cleanId) + "/export?format=" + fmt);
    if (!resp.ok) {
      const data = await resp.json().catch(() => ({}));
      throw new Error(data?.error || ("HTTP " + resp.status));
    }
    return resp.text();
  }

  async function uploadAttachment(file: File, opts?: { onProgress?: (pct: number) => void }) {
    if (!file) throw new Error("File is required");
    const fd = new FormData();
    fd.append("file", file, file.name);
    if (typeof opts?.onProgress === "function") opts.onProgress(0);
    const resp = await authFetch("/api/attachments", { method: "POST", body: fd });
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) throw new Error(data?.error || ("HTTP " + resp.status));
    if (typeof opts?.onProgress === "function") opts.onProgress(100);
    return data;
  }

  async function runShellCommand(cmd: string, opts?: { cwd?: string }) {
    const clean = String(cmd || "").trim();
    if (!clean) throw new Error("Command is required");
    const res = await apiFetch<any>("/api/chat/shell", {
      method: "POST",
      body: JSON.stringify({
        command: clean,
        cwd: opts?.cwd || state.cwd || "",
        durableConversationId: state.activeDurableId || "",
      }),
    });
    const shellMsg: ChatMessage = {
      id: "sh-" + Date.now(),
      kind: "shell",
      role: "user",
      content: "$ " + clean + (res?.output ? ("\n" + String(res.output)) : ""),
      harness: state.activeHarness || "pig",
      timestamp: new Date().toISOString(),
    };
    setState((prev) => ({ messages: [...prev.messages, shellMsg] }));
    return res;
  }

  async function refreshWorkspaceFiles(targetCwd?: string) {
    const c = targetCwd || state.cwd || "";
    const filesRes = await apiFetch<any>("/api/workspace/files" + (c ? "?cwd=" + encodeURIComponent(c) : "")).catch(() => null);
    if (filesRes && Array.isArray(filesRes.files)) {
      setState({ workspaceFiles: filesRes.files });
    }
  }

  async function createFile(relPath: string, content = "", opts?: { overwrite?: boolean }) {
    const res = await apiFetch<any>("/api/workspace/file/create", {
      method: "POST",
      body: JSON.stringify({ path: relPath, content, overwrite: Boolean(opts?.overwrite) }),
    });
    await refreshWorkspaceFiles();
    return res;
  }

  async function renameFile(fromPath: string, toPath: string, opts?: { overwrite?: boolean }) {
    const res = await apiFetch<any>("/api/workspace/file/rename", {
      method: "POST",
      body: JSON.stringify({ from: fromPath, to: toPath, overwrite: Boolean(opts?.overwrite) }),
    });
    await refreshWorkspaceFiles();
    return res;
  }

  async function deleteFile(relPath: string): Promise<void> {
    await apiFetch<any>("/api/workspace/file/delete", {
      method: "POST",
      body: JSON.stringify({ path: relPath }),
    });
    await refreshWorkspaceFiles();
  }

  async function listWorktrees(cwd?: string) {
    const c = cwd || state.cwd || "";
    const res = await apiFetch<any>("/api/workspace/worktrees" + (c ? "?cwd=" + encodeURIComponent(c) : ""));
    return Array.isArray(res?.worktrees) ? res.worktrees : [];
  }

  async function createWorktree(opts: { path: string; branch?: string; base?: string; cwd?: string }) {
    return apiFetch<any>("/api/workspace/worktrees", {
      method: "POST",
      body: JSON.stringify({ ...opts, cwd: opts?.cwd || state.cwd || "" }),
    });
  }

  async function removeWorktree(path: string, opts?: { force?: boolean; cwd?: string }): Promise<void> {
    await apiFetch<any>("/api/workspace/worktrees", {
      method: "DELETE",
      body: JSON.stringify({ path, force: Boolean(opts?.force), cwd: opts?.cwd || state.cwd || "" }),
    });
  }

  async function listProjects() {
    const res = await apiFetch<any>("/api/workspace/recent");
    return Array.isArray(res?.recent) ? res.recent : [];
  }

  async function selectProject(path: string): Promise<string> {
    const res = await apiFetch<any>("/api/workspace/select", {
      method: "POST",
      body: JSON.stringify({ path }),
    });
    const nextCwd = String(res?.cwd || path);
    setState({ cwd: nextCwd });
    window.dispatchEvent(new CustomEvent("piggy:workspace-changed", { detail: { cwd: nextCwd } }));
    return nextCwd;
  }

  async function removeProject(path: string): Promise<void> {
    await apiFetch<any>("/api/workspace/recent?path=" + encodeURIComponent(path), { method: "DELETE" });
  }


  async function connectProvider(secretKey: string, apiKey: string): Promise<void> {
    await apiFetch<any>("/api/secrets", {
      method: "POST",
      body: JSON.stringify({ key: secretKey, value: apiKey }),
    });
    await refreshData();
  }

  async function reloadServer() {
    const res = await applyPlugins();
    await refreshData();
    return res;
  }

  async function selectSession(session: SessionInfo) {
    const sessPath = session.path || session.filePath || "";
    const sessTitle = session.title || session.id;
    setState({
      activeDurableId: null,
      activeSessionId: session.id,
      activeSessionPath: sessPath || null,
      activeSessionTitle: sessTitle,
      loadingSession: true,
      sessionStartedAt: session.updatedAt || undefined,
      parentSessionId: undefined,
      activeHarness: session.harness || state.activeHarness,
      cwd: session.cwd || state.cwd,
      activeRoute: "coding",
    });
    window.dispatchEvent(new CustomEvent("piggy:session-loading", { detail: { id: session.id } }));
    let loadedMsgs: any[] = [];
    let loadStatus: "ready" | "denied" | "missing" = "ready";
    if (sessPath) {
      try {
        const res = await apiFetch<any>("/api/sessions/messages?path=" + encodeURIComponent(sessPath));
        if (Array.isArray(res?.messages)) {
          loadedMsgs = res.messages;
        }
      } catch (err: any) {
        const status = typeof err?.status === "number" ? err.status : 0;
        if (status === 401 || status === 403) loadStatus = "denied";
        else if (status === 404) loadStatus = "missing";
        console.error("[piggy] failed to load session messages:", err);
      }
    }
    const normalized: ChatMessage[] = loadedMsgs.map((m: any, idx: number) => ({
      id: String(m.id || ("m-" + idx)),
      kind: m.kind || undefined,
      role: (m.role === "user" || m.role === "system" ? m.role : "assistant"),
      content: String(m.text ?? m.content ?? ""),
      harness: session.harness || state.activeHarness,
      timestamp: String(m.timestamp || ""),
      thinking: m.thinking ? String(m.thinking) : "",
      tokens: m.tokens || undefined,
      cost: typeof m.cost === "number" ? m.cost : undefined,
      toolCalls: Array.isArray(m.tools)
        ? m.tools.map((t: any) => ({
            id: t.id ? String(t.id) : undefined,
            name: String(t.name || "tool"),
            input: t.args ? String(t.args) : "",
            output: t.result ? String(t.result) : "",
            status: t.status ? String(t.status) : "done",
            metadata: t.metadata || undefined,
            childSessionId: t.childSessionId || undefined,
          }))
        : [],
    }));
    setState({
      loadingSession: false,
      messages: normalized,
      activeRoute: "coding",
    });
    window.dispatchEvent(new CustomEvent("piggy:session-loaded", {
      detail: { session: { ...session, path: sessPath }, loadState: loadStatus, messages: loadedMsgs },
    }));
  }

  async function selectFile(relPath: string) {
    setState({ selectedFile: relPath, inspectorTab: "files" });
    try {
      const qs = "?path=" + encodeURIComponent(relPath) + (state.cwd ? "&cwd=" + encodeURIComponent(state.cwd) : "");
      const res = await apiFetch<any>("/api/workspace/file" + qs);
      setState({ selectedFileContent: typeof res?.content === "string" ? res.content : "" });
    } catch (err: any) {
      setState({ selectedFileContent: "Error: " + (err?.message || err) });
    }
  }

  function toggleTheme() {
    const next = state.theme === "dark" ? "light" : "dark";
    localStorage.setItem("piggy.theme", next);
    setState({ theme: next });
  }

  function setRoute(route: ShellState["activeRoute"]) {
    setState({ activeRoute: route });
  }

  function setHarness(harnessId: string) {
    const thinkingState = computeThinkingState(state.harnesses, state.models, harnessId, state.activeModel, state.thinkingLevel);
    setState({
      activeHarness: harnessId,
      thinkingLevels: thinkingState.thinkingLevels,
      thinkingLevel: thinkingState.thinkingLevel,
    });
  }

  function setModel(modelId: string) {
    const val = String(modelId || "");
    try { localStorage.setItem("piggy.model", val); } catch {}
    const thinkingState = computeThinkingState(state.harnesses, state.models, state.activeHarness, val, state.thinkingLevel);
    setState({
      activeModel: val,
      thinkingLevels: thinkingState.thinkingLevels,
      thinkingLevel: thinkingState.thinkingLevel,
    });
  }

  async function setThinkingLevel(level: string): Promise<void> {
    const clean = String(level || "").trim().toLowerCase();
    const allowed = Array.isArray(state.thinkingLevels) ? state.thinkingLevels : [];
    if (allowed.length === 0) {
      throw new Error("Active harness or model does not support thinking levels");
    }
    const matched = allowed.find((l) => l.toLowerCase() === clean);
    if (!matched) {
      throw new Error("Unsupported thinking level: " + level + " (allowed: " + allowed.join(", ") + ")");
    }
    setState({ thinkingLevel: matched });
    try {
      await apiFetch("/api/providers", {
        method: "PUT",
        body: JSON.stringify({ defaultThinking: matched }),
      });
    } catch (_) {
      // Best-effort persistence when runtime is attached; active shell state still holds the chosen level.
    }
  }
  function renderSlotViews(container: HTMLElement, slot: SlotName): number {
    const slotViews = getViews(slot);
    container.innerHTML = "";
    for (const v of slotViews) {
      const key = v.pluginName + "::" + v.id;
      const oldCleanup = renderCleanups.get(key);
      if (oldCleanup) {
        renderCleanups.delete(key);
        try { oldCleanup(); } catch (_) {}
      }
      const hostEl = document.createElement("div");
      hostEl.className = "pg-slot-view";
      hostEl.dataset.viewId = v.id;
      hostEl.dataset.plugin = v.pluginName;
      container.appendChild(hostEl);
      try {
        const cleanup = v.render(hostEl, { shell, state, slot, pluginName: v.pluginName });
        if (typeof cleanup === "function") renderCleanups.set(key, cleanup);
      } catch (err) {
        const errBox = document.createElement("div");
        errBox.className = "pg-view-error";
        errBox.setAttribute("role", "alert");
        const title = document.createElement("strong");
        title.textContent = "Plugin render error (" + v.id + ")";
        const det = document.createElement("details");
        const sum = document.createElement("summary");
        sum.textContent = "Details";
        const pre = document.createElement("pre");
        pre.textContent = err instanceof Error ? (err.stack || err.message) : String(err);
        det.append(sum, pre);
        errBox.append(title, det);
        hostEl.innerHTML = "";
        hostEl.append(errBox);
      }
    }
    return slotViews.length;
  }

  type AdminPaneLeaf = { type: "leaf"; id: string; tabs: string[]; activeTab: string };
  type AdminPaneSplit = { type: "split"; id: string; direction: "row" | "column"; ratio: number; a: AdminPaneNode; b: AdminPaneNode };
  type AdminPaneNode = AdminPaneLeaf | AdminPaneSplit;

  const ADMIN_LAYOUT_KEY = "piggy.admin.layout";
  const ADMIN_TABS: Array<{ id: string; label: string; viewId: string; codingTab?: string }> = [
    { id: "plugins", label: "Plugins & Reload", viewId: "piggy.coding.inspector", codingTab: "plugins" },
    { id: "providers", label: "Providers & Models", viewId: "piggy.providers.inspector" },
    { id: "secrets", label: "Secrets", viewId: "piggy.secrets.inspector" },
    { id: "backup", label: "Backup", viewId: "piggy.backup.inspector" },
    { id: "signin", label: "Sign-In", viewId: "piggy.signin.inspector" },
    { id: "control", label: "Control", viewId: "piggy.control.inspector" },
    { id: "admin", label: "Runtime Admin", viewId: "piggy.admin.inspector" },
    { id: "environments", label: "Environments", viewId: "piggy.environments.inspector" },
    { id: "tools", label: "Tools", viewId: "piggy.tools.inspector" },
    { id: "things", label: "Things", viewId: "piggy.things.inspector" },
    { id: "notes", label: "Notes", viewId: "piggy.notes.scratchpad" },
  ];
  const ADMIN_TAB_IDS = ADMIN_TABS.map((t) => t.id);

  let paneIdCounter = 1;
  function nextPaneId(): string {
    return "pane-" + (paneIdCounter++) + "-" + Math.random().toString(36).slice(2, 6);
  }

  function defaultAdminLayout(initialTab = "plugins"): AdminPaneLeaf {
    const active = ADMIN_TAB_IDS.includes(initialTab) ? initialTab : ADMIN_TAB_IDS[0];
    return { type: "leaf", id: "pane-root", tabs: [...ADMIN_TAB_IDS], activeTab: active };
  }

  function sanitizeAdminNode(node: any): AdminPaneNode | null {
    if (!node || typeof node !== "object") return null;
    if (node.type === "leaf") {
      const rawTabs = Array.isArray(node.tabs) ? node.tabs.filter((t: any) => typeof t === "string" && ADMIN_TAB_IDS.includes(t)) : [];
      const tabs = rawTabs.length > 0 ? Array.from(new Set<string>(rawTabs)) : [ADMIN_TAB_IDS[0]];
      const activeTab = typeof node.activeTab === "string" && tabs.includes(node.activeTab) ? node.activeTab : tabs[0];
      return { type: "leaf", id: typeof node.id === "string" && node.id ? node.id : nextPaneId(), tabs, activeTab };
    }
    if (node.type === "split") {
      const a = sanitizeAdminNode(node.a);
      const b = sanitizeAdminNode(node.b);
      if (!a && !b) return null;
      if (!a) return b;
      if (!b) return a;
      const dir = node.direction === "column" ? "column" : "row";
      const ratio = typeof node.ratio === "number" && Number.isFinite(node.ratio) ? Math.min(0.8, Math.max(0.2, node.ratio)) : 0.5;
      return { type: "split", id: typeof node.id === "string" && node.id ? node.id : nextPaneId(), direction: dir, ratio, a, b };
    }
    return null;
  }

  const gridStore = new piggyWebAPI.GridStore(typeof localStorage !== "undefined" ? localStorage : undefined);
  const GRID_PERSON = "owner";
  const GRID_ADMIN_KEY = "admin.layout";

  function loadAdminLayout(): AdminPaneNode {
    try {
      // Upstream apps/p4/plugins/layout/grid-store.ts:36-46 per-person LRU record, with legacy fallback.
      const stored = gridStore.read(GRID_PERSON, GRID_ADMIN_KEY);
      const parsed = sanitizeAdminNode(stored);
      if (parsed) return parsed;
      const raw = localStorage.getItem(ADMIN_LAYOUT_KEY);
      if (raw) {
        const legacy = sanitizeAdminNode(JSON.parse(raw));
        if (legacy) {
          gridStore.write(GRID_PERSON, GRID_ADMIN_KEY, legacy);
          return legacy;
        }
      }
    } catch (_) {}
    return defaultAdminLayout();
  }

  function saveAdminLayout(node: AdminPaneNode) {
    try {
      gridStore.write(GRID_PERSON, GRID_ADMIN_KEY, node);
      localStorage.setItem(ADMIN_LAYOUT_KEY, JSON.stringify(node));
    } catch (_) {}
  }

  function updatePaneNode(node: AdminPaneNode, targetId: string, fn: (leaf: AdminPaneLeaf) => AdminPaneNode | null): AdminPaneNode | null {
    if (node.type === "leaf") {
      return node.id === targetId ? fn(node) : node;
    }
    const nextA = updatePaneNode(node.a, targetId, fn);
    const nextB = updatePaneNode(node.b, targetId, fn);
    if (!nextA && !nextB) return null;
    if (!nextA) return nextB;
    if (!nextB) return nextA;
    if (nextA === node.a && nextB === node.b) return node;
    return { ...node, a: nextA, b: nextB };
  }

  function updateSplitRatio(node: AdminPaneNode, splitId: string, ratio: number): AdminPaneNode {
    if (node.type === "leaf") return node;
    if (node.id === splitId) return { ...node, ratio: Math.min(0.8, Math.max(0.2, ratio)) };
    const nextA = updateSplitRatio(node.a, splitId, ratio);
    const nextB = updateSplitRatio(node.b, splitId, ratio);
    if (nextA === node.a && nextB === node.b) return node;
    return { ...node, a: nextA, b: nextB };
  }

  function focusTabInLayout(node: AdminPaneNode, tabId: string): { node: AdminPaneNode; found: boolean } {
    if (node.type === "leaf") {
      if (node.tabs.includes(tabId)) {
        return { node: { ...node, activeTab: tabId }, found: true };
      }
      return { node, found: false };
    }
    const resA = focusTabInLayout(node.a, tabId);
    if (resA.found) return { node: { ...node, a: resA.node }, found: true };
    const resB = focusTabInLayout(node.b, tabId);
    if (resB.found) return { node: { ...node, b: resB.node }, found: true };
    return { node, found: false };
  }

  function addTabToFirstLeaf(node: AdminPaneNode, tabId: string): AdminPaneNode {
    if (node.type === "leaf") {
      const tabs = node.tabs.includes(tabId) ? node.tabs : [...node.tabs, tabId];
      return { ...node, tabs, activeTab: tabId };
    }
    return { ...node, a: addTabToFirstLeaf(node.a, tabId) };
  }
  function moveTabBetweenPanes(layout: AdminPaneNode, fromPaneId: string, toPaneId: string, tabId: string): AdminPaneNode | null {
    if (!fromPaneId || !toPaneId || fromPaneId === toPaneId || !ADMIN_TAB_IDS.includes(tabId)) return null;
    const withoutSource = updatePaneNode(layout, fromPaneId, (leaf) => {
      if (!leaf.tabs.includes(tabId)) return leaf;
      const remaining = leaf.tabs.filter((t) => t !== tabId);
      if (remaining.length === 0) return null;
      const nextActive = leaf.activeTab === tabId ? remaining[0] : leaf.activeTab;
      return { ...leaf, tabs: remaining, activeTab: nextActive };
    });
    if (!withoutSource) return null;
    const withTarget = updatePaneNode(withoutSource, toPaneId, (leaf) => {
      const tabs = leaf.tabs.includes(tabId) ? leaf.tabs : [...leaf.tabs, tabId];
      return { ...leaf, tabs, activeTab: tabId };
    });
    return withTarget;
  }


  function adminLayoutSig(node: AdminPaneNode): string {
    if (node.type === "leaf") {
      return "L:" + node.id + ":" + node.activeTab + ":" + node.tabs.join(",");
    }
    return "S:" + node.id + ":" + node.direction + ":" + node.ratio.toFixed(3) + "(" + adminLayoutSig(node.a) + "|" + adminLayoutSig(node.b) + ")";
  }

  function countLeaves(node: AdminPaneNode): number {
    if (node.type === "leaf") return 1;
    return countLeaves(node.a) + countLeaves(node.b);
  }

  function disposeAdminPaneCleanups() {
    for (const [k, fn] of Array.from(renderCleanups.entries())) {
      if (k.startsWith("adminPane::")) {
        renderCleanups.delete(k);
        try { fn(); } catch (_) {}
      }
    }
  }

  let activeInspectorId = "";
  let mountedInspectorId = "";
  let activeAdminTab = "plugins";
  let adminLayout: AdminPaneNode = loadAdminLayout();
  let adminLayoutVersion = 0;

  function setAdminLayout(next: AdminPaneNode, persist = true) {
    adminLayout = next;
    adminLayoutVersion++;
    if (persist) saveAdminLayout(next);
    scheduleRender();
  }

  function openAdminTab(tabId: string) {
    const target = ADMIN_TAB_IDS.includes(tabId) ? tabId : ADMIN_TAB_IDS[0];
    activeAdminTab = target;
    const res = focusTabInLayout(adminLayout, target);
    const next = res.found ? res.node : addTabToFirstLeaf(adminLayout, target);
    adminLayout = next;
    adminLayoutVersion++;
    saveAdminLayout(next);
  }

  function applyNavigationTarget(detail: { route?: string; tab?: string; session?: string; viewId?: string }) {
    if (!detail) return;
    const validRoutes = ["home", "coding", "admin", "sessions", "plugins"];
    const activeSkinObj = state.activeSkin ? skins.get(state.activeSkin) : undefined;
    if (activeSkinObj && Array.isArray(activeSkinObj.routes)) {
      for (const r of activeSkinObj.routes) {
        if (r && r.id) validRoutes.push(r.id);
      }
    }
    if (detail.viewId) {
      activeInspectorId = String(detail.viewId);
    }
    if (detail.tab) {
      const tabStr = String(detail.tab);
      if (ADMIN_TAB_IDS.includes(tabStr)) {
        openAdminTab(tabStr);
      } else {
        (globalThis as any).__piggyCodingTab = tabStr;
        window.dispatchEvent(new CustomEvent("piggy:coding-tab", { detail: { tab: tabStr } }));
      }
    }
    if (detail.route && validRoutes.includes(detail.route)) {
      const targetRoute = detail.route;
      if (state.activeRoute !== targetRoute) {
        setState({ activeRoute: targetRoute });
      } else {
        scheduleRender();
      }
    } else if (detail.viewId || detail.tab) {
      scheduleRender();
    }
    if (detail.session) {
      const sessKey = String(detail.session);
      const match = state.sessions.find((s) => s.id === sessKey || s.path === sessKey || s.filePath === sessKey);
      if (match) {
        void selectSession(match);
      } else {
        void selectSession({ id: sessKey, harness: state.activeHarness || "pig", cwd: state.cwd, path: sessKey });
      }
    }
  }

  function handleDeepLink(rawUrl: string) {
    if (!rawUrl) return;
    try {
      const normalized = rawUrl.startsWith("pig://") ? rawUrl.replace(/^pig:\/\//, "https://pig.local/") : rawUrl;
      const url = new URL(normalized, window.location.origin);
      const params = url.searchParams;
      const segments = url.pathname.replace(/^\/+/, "").split("/").filter(Boolean);
      const seg0 = segments[0] || "";
      const seg1 = segments[1] || "";
      let route = params.get("route") || "";
      let tab = params.get("tab") || "";
      let session = params.get("session") || "";
      const viewId = params.get("viewId") || params.get("inspector") || "";
      if (!route && ["home", "coding", "admin", "sessions", "plugins", "me"].includes(seg0)) {
        route = seg0;
      }
      if (seg0 === "admin" && seg1 && !tab) {
        tab = decodeURIComponent(seg1);
      } else if (seg0 === "session" && seg1) {
        route = route || "coding";
        session = session || decodeURIComponent(seg1);
      } else if (seg0 === "durable" && seg1) {
        route = route || "coding";
        void selectDurableConversation(decodeURIComponent(seg1));
      }
      if (route || tab || session || viewId) {
        applyNavigationTarget({
          route: route || undefined,
          tab: tab || undefined,
          session: session || undefined,
          viewId: viewId || undefined,
        });
      }
    } catch (err) {
      console.error("[piggy] invalid deeplink:", rawUrl, err);
    }
  }

  window.addEventListener("piggy:open-inspector", (ev: Event) => {
    const detail = (ev as CustomEvent).detail || {};
    if (detail.viewId) {
      activeInspectorId = String(detail.viewId);
    }
    if (detail.tab) {
      (globalThis as any).__piggyCodingTab = String(detail.tab);
      window.dispatchEvent(new CustomEvent("piggy:coding-tab", { detail: { tab: String(detail.tab) } }));
    }
    scheduleRender();
  });
  window.addEventListener("piggy:open-admin", (ev: Event) => {
    const detail = (ev as CustomEvent).detail || {};
    if (detail.tab) {
      openAdminTab(String(detail.tab));
    }
    if (state.activeRoute !== "admin") {
      setState({ activeRoute: "admin" });
    } else {
      scheduleRender();
    }
  });
  window.addEventListener("piggy:navigate", (ev: Event) => {
    const detail = (ev as CustomEvent).detail || {};
    applyNavigationTarget(detail);
  });
  window.addEventListener("piggy:deeplink", (ev: Event) => {
    const detail = (ev as CustomEvent).detail;
    if (typeof detail === "string") {
      handleDeepLink(detail);
    } else if (detail && typeof detail.url === "string") {
      handleDeepLink(detail.url);
    } else if (detail && typeof detail === "object") {
      applyNavigationTarget(detail);
    }
  });
  window.addEventListener("hashchange", () => {
    const h = window.location.hash.replace(/^#\/?/, "");
    if (h) handleDeepLink("https://pig.local/" + h);
  });

  window.addEventListener("piggy:workspace-changed", (ev: Event) => {
    const detail = (ev as CustomEvent).detail || {};
    const nextCwd = typeof detail.cwd === "string" ? detail.cwd.trim() : "";
    if (!nextCwd) return;
    setState({
      cwd: nextCwd,
      selectedFilePath: null,
      selectedFileContent: "",
    });
    void Promise.all([
      apiFetch<any>("/api/workspace/files?cwd=" + encodeURIComponent(nextCwd)).catch(() => null),
      apiFetch<any>("/api/workspace/diff?cwd=" + encodeURIComponent(nextCwd)).catch(() => null),
    ]).then(([filesRes, diffRes]) => {
      setState({
        cwd: typeof filesRes?.cwd === "string" && filesRes.cwd ? filesRes.cwd : nextCwd,
        workspaceFiles: Array.isArray(filesRes?.files) ? filesRes.files : [],
        gitDiff: typeof diffRes?.diff === "string" ? diffRes.diff : "",
      });
    });
  });

  window.addEventListener("keydown", (ev: KeyboardEvent) => {
    const mod = ev.metaKey || ev.ctrlKey;
    if (mod && !ev.shiftKey && !ev.altKey && (ev.key === "1" || ev.key === "2" || ev.key === "3")) {
      ev.preventDefault();
      setRoute(ev.key === "1" ? "home" : ev.key === "2" ? "coding" : "admin");
    }
  });

  function renderTabbedInspector(container: HTMLElement) {
    const insViews = getViews("inspector");
    if (insViews.length === 0) return 0;
    if (!activeInspectorId || !insViews.some((v) => v.id === activeInspectorId)) {
      const primary = insViews.find((v) => v.id === "piggy.coding.inspector") || insViews[0];
      activeInspectorId = primary.id;
    }
    container.innerHTML = "";
    const bar = document.createElement("div");
    bar.style.cssText =
      "display:flex;align-items:center;gap:8px;padding:8px 10px;border-bottom:1px solid var(--border);" +
      "background:var(--bg-elev);flex-shrink:0;";
    const lbl = document.createElement("span");
    lbl.textContent = "Panel";
    lbl.style.cssText =
      "font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:0.05em;color:var(--text-muted);flex-shrink:0;";
    const sel = document.createElement("select");
    sel.title = "Select inspector panel";
    sel.style.cssText =
      "flex:1;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--border);" +
      "border-radius:7px;padding:5px 8px;font-size:12px;font-weight:600;cursor:pointer;outline:none;";
    for (const v of insViews) {
      const opt = document.createElement("option");
      opt.value = v.id;
      opt.textContent = v.title || v.id;
      if (v.id === activeInspectorId) opt.selected = true;
      sel.appendChild(opt);
    }
    sel.onchange = () => {
      activeInspectorId = sel.value;
      scheduleRender();
    };
    bar.append(lbl, sel);
    container.appendChild(bar);

    const bodyEl = document.createElement("div");
    bodyEl.style.cssText = "flex:1;min-height:0;overflow-y:auto;display:flex;flex-direction:column;";
    const chosen = insViews.find((v) => v.id === activeInspectorId) || insViews[0];
    if (mountedInspectorId) {
      const prevCleanup = renderCleanups.get("inspector:" + mountedInspectorId);
      if (prevCleanup) {
        renderCleanups.delete("inspector:" + mountedInspectorId);
        try { prevCleanup(); } catch (_) {}
      }
      mountedInspectorId = "";
    }
    const oldCleanup = renderCleanups.get("inspector:" + chosen.id);
    if (oldCleanup) {
      renderCleanups.delete("inspector:" + chosen.id);
      try { oldCleanup(); } catch (_) {}
    }
    const hostEl = document.createElement("div");
    hostEl.className = "pg-slot-view";
    hostEl.style.cssText = "flex:1;min-height:0;display:flex;flex-direction:column;";
    hostEl.dataset.viewId = chosen.id;
    hostEl.dataset.plugin = chosen.pluginName;
    bodyEl.appendChild(hostEl);
    try {
      mountedInspectorId = chosen.id;
      const cleanup = chosen.render(hostEl, { shell, state, slot: "inspector", pluginName: chosen.pluginName });
      if (typeof cleanup === "function") renderCleanups.set("inspector:" + chosen.id, cleanup);
    } catch (err) {
      hostEl.textContent = "Plugin render error (" + chosen.id + "): " + String(err);
    }
    container.appendChild(bodyEl);
    return insViews.length;
  }

  function renderAdminPaneNode(node: AdminPaneNode, insViews: RegisteredView[], totalLeaves: number): HTMLElement {
    if (node.type === "split") {
      const splitEl = document.createElement("div");
      splitEl.dataset.paneSplitId = node.id;
      const isRow = node.direction === "row";
      splitEl.style.cssText =
        "flex:1;min-width:0;min-height:0;display:flex;flex-direction:" + (isRow ? "row" : "column") + ";overflow:hidden;";

      const paneA = document.createElement("div");
      paneA.style.cssText = "min-width:0;min-height:0;display:flex;flex-direction:column;overflow:hidden;flex:" + node.ratio + " 1 0%;";
      paneA.appendChild(renderAdminPaneNode(node.a, insViews, totalLeaves));

      const handle = document.createElement("div");
      handle.setAttribute("role", "separator");
      handle.setAttribute("aria-orientation", isRow ? "vertical" : "horizontal");
      handle.setAttribute("aria-valuemin", "10");
      handle.setAttribute("aria-valuemax", "90");
      handle.setAttribute("aria-valuenow", String(Math.round(node.ratio * 100)));
      handle.tabIndex = 0;
      handle.title = "Drag or use Arrow keys to resize panes";
      handle.style.cssText = isRow
        ? "width:6px;flex-shrink:0;cursor:col-resize;background:var(--border);opacity:0.6;transition:opacity 0.12s;outline:none;"
        : "height:6px;flex-shrink:0;cursor:row-resize;background:var(--border);opacity:0.6;transition:opacity 0.12s;outline:none;";
      handle.onmouseenter = () => { handle.style.opacity = "1"; handle.style.background = "var(--accent)"; };
      handle.onmouseleave = () => { handle.style.opacity = "0.6"; handle.style.background = "var(--border)"; };
      handle.addEventListener("keydown", (ev: KeyboardEvent) => {
        let delta = 0;
        if (isRow && ev.key === "ArrowLeft") delta = -0.05;
        else if (isRow && ev.key === "ArrowRight") delta = 0.05;
        else if (!isRow && ev.key === "ArrowUp") delta = -0.05;
        else if (!isRow && ev.key === "ArrowDown") delta = 0.05;
        if (delta === 0) return;
        ev.preventDefault();
        const nextRatio = Math.min(0.9, Math.max(0.1, node.ratio + delta));
        adminLayout = updateSplitRatio(adminLayout, node.id, nextRatio);
        saveAdminLayout(adminLayout);
        scheduleRender();
      });

      const paneB = document.createElement("div");
      paneB.style.cssText = "min-width:0;min-height:0;display:flex;flex-direction:column;overflow:hidden;flex:" + (1 - node.ratio) + " 1 0%;";
      paneB.appendChild(renderAdminPaneNode(node.b, insViews, totalLeaves));

      handle.addEventListener("pointerdown", (ev: PointerEvent) => {
        ev.preventDefault();
        handle.setPointerCapture(ev.pointerId);
        const rect = splitEl.getBoundingClientRect();
        let latestRatio = node.ratio;
        const onMove = (moveEv: PointerEvent) => {
          const span = isRow ? rect.width : rect.height;
          if (span <= 0) return;
          const pos = isRow ? (moveEv.clientX - rect.left) : (moveEv.clientY - rect.top);
          latestRatio = Math.min(0.9, Math.max(0.1, pos / span));
          paneA.style.flex = latestRatio + " 1 0%";
          paneB.style.flex = (1 - latestRatio) + " 1 0%";
          handle.setAttribute("aria-valuenow", String(Math.round(latestRatio * 100)));
        };
        const onUp = (upEv: PointerEvent) => {
          handle.removeEventListener("pointermove", onMove);
          handle.removeEventListener("pointerup", onUp);
          handle.removeEventListener("pointercancel", onUp);
          try { handle.releasePointerCapture(upEv.pointerId); } catch (_) {}
          adminLayout = updateSplitRatio(adminLayout, node.id, latestRatio);
          saveAdminLayout(adminLayout);
        };
        handle.addEventListener("pointermove", onMove);
        handle.addEventListener("pointerup", onUp);
        handle.addEventListener("pointercancel", onUp);
      });

      splitEl.append(paneA, handle, paneB);
      return splitEl;
    }

    const leafEl = document.createElement("div");
    leafEl.dataset.paneId = node.id;
    leafEl.style.cssText =
      "flex:1;min-width:0;min-height:0;display:flex;flex-direction:column;background:var(--bg-elev);" +
      "border:1px solid var(--border);border-radius:10px;overflow:hidden;";

    const bar = document.createElement("div");
    bar.style.cssText =
      "display:flex;align-items:center;gap:4px;padding:6px 8px;border-bottom:1px solid var(--border);" +
      "background:var(--bg);flex-shrink:0;overflow-x:auto;";

    const tabStrip = document.createElement("div");
    tabStrip.style.cssText = "display:flex;align-items:center;gap:4px;flex:1;min-width:0;flex-wrap:wrap;";

    for (const tabId of node.tabs) {
      const tabDef = ADMIN_TABS.find((t) => t.id === tabId);
      if (!tabDef) continue;
      const on = node.activeTab === tabId;
      const tabChip = document.createElement("div");
      tabChip.draggable = true;
      tabChip.title = "Drag to move tab to another pane";
      tabChip.style.cssText =
        "display:inline-flex;align-items:center;gap:4px;border-radius:7px;padding:4px 8px;font-size:12px;font-weight:600;" +
        "border:1px solid " + (on ? "var(--accent)" : "var(--border)") + ";" +
        "background:" + (on ? "var(--accent-soft)" : "var(--bg-elev)") + ";" +
        "color:" + (on ? "var(--accent)" : "var(--text-muted)") + ";cursor:grab;white-space:nowrap;user-select:none;";
      tabChip.addEventListener("auxclick", (ev: MouseEvent) => {
        if (ev.button !== 1 || node.tabs.length <= 1) return;
        ev.preventDefault();
        const updated = updatePaneNode(adminLayout, node.id, (leaf) => {
          const remaining = leaf.tabs.filter((t) => t !== tabId);
          if (remaining.length === 0) return null;
          const nextActive = leaf.activeTab === tabId ? remaining[0] : leaf.activeTab;
          return { ...leaf, tabs: remaining, activeTab: nextActive };
        });
        if (updated) setAdminLayout(updated);
      });
      tabChip.addEventListener("dragstart", (ev: DragEvent) => {
        if (ev.dataTransfer) {
          ev.dataTransfer.effectAllowed = "move";
          ev.dataTransfer.setData("text/plain", JSON.stringify({ fromPaneId: node.id, tabId }));
        }
        tabChip.style.opacity = "0.55";
      });
      tabChip.addEventListener("dragend", () => {
        tabChip.style.opacity = "1";
      });
      const labelBtn = document.createElement("span");
      labelBtn.textContent = tabDef.label;
      labelBtn.onclick = () => {
        activeAdminTab = tabId;
        if (tabDef.codingTab) {
          (globalThis as any).__piggyCodingTab = tabDef.codingTab;
        }
        const updated = updatePaneNode(adminLayout, node.id, (leaf) => ({ ...leaf, activeTab: tabId }));
        if (updated) setAdminLayout(updated);
      };
      tabChip.appendChild(labelBtn);

      if (node.tabs.length > 1) {
        const closeTab = document.createElement("button");
        closeTab.type = "button";
        closeTab.textContent = "×";
        closeTab.title = "Close tab";
        closeTab.style.cssText =
          "border:none;background:transparent;color:inherit;cursor:pointer;padding:0 2px;font-size:12px;line-height:1;opacity:0.75;";
        closeTab.onclick = (e) => {
          e.stopPropagation();
          const updated = updatePaneNode(adminLayout, node.id, (leaf) => {
            const remaining = leaf.tabs.filter((t) => t !== tabId);
            if (remaining.length === 0) return null;
            const nextActive = leaf.activeTab === tabId ? remaining[0] : leaf.activeTab;
            return { ...leaf, tabs: remaining, activeTab: nextActive };
          });
          if (updated) setAdminLayout(updated);
        };
        tabChip.appendChild(closeTab);
      }
      tabStrip.appendChild(tabChip);
    }

    const missingTabs = ADMIN_TABS.filter((t) => !node.tabs.includes(t.id));
    if (missingTabs.length > 0) {
      const addSel = document.createElement("select");
      addSel.title = "Add tab to pane";
      addSel.style.cssText =
        "background:var(--bg-elev);color:var(--text-muted);border:1px dashed var(--border);border-radius:7px;" +
        "padding:3px 6px;font-size:11.5px;font-weight:600;cursor:pointer;outline:none;";
      const placeholder = document.createElement("option");
      placeholder.value = "";
      placeholder.textContent = "+ Add Tab";
      addSel.appendChild(placeholder);
      for (const mt of missingTabs) {
        const opt = document.createElement("option");
        opt.value = mt.id;
        opt.textContent = mt.label;
        addSel.appendChild(opt);
      }
      addSel.onchange = () => {
        const chosenId = addSel.value;
        if (!chosenId) return;
        activeAdminTab = chosenId;
        const updated = updatePaneNode(adminLayout, node.id, (leaf) => ({
          ...leaf,
          tabs: leaf.tabs.includes(chosenId) ? leaf.tabs : [...leaf.tabs, chosenId],
          activeTab: chosenId,
        }));
        if (updated) setAdminLayout(updated);
      };
      tabStrip.appendChild(addSel);
    }

    const controls = document.createElement("div");
    controls.style.cssText = "display:flex;align-items:center;gap:4px;flex-shrink:0;";

    const makeCtrlBtn = (label: string, title: string, onClick: () => void) => {
      const b = document.createElement("button");
      b.type = "button";
      b.textContent = label;
      b.title = title;
      b.style.cssText =
        "padding:3px 7px;border-radius:6px;font-size:11px;font-weight:600;cursor:pointer;" +
        "border:1px solid var(--border);background:var(--bg-elev);color:var(--text-muted);white-space:nowrap;";
      b.onclick = onClick;
      return b;
    };

    const splitLeaf = (direction: "row" | "column") => {
      const altTab = ADMIN_TAB_IDS.find((id) => id !== node.activeTab) || node.activeTab;
      const updated = updatePaneNode(adminLayout, node.id, (leaf): AdminPaneNode => ({
        type: "split",
        id: nextPaneId(),
        direction,
        ratio: 0.5,
        a: leaf,
        b: { type: "leaf", id: nextPaneId(), tabs: [altTab], activeTab: altTab },
      }));
      if (updated) setAdminLayout(updated);
    };

    controls.appendChild(makeCtrlBtn("Split →", "Split pane horizontally", () => splitLeaf("row")));
    controls.appendChild(makeCtrlBtn("Split ↓", "Split pane vertically", () => splitLeaf("column")));
    if (totalLeaves > 1) {
      controls.appendChild(makeCtrlBtn("Close Pane", "Close this pane", () => {
        const updated = updatePaneNode(adminLayout, node.id, () => null);
        setAdminLayout(updated || defaultAdminLayout(activeAdminTab));
      }));
    }
    controls.appendChild(makeCtrlBtn("Reset Layout", "Reset admin pane layout", () => {
      setAdminLayout(defaultAdminLayout(activeAdminTab));
    }));

    let dragHoverDepth = 0;
    const clearDropHighlight = () => {
      dragHoverDepth = 0;
      bar.style.boxShadow = "";
      bar.style.borderBottomColor = "var(--border)";
      leafEl.style.borderColor = "var(--border)";
    };
    bar.addEventListener("dragenter", (ev: DragEvent) => {
      ev.preventDefault();
      dragHoverDepth++;
      bar.style.boxShadow = "inset 0 0 0 2px var(--accent)";
      bar.style.borderBottomColor = "var(--accent)";
      leafEl.style.borderColor = "var(--accent)";
    });
    bar.addEventListener("dragover", (ev: DragEvent) => {
      ev.preventDefault();
      if (ev.dataTransfer) ev.dataTransfer.dropEffect = "move";
      bar.style.boxShadow = "inset 0 0 0 2px var(--accent)";
      bar.style.borderBottomColor = "var(--accent)";
      leafEl.style.borderColor = "var(--accent)";
    });
    bar.addEventListener("dragleave", () => {
      dragHoverDepth = Math.max(0, dragHoverDepth - 1);
      if (dragHoverDepth === 0) clearDropHighlight();
    });
    bar.addEventListener("drop", (ev: DragEvent) => {
      ev.preventDefault();
      clearDropHighlight();
      const raw = ev.dataTransfer?.getData("text/plain") || "";
      if (!raw) return;
      try {
        const payload = JSON.parse(raw);
        const fromPaneId = typeof payload?.fromPaneId === "string" ? payload.fromPaneId : "";
        const draggedTabId = typeof payload?.tabId === "string" ? payload.tabId : "";
        if (!fromPaneId || !draggedTabId || fromPaneId === node.id) return;
        const moved = moveTabBetweenPanes(adminLayout, fromPaneId, node.id, draggedTabId);
        if (moved) {
          activeAdminTab = draggedTabId;
          const movedDef = ADMIN_TABS.find((t) => t.id === draggedTabId);
          if (movedDef?.codingTab) {
            (globalThis as any).__piggyCodingTab = movedDef.codingTab;
          }
          setAdminLayout(moved);
        }
      } catch (_) {}
    });

    bar.append(tabStrip, controls);
    leafEl.appendChild(bar);

    const body = document.createElement("div");
    body.style.cssText = "flex:1;min-height:0;overflow-y:auto;display:flex;flex-direction:column;";

    const activeTabDef = ADMIN_TABS.find((t) => t.id === node.activeTab) || ADMIN_TABS[0];
    if (activeTabDef.codingTab) {
      (globalThis as any).__piggyCodingTab = activeTabDef.codingTab;
    }
    const chosen = insViews.find((v) => v.id === activeTabDef.viewId) || insViews[0];
    if (chosen) {
      const cleanupKey = "adminPane::" + node.id + "::" + chosen.id;
      const oldCleanup = renderCleanups.get(cleanupKey);
      if (oldCleanup) {
        renderCleanups.delete(cleanupKey);
        try { oldCleanup(); } catch (_) {}
      }
      const hostEl = document.createElement("div");
      hostEl.className = "pg-slot-view";
      hostEl.style.cssText = "flex:1;min-height:0;display:flex;flex-direction:column;";
      hostEl.dataset.viewId = chosen.id;
      hostEl.dataset.plugin = chosen.pluginName;
      hostEl.dataset.paneId = node.id;
      body.appendChild(hostEl);
      try {
        const tabHost: piggyWebAPI.ViewHost = {
          openTarget(target, face) {
            if (face?.kind === "settings" && (target.kind === "workspace" || target.kind === "thing")) {
              piggyWebAPI.openSettingsSheet({ target });
            } else if (target.kind === "person") {
              piggyWebAPI.openPersonViewSheet(target.workspace, target.person);
            } else if (target.kind === "group") {
              piggyWebAPI.openGroupViewSheet(target.workspace, target.group);
            } else {
              piggyWebAPI.pageViewHost.openTarget(target, face);
            }
          },
        };
        const cleanup = piggyWebAPI.runInHostedView(() =>
          piggyWebAPI.withViewHost(tabHost, () =>
            chosen.render(hostEl, { shell, state, slot: "inspector", pluginName: chosen.pluginName })
          )
        );
        if (typeof cleanup === "function") renderCleanups.set(cleanupKey, cleanup);
      } catch (err) {
        hostEl.textContent = "Plugin render error (" + chosen.id + "): " + String(err);
      }
    }

    leafEl.appendChild(body);
    return leafEl;
  }

  function collectAdminTabsInOrder(node: AdminPaneNode): string[] {
    if (node.type === "leaf") return [...node.tabs];
    return [...collectAdminTabsInOrder(node.a), ...collectAdminTabsInOrder(node.b)];
  }

  // Phone PaneChips + sideways swipe (upstream apps/p4/plugins/layout/pane-chips.tsx:17-134).
  function renderAdminPhoneChips(paneHost: HTMLElement, insViews: RegisteredView[]) {
    const openIds = Array.from(new Set(collectAdminTabsInOrder(adminLayout)));
    const shownId = openIds.includes(activeAdminTab) ? activeAdminTab : (openIds[0] || ADMIN_TAB_IDS[0]);
    activeAdminTab = shownId;
    const shownIndex = openIds.indexOf(shownId);

    const form = document.createElement("div");
    form.className = "pg-pane-chips-form";
    form.dataset.paneLayout = "";

    const chipsBar = document.createElement("div");
    chipsBar.className = "pg-pane-chips-bar";
    chipsBar.dataset.paneChips = "";
    chipsBar.setAttribute("role", "tablist");
    chipsBar.setAttribute("aria-label", "Tabs");

    const goToTab = (id: string) => {
      if (id === shownId) return;
      activeAdminTab = id;
      const res = focusTabInLayout(adminLayout, id);
      if (res.found) setAdminLayout(res.node);
      else scheduleRender();
    };

    for (const id of openIds) {
      const def = ADMIN_TABS.find((t) => t.id === id);
      if (!def) continue;
      const chip = document.createElement("div");
      chip.className = "pg-pane-chip";
      chip.dataset.paneChip = id;
      if (id === shownId) chip.dataset.active = "";
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "pg-pane-chip-btn";
      btn.setAttribute("role", "tab");
      btn.setAttribute("aria-selected", id === shownId ? "true" : "false");
      btn.textContent = def.label;
      btn.onclick = () => goToTab(id);
      chip.append(btn);
      if (openIds.length > 1) {
        const closeBtn = document.createElement("button");
        closeBtn.type = "button";
        closeBtn.className = "pg-pane-chip-close";
        closeBtn.dataset.paneClose = id;
        closeBtn.setAttribute("aria-label", "Close " + def.label);
        closeBtn.textContent = "×";
        closeBtn.onclick = () => {
          const removeFrom = (n: AdminPaneNode): AdminPaneNode | null => {
            if (n.type === "leaf") {
              if (!n.tabs.includes(id)) return n;
              const remaining = n.tabs.filter((t) => t !== id);
              if (remaining.length === 0) return null;
              return { ...n, tabs: remaining, activeTab: n.activeTab === id ? remaining[0] : n.activeTab };
            }
            const a = removeFrom(n.a);
            const b = removeFrom(n.b);
            if (!a && !b) return null;
            if (!a) return b;
            if (!b) return a;
            return { ...n, a, b };
          };
          const next = removeFrom(adminLayout);
          if (next) setAdminLayout(next);
        };
        chip.append(closeBtn);
      }
      chipsBar.append(chip);
    }

    const body = document.createElement("div");
    body.className = "pg-pane-chips-body";
    body.dataset.pane = shownId;
    body.dataset.paneBody = "";

    // Sideways touch/pen swipe (60px threshold, |dx| > 1.5*|dy|, innermost layout only; pane-chips.tsx:90-134).
    let swipeStart: { id: number; x: number; y: number } | undefined;
    body.addEventListener("pointerdown", (ev: PointerEvent) => {
      if (ev.pointerType === "mouse") return;
      const targetEl = ev.target instanceof Element ? ev.target : null;
      if (targetEl?.closest("[data-pane-layout]") !== form) return;
      for (let at: Element | null = targetEl; at !== null && at !== body; at = at.parentElement) {
        const ta = getComputedStyle(at).touchAction;
        if (ta === "none" || ta === "pan-x") return;
      }
      swipeStart = { id: ev.pointerId, x: ev.clientX, y: ev.clientY };
    });
    body.addEventListener("pointerup", (ev: PointerEvent) => {
      const from = swipeStart;
      swipeStart = undefined;
      if (!from || from.id !== ev.pointerId) return;
      const dx = ev.clientX - from.x;
      const dy = ev.clientY - from.y;
      if (Math.abs(dx) >= 60 && Math.abs(dx) > 1.5 * Math.abs(dy)) {
        const neighbour = openIds[shownIndex + (dx < 0 ? 1 : -1)];
        if (neighbour !== undefined) goToTab(neighbour);
      }
    });
    body.addEventListener("pointercancel", () => {
      swipeStart = undefined;
    });

    const activeTabDef = ADMIN_TABS.find((t) => t.id === shownId) || ADMIN_TABS[0];
    if (activeTabDef.codingTab) {
      (globalThis as any).__piggyCodingTab = activeTabDef.codingTab;
    }
    const chosen = insViews.find((v) => v.id === activeTabDef.viewId) || insViews[0];
    if (chosen) {
      const cleanupKey = "adminPane::phone::" + chosen.id;
      const hostEl = document.createElement("div");
      hostEl.className = "pg-slot-view";
      hostEl.dataset.viewId = chosen.id;
      hostEl.dataset.plugin = chosen.pluginName;
      body.appendChild(hostEl);
      try {
        const cleanup = chosen.render(hostEl, { shell, state, slot: "inspector", pluginName: chosen.pluginName });
        if (typeof cleanup === "function") renderCleanups.set(cleanupKey, cleanup);
      } catch (err) {
        hostEl.textContent = "Plugin render error (" + chosen.id + "): " + String(err);
      }
    } else {
      body.appendChild(piggyWebAPI.createNoView());
    }

    form.append(chipsBar, body);
    paneHost.appendChild(form);
    requestAnimationFrame(() => {
      chipsBar.querySelector("[data-active]")?.scrollIntoView({ block: "nearest", inline: "nearest" });
    });
  }

  // Upstream apps/p4/plugins/admin/admin-app.tsx:143-166 & things/settings-view.tsx:76-95,216:
  // On a phone (<48rem), PaneChips renders only when a tab is explicitly opened (route.value?.kind === "tab"),
  // otherwise the root settings/admin view shows collapsible sections without chips.
  let phoneAdminTabOpen = false;

  function renderAdminPhoneSettings(paneHost: HTMLElement, insViews: RegisteredView[]) {
    const list = document.createElement("div");
    list.dataset.thingsSettings = "narrow";
    list.style.cssText = "flex:1;min-height:0;overflow-y:auto;display:flex;flex-direction:column;gap:4px;padding:4px 0;";
    for (let i = 0; i < ADMIN_TABS.length; i++) {
      const tabDef = ADMIN_TABS[i];
      const det = document.createElement("details");
      det.dataset.thingsSection = tabDef.id;
      if (i === 0) det.open = true;
      det.style.cssText = "border-bottom:1px solid var(--border);padding:8px 0;";
      const sum = document.createElement("summary");
      sum.dataset.thingsSectionToggle = tabDef.id;
      sum.textContent = tabDef.label;
      sum.style.cssText = "cursor:pointer;font-size:14px;font-weight:600;color:var(--text);list-style:none;display:flex;align-items:center;justify-content:space-between;padding:4px 2px;";
      const openTabBtn = document.createElement("button");
      openTabBtn.type = "button";
      openTabBtn.textContent = "Open tab";
      openTabBtn.style.cssText = "border:1px solid var(--border);background:transparent;color:var(--text-muted);border-radius:6px;padding:2px 8px;font-size:11px;font-weight:600;cursor:pointer;";
      openTabBtn.onclick = (ev: MouseEvent) => {
        ev.preventDefault();
        ev.stopPropagation();
        activeAdminTab = tabDef.id;
        phoneAdminTabOpen = true;
        scheduleRender();
      };
      sum.append(openTabBtn);
      det.append(sum);
      const body = document.createElement("div");
      body.dataset.thingsSectionFields = tabDef.id;
      body.style.cssText = "padding:8px 2px 4px;";
      const mountBody = () => {
        if (body.childElementCount > 0) return;
        if (tabDef.codingTab) (globalThis as any).__piggyCodingTab = tabDef.codingTab;
        const chosen = insViews.find((v) => v.id === tabDef.viewId);
        if (chosen) {
          const hostEl = document.createElement("div");
          hostEl.className = "pg-slot-view";
          hostEl.dataset.viewId = chosen.id;
          body.appendChild(hostEl);
          try {
            const cleanup = chosen.render(hostEl, { shell, state, slot: "inspector", pluginName: chosen.pluginName });
            if (typeof cleanup === "function") renderCleanups.set("adminPane::narrow::" + tabDef.id, cleanup);
          } catch (err) {
            hostEl.textContent = "Plugin render error (" + chosen.id + "): " + String(err);
          }
        }
      };
      if (det.open) mountBody();
      det.addEventListener("toggle", () => {
        if (det.open) mountBody();
      });
      det.append(body);
      list.append(det);
    }
    paneHost.appendChild(list);
  }

  function renderAdminRoute(container: HTMLElement) {
    disposeAdminPaneCleanups();
    container.innerHTML = "";
    const wrap = document.createElement("div");
    wrap.style.cssText =
      "flex:1;min-height:0;width:100%;padding:14px 18px 18px;display:flex;flex-direction:column;gap:12px;overflow:hidden;";

    const head = document.createElement("div");
    head.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;flex-shrink:0;";
    const h1 = document.createElement("h1");
    h1.textContent = "Admin & Settings";
    h1.style.cssText = "margin:0;font-size:18px;font-weight:700;color:var(--text);letter-spacing:-0.01em;";
    head.append(h1);

    const paneHost = document.createElement("div");
    paneHost.style.cssText = "flex:1;min-height:0;display:flex;flex-direction:column;overflow:hidden;";
    const insViews = getViews("inspector");
    const narrow = typeof window.matchMedia === "function" ? window.matchMedia("(max-width: 47.99rem)").matches : window.innerWidth < 768;
    if (narrow) {
      if (phoneAdminTabOpen) {
        const backBtn = document.createElement("button");
        backBtn.type = "button";
        backBtn.dataset.adminToTree = "";
        backBtn.textContent = "← Sections";
        backBtn.style.cssText = "border:1px solid var(--border);background:transparent;color:var(--text-muted);border-radius:6px;padding:3px 9px;font-size:11.5px;font-weight:600;cursor:pointer;";
        backBtn.onclick = () => {
          phoneAdminTabOpen = false;
          scheduleRender();
        };
        head.append(backBtn);
        renderAdminPhoneChips(paneHost, insViews);
      } else {
        renderAdminPhoneSettings(paneHost, insViews);
      }
    } else {
      const adminBody = document.createElement("div");
      adminBody.className = "pg-admin-body";
      // Upstream apps/p4/plugins/admin/admin-tree.tsx:81-118 (AdminTree with useMoveDrop + useWorkspaceDrag).
      const treeNav = document.createElement("nav");
      treeNav.className = "pg-admin-tree";
      treeNav.setAttribute("aria-label", "Workspaces");
      treeNav.dataset.adminTree = "";
      const treeTitle = document.createElement("div");
      treeTitle.className = "pg-admin-tree-title";
      treeTitle.textContent = "Workspaces";
      const moveNoticeHost = document.createElement("div");
      moveNoticeHost.dataset.adminMoveNoticeHost = "";
      const moveErrEl = document.createElement("p");
      moveErrEl.className = "pg-admin-tree-err";
      moveErrEl.dataset.adminMoveError = "";
      moveErrEl.setAttribute("role", "alert");
      moveErrEl.hidden = true;
      const treeListHost = document.createElement("div");
      treeNav.append(treeTitle, moveNoticeHost, moveErrEl, treeListHost);

      let treeDisposed = false;
      let treeKinds: Record<string, piggyWebAPI.MoveWorkspaceKindView> = {};
      const treeNodeCleanups: Array<() => void> = [];
      const clearTreeNodes = () => {
        for (const fn of treeNodeCleanups.splice(0)) {
          try { fn(); } catch (_) {}
        }
      };
      const setMoveErr = (msg: string) => {
        moveErrEl.textContent = msg;
        moveErrEl.hidden = !msg;
      };
      const drag = piggyWebAPI.createWorkspaceDrag(
        () => treeKinds,
        (item, target) => {
          setMoveErr("");
          void piggyWebAPI.handleMoveDrop(
            { ...item, to: target.workspace, toName: target.name },
            {
              noticeHost: moveNoticeHost,
              onMoved: () => { void loadAdminTree(); },
              onError: (msg) => setMoveErr(msg),
            }
          );
        }
      );

      const loadAdminTree = async () => {
        try {
          const root = await piggyWebAPI.apiFetch("/api/things/workspaces");
          if (treeDisposed) return;
          if (!root?.info?.workspace) {
            treeListHost.innerHTML = "";
            treeListHost.append(piggyWebAPI.createNotAvailable());
            return;
          }
          treeKinds = root.workspaceKinds || {};
          clearTreeNodes();
          treeListHost.innerHTML = "";
          const ul = document.createElement("ul");
          ul.className = "pg-admin-tree-list";

          const mountNode = async (
            node: { workspace: string; kind: string; name: string; link: boolean },
            parentId: string | undefined,
            pathIds: readonly string[],
            depth: number
          ): Promise<HTMLLIElement> => {
            const li = document.createElement("li");
            const row = document.createElement("div");
            row.className = "pg-admin-tree-row";
            row.dataset.adminWorkspace = node.workspace;
            const labelSpan = document.createElement("span");
            labelSpan.textContent = node.name || node.workspace;
            const gearBtn = piggyWebAPI.createSettingsButton(node.workspace, node.name || node.workspace, () => { void loadAdminTree(); });
            row.append(labelSpan, gearBtn);
            treeNodeCleanups.push(
              drag.registerTarget(row, {
                workspace: node.workspace,
                kind: node.kind,
                name: node.name || node.workspace,
                link: Boolean(node.link),
                path: pathIds,
              })
            );
            if (parentId) {
              treeNodeCleanups.push(
                drag.bindSource(row, {
                  workspace: node.workspace,
                  kind: node.kind,
                  parent: parentId,
                  name: node.name || node.workspace,
                })
              );
            }
            li.append(row);

            if (depth < 2 && treeKinds[node.kind]?.leaf === false) {
              try {
                const lvl = depth === 0 ? root : await piggyWebAPI.apiFetch("/api/things/workspaces?workspace=" + encodeURIComponent(node.workspace));
                const kids: Array<{ workspace: string; kind: string; name: string; link: boolean }> = Array.isArray(lvl?.children) ? lvl.children : [];
                if (!treeDisposed && kids.length > 0) {
                  const childUl = document.createElement("ul");
                  childUl.className = "pg-admin-tree-children";
                  for (const kid of kids) {
                    childUl.append(await mountNode(kid, node.workspace, [...pathIds, kid.workspace], depth + 1));
                  }
                  li.append(childUl);
                }
              } catch (_) {}
            }
            return li;
          };

          const rootId = String(root.info.workspace);
          const rootLi = await mountNode(
            { workspace: rootId, kind: String(root.info.kind || ""), name: String(root.info.name || "Pi"), link: Boolean(root.link) },
            undefined,
            [rootId],
            0
          );
          if (!treeDisposed) {
            ul.append(rootLi);
            treeListHost.append(ul);
          }
        } catch (err: any) {
          if (!treeDisposed && (err?.status === 403 || err?.status === 404)) {
            treeListHost.innerHTML = "";
            treeListHost.append(piggyWebAPI.createNotAvailable());
          } else {
            console.error("[piggy] loadAdminTree failed:", err);
          }
        }
      };

      renderCleanups.set("adminPane::tree", () => {
        treeDisposed = true;
        clearTreeNodes();
      });
      void loadAdminTree();

      const totalLeaves = countLeaves(adminLayout);
      const paneArea = renderAdminPaneNode(adminLayout, insViews, totalLeaves);
      paneArea.style.flex = "1";
      paneArea.style.minWidth = "0";
      adminBody.append(treeNav, paneArea);
      paneHost.appendChild(adminBody);
    }

    wrap.append(head, paneHost);
    container.appendChild(wrap);
  }

  function renderMainSlots(mainEl: HTMLElement, draftValue: string) {
    disposeAdminPaneCleanups();
    if (skinRouteCleanup) {
      const fn = skinRouteCleanup;
      skinRouteCleanup = null;
      try { fn(); } catch (_) {}
    }
    mainEl.innerHTML = "";
    const activeSkinObj = state.activeSkin ? skins.get(state.activeSkin) : undefined;
    const skinRoute = activeSkinObj?.routes?.find((r) => r.id === state.activeRoute);
    if (activeSkinObj && skinRoute) {
      const routeScroll = document.createElement("div");
      routeScroll.className = "pg-skin-route";
      routeScroll.dataset.skinRoute = skinRoute.id;
      routeScroll.style.cssText = "flex:1;min-height:0;overflow-y:auto;display:flex;flex-direction:column;";
      try {
        const cleanup = skinRoute.render(routeScroll, { shell, state, slot: "main", pluginName: activeSkinObj.pluginName });
        if (typeof cleanup === "function") skinRouteCleanup = cleanup;
      } catch (err) {
        routeScroll.textContent = "Skin route render error (" + skinRoute.id + "): " + String(err);
      }
      mainEl.appendChild(routeScroll);
      return;
    }
    if (state.activeRoute === "home" && getViews("home").length > 0) {
      const homeScroll = document.createElement("div");
      homeScroll.style.cssText = "flex:1;min-height:0;overflow-y:auto;display:flex;flex-direction:column;";
      renderSlotViews(homeScroll, "home");
      const homeView = homeScroll.firstElementChild as HTMLElement | null;
      if (homeView) {
        homeView.style.cssText = "flex:1;min-height:100%;display:flex;flex-direction:column;";
      }
      mainEl.appendChild(homeScroll);
      return;
    }
    if (state.activeRoute === "admin" || state.activeRoute === "plugins") {
      const adminScroll = document.createElement("div");
      adminScroll.style.cssText = "flex:1;min-height:0;overflow:hidden;display:flex;flex-direction:column;";
      renderAdminRoute(adminScroll);
      mainEl.appendChild(adminScroll);
      return;
    }
    if (state.activeRoute === "me") {
      const meScroll = document.createElement("div");
      meScroll.style.cssText = "flex:1;min-height:0;overflow-y:auto;display:flex;flex-direction:column;padding:18px 24px;";
      const cleanup = piggyWebAPI.renderMePage(meScroll);
      if (typeof cleanup === "function") skinRouteCleanup = cleanup;
      mainEl.appendChild(meScroll);
      return;
    }
    const mainScroll = document.createElement("div");
    mainScroll.style.cssText = "flex:1;min-height:0;overflow:hidden;display:flex;flex-direction:column;";
    if (renderSlotViews(mainScroll, "transcript") > 0) {
      const trView = mainScroll.firstElementChild as HTMLElement | null;
      if (trView) {
        trView.style.cssText = "flex:1;min-height:0;display:flex;flex-direction:column;overflow:hidden;";
      }
    } else {
      renderSlotViews(mainScroll, "home");
    }
    mainEl.appendChild(mainScroll);
    const composerWrap = document.createElement("div");
    composerWrap.style.cssText = "flex-shrink:0;background:var(--bg);";
    renderSlotViews(composerWrap, "composer");
    const ta = composerWrap.querySelector<HTMLTextAreaElement>("textarea");
    if (ta && draftValue && !ta.value) ta.value = draftValue;
    mainEl.appendChild(composerWrap);
  }

  function viewsKeyFor(slot: SlotName): string {
    const ver = slotVersions.get(slot) ?? 0;
    return ver + "::" + getViews(slot).map((v) => v.pluginName + "::" + v.id + ":" + (v.order ?? 50)).join("|");
  }

  let mountedShellMode: "none" | "layout" | "fallback" = "none";
  let mountedOuterEl: HTMLElement | null = null;
  let mountedChromeHost: HTMLElement | null = null;
  let mountedLayoutHost: HTMLElement | null = null;
  let mountedLayoutKey = "";
  let mountedChromeKey = "";
  let mountedSidebarKey = "";
  let mountedMainKey = "";
  let mountedInspectorKey = "";

  function resetMountedShellRefs() {
    mountedShellMode = "none";
    mountedOuterEl = null;
    mountedChromeHost = null;
    mountedLayoutHost = null;
    mountedLayoutKey = "";
    mountedChromeKey = "";
    mountedSidebarKey = "";
    mountedMainKey = "";
    mountedInspectorKey = "";
  }

  function ensureBrandMarkAndHarnessNotice(chromeHost: HTMLElement, outer: HTMLElement) {
    // Guarantee PiG branding stays visible when a skin replaces chrome without placing renderBrandMark().
    const hasBrand = Boolean(outer.querySelector('[data-piggy-brand="1"]'));
    const existingFallback = chromeHost.querySelector<HTMLElement>('[data-piggy-brand-fallback="1"]');
    if (!hasBrand && state.activeSkin) {
      if (!existingFallback) {
        const strip = document.createElement("div");
        strip.setAttribute("data-piggy-brand-fallback", "1");
        strip.style.cssText =
          "display:flex;align-items:center;justify-content:space-between;gap:8px;padding:4px 12px;" +
          "background:var(--bg-elev);border-bottom:1px solid var(--border);font-size:12px;";
        renderBrandMark(strip, { compact: true });
        const clearBtn = document.createElement("button");
        clearBtn.type = "button";
        clearBtn.textContent = "Default UI";
        clearBtn.title = "Clear active skin and restore default Piggy UI";
        clearBtn.style.cssText =
          "background:var(--bg);color:var(--text-muted);border:1px solid var(--border);" +
          "border-radius:6px;padding:2px 8px;font-size:11px;font-weight:600;cursor:pointer;";
        clearBtn.onclick = () => setActiveSkin(null);
        strip.appendChild(clearBtn);
        chromeHost.prepend(strip);
      }
    } else if (existingFallback) {
      existingFallback.remove();
    }

    // Show missing harness banner when the active skin requests a harness that is not installed.
    const existingBanner = outer.querySelector<HTMLElement>('[data-piggy-missing-harness="1"]');
    if (state.missingHarness) {
      const msg = "Skin requests harness \"" + state.missingHarness + "\" (not installed). Using \"" + (state.activeHarness || "pig") + "\".";
      if (existingBanner) {
        existingBanner.textContent = msg;
      } else {
        const banner = document.createElement("div");
        banner.setAttribute("data-piggy-missing-harness", "1");
        banner.style.cssText =
          "padding:5px 12px;font-size:12px;font-weight:500;background:rgba(240,198,116,0.16);" +
          "color:var(--warn, #f0c674);border-bottom:1px solid var(--border);flex-shrink:0;";
        banner.textContent = msg;
        chromeHost.appendChild(banner);
      }
    } else if (existingBanner) {
      existingBanner.remove();
    }
  }

  function renderDefaultShell(root: HTMLElement) {
    const layoutViews = getViews("layout");
    if (layoutViews.length > 0) {
      const layoutViewsKey = viewsKeyFor("layout");
      const chromeViewsKey = viewsKeyFor("chrome");
      const sidebarViewsKey = viewsKeyFor("sidebar");
      const inspectorViewsKey = viewsKeyFor("inspector");
      const mainViewsKey =
        state.activeRoute +
        "|" + viewsKeyFor("home") +
        "|" + viewsKeyFor("transcript") +
        "|" + viewsKeyFor("composer") +
        (state.activeRoute === "admin" || state.activeRoute === "plugins"
          ? "|" + activeAdminTab + "|" + adminLayoutSig(adminLayout) + "|" + inspectorViewsKey + "|" + adminLayoutVersion
          : "");
      const nextInspectorKey = inspectorViewsKey + "|" + activeInspectorId;

      const needsOuterMount =
        mountedShellMode !== "layout" ||
        !mountedOuterEl ||
        !mountedOuterEl.isConnected ||
        !mountedLayoutHost ||
        mountedLayoutKey !== layoutViewsKey;

      if (needsOuterMount) {
        const existingInput = root.querySelector<HTMLTextAreaElement>("textarea");
        const draftValue = existingInput ? existingInput.value : "";

        root.innerHTML = "";
        const outer = document.createElement("div");
        outer.className = "pg-shell";
        const chromeHost = document.createElement("div");
        chromeHost.className = "pg-chrome-host";
        chromeHost.style.cssText = "flex-shrink:0;";
        if (renderSlotViews(chromeHost, "chrome") > 0) {
          outer.appendChild(chromeHost);
        }
        const layoutHost = document.createElement("div");
        layoutHost.className = "pg-layout-host";
        layoutHost.style.cssText = "flex:1;min-height:0;display:flex;flex-direction:column;overflow:hidden;";
        renderSlotViews(layoutHost, "layout");
        const sb = layoutHost.querySelector<HTMLElement>('[data-slot="sidebar"]');
        if (sb) renderSlotViews(sb, "sidebar");
        const mn = layoutHost.querySelector<HTMLElement>('[data-slot="main"]');
        if (mn) renderMainSlots(mn, draftValue);
        const ins = layoutHost.querySelector<HTMLElement>('[data-slot="inspector"]');
        if (ins) renderTabbedInspector(ins);
        outer.appendChild(layoutHost);
        ensureBrandMarkAndHarnessNotice(chromeHost, outer);
        if (chromeHost.childElementCount > 0 && !chromeHost.isConnected) {
          outer.insertBefore(chromeHost, layoutHost);
        }
        root.appendChild(outer);

        mountedShellMode = "layout";
        mountedOuterEl = outer;
        mountedChromeHost = chromeHost;
        mountedLayoutHost = layoutHost;
        mountedLayoutKey = layoutViewsKey;
        mountedChromeKey = chromeViewsKey;
        mountedSidebarKey = sidebarViewsKey;
        mountedMainKey = mainViewsKey;
        mountedInspectorKey = nextInspectorKey;
        return;
      }

      if (mountedChromeHost && mountedOuterEl && mountedChromeKey !== chromeViewsKey) {
        const count = renderSlotViews(mountedChromeHost, "chrome");
        ensureBrandMarkAndHarnessNotice(mountedChromeHost, mountedOuterEl);
        if ((count > 0 || mountedChromeHost.childElementCount > 0) && !mountedChromeHost.isConnected) {
          mountedOuterEl.insertBefore(mountedChromeHost, mountedLayoutHost);
        } else if (count === 0 && mountedChromeHost.childElementCount === 0 && mountedChromeHost.isConnected) {
          mountedChromeHost.remove();
        }
        mountedChromeKey = chromeViewsKey;
      } else if (mountedChromeHost && mountedOuterEl) {
        ensureBrandMarkAndHarnessNotice(mountedChromeHost, mountedOuterEl);
      }

      if (mountedLayoutHost && mountedSidebarKey !== sidebarViewsKey) {
        const sb = mountedLayoutHost.querySelector<HTMLElement>('[data-slot="sidebar"]');
        if (sb) renderSlotViews(sb, "sidebar");
        mountedSidebarKey = sidebarViewsKey;
      }

      if (mountedLayoutHost && mountedMainKey !== mainViewsKey) {
        const mn = mountedLayoutHost.querySelector<HTMLElement>('[data-slot="main"]');
        if (mn) {
          const existingInput = mn.querySelector<HTMLTextAreaElement>("textarea");
          const draftValue = existingInput ? existingInput.value : "";
          renderMainSlots(mn, draftValue);
        }
        mountedMainKey = mainViewsKey;
      }

      if (mountedLayoutHost && mountedInspectorKey !== nextInspectorKey) {
        const ins = mountedLayoutHost.querySelector<HTMLElement>('[data-slot="inspector"]');
        if (ins) renderTabbedInspector(ins);
        mountedInspectorKey = nextInspectorKey;
      }
      return;
    }

    resetMountedShellRefs();
    mountedShellMode = "fallback";
    // Preserve composer draft across re-renders
    const existingInput = root.querySelector<HTMLTextAreaElement>("textarea");
    const draftValue = existingInput ? existingInput.value : "";

    root.innerHTML = "";
    const shellEl = document.createElement("div");
    shellEl.className = "pg-shell";
    // Chrome header
    const chrome = document.createElement("header");
    chrome.className = "pg-chrome";
    chrome.innerHTML =
      '<div class="pg-brand"><img src="/logo.png" alt="Piggy"><span>Piggy</span></div>' +
      '<nav class="pg-nav">' +
      '<button class="pg-btn ' + (state.activeRoute === "home" ? "pg-btn-active" : "") + '" data-route="home">Home</button>' +
      '<button class="pg-btn ' + (state.activeRoute === "coding" ? "pg-btn-active" : "") + '" data-route="coding">Coding</button>' +
      '<button class="pg-btn ' + (state.activeRoute === "sessions" ? "pg-btn-active" : "") + '" data-route="sessions">Sessions</button>' +
      '<button class="pg-btn ' + (state.activeRoute === "plugins" ? "pg-btn-active" : "") + '" data-route="plugins">Plugins</button>' +
      '</nav>' +
      '<div class="pg-chrome-slot" data-slot="chrome"></div>' +
      '<div class="pg-nav">' +
      '<button class="pg-btn" data-action="theme">' + (state.theme === "dark" ? "Light" : "Dark") + '</button>' +
      '<button class="pg-btn pg-btn-primary" data-action="apply">' + (state.applying ? "Applying..." : "Apply Plugins") + '</button>' +
      '</div>';
    chrome.querySelectorAll<HTMLButtonElement>("[data-route]").forEach((btn) => {
      btn.onclick = () => setRoute(btn.dataset.route as ShellState["activeRoute"]);
    });
    const themeBtn = chrome.querySelector<HTMLButtonElement>('[data-action="theme"]');
    if (themeBtn) themeBtn.onclick = toggleTheme;
    const applyBtn = chrome.querySelector<HTMLButtonElement>('[data-action="apply"]');
    if (applyBtn) applyBtn.onclick = () => { void applyPlugins(); };
    const chromeSlot = chrome.querySelector<HTMLElement>('[data-slot="chrome"]');
    if (chromeSlot) renderSlotViews(chromeSlot, "chrome");
    shellEl.appendChild(chrome);

    // Body 3-pane layout
    const body = document.createElement("div");
    body.className = "pg-body";

    // Sidebar
    const sidebar = document.createElement("aside");
    sidebar.className = "pg-sidebar";
    if (renderSlotViews(sidebar, "sidebar") === 0) {
      const hTitle = document.createElement("div");
      hTitle.innerHTML = '<strong>Harnesses</strong>';
      sidebar.appendChild(hTitle);
      const sel = document.createElement("select");
      sel.className = "pg-select";
      const list = state.harnesses.length > 0 ? state.harnesses : [{ id: "pig", name: "pig", binaryPath: "", available: true }];
      for (const h of list) {
        const opt = document.createElement("option");
        opt.value = h.id;
        opt.textContent = h.name || h.id;
        if (h.id === state.activeHarness) opt.selected = true;
        sel.appendChild(opt);
      }
      sel.onchange = () => setHarness(sel.value);
      sidebar.appendChild(sel);

      const sTitle = document.createElement("div");
      sTitle.innerHTML = '<strong>Sessions (' + state.sessions.length + ')</strong>';
      sidebar.appendChild(sTitle);
      for (const s of state.sessions.slice(0, 25)) {
        const item = document.createElement("button");
        item.className = "pg-list-item" + (s.id === state.activeSessionId ? " active" : "");
        item.innerHTML = '<span>' + piggyWebAPI.escapeHtml(s.title || s.id) + '</span><span class="pg-muted">' + piggyWebAPI.escapeHtml(s.harness) + '</span>';
        item.onclick = () => selectSession(s);
        sidebar.appendChild(item);
      }
    }
    body.appendChild(sidebar);

    // Main pane
    const main = document.createElement("main");
    main.className = "pg-main";
    const mainScroll = document.createElement("div");
    mainScroll.className = "pg-main-scroll";

    if (state.activeRoute === "home" && renderSlotViews(mainScroll, "home") > 0) {
      main.appendChild(mainScroll);
    } else if (renderSlotViews(mainScroll, "main") > 0 && state.activeRoute !== "coding") {
      main.appendChild(mainScroll);
    } else {
      const transcriptHost = document.createElement("div");
      transcriptHost.className = "pg-slot-section";
      if (renderSlotViews(transcriptHost, "transcript") === 0) {
        if (state.messages.length === 0) {
          const empty = document.createElement("div");
          empty.className = "pg-card";
          empty.innerHTML = '<strong>Piggy Chord AppWeb</strong><div class="pg-muted">Live plugin hot-reload active · Harness: ' +
            piggyWebAPI.escapeHtml(state.activeHarness) + ' · Reloads: ' + state.hotReloadCount + '</div>';
          transcriptHost.appendChild(empty);
        } else {
          for (const m of state.messages) {
            const box = document.createElement("div");
            box.className = "pg-msg" + (m.role === "user" ? " pg-msg-user" : "");
            box.innerHTML = '<div class="pg-muted">' + piggyWebAPI.escapeHtml(m.role) + (m.harness ? " · " + piggyWebAPI.escapeHtml(m.harness) : "") + '</div>' +
              '<div>' + piggyWebAPI.escapeHtml(m.content || (m.streaming ? "..." : "")) + '</div>';
            transcriptHost.appendChild(box);
          }
        }
      }
      mainScroll.appendChild(transcriptHost);
      main.appendChild(mainScroll);

      const composerWrap = document.createElement("div");
      composerWrap.className = "pg-composer-wrap";
      if (renderSlotViews(composerWrap, "composer") === 0) {
        const ta = document.createElement("textarea");
        ta.className = "pg-textarea";
        ta.placeholder = "Ask " + state.activeHarness + "... (Cmd/Ctrl+Enter to send)";
        ta.setAttribute("data-piggy-composer", "1");
        ta.value = draftValue;
        const row = document.createElement("div");
        row.style.display = "flex";
        row.style.justifyContent = "flex-end";
        row.style.gap = "8px";
        row.style.marginTop = "8px";
        const sendBtn = document.createElement("button");
        sendBtn.className = "pg-btn pg-btn-primary";
        sendBtn.textContent = state.streaming ? "Stop" : "Send";
        sendBtn.onclick = () => {
          if (state.streaming) { void stopRun(); return; }
          const val = ta.value;
          ta.value = "";
          void sendPrompt(val);
        };
        ta.onkeydown = (e) => {
          if ((e.metaKey || e.ctrlKey) && e.key === "Enter") {
            e.preventDefault();
            sendBtn.click();
          }
        };
        row.appendChild(sendBtn);
        composerWrap.appendChild(ta);
        composerWrap.appendChild(row);
      }
      main.appendChild(composerWrap);
    }
    body.appendChild(main);

    // Inspector
    const inspector = document.createElement("aside");
    inspector.className = "pg-inspector";
    if (renderSlotViews(inspector, "inspector") === 0) {
      const title = document.createElement("div");
      title.innerHTML = '<strong>Workspace & Plugins</strong>';
      inspector.appendChild(title);
      if (state.lastApplyMessage) {
        const note = document.createElement("div");
        note.className = "pg-card pg-muted";
        note.textContent = state.lastApplyMessage;
        inspector.appendChild(note);
      }
      if (state.selectedFileContent !== null) {
        const pre = document.createElement("pre");
        pre.className = "pg-pre";
        pre.textContent = state.selectedFileContent;
        inspector.appendChild(pre);
      }
      for (const f of state.workspaceFiles.slice(0, 40)) {
        const item = document.createElement("button");
        item.className = "pg-list-item" + (f === state.selectedFile ? " active" : "");
        item.textContent = f;
        item.onclick = () => { void selectFile(f); };
        inspector.appendChild(item);
      }
    }
    body.appendChild(inspector);

    shellEl.appendChild(body);
    root.appendChild(shellEl);
  }

  function scheduleRender() {
    if (renderScheduled || !rootEl) return;
    renderScheduled = true;
    queueMicrotask(() => {
      renderScheduled = false;
      if (rootEl) renderDefaultShell(rootEl);
    });
  }

  const shell: PiggyShell & {
    loadPluginFacet: (pluginName: string, digest: string, factory: any) => void;
    syncWebScripts: (set?: WebScriptSet | null) => Promise<void>;
    mount: (root: HTMLElement) => void;
  } = {
    hotReloadCount: 0,
    registerView,
    registerTheme,
    registerToolCard,
    getToolCard,
    registerEntryRenderer,
    getEntryRenderer,
    registerPaletteAction,
    getPaletteActions,
    registerShortcutHelp,
    getShortcutHelps,
    registerChromeToolbarItem,
    getChromeToolbarItems,
    registerCodingInspectorTab,
    getCodingInspectorTabs,
    registerSessionSidebarExt,
    getSessionSidebarExts,
    registerComposerExt,
    getComposerExts,
    registerTranscriptHeaderExt,
    getTranscriptHeaderExts,
    registerSkin,
    listSkins,
    getActiveSkin,
    setActiveSkin,
    renderBrandMark,
    getViews,
    getState: () => state,
    setState,
    subscribe(fn) {
      listeners.add(fn);
      return () => { listeners.delete(fn); };
    },
    apiFetch,
    applyPlugins,
    refreshData,
    refreshDurableConversations,
    selectDurableConversation,
    createDurableConversation,
    forkDurableConversation,
    renameSession,
    archiveSession,
    pinSession,
    deleteSession,
    compactSession,
    revertTurn,
    forkSession,
    exportSession,
    uploadAttachment,
    runShellCommand,
    createFile,
    renameFile,
    deleteFile,
    listWorktrees,
    createWorktree,
    removeWorktree,
    listProjects,
    selectProject,
    removeProject,
    connectProvider,
    reloadServer,
    sendPrompt,
    steerRun,
    stopRun,
    getPendingRequests,
    respondApproval,
    respondClarify,
    respondForm,
    cancelRequest,
    gitStage,
    gitUnstage,
    gitDiscard,
    gitCommit,
    openTerminal,
    closeTerminal,
    resizeTerminal,
    listTerminals,
    pluginAssetUrl,
    selectSession,
    selectFile,
    toggleTheme,
    setRoute,
    setHarness,
    setModel,
    setThinkingLevel,
    loadPluginFacet,
    syncWebScripts,
    mount(root: HTMLElement) {
      rootEl = root;
      scheduleRender();
    },
  };

  return shell;
}

const shell = createPiggyShell();
(globalThis as any).__piggyShell = shell;
(globalThis as any).__piggyWebAPI = piggyWebAPI;

// Register built-in Things views into the Things view registries (upstream apps/p4/plugins/things/views.ts, page-registries.ts).
piggyWebAPI.registerWorkspaceView({
  view: "things.what",
  title: "What is here",
  area: "main",
  nests: true,
  plugin: "p4.things",
  render: (container, props) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "pg-btn-secondary";
    btn.dataset.thingsHostedWhat = props.workspace;
    btn.textContent = "What is here";
    btn.onclick = () => piggyWebAPI.openManageDialog({ workspace: props.workspace, part: "what", triggerEl: btn });
    container.append(btn);
  },
});
piggyWebAPI.registerPersonView({
  view: "things.person",
  title: "Person",
  area: "main",
  nests: true,
  plugin: "p4.things",
  render: (container, props) => {
    const wrap = document.createElement("div");
    wrap.dataset.thingsHostedPerson = props.person || "";
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "pg-btn-secondary";
    btn.textContent = "Open person";
    btn.onclick = () => { if (props.person) piggyWebAPI.openPersonViewSheet(props.workspace, props.person, btn); };
    wrap.append(btn);
    container.append(wrap);
  },
});
piggyWebAPI.registerGroupView({
  view: "things.group",
  title: "Group",
  area: "main",
  nests: true,
  plugin: "p4.things",
  render: (container, props) => {
    const wrap = document.createElement("div");
    wrap.dataset.thingsHostedGroup = props.group || "";
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "pg-btn-secondary";
    btn.textContent = "Open group";
    btn.onclick = () => { if (props.group) piggyWebAPI.openGroupViewSheet(props.workspace, props.group, btn); };
    wrap.append(btn);
    container.append(wrap);
  },
});
// Take over Chord's chordFacet registration hook; queued plugin facets are drained inside boot()
// after remote authentication is verified so plugins do not fire unauthenticated /api/* calls
// before redirecting to sign-in.
const pendingFacets: Array<[string, string, any]> = [];
let facetsDrained = false;
(globalThis as any).chordFacet = (pluginName: string, digest: string, factory: any) => {
  if (facetsDrained) {
    shell.loadPluginFacet(pluginName, digest, factory);
  } else {
    pendingFacets.push([pluginName, digest, factory]);
  }
};

function drainQueuedFacets() {
  facetsDrained = true;
  const chordPage = (globalThis as any).chordPage;
  if (chordPage && Array.isArray(chordPage.queued)) {
    const queued = chordPage.queued.splice(0);
    for (const item of queued) {
      if (Array.isArray(item) && item.length >= 3) {
        shell.loadPluginFacet(item[0], item[1], item[2]);
      }
    }
  }
  for (const item of pendingFacets.splice(0)) {
    shell.loadPluginFacet(item[0], item[1], item[2]);
  }
}

async function boot() {
  // If returning from /_p4/sign-in/owner/ after redeeming a link, restore the original same-origin path.
  try {
    const ret = sessionStorage.getItem("p4.sign-in.return");
    if (ret && ret.startsWith("/") && !ret.startsWith("//") && !ret.startsWith("/_p4/sign-in/")) {
      sessionStorage.removeItem("p4.sign-in.return");
      if (ret !== window.location.pathname + window.location.search + window.location.hash) {
        window.history.replaceState(null, "", ret);
      }
    }
  } catch {}

  // On non-loopback hosts, verify session before mounting/fetching /api/* so an unsigned
  // browser lands cleanly on the sign-in page with zero failed 401 API requests.
  const host = (window.location.hostname || "").toLowerCase();
  const isLoopback = host === "localhost" || host === "127.0.0.1" || host === "::1" || host === "[::1]";
  if (!isLoopback) {
    const tok = (() => { try { return (localStorage.getItem("p4.sign-in") || "").trim(); } catch { return ""; } })();
    if (!tok) {
      try {
        const back = window.location.pathname + window.location.search + window.location.hash;
        if (back.startsWith("/") && !back.startsWith("//")) sessionStorage.setItem("p4.sign-in.return", back);
      } catch {}
      window.location.replace("/_p4/sign-in/owner/");
      return;
    }
    try {
      const probe = await fetch("/_p4/signed-in", { headers: { "Authorization": "Bearer " + tok } });
      if (!probe.ok) {
        try { localStorage.removeItem("p4.sign-in"); } catch {}
        window.location.replace("/_p4/sign-in/owner/");
        return;
      }
    } catch {}
  }

  drainQueuedFacets();
  const root = document.getElementById("piggy-root") || document.body;
  shell.mount(root);
  if (window.location.search || window.location.hash) {
    const params = new URLSearchParams(window.location.search);
    const route = params.get("route") || "";
    const tab = params.get("tab") || "";
    const session = params.get("session") || "";
    const viewId = params.get("viewId") || params.get("inspector") || "";
    if (route || tab || session || viewId) {
      window.dispatchEvent(new CustomEvent("piggy:navigate", {
        detail: {
          route: route || undefined,
          tab: tab || undefined,
          session: session || undefined,
          viewId: viewId || undefined,
        },
      }));
    } else if (window.location.hash.length > 1) {
      window.dispatchEvent(new CustomEvent("piggy:deeplink", {
        detail: "https://pig.local/" + window.location.hash.replace(/^#\/?/, ""),
      }));
    }
  }
  void shell.refreshData();
  // Poll runtime status lightly so CLI "piggy apply" hot-reloads open browser tabs.
  setInterval(() => {
    void shell.apiFetch<any>("/api/runtime").then((rt) => {
      if (rt?.webScripts) {
        void shell.syncWebScripts(rt.webScripts);
      }
    }).catch(() => {});
  }, 3000);
}
if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", boot, { once: true });
} else {
  boot();
}
`
