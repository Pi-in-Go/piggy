// Ports of apps/p4/plugins/files/file-mention-web.tsx,
// apps/p4/plugins/mentions/party-web.tsx, and apps/p4/plugins/mentions/web.tsx.

import { filesMessages, mentionsMessages } from "./messages.ts";
import {
  btn,
  el,
  type FileSubject,
  isPathQuery,
  type MentionItem,
  type MentionOpenTarget,
  type MentionTypeSpec,
  type MentionWhere,
  type PartySubject,
  type PeopleRow,
  rankLabel,
  replaceAll,
} from "./types.ts";

export const AGENT_HANDLE = "pi";
const MENTION_LIMIT = 20;

export interface MentionRegistry {
  register<S>(spec: MentionTypeSpec<S>): () => void;
  get(name: string): MentionTypeSpec | undefined;
  all(): readonly MentionTypeSpec[];
}

export function createMentionRegistry(): MentionRegistry {
  const byName = new Map<string, MentionTypeSpec>();
  return {
    register(spec) {
      if (!byName.has(spec.name)) byName.set(spec.name, spec);
      return () => {
        if (byName.get(spec.name) === spec) byName.delete(spec.name);
      };
    },
    get(name) {
      return byName.get(name);
    },
    all() {
      return [...byName.values()];
    },
  };
}

// ---------------------------------------------------------------------------
// `@` Trigger extractor (supports up to `spaces` single spaces, upstream default: 2)
// ---------------------------------------------------------------------------

export interface AtTriggerMatch {
  readonly query: string;
  readonly start: number;
  readonly end: number;
}

export function extractAtTrigger(text: string, cursor: number, maxSpaces = 2): AtTriggerMatch | null {
  const clamped = Math.max(0, Math.min(cursor, text.length));
  const before = text.slice(0, clamped);
  const at = before.lastIndexOf("@");
  if (at < 0) return null;
  if (at > 0 && !/[\s([{"']/.test(before[at - 1])) return null;
  const raw = before.slice(at + 1);
  if (raw.includes("\n") || raw.includes("\t")) return null;
  if (raw.includes("  ")) return null;
  const spaces = (raw.match(/ /g) || []).length;
  if (spaces > maxSpaces) return null;
  return { query: raw, start: at, end: clamped };
}

// ---------------------------------------------------------------------------
// File mention type (`file-mention-web.tsx`)
// ---------------------------------------------------------------------------

export const FILE_MENTION_SPEC: MentionTypeSpec<FileSubject> = {
  name: "file",
  title: filesMessages.title,
  describe: () => filesMessages.fileMention,
  scope(subject, label) {
    if (!label.endsWith("/")) return undefined;
    return { machine: subject.machine, folder: subject.path };
  },
  open(subject, label): MentionOpenTarget {
    return {
      kind: "side",
      pane: label.endsWith("/") ? "files-pane" : "file-pane",
      path: subject.path,
      machine: subject.machine,
    };
  },
};

export function matchFileMentions(
  query: string,
  paths: readonly string[],
  machine = "local",
): readonly MentionItem<FileSubject>[] {
  const dotted = query.startsWith(".") || query.includes("/.");
  const items: MentionItem<FileSubject>[] = [];
  for (const rawPath of paths) {
    const isDir = rawPath.endsWith("/");
    const clean = isDir ? rawPath.slice(0, -1) : rawPath;
    const score = rankLabel(query, rawPath);
    if (score <= 0) continue;
    const isDot = clean.startsWith(".") || clean.includes("/.");
    const adjusted = isDot && !dotted ? score - 5 : score;
    items.push({
      key: `file:${machine}:${clean}`,
      type: "file",
      label: rawPath,
      typed: clean,
      hint: isPathQuery(query) ? filesMessages.mentionFolder : filesMessages.fileMention,
      subject: { machine, path: clean },
      iconKind: isDir ? "folder" : "file",
      score: adjusted,
    });
  }
  return items.sort((a, b) => b.score - a.score).slice(0, MENTION_LIMIT);
}

// ---------------------------------------------------------------------------
// Party mention type (`party-web.tsx`)
// ---------------------------------------------------------------------------

export const PARTY_MENTION_SPEC: MentionTypeSpec<PartySubject> = {
  name: "party",
  title: mentionsMessages.peopleAndAgents,
  describe: (subject) =>
    subject.kind === "person" ? mentionsMessages.partyPerson : mentionsMessages.partyAgent,
  open(subject, _label, where): MentionOpenTarget | undefined {
    if (subject.kind === "person" && subject.person) {
      return {
        kind: "target",
        target: { kind: "person", workspace: where.workspace, person: subject.person },
      };
    }
    return undefined;
  },
};

export function matchPartyMentions(
  query: string,
  rows: readonly PeopleRow[],
  where: MentionWhere,
  base = true,
): readonly MentionItem<PartySubject>[] {
  if (!base) return [];
  const items: MentionItem<PartySubject>[] = [];
  const hasAgent = rows.some((r) => r.party.kind === "agent" && (!where.session || r.party.session === where.session));
  if (hasAgent && where.session) {
    const score = rankLabel(query, AGENT_HANDLE);
    if (score > 0) {
      items.push({
        key: "party:agent",
        type: "party",
        label: AGENT_HANDLE,
        hint: mentionsMessages.partyAgent,
        subject: { kind: "agent", session: where.session },
        iconKind: "agent",
        score: score + 0.5,
      });
    }
  }
  for (const row of rows) {
    if (row.party.kind !== "person" || !row.party.person || !row.name) continue;
    const score = rankLabel(query, row.name);
    if (score > 0) {
      items.push({
        key: `party:person:${row.party.person}`,
        type: "party",
        label: row.name,
        hint: mentionsMessages.partyPerson,
        subject: { kind: "person", person: row.party.person },
        iconKind: "person",
        score,
      });
    }
  }
  return items.sort((a, b) => b.score - a.score).slice(0, MENTION_LIMIT);
}

// ---------------------------------------------------------------------------
// Chip & interactive mentions completion panel (CSP-strict DOM)
// ---------------------------------------------------------------------------

export function renderMentionChip(
  type: "party" | "file" | "skill",
  label: string,
  subject: PartySubject | FileSubject | { readonly name: string },
  onOpen?: () => void,
): HTMLElement {
  const tooltip =
    type === "party"
      ? (subject as PartySubject).kind === "agent"
        ? mentionsMessages.mentionedAgent(label)
        : mentionsMessages.mentionedPerson(label)
      : type === "file"
        ? `${label} · ${filesMessages.fileMention}`
        : `${label} · skill`;

  const chip = onOpen
    ? btn(`@${label}`, "pfp-mention-chip", onOpen)
    : el("span", "pfp-mention-chip", `@${label}`);
  chip.setAttribute("data-chip-kind", "mention");
  chip.setAttribute("data-mention-type", type);
  chip.setAttribute("title", tooltip);
  chip.setAttribute("aria-label", tooltip);
  return chip;
}

export interface MentionsPanelOptions {
  readonly query?: string;
  readonly items?: readonly MentionItem[];
  readonly onLoad?: (query: string) => Promise<readonly MentionItem[]>;
  readonly onExpand?: (text: string) => Promise<{ readonly text: string; readonly tokens?: readonly any[] }>;
  readonly onInsert?: (item: MentionItem) => void;
}

export function renderMentionsPanel(container: HTMLElement, opts: MentionsPanelOptions): () => void {
  let query = opts.query ?? "";
  let items: readonly MentionItem[] = opts.items ?? [];
  let expandedText = "";
  let disposed = false;

  const root = el("section", "pfp-mentions-panel");
  root.setAttribute("data-mentions-panel", "");

  const input = el("input", "pfp-input");
  input.type = "text";
  input.value = query;
  input.setAttribute("placeholder", "Type @query to search people, files, skills…");
  input.setAttribute("data-mentions-query", "");

  const list = el("div", "pfp-choice-list");
  list.setAttribute("data-mentions-list", "");

  const chips = el("div", "pfp-chip-row");
  chips.setAttribute("data-mentions-chips", "");

  const expandOut = el("pre", "pfp-pre");
  expandOut.setAttribute("data-mentions-expanded", "");
  expandOut.hidden = true;

  const expandBtn = btn("Expand mentions", "pfp-btn pfp-btn-secondary", () => {
    if (!opts.onExpand) return;
    opts.onExpand(input.value).then(
      (res) => {
        if (disposed) return;
        expandedText = res.text || "";
        expandOut.textContent = expandedText;
        expandOut.hidden = !expandedText;
      },
      () => {},
    );
  });
  expandBtn.setAttribute("data-mentions-expand-btn", "");

  const paintList = () => {
    const nodes: Node[] = [];
    if (items.length === 0) {
      nodes.push(el("p", "pfp-faded", "No matching mentions."));
    } else {
      for (const item of items) {
        const icon =
          item.iconKind === "agent"
            ? "◆"
            : item.iconKind === "person"
              ? "●"
              : item.iconKind === "folder"
                ? "▸"
                : item.iconKind === "skill"
                  ? "★"
                  : "·";
        const row = btn(`${icon} @${item.label}${item.hint ? ` — ${item.hint}` : ""}`, "pfp-choice-row", () => {
          chips.append(
            renderMentionChip(
              item.type === "party" || item.type === "skill" ? item.type : "file",
              item.label,
              item.subject as any,
            ),
          );
          opts.onInsert?.(item);
        });
        row.setAttribute("data-mention-item", item.key);
        row.setAttribute("data-mention-type", item.type);
        nodes.push(row);
      }
    }
    replaceAll(list, ...nodes);
  };

  const refresh = () => {
    if (!opts.onLoad) {
      paintList();
      return;
    }
    opts.onLoad(query).then(
      (next) => {
        if (disposed) return;
        items = next;
        paintList();
      },
      () => {},
    );
  };

  input.addEventListener("input", () => {
    const match = extractAtTrigger(input.value, input.value.length);
    query = match ? match.query : input.value.trim();
    refresh();
  });

  const bar = el("div", "pfp-row-bar");
  bar.append(input, expandBtn);
  root.append(bar, list, chips, expandOut);
  replaceAll(container, root);
  paintList();

  return () => {
    disposed = true;
  };
}
