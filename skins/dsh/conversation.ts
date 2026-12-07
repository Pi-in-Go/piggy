// Conversation center panel:
//   - 76px header aligned with right sidebar tab strip (breadcrumbs, preset badge, Chat/Trajectory tabs, utilities)
//   - EmptyHero blank state (PiG brand mark, "Into the Unknown" + Preview pill, Workspace chip, Preset selector, centered composer)
//   - Populated ChatView transcript (user bubbles, TurnProcess disclosure, reasoning blocks, typed tool cards, markdown + code blocks, turn tail actions)
//   - TrajectoryView developer tab (toolbar, duration/turns/calls/subcalls toggles, timeline waterfall, expandable event ledger)
//   - Composer card (28px panel radius, soft hairline elevation, + commands, Permission preset, Plan toggle, Model picker, Send/Stop, stats pills, / and @ triggers)

import { escapeHtml, type ChatMessage, type PiggyShell, type ShellState } from "@piggy/app/v1/web";
import { svgIcon } from "./icons";
import type { DshStore, PermissionPreset } from "./state";

function basenameOf(path: string): string {
  const clean = (path || "").replace(/[\\/]+$/, "");
  if (!clean) return "Workspace";
  const parts = clean.split(/[\\/]/);
  return parts[parts.length - 1] || clean;
}

function formatClock(iso?: string): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false });
}

function maskSecrets(text: string): string {
  return text.replace(/\b(sk-[a-zA-Z0-9]{10,}|ghp_[a-zA-Z0-9]{16,})\b/g, (m) => `${m.slice(0, 5)}••••••`);
}

function renderMarkdownLite(md: string): string {
  const parts: string[] = [];
  const fenceRe = /```([a-zA-Z0-9_-]*)\n([\s\S]*?)```/g;
  let lastIdx = 0;
  let match: RegExpExecArray | null;

  const formatInline = (chunk: string): string => {
    const escaped = escapeHtml(chunk);
    return escaped
      .replace(/`([^`]+)`/g, `<code class="dsh-inline-code">$1</code>`)
      .replace(/\*\*([^*]+)\*\*/g, `<strong>$1</strong>`)
      .replace(/\n\n+/g, `</p><p>`)
      .replace(/\n/g, `<br>`);
  };

  while ((match = fenceRe.exec(md)) !== null) {
    const before = md.slice(lastIdx, match.index).trim();
    if (before) parts.push(`<p>${formatInline(before)}</p>`);
    const lang = match[1] || "text";
    const code = match[2].replace(/\n$/, "");
    parts.push(
      `<div class="dsh-code-block" data-dsh-rounded>` +
        `<div class="dsh-code-header"><span>${escapeHtml(lang)}</span>` +
        `<button type="button" class="dsh-tail-btn" data-copy-code="${escapeHtml(code)}" aria-label="Copy code">${svgIcon("copy", 14)}</button>` +
        `</div>` +
        `<pre class="dsh-code-pre"><code>${escapeHtml(code)}</code></pre>` +
      `</div>`
    );
    lastIdx = match.index + match[0].length;
  }

  const tail = md.slice(lastIdx).trim();
  if (tail) parts.push(`<p>${formatInline(tail)}</p>`);
  return parts.join("") || `<p></p>`;
}

function renderToolCard(
  tool: NonNullable<ChatMessage["toolCalls"]>[number],
  key: string,
  store: DshStore
): HTMLElement {
  const ui = store.get();
  const expanded = Boolean(ui.expandedTools[key]);
  const name = (tool.name || "tool").toLowerCase();
  const isErr = tool.status === "err" || tool.status === "error";

  const card = document.createElement("div");
  card.className = "dsh-tool-card";
  card.dataset.toolName = name;

  let iconName: "terminal" | "file" | "files-diff" | "search" | "globe" | "checklist" | "plugins" = "plugins";
  let label = tool.name || "Tool";
  if (name === "bash" || name === "shell" || name === "exec") {
    iconName = "terminal";
    label = "bash";
  } else if (name === "read" || name === "read_file") {
    iconName = "file";
    label = "read";
  } else if (name === "edit" || name === "write" || name === "apply_patch") {
    iconName = "files-diff";
    label = name;
  } else if (name === "grep" || name === "glob") {
    iconName = "search";
    label = name;
  } else if (name === "web_search" || name === "web_fetch") {
    iconName = "globe";
    label = name;
  } else if (name === "todo_write") {
    iconName = "checklist";
    label = "Update to-do list";
  }

  const head = document.createElement("div");
  head.className = "dsh-tool-card-head";
  const summary = (tool.input || "").slice(0, 72);
  head.innerHTML =
    `<span class="dsh-tool-card-head-left">` +
      `${svgIcon(iconName, 14)}` +
      `<strong style="font-weight:500;color:var(--dsw-alias-label-primary)">${escapeHtml(label)}</strong>` +
      `<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${escapeHtml(summary)}</span>` +
    `</span>` +
    `<span style="display:inline-flex;align-items:center;gap:6px">` +
      `<span class="dsh-exit-badge" data-err="${isErr ? "true" : "false"}">${isErr ? "err" : tool.status === "running" ? "running" : "ok"}</span>` +
      `${svgIcon(expanded ? "chevron-up" : "chevron-down", 13)}` +
    `</span>`;
  head.onclick = () => {
    store.set({ expandedTools: { ...ui.expandedTools, [key]: !expanded } });
  };
  card.appendChild(head);

  if (expanded) {
    const body = document.createElement("div");
    body.className = "dsh-tool-card-body";
    if (name === "edit" || name === "apply_patch") {
      const diffLines = (tool.output || tool.input || "").split("\n");
      body.innerHTML = diffLines
        .map((line) => {
          if (line.startsWith("+")) return `<span class="dsh-diff-add">${escapeHtml(line)}</span>`;
          if (line.startsWith("-")) return `<span class="dsh-diff-del">${escapeHtml(line)}</span>`;
          return `<span>${escapeHtml(line)}</span>`;
        })
        .join("\n");
    } else {
      const inputPart = tool.input ? `$ ${tool.input}\n` : "";
      const outPart = tool.output || "(no output)";
      body.textContent = `${inputPart}${outPart}`;
    }
    card.appendChild(body);
  }

  return card;
}

function renderComposer(
  shell: PiggyShell,
  shellState: ShellState,
  store: DshStore,
  isHero: boolean
): HTMLElement {
  const ui = store.get();
  const wrap = document.createElement("div");
  wrap.className = "dsh-composer-wrap";

  const hasWorkspace = Boolean(shellState.cwd);
  const draftKey = shellState.activeSessionId || shellState.activeDurableId || "__blank__";
  const draftVal = ui.drafts[draftKey] || "";

  const card = document.createElement("div");
  card.className = "dsh-composer-card";
  card.setAttribute("data-dsh-rounded", "");
  if (!hasWorkspace && isHero) {
    card.dataset.noWorkspace = "true";
    card.onclick = () => {
      const cwd = window.prompt("Choose workspace directory:", "/workspace/demo-app");
      if (cwd && cwd.trim()) shell.setState({ cwd: cwd.trim() });
    };
  }

  // Trigger menu (/ commands or @ files/sessions)
  if (ui.triggerMode) {
    const pop = document.createElement("div");
    pop.className = "dsh-trigger-popover";
    pop.setAttribute("role", "listbox");
    const items =
      ui.triggerMode === "/"
        ? [
            { label: "/plan", detail: "Toggle plan mode", run: () => store.set({ planMode: !ui.planMode, triggerMode: null }) },
            { label: "/model", detail: "Open model settings", run: () => store.set({ settingsOpen: true, settingsSection: "models", triggerMode: null }) },
            { label: "/permission", detail: "Cycle permission preset", run: () => {
              const order: PermissionPreset[] = ["workspace-write", "read-only", "full-access"];
              const next = order[(order.indexOf(ui.permissionPreset) + 1) % order.length];
              store.set({ permissionPreset: next, triggerMode: null });
            }},
            { label: "/clear", detail: "Start a blank session", run: () => store.set({ forceBlankHero: true, triggerMode: null }) },
          ]
        : (shellState.workspaceFiles || ["src/index.ts", "README.md"]).slice(0, 8).map((f) => ({
            label: `@${f}`,
            detail: "Workspace file",
            run: () => {
              store.set({
                drafts: { ...ui.drafts, [draftKey]: `${draftVal.replace(/@\S*$/, "")}@${f} ` },
                triggerMode: null,
              });
            },
          }));

    for (const item of items) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "dsh-menu-item";
      btn.setAttribute("role", "option");
      btn.innerHTML = `<span class="dsh-menu-item-left"><strong>${escapeHtml(item.label)}</strong></span><span class="dsh-menu-shortcut">${escapeHtml(item.detail)}</span>`;
      btn.onclick = (ev) => {
        ev.stopPropagation();
        item.run();
      };
      pop.appendChild(btn);
    }
    card.appendChild(pop);
  }

  // Textarea
  const ta = document.createElement("textarea");
  ta.className = "dsh-composer-textarea";
  ta.dataset.hero = isHero ? "true" : "false";
  ta.rows = isHero ? 2 : 1;
  ta.value = draftVal;
  ta.placeholder = !hasWorkspace
    ? "Choose a workspace to start"
    : ui.planMode
      ? "describe your task to generate plan"
      : isHero
        ? "Describe what you want to build, / commands, @ files or sessions"
        : "Message or run a task, / commands, @ files or sessions";
  ta.setAttribute("aria-label", "Message composer");

  const doSend = () => {
    const text = ta.value.trim();
    if (!text) return;
    if (shellState.streaming) {
      store.set({
        queuedMessages: [...ui.queuedMessages, text],
        drafts: { ...ui.drafts, [draftKey]: "" },
      });
      store.showToast(ui.busyEnterMode === "steer" ? "Queued to steer active turn" : "Message queued");
      return;
    }
    store.set({
      forceBlankHero: false,
      drafts: { ...ui.drafts, [draftKey]: "" },
      promptHistory: [...ui.promptHistory, text],
      historyIndex: -1,
      triggerMode: null,
    });
    void shell.sendPrompt(text, {
      harness: shellState.activeHarness,
      cwd: shellState.cwd,
      model: shellState.activeModel,
      durableConversationId: shellState.activeDurableId ?? undefined,
    });
  };

  ta.oninput = () => {
    const v = ta.value;
    let triggerMode: null | "/" | "@" = null;
    if (v.startsWith("/") && !v.includes(" ")) triggerMode = "/";
    else if (/(?:^|\s)@[^\s]*$/.test(v)) triggerMode = "@";
    store.set({
      drafts: { ...ui.drafts, [draftKey]: v },
      triggerMode,
    });
  };

  ta.onkeydown = (ev) => {
    if (ev.key === "Enter" && !ev.shiftKey) {
      ev.preventDefault();
      doSend();
    } else if (ev.key === "Escape" && ui.triggerMode) {
      ev.preventDefault();
      store.set({ triggerMode: null });
    } else if (ev.key === "ArrowUp" && ta.value === "" && ui.promptHistory.length > 0) {
      ev.preventDefault();
      const idx = ui.historyIndex < 0 ? ui.promptHistory.length - 1 : Math.max(0, ui.historyIndex - 1);
      const val = ui.promptHistory[idx] || "";
      store.set({ historyIndex: idx, drafts: { ...ui.drafts, [draftKey]: val } });
    }
  };
  card.appendChild(ta);

  // Toolbar row: + | Permission preset | Plan | ... | Model selector | Send/Stop
  const toolbar = document.createElement("div");
  toolbar.className = "dsh-composer-toolbar";

  const leftTools = document.createElement("div");
  leftTools.className = "dsh-composer-tools-left";

  const addBtn = document.createElement("button");
  addBtn.type = "button";
  addBtn.className = "dsh-circle-add";
  addBtn.setAttribute("aria-label", "Add files or run commands");
  addBtn.innerHTML = svgIcon("plus", 16);
  addBtn.onclick = (ev) => {
    ev.stopPropagation();
    store.set({ triggerMode: ui.triggerMode === "/" ? null : "/" });
  };
  leftTools.appendChild(addBtn);

  const permLabels: Record<PermissionPreset, string> = {
    "workspace-write": "Workspace Write",
    "read-only": "Read-only",
    "full-access": "Full Access",
  };
  const permBtn = document.createElement("button");
  permBtn.type = "button";
  permBtn.className = "dsh-pill-btn";
  permBtn.setAttribute("aria-label", "Permission preset");
  permBtn.innerHTML = `${svgIcon("shield", 14)}<span>${permLabels[ui.permissionPreset]}</span>${svgIcon("chevron-down", 12)}`;
  permBtn.onclick = (ev) => {
    ev.stopPropagation();
    const order: PermissionPreset[] = ["workspace-write", "read-only", "full-access"];
    const next = order[(order.indexOf(ui.permissionPreset) + 1) % order.length];
    store.set({ permissionPreset: next });
  };
  leftTools.appendChild(permBtn);

  const planBtn = document.createElement("button");
  planBtn.type = "button";
  planBtn.className = "dsh-pill-btn";
  planBtn.dataset.active = ui.planMode ? "true" : "false";
  planBtn.setAttribute("aria-pressed", String(ui.planMode));
  planBtn.innerHTML = `${svgIcon("checklist", 14)}<span>Plan</span>`;
  planBtn.onclick = (ev) => {
    ev.stopPropagation();
    store.set({ planMode: !ui.planMode });
  };
  leftTools.appendChild(planBtn);
  toolbar.appendChild(leftTools);

  const rightTools = document.createElement("div");
  rightTools.className = "dsh-composer-tools-right";

  const modelLabel = shellState.activeModel || (shellState.models[0]?.id ?? "pig-default");
  const modelBtn = document.createElement("button");
  modelBtn.type = "button";
  modelBtn.className = "dsh-pill-btn";
  modelBtn.setAttribute("aria-label", "Select model");
  modelBtn.innerHTML = `<span>${escapeHtml(modelLabel)}</span>${svgIcon("chevron-down", 12)}`;
  modelBtn.onclick = (ev) => {
    ev.stopPropagation();
    if (shellState.models.length > 1) {
      const idx = shellState.models.findIndex((m) => m.id === shellState.activeModel);
      const next = shellState.models[(idx + 1) % shellState.models.length];
      shell.setModel(next.id);
    } else {
      store.set({ settingsOpen: true, settingsSection: "models" });
    }
  };
  rightTools.appendChild(modelBtn);

  const sendBtn = document.createElement("button");
  sendBtn.type = "button";
  sendBtn.className = "dsh-send-btn";
  if (shellState.streaming && !draftVal.trim()) {
    sendBtn.setAttribute("aria-label", "Stop generating");
    sendBtn.innerHTML = svgIcon("stop", 14);
    sendBtn.onclick = (ev) => {
      ev.stopPropagation();
      void shell.stopRun(shellState.activeRunId ?? undefined);
    };
  } else {
    sendBtn.setAttribute("aria-label", "Send message");
    sendBtn.disabled = !draftVal.trim() || !hasWorkspace;
    sendBtn.innerHTML = svgIcon("send", 15);
    sendBtn.onclick = (ev) => {
      ev.stopPropagation();
      doSend();
    };
  }
  rightTools.appendChild(sendBtn);
  toolbar.appendChild(rightTools);
  card.appendChild(toolbar);
  wrap.appendChild(card);

  // Dock stats row below composer (populated conversation only)
  if (!isHero) {
    const msgs = shellState.messages || [];
    const userTurns = msgs.filter((m) => m.role === "user").length;
    const steps = msgs.filter((m) => m.role === "assistant").length;
    const estTokens = Math.max(
      0,
      Math.round(msgs.reduce((acc, m) => acc + (m.content?.length || 0) + (m.thinking?.length || 0), 0) / 4)
    );
    const tokText = estTokens >= 1000 ? `${(estTokens / 1000).toFixed(1)}K tok` : `${estTokens} tok`;

    const dock = document.createElement("div");
    dock.className = "dsh-composer-dock";
    dock.innerHTML =
      `<button type="button" class="dsh-stat-pill">${svgIcon("gauge", 13)}<span>${userTurns} turns ${steps} steps</span></button>` +
      `<button type="button" class="dsh-stat-pill">${svgIcon("database", 13)}<span>${tokText}</span></button>` +
      `<button type="button" class="dsh-stat-pill" aria-label="Context occupancy"><span>0%</span></button>`;
    wrap.appendChild(dock);
  }

  return wrap;
}

function renderTrajectoryView(
  container: HTMLElement,
  shellState: ShellState,
  store: DshStore
): void {
  const ui = store.get();
  const wrap = document.createElement("div");
  wrap.className = "dsh-traj-wrap";

  // Toolbar
  const toolbar = document.createElement("div");
  toolbar.className = "dsh-traj-toolbar";

  const toggles = document.createElement("div");
  toggles.className = "dsh-traj-toggles";
  const toggleDefs: Array<{ key: "trajectoryShowDuration" | "trajectoryShowTurns" | "trajectoryShowCalls" | "trajectoryShowSubcalls"; label: string }> = [
    { key: "trajectoryShowDuration", label: "Duration" },
    { key: "trajectoryShowTurns", label: "Turns" },
    { key: "trajectoryShowCalls", label: "Calls" },
    { key: "trajectoryShowSubcalls", label: "Subcalls" },
  ];
  for (const def of toggleDefs) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "dsh-traj-toggle-btn";
    btn.dataset.active = ui[def.key] ? "true" : "false";
    btn.textContent = def.label;
    btn.onclick = () => store.set({ [def.key]: !ui[def.key] });
    toggles.appendChild(btn);
  }
  toolbar.appendChild(toggles);

  const search = document.createElement("input");
  search.type = "search";
  search.className = "dsh-traj-search";
  search.placeholder = "Search";
  search.value = ui.trajectorySearch;
  search.setAttribute("aria-label", "Search trajectory");
  search.oninput = () => store.set({ trajectorySearch: search.value });
  toolbar.appendChild(search);
  wrap.appendChild(toolbar);

  // Timeline waterfall strip
  const timeline = document.createElement("div");
  timeline.className = "dsh-traj-timeline";
  timeline.innerHTML =
    `<span>Input</span><div class="dsh-traj-track"><div class="dsh-traj-seg" style="width:16%;background:var(--dsw-alias-label-tertiary)"></div><div class="dsh-traj-seg" style="width:14%;background:var(--dsw-alias-state-business-primary)"></div><div class="dsh-traj-seg" style="width:28%;background:var(--dsw-alias-state-success-primary)"></div></div>` +
    `<span>Model</span><div class="dsh-traj-track"><div class="dsh-traj-seg" style="margin-left:58%;width:18%;background:var(--dsw-alias-state-done-primary)"></div><div class="dsh-traj-seg" style="margin-left:10%;width:14%;background:var(--dsw-alias-state-done-primary)"></div></div>` +
    `<span>Tools</span><div class="dsh-traj-track"><div class="dsh-traj-seg" style="margin-left:76%;width:10%;background:var(--dsw-alias-state-warn-primary)"></div></div>`;
  wrap.appendChild(timeline);

  // Event ledger rows
  const tableWrap = document.createElement("div");
  tableWrap.className = "dsh-traj-table-wrap";
  tableWrap.setAttribute("role", "table");
  tableWrap.setAttribute("aria-label", "Trajectory event ledger");

  type TrajRow = { id: string; turn: string; kind: "system" | "user" | "assistant" | "tool"; label: string; preview: string; payload: unknown };
  const rows: TrajRow[] = [
    {
      id: "sys-0",
      turn: "",
      kind: "system",
      label: "SYSTEM",
      preview: "Initial System Prompt",
      payload: { harness: shellState.activeHarness, model: shellState.activeModel, cwd: shellState.cwd },
    },
  ];

  let turnNum = 0;
  for (const msg of shellState.messages || []) {
    if (msg.role === "user") {
      turnNum++;
      rows.push({
        id: `u-${msg.id}`,
        turn: `Turn ${turnNum}`,
        kind: "user",
        label: "USER",
        preview: msg.content || "",
        payload: msg,
      });
    } else if (msg.role === "assistant") {
      if (msg.content) {
        rows.push({
          id: `a-${msg.id}`,
          turn: "",
          kind: "assistant",
          label: "ASSISTANT",
          preview: msg.content,
          payload: msg,
        });
      }
      for (let i = 0; i < (msg.toolCalls || []).length; i++) {
        const tc = msg.toolCalls![i];
        rows.push({
          id: `t-${msg.id}-${i}`,
          turn: "",
          kind: "tool",
          label: "TOOL",
          preview: `${tc.name} ${tc.input || ""}${tc.output ? ` → ${tc.output.slice(0, 60)}` : ""}`,
          payload: tc,
        });
      }
    }
  }

  const q = ui.trajectorySearch.trim().toLowerCase();
  const filtered = q
    ? rows.filter((r) => r.label.toLowerCase().includes(q) || r.preview.toLowerCase().includes(q))
    : rows;

  for (const r of filtered) {
    const expanded = Boolean(ui.trajectoryExpandedRows[r.id]);
    const rowEl = document.createElement("div");
    rowEl.className = "dsh-traj-row";
    rowEl.setAttribute("role", "row");
    rowEl.innerHTML =
      `<span style="font-size:11px;color:var(--dsw-alias-label-tertiary)">${escapeHtml(r.turn)}</span>` +
      `<span class="dsh-traj-badge" data-kind="${r.kind}">${escapeHtml(r.label)}</span>` +
      `<span class="dsh-traj-preview">${escapeHtml(r.preview)}</span>` +
      `<span style="color:var(--dsw-alias-label-tertiary)">${svgIcon(expanded ? "chevron-up" : "chevron-down", 12)}</span>`;
    rowEl.onclick = () => {
      store.set({
        trajectoryExpandedRows: { ...ui.trajectoryExpandedRows, [r.id]: !expanded },
      });
    };
    if (expanded) {
      const pre = document.createElement("pre");
      pre.className = "dsh-traj-json";
      pre.textContent = JSON.stringify(r.payload, null, 2);
      rowEl.appendChild(pre);
    }
    tableWrap.appendChild(rowEl);
  }

  wrap.appendChild(tableWrap);
  container.appendChild(wrap);
}

export function renderConversation(
  el: HTMLElement,
  shell: PiggyShell,
  shellState: ShellState,
  store: DshStore,
  isDrawer: boolean
): void {
  const ui = store.get();
  const messages = shellState.messages || [];
  const isBlank = ui.forceBlankHero || messages.length === 0;

  // 1. 76px Header (or 44px blank header)
  const header = document.createElement("header");
  header.className = "dsh-conv-header";
  header.dataset.blank = isBlank ? "true" : "false";

  const titleRow = document.createElement("div");
  titleRow.className = "dsh-header-title-row";

  const left = document.createElement("div");
  left.className = "dsh-header-left";
  if (isDrawer) {
    const openDrawerBtn = document.createElement("button");
    openDrawerBtn.type = "button";
    openDrawerBtn.className = "dsh-icon-btn";
    openDrawerBtn.setAttribute("aria-label", "Open sidebar");
    openDrawerBtn.innerHTML = svgIcon("panel-left", 16);
    openDrawerBtn.onclick = () => store.set({ sidebarDrawerOpen: true });
    left.appendChild(openDrawerBtn);
  }

  if (!isBlank) {
    const titleSpan = document.createElement("span");
    titleSpan.className = "dsh-header-title";
    titleSpan.textContent =
      (shellState.activeSessionId && ui.sessionTitleOverrides[shellState.activeSessionId]) ||
      shellState.activeSessionTitle ||
      "Conversation";
    left.appendChild(titleSpan);

    const preset = document.createElement("span");
    preset.className = "dsh-header-preset-badge";
    preset.innerHTML = `${svgIcon("preset", 14)}<span>${escapeHtml(ui.agentPreset)}</span>`;
    left.appendChild(preset);
  }
  titleRow.appendChild(left);

  // Right utility icons (Session panel toggle, More actions, Right sidebar toggle)
  const utils = document.createElement("div");
  utils.className = "dsh-header-utilities";

  if (!isBlank) {
    const spBtn = document.createElement("button");
    spBtn.type = "button";
    spBtn.className = "dsh-icon-btn";
    spBtn.setAttribute("aria-label", "Toggle session panel");
    spBtn.innerHTML = svgIcon("session-panel", 16);
    spBtn.onclick = () => store.set({ sessionPanelOpen: !ui.sessionPanelOpen });
    utils.appendChild(spBtn);

    const moreBtn = document.createElement("button");
    moreBtn.type = "button";
    moreBtn.className = "dsh-icon-btn";
    moreBtn.setAttribute("aria-label", "More actions");
    moreBtn.innerHTML = svgIcon("ellipsis", 16);
    moreBtn.onclick = () => store.set({ settingsOpen: true });
    utils.appendChild(moreBtn);
  }

  const rightBtn = document.createElement("button");
  rightBtn.type = "button";
  rightBtn.className = "dsh-icon-btn";
  rightBtn.setAttribute("aria-label", ui.rightbarOpen ? "Close right sidebar" : "Open right sidebar");
  rightBtn.innerHTML = svgIcon("panel-right", 16);
  rightBtn.onclick = () => store.set({ rightbarOpen: !ui.rightbarOpen });
  utils.appendChild(rightBtn);

  titleRow.appendChild(utils);
  header.appendChild(titleRow);

  // Header View Tabs (Chat | Trajectory) when populated
  if (!isBlank) {
    const tabs = document.createElement("div");
    tabs.className = "dsh-view-tabs";
    tabs.setAttribute("role", "tablist");

    const addTab = (id: "chat" | "trajectory", label: string) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "dsh-view-tab";
      btn.setAttribute("role", "tab");
      btn.setAttribute("aria-selected", String(ui.activeViewTab === id));
      btn.textContent = label;
      btn.onclick = () => store.set({ activeViewTab: id });
      tabs.appendChild(btn);
    };

    addTab("chat", "Chat");
    if (ui.developerTools) {
      addTab("trajectory", "Trajectory");
    }
    header.appendChild(tabs);
  }

  el.appendChild(header);

  // 2. EmptyHero State
  if (isBlank) {
    const heroWrap = document.createElement("div");
    heroWrap.className = "dsh-hero-wrap";

    const stack = document.createElement("div");
    stack.className = "dsh-hero-stack";

    const headline = document.createElement("div");
    headline.className = "dsh-hero-headline";
    const heroMark = document.createElement("span");
    heroMark.style.display = "inline-flex";
    heroMark.style.alignItems = "center";
    shell.renderBrandMark(heroMark, { compact: true });
    headline.appendChild(heroMark);

    const hText = document.createElement("span");
    hText.textContent = "Into the Unknown";
    headline.appendChild(hText);

    const previewBadge = document.createElement("span");
    previewBadge.className = "dsh-preview-badge";
    previewBadge.textContent = "Preview";
    headline.appendChild(previewBadge);
    stack.appendChild(headline);

    const controlsRow = document.createElement("div");
    controlsRow.className = "dsh-hero-controls-row";

    const wsChip = document.createElement("button");
    wsChip.type = "button";
    wsChip.className = "dsh-workspace-chip";
    wsChip.setAttribute("aria-label", "Choose workspace");
    const hasWs = Boolean(shellState.cwd);
    wsChip.innerHTML = `${svgIcon(hasWs ? "folder-open" : "folder-close", 15)}<span>${escapeHtml(hasWs ? basenameOf(shellState.cwd) : "Choose workspace")}</span>${svgIcon("chevron-down", 12)}`;
    wsChip.onclick = () => {
      const next = window.prompt("Workspace directory path:", shellState.cwd || "");
      if (next && next.trim()) shell.setState({ cwd: next.trim() });
    };
    controlsRow.appendChild(wsChip);

    const presetChip = document.createElement("button");
    presetChip.type = "button";
    presetChip.className = "dsh-workspace-chip";
    presetChip.innerHTML = `${svgIcon("preset", 15)}<span>${escapeHtml(ui.agentPreset)}</span>${svgIcon("chevron-down", 12)}`;
    presetChip.onclick = () => {
      const next = ui.agentPreset === "Standard mode" ? "Plan mode" : "Standard mode";
      store.set({ agentPreset: next, planMode: next === "Plan mode" });
    };
    controlsRow.appendChild(presetChip);
    stack.appendChild(controlsRow);

    stack.appendChild(renderComposer(shell, shellState, store, true));
    heroWrap.appendChild(stack);
    el.appendChild(heroWrap);
    return;
  }

  // 3. Populated Body (Trajectory or Chat)
  const body = document.createElement("div");
  body.className = "dsh-conv-body";

  if (ui.activeViewTab === "trajectory" && ui.developerTools) {
    renderTrajectoryView(body, shellState, store);
  } else {
    // Floating Environment SessionPanel on wide screens
    if (ui.sessionPanelOpen) {
      const aside = document.createElement("aside");
      aside.className = "dsh-session-aside";
      aside.setAttribute("data-dsh-rounded", "");
      aside.setAttribute("aria-label", "Session environment");
      aside.innerHTML =
        `<div class="dsh-aside-title">Environment</div>` +
        `<div class="dsh-aside-row">${svgIcon("folder-close", 14)}<span>${escapeHtml(basenameOf(shellState.cwd))}</span><span class="dsh-aside-path">· ${escapeHtml(shellState.cwd || "")}</span></div>`;
      body.appendChild(aside);
    }

    const scroll = document.createElement("div");
    scroll.className = "dsh-chat-scroll";
    scroll.dataset.asideOpen = ui.sessionPanelOpen ? "true" : "false";
    const col = document.createElement("div");
    col.className = "dsh-chat-column";

    for (const msg of messages) {
      if (msg.role === "user") {
        const uRow = document.createElement("div");
        uRow.className = "dsh-user-row";

        const bubble = document.createElement("div");
        bubble.className = "dsh-user-bubble";
        bubble.setAttribute("data-dsh-rounded", "");
        bubble.textContent = maskSecrets(msg.content || "");
        uRow.appendChild(bubble);

        const meta = document.createElement("div");
        meta.className = "dsh-user-meta";
        const t = formatClock(msg.timestamp);
        if (t) {
          const ts = document.createElement("span");
          ts.textContent = t;
          meta.appendChild(ts);
        }
        const copyBtn = document.createElement("button");
        copyBtn.type = "button";
        copyBtn.className = "dsh-tail-btn";
        copyBtn.setAttribute("aria-label", "Copy message");
        copyBtn.innerHTML = svgIcon("copy", 13);
        copyBtn.onclick = () => {
          void navigator.clipboard?.writeText(msg.content || "");
          store.showToast("Copied to clipboard");
        };
        meta.appendChild(copyBtn);
        uRow.appendChild(meta);
        col.appendChild(uRow);
      } else if (msg.role === "system") {
        const divRow = document.createElement("div");
        divRow.className = "dsh-divider-row";
        divRow.innerHTML = `<span class="dsh-divider-line"></span><span>${escapeHtml(msg.content || "System context")}</span><span class="dsh-divider-line"></span>`;
        col.appendChild(divRow);
      } else {
        // Assistant turn: TurnProcess disclosure (thinking + tool calls) + markdown response + TurnTail
        const hasProcess = Boolean(msg.thinking) || (msg.toolCalls && msg.toolCalls.length > 0);
        if (hasProcess) {
          const turnExpanded = ui.expandedTurns[msg.id] ?? ui.workDetails === "detailed";
          const proc = document.createElement("div");
          proc.className = "dsh-turn-process";

          const disc = document.createElement("button");
          disc.type = "button";
          disc.className = "dsh-disclosure-row";
          const toolCount = msg.toolCalls?.length || 0;
          const summaryLabel = toolCount > 0 ? `Completed · ${toolCount} tool call${toolCount === 1 ? "" : "s"}` : "Completed in 1s";
          disc.innerHTML = `<span>${escapeHtml(summaryLabel)}</span>${svgIcon(turnExpanded ? "chevron-up" : "chevron-down", 13)}`;
          disc.onclick = () => {
            store.set({ expandedTurns: { ...ui.expandedTurns, [msg.id]: !turnExpanded } });
          };
          proc.appendChild(disc);

          if (turnExpanded) {
            if (msg.thinking) {
              const think = document.createElement("div");
              think.className = "dsh-reasoning-box";
              think.textContent = msg.thinking;
              proc.appendChild(think);
            }
            for (let i = 0; i < (msg.toolCalls || []).length; i++) {
              proc.appendChild(renderToolCard(msg.toolCalls![i], `${msg.id}-tc-${i}`, store));
            }
          }
          col.appendChild(proc);
        }

        const bodyEl = document.createElement("div");
        bodyEl.className = "dsh-assistant-body";
        bodyEl.innerHTML = renderMarkdownLite(msg.content || "");
        bodyEl.querySelectorAll("[data-copy-code]").forEach((btn) => {
          (btn as HTMLButtonElement).onclick = () => {
            const code = btn.getAttribute("data-copy-code") || "";
            void navigator.clipboard?.writeText(code);
            store.showToast("Code copied");
          };
        });
        col.appendChild(bodyEl);

        // TurnTail actions (Copy, Like, Dislike, Fork, Usage, Clock)
        const tail = document.createElement("div");
        tail.className = "dsh-turn-tail";

        const copyBtn = document.createElement("button");
        copyBtn.type = "button";
        copyBtn.className = "dsh-tail-btn";
        copyBtn.setAttribute("aria-label", "Copy response");
        copyBtn.innerHTML = svgIcon("copy", 14);
        copyBtn.onclick = () => {
          void navigator.clipboard?.writeText(msg.content || "");
          store.showToast("Response copied");
        };
        tail.appendChild(copyBtn);

        const likeBtn = document.createElement("button");
        likeBtn.type = "button";
        likeBtn.className = "dsh-tail-btn";
        likeBtn.setAttribute("aria-label", "Like response");
        likeBtn.dataset.active = ui.feedbackByMsg[msg.id] === "like" ? "true" : "false";
        likeBtn.innerHTML = svgIcon("like", 14);
        likeBtn.onclick = () => {
          store.set({ feedbackByMsg: { ...ui.feedbackByMsg, [msg.id]: "like" } });
          store.showToast("Feedback recorded");
        };
        tail.appendChild(likeBtn);

        const dislikeBtn = document.createElement("button");
        dislikeBtn.type = "button";
        dislikeBtn.className = "dsh-tail-btn";
        dislikeBtn.setAttribute("aria-label", "Dislike response");
        dislikeBtn.dataset.active = ui.feedbackByMsg[msg.id] === "dislike" ? "true" : "false";
        dislikeBtn.innerHTML = svgIcon("dislike", 14);
        dislikeBtn.onclick = () => {
          store.set({ feedbackByMsg: { ...ui.feedbackByMsg, [msg.id]: "dislike" } });
          store.showToast("Feedback recorded");
        };
        tail.appendChild(dislikeBtn);

        if (shellState.activeDurableId && msg.entryId) {
          const forkBtn = document.createElement("button");
          forkBtn.type = "button";
          forkBtn.className = "dsh-tail-btn";
          forkBtn.setAttribute("aria-label", "Fork conversation from this turn");
          forkBtn.innerHTML = svgIcon("branch", 14);
          forkBtn.onclick = () => {
            void shell.forkDurableConversation(shellState.activeDurableId!, msg.entryId!);
          };
          tail.appendChild(forkBtn);
        }

        const tokCount = Math.max(12, Math.round((msg.content?.length || 0) / 4));
        const usageSpan = document.createElement("span");
        usageSpan.style.display = "inline-flex";
        usageSpan.style.alignItems = "center";
        usageSpan.style.gap = "4px";
        usageSpan.style.marginLeft = "6px";
        usageSpan.innerHTML = `${svgIcon("database", 13)}<span>Usage ${tokCount} tok</span>`;
        tail.appendChild(usageSpan);

        const t = formatClock(msg.timestamp);
        if (t) {
          const ts = document.createElement("span");
          ts.textContent = t;
          tail.appendChild(ts);
        }

        col.appendChild(tail);
      }
    }

    if (shellState.streaming) {
      const running = document.createElement("div");
      running.className = "dsh-running-bar";
      running.innerHTML = `<span class="dsh-pulse-dot"></span><span>Working…</span>`;
      col.appendChild(running);
    }

    scroll.appendChild(col);
    body.appendChild(scroll);
  }

  // Docked Composer at bottom
  body.appendChild(renderComposer(shell, shellState, store, false));
  el.appendChild(body);
}
