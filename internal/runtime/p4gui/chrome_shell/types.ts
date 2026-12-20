// Shared types, strict-CSP DOM helpers, safe URL validation, and i18n catalog for @piggy/gui-chrome-shell.

export const PLUGIN_PKG = "@piggy/gui-chrome-shell";
export const STYLES_ID = "pg-gui-chrome-shell-styles";
export const TEXT_SIZE_KEY = "p4.chrome.text-size";
export const THEME_KEY = "piggy.theme";
export const PANE_SPLITS_KEY = "piggy.layout.pane-splits";

export type ChromeVariant = "default" | "compact";

export type ChipKind = "none" | "changed" | "restart" | "failed";

export interface ChipState {
  kind: ChipKind;
  count?: number;
}

export interface ConnectionStatus {
  kind: "connected" | "connecting" | "offline";
}

export interface SwitcherEntry {
  id: string;
  title: string;
  path: string;
  iconText?: string;
}

export type PageShown =
  | { kind: "home"; path?: string }
  | { kind: "app"; app: string; title: string; iconText?: string; path?: string }
  | {
      kind: "target";
      name: string;
      kindLabel?: string;
      iconText?: string;
      path: string;
      face: "none" | "settings";
      choices: Array<"view" | "settings">;
      editableTitle?: boolean;
    }
  | { kind: "me" }
  | { kind: "unknown" }
  | { kind: "loading" };

export interface OwnBarContext {
  chip: ChipState;
  connection?: ConnectionStatus;
}

export interface ChromeStateResponse {
  plugin?: string;
  homePlugin?: string;
  homeApp?: string;
  homePath?: string;
  chipState?: { Kind?: string; Count?: number; kind?: string; count?: number };
  switcherCount?: number;
  switcherEntries?: Array<{
    App?: { App?: string; Title?: { Key?: string; Namespace?: string } };
    Path?: string;
    app?: { app?: string; title?: string };
    path?: string;
  }>;
}

export interface MeIdentity {
  kind: "person" | "anonymous";
  name: string;
  owner?: boolean;
}

export type LocaleChoice = "system" | "en" | "de";
export type ThemeChoice = "system" | "light" | "dark";

export interface PluginRowInfo {
  plugin: string;
  name?: string;
  root?: string;
  facets?: string[];
  state?: "loaded" | "changed" | "needs_install" | "failed";
  changedSince?: boolean;
  error?: string;
}

export interface HostFailureInfo {
  host: { kind: "server" | "web" | "session"; session?: string };
  failed: Array<{ plugin: string; lines: string[] }>;
}

export interface ApplyStepHost {
  host: string;
  kind: "reloaded" | "stopped" | "failed";
  lines?: string[];
  failed?: Array<{ plugin: string; lines: string[] }>;
}

export interface ApplyRecordInfo {
  seq: number;
  steps?: Array<{ name: string; hosts: ApplyStepHost[] }>;
  stopped?: { step: string; lines: string[] } | null;
  restartNeeded?: string[];
  comparison?: { kind: "ok" | "not_compared"; failed?: Array<{ base: string; error: string }> };
}

export interface ControlPluginsSnapshot {
  owner?: boolean;
  supervised?: boolean;
  plugins?: PluginRowInfo[];
  marks?: { dirty?: string[]; install?: string[]; base?: string[] };
  failures?: HostFailureInfo[];
  problems?: Array<{ path: string; error: string }>;
  lastApply?: ApplyRecordInfo | null;
}

export const DEFAULT_EN_MESSAGES: Record<string, string> = {
  plugin: "Page frame",
  home: "Home",
  apps: "Apps",
  more: "More",
  view: "View",
  settings: "Settings",
  thisTab: "This tab",
  applyFailed: "Apply failed",
  restartNeeded: "Restart needed",
  restartShort: "Restart",
  plugins: "Plugins",
  allRunning: "All plugins running",
  applying: "Applying…",
  restartFiles: "Base files changed since the server started; a restart applies them:",
  restart: "Restart",
  restarting: "Restarting…",
  restartAsk: "Restart the server?",
  restartWhat:
    "It stops and starts again at once with the changed files. Running sessions pause and go on; open pages reload.",
  problems: "Plugins not loaded",
  notCompared: "Not every base was compared",
  stateFailed: "failed",
  stateFailedChanged: "failed · changed since",
  stateChanged: "changed",
  stateInstall: "to install",
  stateRunning: "running",
  pluginState: "State",
  pluginFolder: "Folder",
  pluginRuns: "Runs on",
  hostServer: "the server",
  hostPage: "the page",
  hostSession: "a session",
  hostReloaded: "reloaded",
  hostStopped: "stopped",
  hostFailed: "failed",
  applyFailedShort: "Failed",
  connected: "Connected",
  connecting: "Connecting…",
  offline: "Offline",
  account: "Account",
  me: "Your page",
  signOut: "Sign out",
  signOutFailed: "Signing out didn't work. Check the connection and try again.",
  signOutRefused: "This sign-in can't be ended here: another sign-in provider made it.",
  menu: "Menu",
  close: "Close",
  cancel: "Cancel",
  nothingToShow: "Nothing to show here yet.",
  notFound: "There is nothing at this address.",
  stopped: "This view stopped with an error.",
  details: "Details",
  preferences: "Preferences",
  theme: "Theme",
  system: "System",
  light: "Light",
  dark: "Dark",
  language: "Language",
  browserLanguage: "Browser language",
  textSize: "Text size",
  textSizeReset: "Reset text size",
  zoomIn: "Zoom in",
  zoomOut: "Zoom out",
  resize: "Resize panes",
  closeTab: "Close tab",
  tabs: "Tabs",
  place: "Place",
  private: "Private",
  privateHint: "Only you and invited people can see this place.",
  recommended: "Recommended",
  signedOut: "Signed out",
  signInHere: "Open a sign-in link to use Piggy here.",
  ownerLink: "On the computer Piggy runs on, the piggy command prints the owner's sign-in link.",
  tooOld: "This browser is too old for Piggy",
  updateBrowser: "Open Piggy in a current Chrome, Safari or Firefox, or update this browser.",
  holdError: "A background hold stopped with an error.",
};

export const FALLBACK_DE_MESSAGES: Record<string, string> = {
  plugin: "Seitenrahmen",
  home: "Start",
  apps: "Apps",
  view: "Ansicht",
  settings: "Einstellungen",
  thisTab: "Dieser Tab",
  applyFailed: "Übernehmen fehlgeschlagen",
  restartNeeded: "Neustart erforderlich",
  restartShort: "Neustart",
  plugins: "Plugins",
  allRunning: "Alle Plugins laufen",
  applying: "Wird angewendet…",
  restart: "Neu starten",
  restarting: "Startet neu…",
  problems: "Nicht geladene Plugins",
  stateFailed: "fehlgeschlagen",
  stateChanged: "geändert",
  stateInstall: "zu installieren",
  stateRunning: "läuft",
  connected: "Verbunden",
  connecting: "Verbinde…",
  offline: "Offline",
  account: "Konto",
  me: "Deine Seite",
  signOut: "Abmelden",
  menu: "Menü",
  close: "Schließen",
  cancel: "Abbrechen",
  preferences: "Einstellungen",
  theme: "Farbschema",
  system: "System",
  light: "Hell",
  dark: "Dunkel",
  language: "Sprache",
  browserLanguage: "Browsersprache",
  textSize: "Textgröße",
  textSizeReset: "Textgröße zurücksetzen",
  resize: "Bereiche anpassen",
  place: "Ort",
  private: "Privat",
  signedOut: "Abgemeldet",
  signInHere: "Öffne einen Anmeldelink, um Piggy hier zu nutzen.",
  ownerLink: "Auf dem Computer, auf dem Piggy läuft, gibt der Befehl piggy den Anmeldelink aus.",
};

export type Translator = (key: string, fallback?: string) => string;

export function makeTranslator(locale: string, overrides?: Record<string, string>): Translator {
  const norm = String(locale || "en").toLowerCase();
  const base = norm.startsWith("de") ? { ...DEFAULT_EN_MESSAGES, ...FALLBACK_DE_MESSAGES } : DEFAULT_EN_MESSAGES;
  return (key: string, fallback?: string) => {
    if (overrides && typeof overrides[key] === "string" && overrides[key]) return overrides[key];
    if (typeof base[key] === "string") return base[key];
    return fallback ?? key;
  };
}

export function isSafeHref(raw: string): boolean {
  const s = String(raw || "").trim();
  if (!s) return false;
  if (s.startsWith("/") || s.startsWith("?") || s.startsWith("#")) return !s.startsWith("//");
  try {
    const u = new URL(s, "https://piggy.local");
    return u.protocol === "http:" || u.protocol === "https:";
  } catch {
    return false;
  }
}

export function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  opts?: {
    className?: string;
    text?: string;
    attrs?: Record<string, string | number | boolean | undefined>;
    dataset?: Record<string, string | undefined>;
  }
): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (opts?.className) node.className = opts.className;
  if (opts?.text !== undefined) node.textContent = opts.text;
  if (opts?.attrs) {
    for (const [k, v] of Object.entries(opts.attrs)) {
      if (v === undefined || v === false) continue;
      if (v === true) node.setAttribute(k, "");
      else node.setAttribute(k, String(v));
    }
  }
  if (opts?.dataset) {
    for (const [k, v] of Object.entries(opts.dataset)) {
      if (v !== undefined) node.dataset[k] = v;
    }
  }
  return node;
}

export function ensureChromeShellStyles(assetUrl: string): HTMLLinkElement | null {
  if (typeof document === "undefined" || !document.head) return null;
  const byId = typeof document.getElementById === "function" ? document.getElementById(STYLES_ID) : null;
  const existing = byId || document.querySelector(`link[data-pg-plugin="${PLUGIN_PKG}"]`);
  if (existing) return existing as HTMLLinkElement;
  if (!isSafeHref(assetUrl)) return null;
  const link = document.createElement("link");
  link.id = STYLES_ID;
  link.rel = "stylesheet";
  link.setAttribute("rel", "stylesheet");
  link.href = assetUrl;
  link.setAttribute("href", assetUrl);
  link.setAttribute("data-pg-plugin", PLUGIN_PKG);
  document.head.appendChild(link);
  return link;
}

export function formatCount(count: number, one: string, many: string): string {
  return count === 1 ? one : many.replace("{n}", String(count));
}

export function safeStorageGet(key: string): string | null {
  try {
    return typeof localStorage !== "undefined" ? localStorage.getItem(key) : null;
  } catch {
    return null;
  }
}

export function safeStorageSet(key: string, value: string): void {
  try {
    if (typeof localStorage !== "undefined") localStorage.setItem(key, value);
  } catch {
    // Storage denied or unavailable.
  }
}

export function safeStorageRemove(key: string): void {
  try {
    if (typeof localStorage !== "undefined") localStorage.removeItem(key);
  } catch {
    // Storage denied or unavailable.
  }
}
