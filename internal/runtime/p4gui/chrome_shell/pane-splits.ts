// Port of apps/p4/plugins/layout/pane-splits.tsx
// Interactive split pane tree with drag + keyboard arrow resizing, tab switching, close, and localStorage persistence.
// Uses discrete data-split-pct CSS rules (10..90 in 5% steps) so zero inline styles are ever emitted.

import { PANE_SPLITS_KEY, type Translator, el, makeTranslator, safeStorageGet, safeStorageSet } from "./types.ts";

export type PaneId = string;

export interface PaneSpec {
  pane: PaneId;
  title: string;
  render(): HTMLElement;
  closable?: boolean;
}

export interface PaneGroup {
  kind: "group";
  paneGroup: string;
  tabs: PaneId[];
  active: PaneId | null;
}

export interface PaneSplit {
  kind: "split";
  direction: "row" | "column";
  children: PaneNode[];
  sizes: number[];
}

export type PaneNode = PaneGroup | PaneSplit;

export const MIN_SHARE = 0.1;
export const MAX_SHARE = 0.9;
export const KEY_STEP = 0.05;

export function quantizePct(share: number): string {
  const clamped = Math.min(MAX_SHARE, Math.max(MIN_SHARE, share));
  const rounded = Math.round((clamped * 100) / 5) * 5;
  return String(Math.min(90, Math.max(10, rounded)));
}

export function resizeSplit(node: PaneNode, path: readonly number[], index: number, delta: number): PaneNode {
  if (node.kind === "group") return node;
  if (path.length === 0) {
    if (index < 0 || index >= node.sizes.length - 1) return node;
    const left = node.sizes[index]!;
    const right = node.sizes[index + 1]!;
    const pairSum = left + right;
    const nextLeft = Math.min(Math.max(left + delta, MIN_SHARE), Math.max(MIN_SHARE, pairSum - MIN_SHARE));
    const nextRight = pairSum - nextLeft;
    const nextSizes = [...node.sizes];
    nextSizes[index] = Number(nextLeft.toFixed(4));
    nextSizes[index + 1] = Number(nextRight.toFixed(4));
    return { ...node, sizes: nextSizes };
  }
  const [head, ...rest] = path;
  if (head === undefined || head < 0 || head >= node.children.length) return node;
  const nextChildren = node.children.map((child, i) => (i === head ? resizeSplit(child, rest, index, delta) : child));
  return { ...node, children: nextChildren };
}

export function activatePane(node: PaneNode, pane: PaneId): PaneNode {
  if (node.kind === "group") {
    return node.tabs.includes(pane) ? { ...node, active: pane } : node;
  }
  return { ...node, children: node.children.map((child) => activatePane(child, pane)) };
}

export function closePane(node: PaneNode, pane: PaneId): PaneNode | null {
  if (node.kind === "group") {
    if (!node.tabs.includes(pane)) return node;
    const tabs = node.tabs.filter((id) => id !== pane);
    if (tabs.length === 0) return null;
    const active = node.active === pane ? tabs[tabs.length - 1]! : node.active;
    return { ...node, tabs, active };
  }
  const kept: PaneNode[] = [];
  const keptSizes: number[] = [];
  node.children.forEach((child, i) => {
    const next = closePane(child, pane);
    if (next) {
      kept.push(next);
      keptSizes.push(node.sizes[i] ?? 1);
    }
  });
  if (kept.length === 0) return null;
  if (kept.length === 1) return kept[0]!;
  const total = keptSizes.reduce((a, b) => a + b, 0) || 1;
  return { ...node, children: kept, sizes: keptSizes.map((s) => s / total) };
}

export function loadStoredPaneTree(storageKey = PANE_SPLITS_KEY): PaneNode | null {
  const raw = safeStorageGet(storageKey);
  if (!raw) return null;
  try {
    const parsed = JSON.parse(raw);
    if (parsed && (parsed.kind === "group" || parsed.kind === "split")) return parsed as PaneNode;
  } catch {
    // Corrupt stored tree ignored.
  }
  return null;
}

export interface PaneSplitsOptions {
  tree: PaneNode;
  panes: PaneSpec[];
  focused?: PaneId;
  persistKey?: string;
  t?: Translator;
  onChange?: (nextTree: PaneNode) => void;
  onFocus?: (pane: PaneId) => void;
  onClose?: (pane: PaneId) => void;
}

export interface PaneSplitsHandle {
  element: HTMLElement;
  getTree(): PaneNode;
  setTree(tree: PaneNode): void;
  resize(path: readonly number[], index: number, delta: number): void;
}

export function createPaneSplits(opts: PaneSplitsOptions): PaneSplitsHandle {
  const t = opts.t ?? makeTranslator("en");
  const paneMap = new Map(opts.panes.map((p) => [p.pane, p]));
  let tree: PaneNode = opts.tree;
  let focused: PaneId | undefined = opts.focused;

  const root = el("div", {
    className: "pg-cs-splits-root",
    attrs: { "data-pane-splits": "" },
  });

  function commitTree(next: PaneNode) {
    tree = next;
    if (opts.persistKey) {
      safeStorageSet(opts.persistKey, JSON.stringify(tree));
    }
    opts.onChange?.(tree);
    render();
  }

  function buildDivider(split: PaneSplit, path: number[], index: number): HTMLElement {
    const row = split.direction === "row";
    const pct = Math.round((split.sizes[index] ?? 0.5) * 100);
    const divider = el("div", {
      className: "pg-cs-divider",
      attrs: {
        role: "separator",
        tabindex: 0,
        "aria-label": t("resize"),
        "aria-orientation": row ? "vertical" : "horizontal",
        "aria-valuemin": 10,
        "aria-valuemax": 90,
        "aria-valuenow": pct,
        "data-direction": split.direction,
        "data-pane-divider": [...path, index].join("."),
      },
    });

    divider.addEventListener("keydown", (ev) => {
      const ke = ev as KeyboardEvent;
      let step = 0;
      if (ke.key === "ArrowLeft" || ke.key === "ArrowUp") step = -1;
      else if (ke.key === "ArrowRight" || ke.key === "ArrowDown") step = 1;
      if (step === 0) return;
      ke.preventDefault();
      commitTree(resizeSplit(tree, path, index, step * KEY_STEP));
    });

    divider.addEventListener("pointerdown", (ev) => {
      const pe = ev as PointerEvent;
      if (pe.button !== 0) return;
      const parent = divider.parentElement;
      if (!parent || typeof parent.getBoundingClientRect !== "function") return;
      const rect = parent.getBoundingClientRect();
      const size = row ? rect.width : rect.height;
      if (size <= 0) return;
      const startPos = row ? pe.clientX : pe.clientY;
      const baseTree = tree;

      const onMove = (moveEv: Event) => {
        const me = moveEv as PointerEvent;
        const delta = ((row ? me.clientX : me.clientY) - startPos) / size;
        commitTree(resizeSplit(baseTree, path, index, delta));
      };
      const onUp = () => {
        if (typeof window !== "undefined") {
          window.removeEventListener("pointermove", onMove);
          window.removeEventListener("pointerup", onUp);
        }
      };
      if (typeof window !== "undefined") {
        window.addEventListener("pointermove", onMove);
        window.addEventListener("pointerup", onUp);
      }
    });

    return divider;
  }

  function buildGroup(group: PaneGroup): HTMLElement {
    const section = el("section", {
      className: "pg-cs-group",
      attrs: {
        "data-pane-group": group.paneGroup,
        "data-focused": focused && group.tabs.includes(focused) ? "" : undefined,
      },
    });
    const tabBar = el("div", {
      className: "pg-cs-tabs",
      attrs: { role: "tablist", "aria-label": t("tabs") },
    });
    for (const id of group.tabs) {
      const spec = paneMap.get(id);
      const isSelected = group.active === id;
      const tab = el("button", {
        className: "pg-cs-tab",
        attrs: {
          type: "button",
          role: "tab",
          "aria-selected": isSelected ? "true" : "false",
          "data-pane-tab": id,
        },
      });
      tab.appendChild(el("span", { text: spec?.title ?? id }));
      tab.addEventListener("click", () => {
        focused = id;
        opts.onFocus?.(id);
        commitTree(activatePane(tree, id));
      });
      if (spec?.closable !== false && group.tabs.length > 0) {
        const closeBtn = el("span", {
          className: "pg-cs-tab-close",
          text: "×",
          attrs: { role: "button", "aria-label": `${t("closeTab")}: ${spec?.title ?? id}`, "data-pane-close": id },
        });
        closeBtn.addEventListener("click", (ev) => {
          ev.stopPropagation();
          const next = closePane(tree, id);
          if (next) commitTree(next);
          opts.onClose?.(id);
        });
        tab.appendChild(closeBtn);
      }
      tabBar.appendChild(tab);
    }

    const body = el("div", {
      className: "pg-cs-pane-body",
      attrs: { "data-pane-body": "", "data-pane": group.active ?? undefined },
    });
    const activeSpec = group.active ? paneMap.get(group.active) : undefined;
    if (activeSpec) {
      body.appendChild(activeSpec.render());
    }

    section.appendChild(tabBar);
    section.appendChild(body);
    return section;
  }

  function buildNode(node: PaneNode, path: number[]): HTMLElement {
    if (node.kind === "group") return buildGroup(node);
    const wrap = el("div", {
      className: "pg-cs-split",
      attrs: { "data-direction": node.direction },
    });
    node.children.forEach((child, index) => {
      if (index > 0) wrap.appendChild(buildDivider(node, path, index - 1));
      const pct = quantizePct(node.sizes[index] ?? 0.5);
      const cell = el("div", {
        className: "pg-cs-cell",
        attrs: {
          "data-share": (node.sizes[index] ?? 0.5).toFixed(3),
          "data-split-pct": pct,
        },
      });
      cell.appendChild(buildNode(child, [...path, index]));
      wrap.appendChild(cell);
    });
    return wrap;
  }

  function render() {
    root.replaceChildren(buildNode(tree, []));
  }

  render();

  return {
    element: root,
    getTree: () => tree,
    setTree(next: PaneNode) {
      tree = next;
      render();
    },
    resize(path: readonly number[], index: number, delta: number) {
      commitTree(resizeSplit(tree, path, index, delta));
    },
  };
}
