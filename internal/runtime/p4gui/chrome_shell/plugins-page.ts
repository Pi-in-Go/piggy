// Port of apps/p4/plugins/chrome/plugins-page.tsx
// Owner Plugins page wired to /api/control/plugins and /api/plugins/apply,
// with state ordering, detail sheet, restart confirmation sheet, discovery problems, and last apply view.

import {
  type ApplyRecordInfo,
  type ChipState,
  type ControlPluginsSnapshot,
  type HostFailureInfo,
  type PluginRowInfo,
  type Translator,
  el,
  formatCount,
  makeTranslator,
} from "./types.ts";

export type ComputedPluginState =
  | { kind: "failed"; changedSince: boolean }
  | { kind: "needs_install" }
  | { kind: "changed" }
  | { kind: "loaded" };

const STATE_ORDER: Record<ComputedPluginState["kind"], number> = {
  failed: 0,
  needs_install: 1,
  changed: 2,
  loaded: 3,
};

function pluginIdOf(row: PluginRowInfo): string {
  return row.plugin || row.name || "";
}

function inWords(raw: string): string {
  const seg = raw.split("/").filter(Boolean).pop() ?? raw;
  const words = seg.replaceAll("-", " ");
  return words ? words.charAt(0).toUpperCase() + words.slice(1) : raw;
}

export function computeChipState(snapshot: ControlPluginsSnapshot): ChipState {
  const failures = snapshot.failures ?? [];
  const hasFailure = failures.some((hf) => (hf.failed ?? []).length > 0);
  if (hasFailure) return { kind: "failed" };
  const base = snapshot.marks?.base ?? [];
  if (base.length > 0) return { kind: "restart" };
  const changed = new Set<string>([
    ...(snapshot.marks?.dirty ?? []),
    ...(snapshot.marks?.install ?? []),
  ]);
  if (changed.size > 0) return { kind: "changed", count: changed.size };
  return { kind: "none" };
}

function pluginStateOf(id: string, snapshot: ControlPluginsSnapshot, failingSet: Set<string>): ComputedPluginState {
  const dirty = new Set(snapshot.marks?.dirty ?? []);
  const install = new Set(snapshot.marks?.install ?? []);
  if (failingSet.has(id)) return { kind: "failed", changedSince: dirty.has(id) };
  if (install.has(id)) return { kind: "needs_install" };
  if (dirty.has(id)) return { kind: "changed" };
  return { kind: "loaded" };
}

function stateLabel(state: ComputedPluginState, t: Translator): string {
  if (state.kind === "failed") return state.changedSince ? t("stateFailedChanged") : t("stateFailed");
  if (state.kind === "needs_install") return t("stateInstall");
  if (state.kind === "changed") return t("stateChanged");
  return t("stateRunning");
}

function failureLinesFor(id: string, failures: HostFailureInfo[]): Array<{ host: string; lines: string[] }> {
  const out: Array<{ host: string; lines: string[] }> = [];
  for (const hf of failures) {
    for (const f of hf.failed ?? []) {
      if (f.plugin === id) {
        const hostName = hf.host.kind === "session" ? `session:${hf.host.session ?? ""}` : hf.host.kind;
        out.push({ host: hostName, lines: f.lines ?? [] });
      }
    }
  }
  return out;
}

export interface PluginsPageShellLike {
  apiFetch?: <T = unknown>(path: string, opts?: RequestInit) => Promise<T>;
  applyPlugins?: () => Promise<unknown>;
  reloadServer?: () => Promise<unknown>;
}

export interface PluginsPageOptions {
  shell?: PluginsPageShellLike;
  snapshot?: ControlPluginsSnapshot;
  titled?: "host" | "self";
  sheetHost?: HTMLElement;
  t?: Translator;
  onApply?: () => Promise<void> | void;
  onRestart?: () => Promise<void> | void;
}

export interface PluginsPageHandle {
  element: HTMLElement;
  update(snapshot: ControlPluginsSnapshot): void;
  refresh(): Promise<void>;
}

export function createPluginsSettingRow(opts: {
  chip: ChipState;
  t?: Translator;
  onOpen: () => void;
}): HTMLElement {
  const t = opts.t ?? makeTranslator("en");
  const row = el("button", {
    className: "pg-cs-row",
    attrs: { type: "button", "data-chrome-plugins-row": "" },
  });
  row.appendChild(el("span", { text: t("plugins") }));
  if (opts.chip.kind !== "none") {
    const label =
      opts.chip.kind === "failed"
        ? t("applyFailedShort")
        : opts.chip.kind === "restart"
          ? t("restartShort")
          : formatCount(opts.chip.count ?? 0, "1 change", `${opts.chip.count ?? 0} changes`);
    row.appendChild(el("span", { className: `pg-cs-state-badge pg-cs-state-${opts.chip.kind}`, text: label }));
  }
  row.addEventListener("click", opts.onOpen);
  return row;
}

export function createPluginsPage(opts: PluginsPageOptions = {}): PluginsPageHandle {
  const t = opts.t ?? makeTranslator("en");
  let snapshot: ControlPluginsSnapshot = opts.snapshot ?? { owner: true, plugins: [], marks: {}, failures: [], problems: [] };
  let applying = false;
  let applyError = "";
  let restarting = false;

  const root = el("section", {
    className: "pg-cs-plugins-page",
    attrs: { "data-chrome-plugins": "" },
  });

  function openSheet(title: string, content: HTMLElement, dataAttr?: Record<string, string>) {
    const host = opts.sheetHost ?? (typeof document !== "undefined" ? document.body : null);
    if (!host) return;
    const backdrop = el("div", {
      className: "pg-cs-sheet-backdrop",
      attrs: { role: "dialog", "aria-modal": "true", "aria-label": title, ...(dataAttr ?? {}) },
    });
    const panel = el("div", { className: "pg-cs-sheet-panel" });
    const head = el("div", { className: "pg-cs-sheet-head" });
    head.appendChild(el("h3", { className: "pg-cs-sheet-title", text: title }));
    const closeBtn = el("button", {
      className: "pg-cs-icon-btn",
      text: "✕",
      attrs: { type: "button", "aria-label": t("close"), "data-sheet-close": "" },
    });
    const close = () => backdrop.remove();
    closeBtn.addEventListener("click", close);
    backdrop.addEventListener("click", (ev) => {
      if (ev.target === backdrop) close();
    });
    backdrop.addEventListener("keydown", (ev) => {
      if (ev.key === "Escape") close();
    });
    head.appendChild(closeBtn);
    panel.appendChild(head);
    panel.appendChild(content);
    backdrop.appendChild(panel);
    host.appendChild(backdrop);
  }

  function showPluginSheet(row: PluginRowInfo, state: ComputedPluginState) {
    const id = pluginIdOf(row);
    const body = el("div", { className: "pg-cs-sheet-group", attrs: { "data-chrome-plugin-sheet": id } });
    const meta = el("div", { className: "pg-cs-row-list" });
    const stRow = el("div", { className: "pg-cs-row" });
    stRow.appendChild(el("span", { text: t("pluginState") }));
    stRow.appendChild(el("span", { className: `pg-cs-state-badge pg-cs-state-${state.kind}`, text: stateLabel(state, t) }));
    meta.appendChild(stRow);

    if (row.facets && row.facets.length > 0) {
      const fRow = el("div", { className: "pg-cs-row" });
      fRow.appendChild(el("span", { text: t("pluginRuns") }));
      fRow.appendChild(el("span", { text: row.facets.join(", ") }));
      meta.appendChild(fRow);
    }
    body.appendChild(meta);

    if (row.root) {
      body.appendChild(el("div", { className: "pg-cs-sheet-label", text: t("pluginFolder") }));
      body.appendChild(el("pre", { className: "pg-cs-lines", text: `${row.root}/${id}` }));
    }
    for (const f of failureLinesFor(id, snapshot.failures ?? [])) {
      body.appendChild(el("div", { className: "pg-cs-sheet-label", text: `Fails on ${f.host}` }));
      body.appendChild(el("pre", { className: "pg-cs-lines", text: f.lines.join("\n") }));
    }
    openSheet(inWords(id), body);
  }

  function showLastApplySheet(record: ApplyRecordInfo) {
    const body = el("div", {
      className: "pg-cs-sheet-group",
      attrs: { "data-chrome-plugins-last-apply-sheet": String(record.seq) },
    });
    for (const step of record.steps ?? []) {
      body.appendChild(el("div", { className: "pg-cs-sheet-label", text: step.name }));
      for (const h of step.hosts ?? []) {
        body.appendChild(el("div", { text: `${h.host} · ${h.kind}` }));
        if (h.lines && h.lines.length > 0) {
          body.appendChild(el("pre", { className: "pg-cs-lines", text: h.lines.join("\n") }));
        }
      }
    }
    if (record.stopped) {
      body.appendChild(el("div", { className: "pg-cs-sheet-label", text: `Stopped at ${record.stopped.step}` }));
      body.appendChild(el("pre", { className: "pg-cs-lines", text: record.stopped.lines.join("\n") }));
    }
    if (record.restartNeeded && record.restartNeeded.length > 0) {
      body.appendChild(el("div", { className: "pg-cs-sheet-label", text: t("restartNeeded") }));
      body.appendChild(el("pre", { className: "pg-cs-lines", text: record.restartNeeded.join("\n") }));
    }
    openSheet(`Last apply #${record.seq}`, body);
  }

  function showRestartConfirm() {
    const body = el("div", { className: "pg-cs-sheet-group", attrs: { "data-chrome-plugins-restart-confirm": "" } });
    body.appendChild(el("p", { text: t("restartWhat") }));
    const confirmBtn = el("button", {
      className: "pg-cs-icon-btn pg-cs-btn-primary",
      text: t("restart"),
      attrs: { type: "button", "data-restart-confirm-go": "" },
    });
    confirmBtn.addEventListener("click", async () => {
      restarting = true;
      confirmBtn.closest("[data-restart-confirm-sheet]")?.remove();
      render();
      try {
        if (opts.onRestart) await opts.onRestart();
        else if (opts.shell?.reloadServer) await opts.shell.reloadServer();
      } finally {
        restarting = false;
        render();
      }
    });
    body.appendChild(confirmBtn);
    openSheet(t("restartAsk"), body, { "data-restart-confirm-sheet": "" });
  }

  function render() {
    const nodes: HTMLElement[] = [];
    if (snapshot.owner === false) {
      root.replaceChildren();
      return;
    }
    const failures = snapshot.failures ?? [];
    const failingSet = new Set<string>();
    for (const hf of failures) {
      for (const f of hf.failed ?? []) failingSet.add(f.plugin);
    }
    const listed = (snapshot.plugins ?? [])
      .map((row) => {
        const id = pluginIdOf(row);
        const state = pluginStateOf(id, snapshot, failingSet);
        return { row, id, title: inWords(id), state };
      })
      .sort((a, b) => STATE_ORDER[a.state.kind] - STATE_ORDER[b.state.kind] || a.title.localeCompare(b.title));

    const changes = listed.filter(
      (x) => x.state.kind === "changed" || x.state.kind === "needs_install" || (x.state.kind === "failed" && x.state.changedSince)
    ).length;
    const failedCount = listed.filter((x) => x.state.kind === "failed").length;
    const baseFiles = snapshot.marks?.base ?? [];

    const statusText =
      failedCount > 0
        ? formatCount(failedCount, "1 plugin failed", `${failedCount} plugins failed`)
        : baseFiles.length > 0
          ? `${t("restartNeeded")}: ${baseFiles[0]}${baseFiles.length > 1 ? ` +${baseFiles.length - 1}` : ""}`
          : changes > 0
            ? formatCount(changes, "1 change to apply", `${changes} changes to apply`)
            : t("allRunning");

    if (opts.titled === "host") {
      nodes.push(el("div", { className: "pg-cs-plugins-status", text: statusText, attrs: { "data-chrome-plugins-status": "" } }));
    } else {
      const head = el("div", { className: "pg-cs-plugins-head" });
      const left = el("div");
      left.appendChild(el("h2", { className: "pg-cs-plugins-title", text: t("plugins") }));
      left.appendChild(el("div", { className: "pg-cs-plugins-status", text: statusText, attrs: { "data-chrome-plugins-status": "" } }));
      head.appendChild(left);
      nodes.push(head);
    }

    if (changes > 0) {
      const applyBtn = el("button", {
        className: "pg-cs-icon-btn pg-cs-btn-primary",
        text: applying ? t("applying") : formatCount(changes, "Apply 1 change", `Apply ${changes} changes`),
        attrs: { type: "button", disabled: applying ? true : undefined, "data-chrome-plugins-apply": "" },
      });
      applyBtn.addEventListener("click", async () => {
        applying = true;
        applyError = "";
        render();
        try {
          if (opts.onApply) await opts.onApply();
          else if (opts.shell?.applyPlugins) await opts.shell.applyPlugins();
          else if (opts.shell?.apiFetch) await opts.shell.apiFetch("/api/plugins/apply", { method: "POST" });
          await refresh();
        } catch (err) {
          applyError = err instanceof Error ? err.message : t("applyFailed");
        } finally {
          applying = false;
          render();
        }
      });
      nodes.push(applyBtn);
      if (applyError) nodes.push(el("p", { className: "pg-cs-error-line", text: applyError, attrs: { role: "alert" } }));
    }

    if (baseFiles.length > 0) {
      const restartRow = el("button", {
        className: "pg-cs-row",
        attrs: { type: "button", "data-chrome-plugins-restart": "" },
      });
      restartRow.appendChild(el("span", { text: t("restartNeeded") }));
      restartRow.appendChild(el("span", { text: formatCount(baseFiles.length, "1 file", `${baseFiles.length} files`) }));
      restartRow.addEventListener("click", () => {
        const body = el("div", { className: "pg-cs-sheet-group" });
        body.appendChild(el("p", { text: t("restartFiles") }));
        body.appendChild(el("pre", { className: "pg-cs-lines", text: baseFiles.join("\n") }));
        openSheet(t("restartNeeded"), body);
      });
      const rList = el("div", { className: "pg-cs-row-list" });
      rList.appendChild(restartRow);
      nodes.push(rList);

      if (snapshot.supervised) {
        const restartBtn = el("button", {
          className: "pg-cs-icon-btn",
          text: restarting ? t("restarting") : t("restart"),
          attrs: { type: "button", disabled: restarting ? true : undefined, "data-chrome-plugins-restart-go": "" },
        });
        restartBtn.addEventListener("click", showRestartConfirm);
        nodes.push(restartBtn);
      }
    }

    const listEl = el("div", { className: "pg-cs-row-list", attrs: { "data-chrome-plugins-list": "" } });
    for (const item of listed) {
      const rowBtn = el("button", {
        className: "pg-cs-row",
        attrs: {
          type: "button",
          "data-chrome-plugin": item.id,
          "data-chrome-plugin-state": item.state.kind,
        },
      });
      rowBtn.appendChild(el("span", { text: item.title }));
      if (item.state.kind !== "loaded") {
        rowBtn.appendChild(
          el("span", {
            className: `pg-cs-state-badge pg-cs-state-${item.state.kind}`,
            text: stateLabel(item.state, t),
          })
        );
      }
      rowBtn.addEventListener("click", () => showPluginSheet(item.row, item.state));
      listEl.appendChild(rowBtn);
    }
    nodes.push(listEl);

    const problems = snapshot.problems ?? [];
    if (problems.length > 0) {
      nodes.push(el("div", { className: "pg-cs-sheet-label", text: t("problems") }));
      for (const prob of problems) {
        nodes.push(
          el("pre", {
            className: "pg-cs-lines",
            text: `${prob.path}: ${prob.error}`,
            attrs: { "data-chrome-plugins-problem": prob.path },
          })
        );
      }
    }

    if (snapshot.lastApply) {
      const lastWrap = el("div", { className: "pg-cs-row-list" });
      const lastBtn = el("button", {
        className: "pg-cs-row",
        text: `Last apply #${snapshot.lastApply.seq}`,
        attrs: { type: "button", "data-chrome-plugins-last-apply": String(snapshot.lastApply.seq) },
      });
      lastBtn.addEventListener("click", () => showLastApplySheet(snapshot.lastApply!));
      lastWrap.appendChild(lastBtn);
      nodes.push(lastWrap);
    }

    root.replaceChildren(...nodes);
  }

  async function refresh() {
    if (!opts.shell?.apiFetch) return;
    try {
      const next = await opts.shell.apiFetch<ControlPluginsSnapshot>("/api/control/plugins");
      if (next && typeof next === "object") {
        snapshot = next;
        render();
      }
    } catch {
      // Keep last known snapshot on transient fetch error.
    }
  }

  render();

  return {
    element: root,
    update(next: ControlPluginsSnapshot) {
      snapshot = next;
      render();
    },
    refresh,
  };
}
