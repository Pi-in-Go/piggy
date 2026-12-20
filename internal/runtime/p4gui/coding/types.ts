// Shared types and English UI messages for the @piggy/gui-coding web plugin.
// Pure TypeScript, zero framework dependencies, strict CSP compliant.

export type WorkspaceId = string;
export type ThingId = string;
export type SessionId = string;

export type CodingRoute =
  | { readonly kind: "main" }
  | { readonly kind: "settings" }
  | { readonly kind: "start"; readonly place: WorkspaceId }
  | { readonly kind: "plugins" }
  | { readonly kind: "side"; readonly part: string }
  | { readonly kind: "thing"; readonly thing: ThingId };

export type SessionMarkKind = "idle" | "working" | "unread" | "failed";

export interface WorkspacePresence {
  readonly kind: "present" | "inert";
  readonly touchedAt?: string;
  readonly mark?: SessionMarkKind;
  readonly unread?: boolean;
  readonly working?: boolean;
  readonly failed?: boolean;
}

export interface WorkspaceRailRow {
  readonly kind: "workspace";
  readonly workspace: WorkspaceId;
  readonly parent: WorkspaceId | null;
  readonly workspaceKind: "pi" | "project" | "session" | "workspace" | string;
  readonly name: string;
  readonly cwd?: string;
  readonly archived?: boolean;
  readonly pinned?: boolean;
  readonly durableId?: string;
  readonly sessionPath?: string;
  readonly harness?: string;
  readonly presence: WorkspacePresence;
  readonly opensIn?: { readonly id: string; readonly title: string };
}

export interface ThingRailRow {
  readonly kind: "thing";
  readonly thing: ThingId;
  readonly workspace: WorkspaceId;
  readonly thingKind: string;
  readonly name: string;
  readonly from: WorkspaceId | null;
  readonly hidden?: boolean;
  readonly fixed?: boolean;
  readonly description?: string;
}

export type RailRow = WorkspaceRailRow | ThingRailRow;

export interface ThingGroup {
  readonly key: string;
  readonly title: string;
  readonly icon: IconName;
  readonly rows: readonly ThingRailRow[];
}

export type LevelThings =
  | { readonly kind: "loading" }
  | { readonly kind: "failed"; readonly error: string }
  | {
      readonly kind: "ready";
      readonly here: readonly ThingGroup[];
      readonly above: readonly ThingGroup[];
      readonly aboveCount: number;
      readonly hidden: readonly ThingRailRow[];
    };

export interface RailLevel {
  readonly workspace: WorkspaceId;
  readonly kind: string;
  readonly name: string;
  readonly present: boolean;
  readonly sessions: readonly WorkspaceRailRow[];
  readonly older: readonly WorkspaceRailRow[];
  readonly places: readonly WorkspaceRailRow[];
  readonly things?: LevelThings;
}

export interface ArchivedItemRow {
  readonly workspace: WorkspaceId;
  readonly parent: WorkspaceId;
  readonly parentName: string;
  readonly name: string;
  readonly workspaceKind: string;
  readonly archivedAt?: string;
}

export type MenuIconName =
  | "new"
  | "settings"
  | "rename"
  | "link"
  | "share"
  | "move"
  | "archive"
  | "remove"
  | "hide"
  | "show"
  | "open";

export type RailDialog =
  | { readonly kind: "new"; readonly workspace: WorkspaceId; readonly name: string }
  | {
      readonly kind: "rename";
      readonly row: RailRow;
      readonly name: string;
      readonly rename: (nextName: string) => Promise<void>;
    }
  | {
      readonly kind: "archive";
      readonly row: WorkspaceRailRow;
      readonly archive: () => Promise<void>;
    }
  | {
      readonly kind: "remove";
      readonly row: RailRow;
      readonly remove: () => Promise<void>;
    }
  | {
      readonly kind: "share";
      readonly workspace: WorkspaceId;
      readonly thing?: ThingId;
      readonly name: string;
    }
  | {
      readonly kind: "move-workspace";
      readonly workspace: WorkspaceId;
      readonly parent: WorkspaceId | null;
      readonly workspaceKind: string;
      readonly name: string;
    }
  | {
      readonly kind: "move-thing";
      readonly thing: ThingId;
      readonly from: WorkspaceId;
      readonly name: string;
    };

export type RailMenuItem =
  | {
      readonly id: string;
      readonly kind: "action";
      readonly title: string;
      readonly icon: MenuIconName;
      readonly danger?: boolean;
      readonly run: () => Promise<void>;
    }
  | {
      readonly id: string;
      readonly kind: "dialog";
      readonly title: string;
      readonly icon: MenuIconName;
      readonly danger?: boolean;
      readonly dialog: RailDialog;
    };

export interface RailSectionSpec {
  readonly id: string;
  readonly title?: string;
  readonly order: number;
}

export interface PlaceOption {
  readonly workspace: WorkspaceId;
  readonly kind: string;
  readonly name: string;
  readonly path: string;
  readonly text: string;
}

export interface PresentPerson {
  readonly person: string;
  readonly name: string;
}

export interface SessionThingItem {
  readonly thing: ThingId;
  readonly workspace: WorkspaceId;
  readonly thingKind: string;
  readonly name: string;
  readonly description?: string;
  readonly fixed?: boolean;
  readonly hidden?: boolean;
}

export interface PaneNode {
  readonly kind: "leaf" | "split";
  readonly pane?: string;
  readonly dir?: "row" | "column";
  readonly children?: readonly PaneNode[];
}

export interface SessionPane {
  readonly pane: string;
  readonly title: string;
  readonly icon?: IconName;
  readonly closable: boolean;
  readonly unseen?: boolean;
  readonly render: () => HTMLElement;
}

export interface CodingFocusTarget {
  readonly kind: "workspace" | "thing" | "person" | "group";
  readonly id: string;
  readonly workspace?: WorkspaceId;
  readonly name: string;
  readonly targetKind?: string;
  readonly gear: "toggle" | "only" | "none";
}

export interface CodingLayoutPayload {
  readonly codingPlugin?: string;
  readonly layoutPlugin?: string;
  readonly codingApp?: string;
  readonly projectKind?: string;
  readonly mainRoute?: string;
  readonly panes?: readonly string[];
  readonly groupCount?: number;
  readonly minShare?: number;
  readonly thinkingLevel?: readonly string[];
}

export type IconName =
  | "add"
  | "more"
  | "expand"
  | "collapse"
  | "folder"
  | "chat"
  | "code"
  | "settings"
  | "archive"
  | "unarchive"
  | "delete"
  | "edit"
  | "link"
  | "share"
  | "move"
  | "hide"
  | "show"
  | "check"
  | "close"
  | "back"
  | "menu"
  | "people"
  | "person"
  | "search"
  | "send"
  | "thing"
  | "files"
  | "diff"
  | "terminal"
  | "mcp"
  | "skills"
  | "open"
  | "arrowDown"
  | "sidebar";

export interface CodingShellLike {
  getState(): any;
  setState?(patch: any): void;
  subscribe?(fn: (state: any) => void): () => void;
  apiFetch?<T = any>(path: string, opts?: RequestInit): Promise<T>;
  t?(key: string, ...args: any[]): string;
  pluginAssetUrl?(pluginName: string, assetPath: string): string;
  listProjects?(): Promise<Array<{ path: string; name: string; lastUsed?: string }>>;
  selectProject?(path: string): Promise<string>;
  removeProject?(path: string): Promise<void>;
  selectSession?(session: any): Promise<void>;
  selectDurableConversation?(conv: any): Promise<void>;
  createDurableConversation?(opts?: { title?: string; model?: string; cwd?: string }): Promise<any>;
  renameSession?(id: string, title: string): Promise<any>;
  archiveSession?(id: string, archived?: boolean): Promise<any>;
  pinSession?(id: string, pinned?: boolean): Promise<any>;
  deleteSession?(id: string): Promise<void>;
  sendPrompt?(
    prompt: string,
    opts?: {
      harness?: string;
      cwd?: string;
      sessionPath?: string;
      model?: string;
      thinkingLevel?: string;
      durableConversationId?: string;
    }
  ): Promise<void>;
  setRoute?(route: string): void;
  setModel?(modelId: string): void;
  setThinkingLevel?(level: string): Promise<void>;
  listRemoteInvites?(workspace?: string): Promise<any[]>;
  createRemoteInvite?(opts?: { workspace?: string; role?: "member" | "guest"; uses?: "one" | "several" }): Promise<any>;
  cancelRemoteInvite?(id: string): Promise<void>;
}

export interface RailModel {
  readonly root: WorkspaceId;
  readonly rootName: string;
  readonly selected: string | null;
  readonly showThings: boolean;
  readonly sections: readonly RailSectionSpec[];
  readonly archive: readonly ArchivedItemRow[];
  readonly archiveOpen: boolean;
  level(workspace: WorkspaceId): RailLevel | undefined;
  expanded(workspace: WorkspaceId): boolean;
  folds(row: RailRow): boolean;
  offersAny(workspace: WorkspaceId): boolean;
  newIn(row: WorkspaceRailRow): boolean;
  toggle(workspace: WorkspaceId, open: boolean): void;
  setShowThings(next: boolean): void;
  setArchiveOpen(open: boolean): void;
  menu(row: RailRow): { readonly kind: "ready"; readonly items: readonly RailMenuItem[] } | { readonly kind: "loading" };
  openRow(row: RailRow): void;
  restoreArchived(item: ArchivedItemRow): Promise<void>;
  deleteArchived(item: ArchivedItemRow): Promise<void>;
  createIn(workspace: WorkspaceId, kind: "session" | "project", name: string): Promise<void>;
  moveWorkspace(workspace: WorkspaceId, targetParent: WorkspaceId): Promise<void>;
}

export const MSG = {
  plugin: "Coding",
  app: "Coding",
  project: "Project",
  whatToDo: "What do you want to do?",
  whereTitle: "Where the session is made",
  findPlace: "Find a place",
  sessionName: "Session",
  cantStartHere: "A session can't be started here.",
  chooseModelFirst: "Choose a model first.",
  notAvailable: "Not available",
  new: "New",
  rail: "Projects and sessions",
  openRail: "Projects and sessions",
  collapseRail: "Collapse sidebar",
  expandRail: "Expand sidebar",
  railMenu: "More for the rail",
  showThings: "Show things",
  hideThings: "Hide things",
  archive: "Archive",
  nothingArchived: "Nothing archived.",
  moreArchived: "More",
  settings: "Settings",
  settingsOf: (name: string) => `Settings of ${name}`,
  older: (count: number) => `${count} older`,
  restore: (name: string) => `Restore ${name}`,
  archivedIn: (place: string) => `in ${place}`,
  deleteArchived: (name: string) => `Delete ${name}`,
  hiddenCount: (count: number) => `${count} disabled`,
  fromAboveCount: (count: number) => `${count} inherited`,
  loadingThings: "Loading…",
  thingsFailed: "The things here couldn't be loaded.",
  opensIn: (app: string) => `Opens in ${app}`,
  expand: (name: string) => `Show what is in ${name}`,
  collapse: (name: string) => `Hide what is in ${name}`,
  actions: (name: string) => `Actions for ${name}`,
  newInPlace: (name: string) => `New in ${name}`,
  open: "Open",
  newIn: (name: string) => `New in ${name}…`,
  rename: "Rename",
  copyLink: "Copy link",
  openSettings: "Open settings",
  hide: "Disable here",
  show: "Enable here",
  share: "Share…",
  move: "Move…",
  archiveAction: "Archive",
  remove: "Delete…",
  removeHere: "Delete",
  cancel: "Cancel",
  close: "Close",
  back: "Back",
  save: "Save",
  removeTitle: (name: string) => `Delete “${name}”?`,
  removeWorkspace:
    "It goes with everything in it: the places and sessions below, and every thing living there, including ones you can't see. This can't be undone.",
  removeThing: "It goes for everyone, everywhere it shows. This can't be undone.",
  archiveTitle: (name: string) => `Archive “${name}”?`,
  archiveBody: "It moves to Archive below the root and can be restored later.",
  chat: "Chat",
  loading: "Loading…",
  views: "Views",
  closeView: (view: string) => `Close ${view}`,
  unseen: "New",
  sessionThings: (count: number) => `Things · ${count}`,
  sessionThingsTitle: "This session's things",
  hereNamed: (names: string, count: number) => (count === 1 ? `${names} is here` : `${names} are here`),
  hereMore: (count: number) => `${count} more`,
  hereShare: "Share",
  opensWith: "Opens with",
  inheritThings: "Inherit things",
  startPromptPlaceholder: "Ask to write code, explore files, or run commands…",
  send: "Start",
  plugins: "Plugins",
  name: "Name",
  folder: "Folder",
  moveTarget: "Move to",
  createInvite: "Create invite link",
  noInvites: "No active invites.",
  you: "You",
};
