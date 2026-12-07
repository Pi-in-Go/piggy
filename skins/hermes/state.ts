// Persistent skin UI state (layout, sidebar, statusbar, composer queue,
// approvals, overlays, palettes, context menus, settings, workspace panes).

export type LayoutPreset = "default" | "focus" | "basic" | "terminal" | "quad";
export type RightPaneTab = "files" | "review" | "preview";
export type SettingsTab =
  | "model"
  | "chat"
  | "appearance"
  | "workspace"
  | "safety"
  | "browser"
  | "memory"
  | "voice"
  | "providers"
  | "gateway"
  | "web-access"
  | "keybinds"
  | "keys-vault"
  | "notifications"
  | "sessions-backup"
  | "plugins"
  | "about";

export type OverlayKind =
  | null
  | "settings"
  | "command-center"
  | "palette"
  | "switcher"
  | "model-picker"
  | "session-picker";

export interface QueuedPrompt {
  id: string;
  text: string;
  createdAt: number;
}

export interface PendingApproval {
  id: string;
  kind: "command" | "folder" | "site";
  title: string;
  command: string;
  detail?: string;
}

export interface ComposerAttachment {
  id: string;
  kind: "file" | "url" | "text" | "image";
  label: string;
  value: string;
}

export interface ContextMenuItem {
  id: string;
  label: string;
  shortcut?: string;
  danger?: boolean;
  checked?: boolean;
  separator?: boolean;
  onSelect?: () => void;
}

export interface HermesSkinState {
  // Layout & shell chrome
  leftOpen: boolean;
  rightOpen: boolean;
  rightTab: RightPaneTab;
  terminalOpen: boolean;
  statusbarVisible: boolean;
  panesFlipped: boolean;
  layoutPreset: LayoutPreset;
  layoutEditMode: boolean;
  simpleMode: boolean;
  leftWidth: number;
  rightWidth: number;
  terminalHeight: number;
  hiddenStatusbarIds: string[];
  sidebarTab: "sessions" | "bots";
  sidebarSearch: string;
  sidebarGrouping: "flat" | "date" | "project";
  sidebarSort: "recent" | "title";
  pinnedIds: string[];
  collapsedSections: Record<string, boolean>;
  activeProjectFilter: string | null;

  // Theme & appearance
  presetId: string;
  reasoningEffort: "off" | "low" | "medium" | "high" | "xhigh";
  approvalMode: "manual" | "smart" | "off";
  showReasoning: boolean;
  showToolActivity: boolean;
  hideCodeDiffs: boolean;

  // Chat & composer state
  draft: string;
  attachments: ComposerAttachment[];
  promptHistory: string[];
  historyIndex: number;
  queue: QueuedPrompt[];
  statusStackExpanded: boolean;
  pendingApprovals: PendingApproval[];
  findBarOpen: boolean;
  findQuery: string;
  expandedTools: Record<string, boolean>;
  expandedGroups: Record<string, boolean>;
  expandedThinking: Record<string, boolean>;
  previewUrl: string;
  terminalLines: string[];

  // Overlays & menus
  overlay: OverlayKind;
  settingsTab: SettingsTab;
  settingsSearch: string;
  paletteQuery: string;
  palettePage: "root" | "theme" | "mode";
  paletteIndex: number;
  switcherIndex: number;
  contextMenu: { x: number; y: number; items: ContextMenuItem[] } | null;
  toast: { id: number; message: string; tone: "info" | "warn" | "error" } | null;
}

const STORAGE_KEY = "piggy.skin.hermes.v1";

function loadPersisted(): Partial<HermesSkinState> {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return {};
    return JSON.parse(raw);
  } catch {
    return {};
  }
}

export function createHermesStore() {
  const saved = loadPersisted();
  let state: HermesSkinState = {
    leftOpen: saved.leftOpen ?? true,
    rightOpen: saved.rightOpen ?? false,
    rightTab: saved.rightTab ?? "files",
    terminalOpen: saved.terminalOpen ?? false,
    statusbarVisible: saved.statusbarVisible ?? true,
    panesFlipped: saved.panesFlipped ?? false,
    layoutPreset: saved.layoutPreset ?? "default",
    layoutEditMode: false,
    simpleMode: saved.simpleMode ?? false,
    leftWidth: saved.leftWidth ?? 260,
    rightWidth: saved.rightWidth ?? 237,
    terminalHeight: saved.terminalHeight ?? 180,
    hiddenStatusbarIds: saved.hiddenStatusbarIds ?? [],
    sidebarTab: saved.sidebarTab ?? "sessions",
    sidebarSearch: "",
    sidebarGrouping: saved.sidebarGrouping ?? "flat",
    sidebarSort: saved.sidebarSort ?? "recent",
    pinnedIds: saved.pinnedIds ?? [],
    collapsedSections: saved.collapsedSections ?? {},
    activeProjectFilter: null,

    presetId: saved.presetId ?? "nous",
    reasoningEffort: saved.reasoningEffort ?? "medium",
    approvalMode: saved.approvalMode ?? "smart",
    showReasoning: saved.showReasoning ?? true,
    showToolActivity: saved.showToolActivity ?? true,
    hideCodeDiffs: saved.hideCodeDiffs ?? false,

    draft: "",
    attachments: [],
    promptHistory: saved.promptHistory ?? [],
    historyIndex: -1,
    queue: [],
    statusStackExpanded: false,
    pendingApprovals: [],
    findBarOpen: false,
    findQuery: "",
    expandedTools: {},
    expandedGroups: {},
    expandedThinking: {},
    previewUrl: "",
    terminalLines: [
      "$ pig --status",
      "PiG workspace terminal (read-only mirror; interactive PTY requires shell API)",
    ],

    overlay: null,
    settingsTab: "model",
    settingsSearch: "",
    paletteQuery: "",
    palettePage: "root",
    paletteIndex: 0,
    switcherIndex: 0,
    contextMenu: null,
    toast: null,
  };

  const listeners = new Set<() => void>();

  function persist() {
    try {
      const toSave = {
        leftOpen: state.leftOpen,
        rightOpen: state.rightOpen,
        rightTab: state.rightTab,
        terminalOpen: state.terminalOpen,
        statusbarVisible: state.statusbarVisible,
        panesFlipped: state.panesFlipped,
        layoutPreset: state.layoutPreset,
        simpleMode: state.simpleMode,
        leftWidth: state.leftWidth,
        rightWidth: state.rightWidth,
        terminalHeight: state.terminalHeight,
        hiddenStatusbarIds: state.hiddenStatusbarIds,
        sidebarGrouping: state.sidebarGrouping,
        sidebarSort: state.sidebarSort,
        pinnedIds: state.pinnedIds,
        collapsedSections: state.collapsedSections,
        presetId: state.presetId,
        reasoningEffort: state.reasoningEffort,
        approvalMode: state.approvalMode,
        showReasoning: state.showReasoning,
        showToolActivity: state.showToolActivity,
        hideCodeDiffs: state.hideCodeDiffs,
        promptHistory: state.promptHistory.slice(-40),
      };
      localStorage.setItem(STORAGE_KEY, JSON.stringify(toSave));
    } catch {
      // ignore storage quota errors
    }
  }

  function get(): HermesSkinState {
    return state;
  }

  function set(patch: Partial<HermesSkinState> | ((prev: HermesSkinState) => Partial<HermesSkinState>)) {
    const next = typeof patch === "function" ? patch(state) : patch;
    state = { ...state, ...next };
    persist();
    for (const fn of listeners) fn();
  }

  function subscribe(fn: () => void): () => void {
    listeners.add(fn);
    return () => listeners.delete(fn);
  }

  function notify(message: string, tone: "info" | "warn" | "error" = "info") {
    const id = Date.now();
    set({ toast: { id, message, tone } });
    setTimeout(() => {
      if (state.toast?.id === id) {
        set({ toast: null });
      }
    }, 3200);
  }

  function applyPreset(preset: LayoutPreset) {
    if (preset === "default") {
      set({
        layoutPreset: "default",
        leftOpen: true,
        rightOpen: false,
        terminalOpen: false,
        simpleMode: false,
        leftWidth: 260,
        rightWidth: 237,
      });
    } else if (preset === "focus") {
      set({
        layoutPreset: "focus",
        leftOpen: true,
        rightOpen: false,
        terminalOpen: false,
      });
    } else if (preset === "basic") {
      set({
        layoutPreset: "basic",
        leftOpen: true,
        rightOpen: false,
        terminalOpen: false,
        simpleMode: true,
      });
    } else if (preset === "terminal") {
      set({
        layoutPreset: "terminal",
        leftOpen: true,
        rightOpen: false,
        terminalOpen: true,
      });
    } else if (preset === "quad") {
      set({
        layoutPreset: "quad",
        leftOpen: true,
        rightOpen: true,
        terminalOpen: true,
      });
    }
  }

  return { get, set, subscribe, notify, applyPreset };
}

export interface HermesStore {
  get(): HermesSkinState;
  set(patch: Partial<HermesSkinState> | ((prev: HermesSkinState) => Partial<HermesSkinState>)): void;
  subscribe(fn: () => void): () => void;
  notify(message: string, tone?: "info" | "warn" | "error"): void;
  applyPreset(preset: LayoutPreset): void;
}
