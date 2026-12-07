// Reactive UI state for the DSH web look-alike skin (`@piggy/skin-dsh`).

export type MainPanelId = "conversation" | "plugins" | "schedules";
export type ConversationViewTab = "chat" | "trajectory";
export type RightTabKind = "files" | "preview" | "changes" | "guide" | "terminal";
export type SettingsSectionId = "general" | "models" | "plugins" | "presets" | "remote" | "shortcuts";
export type PermissionPreset = "workspace-write" | "read-only" | "full-access";
export type BusyEnterMode = "queue" | "steer";
export type WorkDetailsMode = "detailed" | "compact";

export interface RightTab {
  id: string;
  kind: RightTabKind;
  title: string;
  filePath?: string;
}

export interface ScheduleTaskItem {
  id: string;
  title: string;
  prompt: string;
  frequency: string;
  timezone: string;
  status: "active" | "paused";
  lastRun: string;
  nextRun: string;
}

export interface DshUIState {
  // Shell layout geometry
  sidebarWidth: number;
  sidebarCollapsed: boolean;
  sidebarDrawerOpen: boolean;
  rightbarOpen: boolean;
  rightbarWidthPct: number;
  rightbarFullscreen: boolean;
  chatUserWidth: number | null;

  // Navigation
  activeMainPanel: MainPanelId;
  activeViewTab: ConversationViewTab;
  sessionPanelOpen: boolean;
  forceBlankHero: boolean;

  // Sidebar workspace & sessions
  searchOpen: boolean;
  searchQuery: string;
  collapsedWorkspaces: Record<string, boolean>;
  pinnedSessions: Record<string, boolean>;
  archivedSessions: Record<string, boolean>;
  unreadSessions: Record<string, boolean>;
  sessionTitleOverrides: Record<string, string>;
  footerMoreOpen: boolean;
  sidebarMoreOpen: boolean;
  workspacePickerOpen: boolean;
  contextMenuSessionId: string | null;

  // Composer & conversation controls
  drafts: Record<string, string>;
  promptHistory: string[];
  historyIndex: number;
  permissionPreset: PermissionPreset;
  planMode: boolean;
  agentPreset: string;
  busyEnterMode: BusyEnterMode;
  triggerMode: null | "/" | "@";
  triggerQuery: string;
  queuedMessages: string[];
  contextPopoverOpen: boolean;
  expandedTurns: Record<string, boolean>;
  expandedTools: Record<string, boolean>;
  feedbackByMsg: Record<string, "like" | "dislike">;

  // Trajectory view
  trajectorySearch: string;
  trajectoryShowDuration: boolean;
  trajectoryShowTurns: boolean;
  trajectoryShowCalls: boolean;
  trajectoryShowSubcalls: boolean;
  trajectoryExpandedRows: Record<string, boolean>;

  // Right sidebar tabs
  rightTabs: RightTab[];
  activeRightTabId: string;

  // Overlays & settings
  settingsOpen: boolean;
  settingsSection: SettingsSectionId;
  shortcutsOpen: boolean;
  developerTools: boolean;
  contentFontSize: number;
  workDetails: WorkDetailsMode;
  collapseTiming: "on-completion" | "manual";
  actionCardsEnabled: boolean;
  language: string;
  toastMessage: string | null;

  // Schedules (local demo/UI state until Piggy exposes schedule API)
  schedules: ScheduleTaskItem[];
}

type Listener = (s: DshUIState) => void;

const STORAGE_KEY = "piggy.skin.dsh.v1";

function loadPersisted(): Partial<DshUIState> {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return {};
    return JSON.parse(raw);
  } catch {
    return {};
  }
}

export class DshStore {
  private state: DshUIState;
  private listeners = new Set<Listener>();
  private toastTimer: number | null = null;

  constructor() {
    const saved = loadPersisted();
    this.state = {
      sidebarWidth: typeof saved.sidebarWidth === "number" ? saved.sidebarWidth : 280,
      sidebarCollapsed: Boolean(saved.sidebarCollapsed),
      sidebarDrawerOpen: false,
      rightbarOpen: false,
      rightbarWidthPct: typeof saved.rightbarWidthPct === "number" ? saved.rightbarWidthPct : 45,
      rightbarFullscreen: false,
      chatUserWidth: null,

      activeMainPanel: "conversation",
      activeViewTab: "chat",
      sessionPanelOpen: true,
      forceBlankHero: false,

      searchOpen: false,
      searchQuery: "",
      collapsedWorkspaces: {},
      pinnedSessions: saved.pinnedSessions ?? {},
      archivedSessions: saved.archivedSessions ?? {},
      unreadSessions: {},
      sessionTitleOverrides: saved.sessionTitleOverrides ?? {},
      footerMoreOpen: false,
      sidebarMoreOpen: false,
      workspacePickerOpen: false,
      contextMenuSessionId: null,

      drafts: {},
      promptHistory: [],
      historyIndex: -1,
      permissionPreset: (saved.permissionPreset as PermissionPreset) ?? "workspace-write",
      planMode: false,
      agentPreset: "Standard mode",
      busyEnterMode: (saved.busyEnterMode as BusyEnterMode) ?? "queue",
      triggerMode: null,
      triggerQuery: "",
      queuedMessages: [],
      contextPopoverOpen: false,
      expandedTurns: {},
      expandedTools: {},
      feedbackByMsg: {},

      trajectorySearch: "",
      trajectoryShowDuration: true,
      trajectoryShowTurns: true,
      trajectoryShowCalls: true,
      trajectoryShowSubcalls: true,
      trajectoryExpandedRows: {},

      rightTabs: [{ id: "tab-files", kind: "files", title: "Files" }],
      activeRightTabId: "tab-files",

      settingsOpen: false,
      settingsSection: "general",
      shortcutsOpen: false,
      developerTools: saved.developerTools !== undefined ? Boolean(saved.developerTools) : true,
      contentFontSize: typeof saved.contentFontSize === "number" ? saved.contentFontSize : 14,
      workDetails: (saved.workDetails as WorkDetailsMode) ?? "detailed",
      collapseTiming: "on-completion",
      actionCardsEnabled: true,
      language: "en",
      toastMessage: null,

      schedules: [
        {
          id: "sched-nightly-review",
          title: "Daily workspace health check",
          prompt: "Review git diff and summarize open issues.",
          frequency: "Daily at 09:00",
          timezone: "UTC",
          status: "active",
          lastRun: "Never",
          nextRun: "Tomorrow 09:00",
        },
      ],
    };
  }

  get(): DshUIState {
    return this.state;
  }

  set(patch: Partial<DshUIState> | ((prev: DshUIState) => Partial<DshUIState>)): void {
    const nextPatch = typeof patch === "function" ? patch(this.state) : patch;
    this.state = { ...this.state, ...nextPatch };
    this.persist();
    for (const fn of this.listeners) fn(this.state);
  }

  subscribe(fn: Listener): () => void {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }

  showToast(message: string): void {
    if (this.toastTimer !== null) {
      window.clearTimeout(this.toastTimer);
    }
    this.set({ toastMessage: message });
    this.toastTimer = window.setTimeout(() => {
      this.toastTimer = null;
      this.set({ toastMessage: null });
    }, 2600);
  }

  openRightTab(kind: RightTabKind, title: string, filePath?: string): void {
    const existing = this.state.rightTabs.find(
      (t) => t.kind === kind && (filePath ? t.filePath === filePath : true)
    );
    if (existing) {
      this.set({ rightbarOpen: true, activeRightTabId: existing.id });
      return;
    }
    const id = `tab-${kind}-${Date.now().toString(36)}`;
    this.set({
      rightbarOpen: true,
      rightTabs: [...this.state.rightTabs, { id, kind, title, filePath }],
      activeRightTabId: id,
    });
  }

  closeRightTab(id: string): void {
    const remaining = this.state.rightTabs.filter((t) => t.id !== id);
    if (remaining.length === 0) {
      this.set({ rightTabs: [{ id: "tab-guide", kind: "guide", title: "New Tab" }], activeRightTabId: "tab-guide", rightbarOpen: false });
      return;
    }
    const nextActive = this.state.activeRightTabId === id ? remaining[remaining.length - 1].id : this.state.activeRightTabId;
    this.set({ rightTabs: remaining, activeRightTabId: nextActive });
  }

  private persist(): void {
    try {
      const subset = {
        sidebarWidth: this.state.sidebarWidth,
        sidebarCollapsed: this.state.sidebarCollapsed,
        rightbarWidthPct: this.state.rightbarWidthPct,
        developerTools: this.state.developerTools,
        contentFontSize: this.state.contentFontSize,
        permissionPreset: this.state.permissionPreset,
        busyEnterMode: this.state.busyEnterMode,
        workDetails: this.state.workDetails,
        pinnedSessions: this.state.pinnedSessions,
        archivedSessions: this.state.archivedSessions,
        sessionTitleOverrides: this.state.sessionTitleOverrides,
      };
      localStorage.setItem(STORAGE_KEY, JSON.stringify(subset));
    } catch {
      // ignore storage quota errors
    }
  }
}
