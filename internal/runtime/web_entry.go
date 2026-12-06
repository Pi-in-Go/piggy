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
.pg-prose pre {
  margin: 10px 0;
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  font-family: var(--pg-font-mono);
  font-size: 12.5px;
  line-height: 1.5;
  overflow-x: auto;
}
.pg-prose code {
  font-family: var(--pg-font-mono);
  font-size: 12.5px;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 5px;
  padding: 1px 5px;
}
.pg-prose pre code {
  background: transparent;
  border: 0;
  padding: 0;
}
.pg-prose h1, .pg-prose h2, .pg-prose h3 {
  margin: 12px 0 6px;
  line-height: 1.3;
  color: var(--text);
}
.pg-prose h1 { font-size: 1.3em; }
.pg-prose h2 { font-size: 1.15em; }
.pg-prose h3 { font-size: 1.05em; }
.pg-prose ul, .pg-prose ol {
  margin: 6px 0;
  padding-left: 22px;
}
.pg-prose li { margin: 2px 0; }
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

@media (max-width: 980px) {
  .pg-body { grid-template-columns: 1fr; }
  .pg-sidebar, .pg-inspector { display: none; }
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
  available: boolean;
  version?: string;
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
  maxOut?: string;
  thinking?: boolean;
  images?: boolean;
}

export interface DurableConversation {
  id: string;
  parentId?: string;
  forkEntryId?: string;
  entryCount: number;
  createdAt?: string;
  updatedAt?: string;
  title?: string;
  active?: boolean;
}

export interface ChatMessage {
  id: string;
  entryId?: string;
  role: "user" | "assistant" | "system";
  content: string;
  harness?: string;
  timestamp: string;
  streaming?: boolean;
  thinking?: string;
  toolCalls?: Array<{ id?: string; name: string; input?: string; output?: string; status?: string }>;
}

export interface ShellState {
  theme: "dark" | "light";
  activeRoute: "home" | "coding" | "admin" | "sessions" | "plugins";
  activeHarness: string;
  models: ModelInfo[];
  activeModel: string;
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
  activeRunId: string | null;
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

export interface FacetHost {
  shell: PiggyShell;
  registerView: (spec: ViewSpec) => () => void;
  registerTheme: (tokens: Record<string, string>) => () => void;
  onDispose: (fn: () => void) => void;
}

export interface PiggyShell {
  hotReloadCount: number;
  registerView(spec: ViewSpec): () => void;
  registerTheme(tokens: Record<string, string>): () => void;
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
  sendPrompt(prompt: string, opts?: { harness?: string; cwd?: string; sessionPath?: string; model?: string; durableConversationId?: string }): Promise<void>;
  stopRun(runId?: string): Promise<void>;
  selectSession(session: SessionInfo): Promise<void>;
  selectFile(relPath: string): Promise<void>;
  toggleTheme(): void;
  setRoute(route: ShellState["activeRoute"]): void;
  setHarness(harnessId: string): void;
  setModel(modelId: string): void;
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

export function escapeHtml(s: string): string {
  return String(s ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}
`

const piggyWebEntryTS = `import "./tokens.css";
import * as piggyWebAPI from "./piggy-web-api.ts";
import type {
  ChatMessage,
  DurableConversation,
  FacetHost,
  ModelInfo,
  PiggyShell,
  SessionInfo,
  ShellState,
  SlotName,
  ViewSpec,
} from "./piggy-web-api.ts";

interface RegisteredView extends ViewSpec {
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
    runtime: null,
    workspaceFiles: [],
    selectedFile: null,
    selectedFileContent: null,
    gitDiff: "",
    inspectorTab: "files",
    applying: false,
    lastApplyMessage: "",
    lastApplySteps: [],
    hotReloadCount: 0,
    loadedPlugins: [],
  };

  const listeners = new Set<(s: ShellState) => void>();
  const views = new Map<string, RegisteredView>();
  const plugins = new Map<string, PluginRecord>();
  const renderCleanups = new Map<string, () => void>();
  let currentPluginName = "core";
  let currentPluginDisposers: Array<() => void> | null = null;
  let rootEl: HTMLElement | null = null;
  let renderScheduled = false;
  let abortController: AbortController | null = null;
  let knownStyles = new Map<string, HTMLLinkElement>();

  function applyThemeAttr() {
    document.documentElement.setAttribute("data-theme", state.theme);
  }
  applyThemeAttr();

  function emit() {
    for (const fn of Array.from(listeners)) {
      try { fn(state); } catch (err) { console.error("[piggy] listener error:", err); }
    }
    scheduleRender();
  }

  function setState(patch: Partial<ShellState> | ((prev: ShellState) => Partial<ShellState>)) {
    const delta = typeof patch === "function" ? patch(state) : patch;
    if (!delta) return;
    state = { ...state, ...delta };
    applyThemeAttr();
    emit();
  }

  function registerView(spec: ViewSpec): () => void {
    const pluginName = currentPluginName;
    const key = pluginName + "::" + spec.id;
    views.set(key, { ...spec, pluginName });
    const dispose = () => {
      views.delete(key);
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
    const out: RegisteredView[] = [];
    for (const v of views.values()) {
      if (!slot || v.slot === slot) out.push(v);
    }
    out.sort((a, b) => (a.order ?? 50) - (b.order ?? 50) || a.id.localeCompare(b.id));
    return out;
  }

  async function apiFetch<T = any>(path: string, opts?: RequestInit): Promise<T> {
    const res = await fetch(path, {
      ...opts,
      headers: {
        "Accept": "application/json",
        ...(opts?.body && !(opts.body instanceof FormData) ? { "Content-Type": "application/json" } : {}),
        ...(opts?.headers || {}),
      },
    });
    const text = await res.text();
    let data: any = null;
    try { data = text ? JSON.parse(text) : null; } catch (_) { data = text; }
    if (!res.ok) {
      throw new Error((data && data.error) || ("HTTP " + res.status));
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
        onDispose(fn: () => void) { disposers.push(fn); },
      };
      let ret: any;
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

  async function refreshData() {
    try {
      const [rt, fl, sess, mdl, dur] = await Promise.all([
        apiFetch<any>("/api/runtime").catch(() => null),
        apiFetch<any>("/api/fleet").catch(() => null),
        apiFetch<any>("/api/sessions").catch(() => null),
        apiFetch<any>("/api/models").catch(() => null),
        apiFetch<any>("/api/durable/conversations").catch(() => null),
      ]);
      const harnesses = Array.isArray(fl?.harnesses) ? fl.harnesses : state.harnesses;
      let activeHarness = state.activeHarness;
      if (harnesses.length > 0 && !harnesses.some((h: any) => h.id === activeHarness)) {
        const pig = harnesses.find((h: any) => h.id === "pig");
        activeHarness = pig ? pig.id : harnesses[0].id;
      }
      const models: ModelInfo[] = Array.isArray(mdl?.models) ? mdl.models : state.models;
      let activeModel = state.activeModel;
      if (!activeModel && typeof mdl?.defaultModel === "string" && mdl.defaultModel) {
        activeModel = mdl.defaultModel;
      }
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
        models,
        activeModel,
        cwd,
        sessions: flatSessions,
        durableConversations,
      });
      if (rt?.webScripts) {
        await syncWebScripts(rt.webScripts);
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

  async function sendPrompt(prompt: string, opts?: { harness?: string; cwd?: string; sessionPath?: string; model?: string; durableConversationId?: string }) {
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
      const res = await fetch("/api/chat/stream", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        signal: abortController.signal,
        body: JSON.stringify({
          harness,
          prompt: text,
          cwd: opts?.cwd || state.cwd,
          sessionPath: opts?.sessionPath || state.activeSessionPath || "",
          model: model || "",
          durableConversationId: durableConversationId || "",
        }),
      });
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
            const deltaText = ev.text ?? ev.delta ?? ev.content ?? ev.error ?? "";
            if (deltaText) {
              setState((prev) => ({
                messages: prev.messages.map((m) =>
                  m.id === asstId ? { ...m, content: m.content + String(deltaText) } : m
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
            m.id === asstId ? { ...m, content: m.content || ("Error: " + (err?.message || err)) } : m
          ),
        }));
      }
    } finally {
      abortController = null;
      setState((prev) => ({
        streaming: false,
        activeRunId: null,
        messages: prev.messages.map((m) => (m.id === asstId ? { ...m, streaming: false } : m)),
      }));
    }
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
    setState({ streaming: false, activeRunId: null });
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
      activeRoute: "coding",
    });
    let entries: any[] = [];
    try {
      const res = await apiFetch<any>("/api/durable/conversations/" + encodeURIComponent(id) + "/entries");
      if (Array.isArray(res?.entries)) {
        entries = res.entries;
      }
    } catch (err) {
      console.error("[piggy] failed to load durable entries:", err);
    }
    const normalized: ChatMessage[] = entries.map((e: any, idx: number) => ({
      id: String(e.id || ("dur-" + idx)),
      entryId: e.id ? String(e.id) : undefined,
      role: (e.role === "user" || e.role === "system" ? e.role : "assistant"),
      content: String(e.text ?? e.content ?? ""),
      harness: state.activeHarness || "pig",
      timestamp: String(e.timestamp || ""),
    }));
    setState({
      activeDurableId: id,
      messages: normalized,
      activeRoute: "coding",
    });
    window.dispatchEvent(new CustomEvent("piggy:session-loaded", {
      detail: {
        session: { id, harness: state.activeHarness || "pig", title, durable: true },
        durableConversationId: id,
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

  async function selectSession(session: SessionInfo) {
    const sessPath = session.path || session.filePath || "";
    const sessTitle = session.title || session.id;
    setState({
      activeDurableId: null,
      activeSessionId: session.id,
      activeSessionPath: sessPath || null,
      activeSessionTitle: sessTitle,
      activeHarness: session.harness || state.activeHarness,
      cwd: session.cwd || state.cwd,
      activeRoute: "coding",
    });
    let loadedMsgs: any[] = [];
    if (sessPath) {
      try {
        const res = await apiFetch<any>("/api/sessions/messages?path=" + encodeURIComponent(sessPath));
        if (Array.isArray(res?.messages)) {
          loadedMsgs = res.messages;
        }
      } catch (err) {
        console.error("[piggy] failed to load session messages:", err);
      }
    }
    const normalized: ChatMessage[] = loadedMsgs.map((m: any, idx: number) => ({
      id: String(m.id || ("m-" + idx)),
      role: (m.role === "user" || m.role === "system" ? m.role : "assistant"),
      content: String(m.text ?? m.content ?? ""),
      harness: session.harness || state.activeHarness,
      timestamp: String(m.timestamp || ""),
      thinking: m.thinking ? String(m.thinking) : "",
      toolCalls: Array.isArray(m.tools)
        ? m.tools.map((t: any) => ({
            id: t.id ? String(t.id) : undefined,
            name: String(t.name || "tool"),
            input: t.args ? String(t.args) : "",
            output: t.result ? String(t.result) : "",
            status: t.status ? String(t.status) : "done",
          }))
        : [],
    }));
    setState({
      messages: normalized,
      activeRoute: "coding",
    });
    window.dispatchEvent(new CustomEvent("piggy:session-loaded", {
      detail: { session: { ...session, path: sessPath }, messages: loadedMsgs },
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
    setState({ activeHarness: harnessId });
  }

  function setModel(modelId: string) {
    const val = String(modelId || "");
    try { localStorage.setItem("piggy.model", val); } catch {}
    setState({ activeModel: val });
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
        hostEl.textContent = "Plugin render error (" + v.id + "): " + String(err);
      }
    }
    return slotViews.length;
  }

  let activeInspectorId = "";
  let mountedInspectorId = "";
  let activeAdminTab = "plugins";
  let mountedAdminViewId = "";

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
      activeAdminTab = String(detail.tab);
    }
    setState({ activeRoute: "admin" });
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

  function renderAdminRoute(container: HTMLElement) {
    container.innerHTML = "";
    const wrap = document.createElement("div");
    wrap.style.cssText = "max-width:920px;width:100%;margin:28px auto;padding:0 24px 48px;display:flex;flex-direction:column;gap:16px;";

    const head = document.createElement("div");
    head.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;";
    const h1 = document.createElement("h1");
    h1.textContent = "Admin & Settings";
    h1.style.cssText = "margin:0;font-size:20px;font-weight:700;color:var(--text);letter-spacing:-0.01em;";
    head.append(h1);

    const tabsDef: Array<{ id: string; label: string; viewId: string; codingTab?: string }> = [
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

    const tabRow = document.createElement("div");
    tabRow.style.cssText = "display:flex;align-items:center;gap:6px;flex-wrap:wrap;border-bottom:1px solid var(--border);padding-bottom:10px;";
    for (const t of tabsDef) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.textContent = t.label;
      const on = activeAdminTab === t.id;
      btn.style.cssText =
        "padding:6px 12px;border-radius:8px;font-size:12.5px;font-weight:600;cursor:pointer;" +
        "border:1px solid " + (on ? "var(--accent)" : "var(--border)") + ";" +
        "background:" + (on ? "var(--accent-soft)" : "var(--bg-elev)") + ";" +
        "color:" + (on ? "var(--accent)" : "var(--text-muted)") + ";";
      btn.onclick = () => {
        activeAdminTab = t.id;
        if (t.codingTab) {
          (globalThis as any).__piggyCodingTab = t.codingTab;
        }
        scheduleRender();
      };
      tabRow.append(btn);
    }

    const panelCard = document.createElement("div");
    panelCard.style.cssText =
      "background:var(--bg-elev);border:1px solid var(--border);border-radius:12px;overflow:hidden;min-height:360px;display:flex;flex-direction:column;";

    const activeTabDef = tabsDef.find((t) => t.id === activeAdminTab) || tabsDef[0];
    if (activeTabDef.codingTab) {
      (globalThis as any).__piggyCodingTab = activeTabDef.codingTab;
    }
    const insViews = getViews("inspector");
    const chosen = insViews.find((v) => v.id === activeTabDef.viewId) || insViews[0];
    if (chosen) {
      if (mountedAdminViewId) {
        const prevAdminCleanup = renderCleanups.get("admin::" + mountedAdminViewId);
        if (prevAdminCleanup) {
          renderCleanups.delete("admin::" + mountedAdminViewId);
          try { prevAdminCleanup(); } catch (_) {}
        }
        mountedAdminViewId = "";
      }
      const key = "admin::" + chosen.id;
      const oldCleanup = renderCleanups.get(key);
      if (oldCleanup) {
        renderCleanups.delete(key);
        try { oldCleanup(); } catch (_) {}
      }
      const hostEl = document.createElement("div");
      hostEl.className = "pg-slot-view";
      hostEl.style.cssText = "flex:1;min-height:0;display:flex;flex-direction:column;";
      hostEl.dataset.viewId = chosen.id;
      hostEl.dataset.plugin = chosen.pluginName;
      panelCard.appendChild(hostEl);
      try {
        mountedAdminViewId = chosen.id;
        const cleanup = chosen.render(hostEl, { shell, state, slot: "inspector", pluginName: chosen.pluginName });
        if (typeof cleanup === "function") renderCleanups.set(key, cleanup);
      } catch (err) {
        hostEl.textContent = "Plugin render error (" + chosen.id + "): " + String(err);
      }
    } else {
      panelCard.style.padding = "18px";
      panelCard.textContent = "Admin views loading...";
    }

    wrap.append(head, tabRow, panelCard);
    container.appendChild(wrap);
  }

  function renderMainSlots(mainEl: HTMLElement, draftValue: string) {
    mainEl.innerHTML = "";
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
      adminScroll.style.cssText = "flex:1;min-height:0;overflow-y:auto;display:flex;flex-direction:column;";
      renderAdminRoute(adminScroll);
      mainEl.appendChild(adminScroll);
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
  function renderDefaultShell(root: HTMLElement) {
    // Preserve composer draft across re-renders
    const existingInput = root.querySelector<HTMLTextAreaElement>("textarea");
    const draftValue = existingInput ? existingInput.value : "";

    root.innerHTML = "";
    const layoutViews = getViews("layout");
    if (layoutViews.length > 0) {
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
      root.appendChild(outer);
      return;
    }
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
    sendPrompt,
    stopRun,
    selectSession,
    selectFile,
    toggleTheme,
    setRoute,
    setHarness,
    setModel,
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

// Take over Chord's chordFacet registration hook and drain any queued plugin facets.
(globalThis as any).chordFacet = (pluginName: string, digest: string, factory: any) => {
  shell.loadPluginFacet(pluginName, digest, factory);
};

const chordPage = (globalThis as any).chordPage;
if (chordPage && Array.isArray(chordPage.queued)) {
  const queued = chordPage.queued.splice(0);
  for (const item of queued) {
    if (Array.isArray(item) && item.length >= 3) {
      shell.loadPluginFacet(item[0], item[1], item[2]);
    }
  }
}

function boot() {
  const root = document.getElementById("piggy-root") || document.body;
  shell.mount(root);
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
