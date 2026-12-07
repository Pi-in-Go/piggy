// Client-side UI state for the OpenCode look-alike skin (`@piggy/skin-opencode`).

export type TabLayout = "horizontal" | "vertical" | "inbox";
export type ActiveView = "home" | "draft" | "session" | "settings";
export type SettingsTab =
  | "general"
  | "appearance"
  | "notifications"
  | "shortcuts"
  | "providers"
  | "models"
  | "extensions"
  | "projects"
  | "workspaces"
  | "servers"
  | "experimental"
  | "about";

export type ComposerDock =
  | null
  | {
      kind: "permission";
      id: string;
      tool: string;
      description: string;
      input: Record<string, string>;
      resources?: string[];
    }
  | {
      kind: "question";
      id: string;
      questions: Array<{
        header: string;
        prompt: string;
        multi?: boolean;
        options: Array<{ label: string; description?: string }>;
      }>;
    }
  | {
      kind: "elicitation";
      id: string;
      title: string;
      description?: string;
      fields: Array<{
        name: string;
        label: string;
        type: "string" | "boolean" | "number" | "enum";
        options?: string[];
        required?: boolean;
      }>;
    };

export interface ToastItem {
  id: string;
  title: string;
  detail?: string;
  tone: "info" | "success" | "warning" | "danger";
}

export interface OpenTab {
  id: string;
  kind: "session" | "draft";
  title: string;
  sessionId?: string;
  project?: string;
  pinned?: boolean;
  unread?: boolean;
}

export interface OpenCodeUIState {
  tabLayout: TabLayout;
  sidebarOpen: boolean;
  sidebarWidth: number;
  sidebarPeek: boolean;
  view: ActiveView;
  settingsTab: SettingsTab;
  settingsSearch: string;
  paletteOpen: boolean;
  paletteQuery: string;
  mobileDrawerOpen: boolean;
  selectedProject: string; // "all" or project name
  homeSearch: string;
  homeViewMode: "populated" | "empty"; // auto-derived from sessions unless forced empty
  tabs: OpenTab[];
  closedTabs: OpenTab[];
  activeTabId: string | null;
  // Session workspace panes (default closed, matching upstream)
  sidePanelOpen: boolean;
  sidePanelTab: "review" | "files" | "context" | "details";
  bottomPanelOpen: boolean;
  timelineSearchOpen: boolean;
  timelineSearchQuery: string;
  // Composer state
  composerText: string;
  composerMode: "normal" | "shell";
  composerAgent: "Build" | "Plan" | "Explore" | "Review";
  composerVariant: "Default" | "High" | "Max";
  composerPopover: null | { kind: "mention" | "slash"; query: string };
  composerAttachments: Array<{ id: string; name: string; size?: string }>;
  composerDock: ComposerDock;
  // Preferences (persisted locally)
  keepSidePanelOpen: boolean;
  autoAcceptPermissions: boolean;
  showAgent: boolean;
  followUpBehavior: "steer" | "queue";
  submitQuestionWith: "enter" | "mod-enter";
  wrapLines: boolean;
  reduceMotion: "system" | "on" | "off";
  // Toasts
  toasts: ToastItem[];
  // Mod-key held for 1-9 tab hints
  modHeld: boolean;
}

const STORAGE_KEY = "piggy:skin:opencode:v1";

function loadPersisted(): Partial<OpenCodeUIState> {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw);
    return parsed && typeof parsed === "object" ? parsed : {};
  } catch {
    return {};
  }
}

function savePersisted(s: OpenCodeUIState): void {
  try {
    localStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({
        tabLayout: s.tabLayout,
        sidebarOpen: s.sidebarOpen,
        sidebarWidth: s.sidebarWidth,
        keepSidePanelOpen: s.keepSidePanelOpen,
        autoAcceptPermissions: s.autoAcceptPermissions,
        showAgent: s.showAgent,
        followUpBehavior: s.followUpBehavior,
        submitQuestionWith: s.submitQuestionWith,
        wrapLines: s.wrapLines,
        reduceMotion: s.reduceMotion,
      })
    );
  } catch {
    // ignore storage errors
  }
}

export interface OpenCodeStore {
  get(): OpenCodeUIState;
  set(patch: Partial<OpenCodeUIState> | ((prev: OpenCodeUIState) => Partial<OpenCodeUIState>)): void;
  subscribe(fn: (s: OpenCodeUIState) => void): () => void;
  toast(title: string, tone?: ToastItem["tone"], detail?: string): void;
  dismissToast(id: string): void;
}

export function createOpenCodeStore(): OpenCodeStore {
  const saved = loadPersisted();
  let state: OpenCodeUIState = {
    tabLayout: saved.tabLayout || "horizontal", // Upstream default (packages/app/src/settings/model.tsx:327)
    sidebarOpen: saved.sidebarOpen ?? true,
    sidebarWidth: typeof saved.sidebarWidth === "number" ? saved.sidebarWidth : 240,
    sidebarPeek: false,
    view: "home",
    settingsTab: "general",
    settingsSearch: "",
    paletteOpen: false,
    paletteQuery: "",
    mobileDrawerOpen: false,
    selectedProject: "all",
    homeSearch: "",
    homeViewMode: "populated",
    tabs: [],
    closedTabs: [],
    activeTabId: null,
    sidePanelOpen: false,
    sidePanelTab: "review",
    bottomPanelOpen: false,
    timelineSearchOpen: false,
    timelineSearchQuery: "",
    composerText: "",
    composerMode: "normal",
    composerAgent: "Build",
    composerVariant: "Default",
    composerPopover: null,
    composerAttachments: [],
    composerDock: null,
    keepSidePanelOpen: saved.keepSidePanelOpen ?? false,
    autoAcceptPermissions: saved.autoAcceptPermissions ?? false,
    showAgent: saved.showAgent ?? true,
    followUpBehavior: saved.followUpBehavior || "steer",
    submitQuestionWith: saved.submitQuestionWith || "enter",
    wrapLines: saved.wrapLines ?? true,
    reduceMotion: saved.reduceMotion || "system",
    toasts: [],
    modHeld: false,
  };

  const listeners = new Set<(s: OpenCodeUIState) => void>();

  const emit = () => {
    for (const fn of listeners) {
      try {
        fn(state);
      } catch {
        // isolate subscriber errors
      }
    }
  };

  const set: OpenCodeStore["set"] = (patch) => {
    const delta = typeof patch === "function" ? patch(state) : patch;
    state = { ...state, ...delta };
    savePersisted(state);
    emit();
  };

  const toast: OpenCodeStore["toast"] = (title, tone = "info", detail) => {
    const id = `t_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`;
    state = { ...state, toasts: [...state.toasts.slice(-3), { id, title, detail, tone }] };
    emit();
    setTimeout(() => {
      state = { ...state, toasts: state.toasts.filter((t) => t.id !== id) };
      emit();
    }, 3600);
  };

  const dismissToast: OpenCodeStore["dismissToast"] = (id) => {
    state = { ...state, toasts: state.toasts.filter((t) => t.id !== id) };
    emit();
  };

  return {
    get: () => state,
    set,
    subscribe: (fn) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    },
    toast,
    dismissToast,
  };
}
