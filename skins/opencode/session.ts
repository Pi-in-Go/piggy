// Session workspace: sticky identity header, grouped timeline (context/read/file-edit accordion/turn diff),
// all tool card variants, composer with docks (permission, question, elicitation), mentions & slash popover,
// model/agent/variant chips, attachments affordances, right side panel & bottom terminal pane.

import { escapeHtml, type ChatMessage, type PiggyShell } from "@piggy/app/v1/web";
import { highlightCodeBlock, highlightCodeLine, highlightDiffPair } from "./highlight";
import { fileTypeIconSvg, iconSvg } from "./icons";
import type { OpenCodeStore, OpenCodeUIState } from "./state";
type ToolCallItem = NonNullable<ChatMessage["toolCalls"]>[number];

const READ_TOOLS = new Set(["read", "read_file", "cat"]);
const CONTEXT_TOOLS = new Set(["grep", "glob", "list", "ls", "find", "search", "webfetch", "websearch"]);
const FILE_TOOLS = new Set(["edit", "write", "patch", "apply_patch", "write_file", "edit_file"]);

function parseJsonSafe(raw?: string): Record<string, any> | null {
  if (!raw) return null;
  try {
    const v = JSON.parse(raw);
    return v && typeof v === "object" ? v : null;
  } catch {
    return null;
  }
}

function renderMarkdownLite(text: string): string {
  const blocks: string[] = [];
  const withPlaceholders = (text || "").replace(/```(\w*)\n([\s\S]*?)```/g, (_m, _lang, code) => {
    const idx = blocks.length;
    blocks.push(`<pre><code>${highlightCodeBlock(code)}</code></pre>`);
    return `\x00BLOCK${idx}\x00`;
  });
  const escaped = escapeHtml(withPlaceholders);
  const lines = escaped.split("\n");
  let html = "";
  let inList = false;
  for (const line of lines) {
    const bullet = line.match(/^\s*[-*]\s+(.*)$/);
    if (bullet) {
      if (!inList) {
        html += "<ul>";
        inList = true;
      }
      html += `<li>${inlineMd(bullet[1])}</li>`;
    } else {
      if (inList) {
        html += "</ul>";
        inList = false;
      }
      if (line.trim()) {
        const blockMatch = line.trim().match(/^\x00BLOCK(\d+)\x00$/);
        if (blockMatch) html += blocks[Number(blockMatch[1])];
        else html += `<p>${inlineMd(line)}</p>`;
      }
    }
  }
  if (inList) html += "</ul>";
  return html;
}

function inlineMd(s: string): string {
  return s
    .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
    .replace(/`([^`]+)`/g, "<code>$1</code>");
}

function countDiffLines(diffText: string): { add: number; del: number; rows: Array<{ kind: "ctx" | "add" | "del"; ln: string; text: string }> } {
  const rows: Array<{ kind: "ctx" | "add" | "del"; ln: string; text: string }> = [];
  let add = 0;
  let del = 0;
  let n = 1;
  for (const line of (diffText || "").split("\n")) {
    if (line.startsWith("+++") || line.startsWith("---") || line.startsWith("@@")) continue;
    if (line.startsWith("+")) {
      add++;
      rows.push({ kind: "add", ln: String(n++), text: line.slice(1) });
    } else if (line.startsWith("-")) {
      del++;
      rows.push({ kind: "del", ln: String(n), text: line.slice(1) });
    } else if (line.length > 0) {
      rows.push({ kind: "ctx", ln: String(n++), text: line.startsWith(" ") ? line.slice(1) : line });
    }
  }
  return { add, del, rows };
}

function renderFileEditCard(tc: ToolCallItem): HTMLElement {
  const args = parseJsonSafe(tc.input);
  const filePath = String(args?.path || args?.file_path || args?.file || "file");
  const diffSource =
    tc.output && (tc.output.includes("\n+") || tc.output.includes("\n-") || tc.output.startsWith("+") || tc.output.startsWith("-"))
      ? tc.output
      : args?.old_string && args?.new_string
        ? `-${String(args.old_string)}\n+${String(args.new_string)}`
        : tc.output || "";
  const parsed = countDiffLines(diffSource);
  const addCount = typeof tc.diffStats?.additions === "number" ? tc.diffStats.additions : parsed.add;
  const delCount = typeof tc.diffStats?.deletions === "number" ? tc.diffStats.deletions : parsed.del;
  const card = document.createElement("div");
  card.className = "oc-tool-card";
  card.setAttribute("data-opencode-tool-card", tc.name.toLowerCase());

  const hdr = document.createElement("h3");
  hdr.className = "oc-tool-card-hdr-wrap";
  const hdrBtn = document.createElement("button");
  hdrBtn.type = "button";
  hdrBtn.className = "oc-tool-card-hdr";
  const parts = filePath.split("/");
  const base = parts.pop() || filePath;
  const dir = parts.length ? parts.join("/") + "/" : "";
  hdrBtn.innerHTML = `
    <span class="oc-tool-card-path">
      ${fileTypeIconSvg(filePath, 16)}
      <span>${escapeHtml(dir)}<strong>${escapeHtml(base)}</strong></span>
    </span>
    <span class="oc-diff-stat">
      <span class="oc-diff-add">+${addCount}</span>
      <span class="oc-diff-del">-${delCount}</span>
      ${iconSvg("chevron-grabber-vertical", 14)}
    </span>
  `;
  hdr.appendChild(hdrBtn);

  const body = document.createElement("div");
  body.className = "oc-diff-body";
  body.setAttribute("data-opencode-diff-body", "1");
  const rows = parsed.rows.slice(0, 40);
  for (let ri = 0; ri < rows.length; ri++) {
    const r = rows[ri];
    const next = rows[ri + 1];
    if (r.kind === "del" && next && next.kind === "add") {
      const { oldHtml, newHtml } = highlightDiffPair(r.text, next.text);
      const delRow = document.createElement("div");
      delRow.className = "oc-diff-row";
      delRow.dataset.kind = "del";
      delRow.innerHTML = `<span class="oc-diff-ln">${escapeHtml(r.ln)}</span><span class="oc-diff-code">${oldHtml}</span>`;
      const addRow = document.createElement("div");
      addRow.className = "oc-diff-row";
      addRow.dataset.kind = "add";
      addRow.innerHTML = `<span class="oc-diff-ln">${escapeHtml(next.ln)}</span><span class="oc-diff-code">${newHtml}</span>`;
      body.append(delRow, addRow);
      ri++;
      continue;
    }
    const row = document.createElement("div");
    row.className = "oc-diff-row";
    row.dataset.kind = r.kind;
    row.innerHTML = `<span class="oc-diff-ln">${escapeHtml(r.ln)}</span><span class="oc-diff-code">${highlightCodeLine(r.text)}</span>`;
    body.appendChild(row);
  }
  hdrBtn.onclick = () => {
    body.style.display = body.style.display === "none" ? "" : "none";
  };
  card.appendChild(hdr);
  if (rows.length > 0) card.appendChild(body);
  return card;
}

function renderShellCard(tc: ToolCallItem, store: OpenCodeStore): HTMLElement {
  const args = parseJsonSafe(tc.input);
  const cmd = String(args?.command || args?.cmd || tc.input || "");
  const outText = tc.output || (tc.status === "running" ? "Running..." : "(no output)");
  const wrap = document.createElement("div");
  wrap.setAttribute("data-opencode-tool-card", "shell");

  const label = document.createElement("button");
  label.type = "button";
  label.className = "oc-group-summary";
  label.innerHTML = `<strong>Shell</strong> ${iconSvg("fill-triangle-down", 12)}`;
  wrap.appendChild(label);

  const card = document.createElement("div");
  card.className = "oc-shell-card";
  card.style.marginTop = "6px";

  const cmdRow = document.createElement("div");
  cmdRow.className = "oc-shell-cmd";
  const cmdCode = document.createElement("code");
  cmdCode.textContent = cmd;
  const copyCmdBtn = document.createElement("button");
  copyCmdBtn.type = "button";
  copyCmdBtn.className = "oc-shell-copy";
  copyCmdBtn.setAttribute("aria-label", "Copy");
  copyCmdBtn.title = "Copy command";
  copyCmdBtn.innerHTML = iconSvg("copy", 14);
  copyCmdBtn.onclick = () => {
    navigator.clipboard?.writeText(cmd).catch(() => {});
    store.toast("Command copied", "success");
  };
  cmdRow.append(cmdCode, copyCmdBtn);

  const outRow = document.createElement("div");
  outRow.className = "oc-shell-out";
  const outCode = document.createElement("code");
  outCode.textContent = outText;
  const copyOutBtn = document.createElement("button");
  copyOutBtn.type = "button";
  copyOutBtn.className = "oc-shell-copy";
  copyOutBtn.setAttribute("aria-label", "Copy output");
  copyOutBtn.title = "Copy output";
  copyOutBtn.innerHTML = iconSvg("copy", 14);
  copyOutBtn.onclick = () => {
    navigator.clipboard?.writeText(outText).catch(() => {});
    store.toast("Output copied", "success");
  };
  outRow.append(outCode, copyOutBtn);

  card.append(cmdRow, outRow);
  label.onclick = () => {
    card.style.display = card.style.display === "none" ? "" : "none";
  };
  wrap.appendChild(card);
  return wrap;
}

function renderGenericToolCard(tc: ToolCallItem): HTMLElement {
  const card = document.createElement("div");
  card.className = "oc-tool-card";
  card.setAttribute("data-opencode-tool-card", tc.name.toLowerCase());
  const isErr = tc.status === "err" || tc.status === "error";
  card.innerHTML = `
    <div class="oc-tool-card-hdr" style="${isErr ? "color:var(--v2-state-fg-danger);" : ""}">
      <span class="oc-tool-card-path">
        ${iconSvg(isErr ? "circle-exclamation" : "terminal", 14)}
        <strong>${escapeHtml(tc.name)}</strong>
        <span>${escapeHtml((tc.input || "").slice(0, 80))}</span>
      </span>
      <span style="font-size:11.5px;color:var(--v2-text-text-faint);">${escapeHtml(tc.status || "done")}</span>
    </div>
    ${tc.output ? `<div class="oc-shell-out">${escapeHtml(tc.output.slice(0, 800))}</div>` : ""}
  `;
  return card;
}

function renderGroupedToolCalls(calls: ToolCallItem[], store: OpenCodeStore): HTMLElement[] {
  const nodes: HTMLElement[] = [];
  let i = 0;
  while (i < calls.length) {
    const tc = calls[i];
    const name = (tc.name || "").toLowerCase();

    // Group consecutive context-gathering calls (grep/glob/list/webfetch/websearch)
    if (CONTEXT_TOOLS.has(name)) {
      const grp: ToolCallItem[] = [];
      while (i < calls.length && CONTEXT_TOOLS.has((calls[i].name || "").toLowerCase())) {
        grp.push(calls[i++]);
      }
      const counts = new Map<string, number>();
      for (const g of grp) {
        const label = g.name.charAt(0).toUpperCase() + g.name.slice(1);
        counts.set(label, (counts.get(label) || 0) + 1);
      }
      const summary = Array.from(counts.entries())
        .map(([k, n]) => `${n} ${k}`)
        .join(", ");
      const wrap = document.createElement("div");
      wrap.setAttribute("data-opencode-context-group", "1");
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "oc-group-summary";
      btn.innerHTML = `Used <strong>${escapeHtml(summary)}</strong>`;
      const details = document.createElement("div");
      details.style.display = "none";
      details.style.marginTop = "6px";
      details.style.flexDirection = "column";
      details.style.gap = "6px";
      for (const g of grp) details.appendChild(renderGenericToolCard(g));
      btn.onclick = () => {
        details.style.display = details.style.display === "none" ? "flex" : "none";
      };
      wrap.appendChild(btn);
      wrap.appendChild(details);
      nodes.push(wrap);
      continue;
    }

    // Group consecutive read calls
    if (READ_TOOLS.has(name)) {
      const grp: ToolCallItem[] = [];
      while (i < calls.length && READ_TOOLS.has((calls[i].name || "").toLowerCase())) {
        grp.push(calls[i++]);
      }
      const wrap = document.createElement("div");
      wrap.setAttribute("data-opencode-read-group", "1");
      for (const r of grp) {
        const args = parseJsonSafe(r.input);
        const p = String(args?.path || args?.file_path || r.input || "file");
        const base = p.split("/").pop() || p;
        const range = args?.offset ? ` offset=${args.offset}${args?.limit ? ` limit=${args.limit}` : ""}` : "";
        const line = document.createElement("div");
        line.className = "oc-read-line";
        line.innerHTML = `<strong>Read</strong> <span>${escapeHtml(base)}${escapeHtml(range)}</span>`;
        wrap.appendChild(line);
        if (p.includes("/")) {
          const loaded = document.createElement("div");
          loaded.className = "oc-read-line";
          loaded.innerHTML = `<strong>Loaded</strong> <span>${escapeHtml(p)}</span>`;
          wrap.appendChild(loaded);
        }
      }
      nodes.push(wrap);
      continue;
    }

    // File edit/write/patch accordion cards
    if (FILE_TOOLS.has(name)) {
      nodes.push(renderFileEditCard(tc));
      i++;
      continue;
    }

    // Shell / bash tool card
    if (name === "bash" || name === "shell" || name === "execute") {
      nodes.push(renderShellCard(tc, store));
      i++;
      continue;
    }

    // Generic / MCP / subagent fallback
    nodes.push(renderGenericToolCard(tc));
    i++;
  }
  return nodes;
}

export function renderComposer(
  host: HTMLElement,
  shell: PiggyShell,
  store: OpenCodeStore,
  onAfterSend?: () => void
): void {
  const st = shell.getState();
  const ui = store.get();
  host.innerHTML = "";

  // Composer docks replace the composer when an interactive permission/question/elicitation request is active
  const pendingList = typeof shell.getPendingRequests === "function" ? shell.getPendingRequests() : st.pendingRequests || [];
  const liveReq = pendingList[0];
  if (liveReq) {
    const card = document.createElement("div");
    card.className = "oc-dock-card";
    const dockKind = liveReq.kind === "approval" ? "permission" : liveReq.kind === "clarify" || liveReq.kind === "question" ? "question" : "elicitation";
    card.setAttribute("data-opencode-dock", dockKind);
    if (dockKind === "permission") {
      card.innerHTML = `
        <div class="oc-dock-hdr">
          <span>${iconSvg("shield", 15)} Permission requested: ${escapeHtml(liveReq.toolName || liveReq.title || "Tool")}</span>
        </div>
        <div style="font-size:12.5px;color:var(--v2-text-text-muted);">${escapeHtml(liveReq.prompt || liveReq.toolArgs || liveReq.title || "")}</div>
      `;
      const actions = document.createElement("div");
      actions.className = "oc-dock-actions";
      const reject = document.createElement("button");
      reject.type = "button";
      reject.className = "oc-btn-danger";
      reject.textContent = "Reject";
      reject.onclick = () => {
        void shell.respondApproval(liveReq.id, "reject");
        store.toast("Permission rejected", "warning");
      };
      const once = document.createElement("button");
      once.type = "button";
      once.className = "oc-btn-neutral";
      once.textContent = "Allow once";
      once.onclick = () => {
        void shell.respondApproval(liveReq.id, "once");
        store.toast("Allowed once", "success");
      };
      const always = document.createElement("button");
      always.type = "button";
      always.className = "oc-btn-accent";
      always.textContent = "Always allow";
      always.onclick = () => {
        void shell.respondApproval(liveReq.id, "always");
        store.toast("Always allowed", "success");
      };
      actions.append(reject, once, always);
      card.appendChild(actions);
    } else if (dockKind === "question") {
      card.innerHTML = `
        <div class="oc-dock-hdr"><span>${escapeHtml(liveReq.title || "Question")}</span></div>
        <div style="font-size:13px;">${escapeHtml(liveReq.prompt || "")}</div>
      `;
      const opts = liveReq.options || [];
      const selected = opts[0]?.id || "";
      const customInput = document.createElement("input");
      customInput.type = "text";
      customInput.placeholder = "Type a custom answer...";
      customInput.className = "oc-select";
      customInput.style.width = "100%";
      if (opts.length > 0) {
        const optWrap = document.createElement("div");
        optWrap.style.cssText = "display:flex;flex-wrap:wrap;gap:6px;";
        for (const o of opts) {
          const b = document.createElement("button");
          b.type = "button";
          b.className = "oc-btn-neutral";
          b.textContent = o.label;
          b.onclick = () => {
            void shell.respondClarify(liveReq.id, o.id);
            store.toast("Answer submitted", "success");
          };
          optWrap.appendChild(b);
        }
        card.appendChild(optWrap);
      }
      if (liveReq.allowCustom !== false) card.appendChild(customInput);
      const actions = document.createElement("div");
      actions.className = "oc-dock-actions";
      const dismiss = document.createElement("button");
      dismiss.type = "button";
      dismiss.className = "oc-btn-neutral";
      dismiss.textContent = "Dismiss";
      dismiss.onclick = () => void shell.cancelRequest(liveReq.id);
      const submit = document.createElement("button");
      submit.type = "button";
      submit.className = "oc-btn-accent";
      submit.textContent = "Submit";
      submit.onclick = () => {
        const ans = customInput.value.trim() || selected;
        void shell.respondClarify(liveReq.id, ans);
        store.toast("Answer submitted", "success");
      };
      actions.append(dismiss, submit);
      card.appendChild(actions);
    } else {
      card.innerHTML = `
        <div class="oc-dock-hdr"><span>${escapeHtml(liveReq.title || "Input requested")}</span></div>
        <div style="font-size:12.5px;color:var(--v2-text-text-muted);">${escapeHtml(liveReq.prompt || "")}</div>
      `;
      const valInput = document.createElement("input");
      valInput.type = "text";
      valInput.className = "oc-select";
      valInput.style.width = "100%";
      valInput.placeholder = "Enter response...";
      card.appendChild(valInput);
      const actions = document.createElement("div");
      actions.className = "oc-dock-actions";
      const dismiss = document.createElement("button");
      dismiss.type = "button";
      dismiss.className = "oc-btn-neutral";
      dismiss.textContent = "Cancel";
      dismiss.onclick = () => void shell.cancelRequest(liveReq.id);
      const submit = document.createElement("button");
      submit.type = "button";
      submit.className = "oc-btn-accent";
      submit.textContent = "Submit";
      submit.onclick = () => {
        void shell.respondForm(liveReq.id, { value: valInput.value.trim() });
        store.toast("Form submitted", "success");
      };
      actions.append(dismiss, submit);
      card.appendChild(actions);
    }
    host.appendChild(card);
    return;
  }

  const box = document.createElement("div");
  box.className = "oc-composer-box";
  box.setAttribute("data-opencode-composer", "1");
  box.dataset.mode = ui.composerMode;

  // Floating mentions (@) or slash (/) popover
  if (ui.composerPopover) {
    const pop = document.createElement("div");
    pop.className = "oc-composer-popover";
    pop.setAttribute("data-opencode-composer-popover", ui.composerPopover.kind);
    const q = ui.composerPopover.query.toLowerCase();
    const items =
      ui.composerPopover.kind === "slash"
        ? [
            { label: "/model", detail: "Select model", run: () => store.set({ paletteOpen: true, composerPopover: null }) },
            { label: "/agent", detail: "Cycle agent", run: () => cycleAgent(store) },
            {
              label: "/compact",
              detail: "Compact session context",
              run: () => {
                const id = st.activeDurableId || st.activeSessionId;
                if (id && typeof shell.compactSession === "function") void shell.compactSession(id);
                store.toast("Compaction requested", "info");
                store.set({ composerPopover: null, composerText: "" });
              },
            },
            { label: "/review", detail: "Toggle review side panel", run: () => store.set((p) => ({ sidePanelOpen: !p.sidePanelOpen, composerPopover: null, composerText: "" })) },
            { label: "/settings", detail: "Open settings", run: () => store.set({ view: "settings", composerPopover: null, composerText: "" }) },
          ].filter((it) => it.label.includes(q) || it.detail.toLowerCase().includes(q))
        : (st.workspaceFiles || []).slice(0, 20)
            .filter((f) => f.toLowerCase().includes(q))
            .slice(0, 8)
            .map((f) => ({
              label: `@${f}`,
              detail: "file",
              run: () => {
                const next = ui.composerText.replace(/@[^\s]*$/, `@${f} `);
                store.set({ composerText: next, composerPopover: null });
              },
            }));

    for (const it of items) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "oc-popover-item";
      btn.innerHTML = `<span>${escapeHtml(it.label)}</span><span style="font-size:11.5px;color:var(--v2-text-text-faint);">${escapeHtml(it.detail)}</span>`;
      btn.onclick = it.run;
      pop.appendChild(btn);
    }
    if (items.length > 0) box.appendChild(pop);
  }

  // Attachment chips row if any
  if (ui.composerAttachments.length > 0) {
    const attRow = document.createElement("div");
    attRow.className = "oc-composer-chips";
    for (const att of ui.composerAttachments) {
      const chip = document.createElement("span");
      chip.className = "oc-chip-btn";
      chip.style.background = "var(--v2-background-bg-layer-02)";
      chip.innerHTML = `${iconSvg("file-document", 13)}<span>${escapeHtml(att.name)}</span>`;
      const rm = document.createElement("button");
      rm.type = "button";
      rm.style.cssText = "border:0;background:transparent;color:inherit;cursor:pointer;padding:0;display:inline-flex;";
      rm.innerHTML = iconSvg("close", 12);
      rm.onclick = () =>
        store.set({ composerAttachments: ui.composerAttachments.filter((a) => a.id !== att.id) });
      chip.appendChild(rm);
      attRow.appendChild(chip);
    }
    box.appendChild(attRow);
  }

  const textarea = document.createElement("textarea");
  textarea.className = "oc-composer-input";
  textarea.rows = 1;
  textarea.placeholder =
    ui.composerMode === "shell"
      ? "Run shell command... (Esc to exit shell mode)"
      : "Ask anything, / for commands, @ for context...";
  textarea.value = ui.composerText;
  textarea.setAttribute("aria-label", "Message composer");

  const doSubmit = async () => {
    const text = textarea.value.trim();
    if (!text) return;
    if (st.streaming && st.activeRunId && typeof shell.steerRun === "function") {
      store.set({ composerText: "", composerPopover: null });
      await shell.steerRun(st.activeRunId, text, ui.followUpBehavior);
      store.toast(ui.followUpBehavior === "steer" ? "Steering sent" : "Follow-up queued", "info");
      return;
    }
    const prompt = ui.composerMode === "shell" ? `! ${text}` : text;
    store.set({ composerText: "", composerPopover: null, composerAttachments: [] });
    if (onAfterSend) onAfterSend();
    await shell.sendPrompt(prompt, {
      harness: st.activeHarness,
      cwd: st.cwd,
      model: st.activeModel || undefined,
      sessionPath: st.activeSessionPath || undefined,
      durableConversationId: st.activeDurableId || undefined,
      interactive: true,
    });
  };
  textarea.oninput = () => {
    const val = textarea.value;
    let pop: OpenCodeUIState["composerPopover"] = null;
    const slashMatch = val.match(/^\/([^\s]*)$/);
    const mentionMatch = val.match(/@([^\s]*)$/);
    if (slashMatch) pop = { kind: "slash", query: slashMatch[1] };
    else if (mentionMatch) pop = { kind: "mention", query: mentionMatch[1] };
    store.set({ composerText: val, composerPopover: pop });
  };

  textarea.onkeydown = (e) => {
    if (e.key === "Escape") {
      if (ui.composerPopover) {
        e.preventDefault();
        store.set({ composerPopover: null });
        return;
      }
      if (ui.composerMode === "shell") {
        e.preventDefault();
        store.set({ composerMode: "normal" });
        return;
      }
      if (st.streaming) {
        e.preventDefault();
        void shell.stopRun(st.activeRunId || undefined);
      }
      return;
    }
    if (e.key === "!" && textarea.value === "" && ui.composerMode === "normal") {
      e.preventDefault();
      store.set({ composerMode: "shell" });
      return;
    }
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      void doSubmit();
    }
  };

  box.appendChild(textarea);

  // Composer footer: attach (+), agent chip, model chip, variant chip, send/stop button
  const footer = document.createElement("div");
  footer.className = "oc-composer-footer";

  const leftChips = document.createElement("div");
  leftChips.className = "oc-composer-chips";

  const fileInput = document.createElement("input");
  fileInput.type = "file";
  fileInput.multiple = true;
  fileInput.style.display = "none";
  fileInput.onchange = () => {
    const files = Array.from(fileInput.files || []);
    if (files.length === 0) return;
    store.set({
      composerAttachments: [
        ...store.get().composerAttachments,
        ...files.map((f) => ({ id: `${Date.now()}_${f.name}`, name: f.name })),
      ],
    });
  };
  box.appendChild(fileInput);

  const attachBtn = document.createElement("button");
  attachBtn.type = "button";
  attachBtn.className = "oc-chip-btn";
  attachBtn.title = "Attach file (⌘U)";
  attachBtn.innerHTML = iconSvg("plus", 15);
  attachBtn.onclick = () => fileInput.click();
  leftChips.appendChild(attachBtn);

  if (ui.showAgent) {
    const agentBtn = document.createElement("button");
    agentBtn.type = "button";
    agentBtn.className = "oc-chip-btn";
    agentBtn.setAttribute("data-opencode-agent-chip", ui.composerAgent);
    agentBtn.innerHTML = `<span>${escapeHtml(ui.composerAgent)}</span>${iconSvg("chevron-down", 12)}`;
    agentBtn.onclick = () => cycleAgent(store);
    leftChips.appendChild(agentBtn);
  }

  const activeModelObj = (st.models || []).find((m) => m.id === st.activeModel);
  const modelLabel = activeModelObj
    ? activeModelObj.provider
      ? `${activeModelObj.provider} / ${activeModelObj.model || activeModelObj.id}`
      : activeModelObj.model || activeModelObj.id
    : st.activeModel || "Select model";

  const modelBtn = document.createElement("button");
  modelBtn.type = "button";
  modelBtn.className = "oc-chip-btn";
  modelBtn.setAttribute("data-opencode-model-chip", "1");
  modelBtn.innerHTML = `<span>${escapeHtml(modelLabel)}</span>${iconSvg("chevron-down", 12)}`;
  modelBtn.onclick = () => {
    const models = st.models || [];
    if (models.length === 0) {
      store.toast("No models configured", "info");
      return;
    }
    const idx = models.findIndex((m) => m.id === st.activeModel);
    const next = models[(idx + 1) % models.length];
    shell.setModel(next.id);
  };
  leftChips.appendChild(modelBtn);

  if (ui.composerVariant !== "Default") {
    const varBtn = document.createElement("button");
    varBtn.type = "button";
    varBtn.className = "oc-chip-btn";
    varBtn.setAttribute("data-opencode-variant-chip", ui.composerVariant);
    varBtn.textContent = ui.composerVariant;
    varBtn.onclick = () => cycleVariant(store);
    leftChips.appendChild(varBtn);
  }

  footer.appendChild(leftChips);

  const sendBtn = document.createElement("button");
  sendBtn.type = "button";
  sendBtn.className = "oc-send-btn";
  sendBtn.dataset.ready = String(st.streaming || ui.composerText.trim().length > 0);
  sendBtn.title = st.streaming ? "Stop (Esc)" : "Send (Enter)";
  sendBtn.innerHTML = st.streaming ? iconSvg("stop", 13) : iconSvg("arrow-up", 15);
  sendBtn.onclick = () => {
    if (st.streaming) void shell.stopRun(st.activeRunId || undefined);
    else void doSubmit();
  };
  footer.appendChild(sendBtn);

  box.appendChild(footer);
  host.appendChild(box);
}

export function cycleAgent(store: OpenCodeStore): void {
  const order: Array<"Build" | "Plan" | "Explore" | "Review"> = ["Build", "Plan", "Explore", "Review"];
  const cur = store.get().composerAgent;
  const next = order[(order.indexOf(cur) + 1) % order.length];
  store.set({ composerAgent: next, composerPopover: null });
}

export function cycleVariant(store: OpenCodeStore): void {
  const order: Array<"Default" | "High" | "Max"> = ["Default", "High", "Max"];
  const cur = store.get().composerVariant;
  const next = order[(order.indexOf(cur) + 1) % order.length];
  store.set({ composerVariant: next });
}

export function renderSessionScreen(
  host: HTMLElement,
  shell: PiggyShell,
  store: OpenCodeStore
): void {
  const st = shell.getState();
  const ui = store.get();
  const cwdName = (st.cwd || "workspace").split(/[\\/]/).filter(Boolean).pop() || "workspace";

  host.innerHTML = "";
  const split = document.createElement("div");
  split.className = "oc-session-split";
  split.setAttribute("data-opencode-session", "1");

  const mainCol = document.createElement("div");
  mainCol.className = "oc-session-main";

  // Sticky Session Identity Header
  const hdr = document.createElement("header");
  hdr.className = "oc-session-header";
  hdr.setAttribute("data-opencode-session-header", "1");

  const hdrLeft = document.createElement("div");
  hdrLeft.className = "oc-session-header-left";
  hdrLeft.innerHTML = `
    ${iconSvg("folder", 16)}
    <div style="min-width:0;">
      <h1 class="oc-session-title">${escapeHtml(st.activeSessionTitle || "New Session")}</h1>
      <p class="oc-session-subtitle">${escapeHtml(cwdName)} · ${escapeHtml(st.activeHarness || "pig-opencode")}</p>
    </div>
  `;
  const hdrRight = document.createElement("div");
  hdrRight.className = "oc-session-header-right";

  const reviewBtn = document.createElement("button");
  reviewBtn.type = "button";
  reviewBtn.className = "oc-tb-btn";
  reviewBtn.dataset.active = String(ui.sidePanelOpen);
  reviewBtn.title = "Toggle review side panel (⌘⇧R)";
  reviewBtn.innerHTML = iconSvg("layout-right", 16);
  reviewBtn.onclick = () => store.set((p) => ({ sidePanelOpen: !p.sidePanelOpen }));
  hdrRight.appendChild(reviewBtn);

  const termBtn = document.createElement("button");
  termBtn.type = "button";
  termBtn.className = "oc-tb-btn";
  termBtn.dataset.active = String(ui.bottomPanelOpen);
  termBtn.title = "Toggle terminal (⌘J)";
  termBtn.innerHTML = iconSvg("layout-bottom", 16);
  termBtn.onclick = () => store.set((p) => ({ bottomPanelOpen: !p.bottomPanelOpen }));
  hdrRight.appendChild(termBtn);

  hdr.append(hdrLeft, hdrRight);
  mainCol.appendChild(hdr);

  // Optional in-session timeline search bar (⌘F)
  if (ui.timelineSearchOpen) {
    const sBar = document.createElement("div");
    sBar.style.cssText =
      "display:flex;align-items:center;gap:8px;padding:6px 16px;border-bottom:1px solid var(--v2-border-border-muted);background:var(--v2-background-bg-layer-01);";
    sBar.innerHTML = iconSvg("magnifying-glass", 14);
    const inp = document.createElement("input");
    inp.type = "text";
    inp.value = ui.timelineSearchQuery;
    inp.placeholder = "Find in session...";
    inp.style.cssText = "flex:1;border:0;outline:none;background:transparent;color:var(--v2-text-text-base);font:inherit;";
    inp.oninput = () => store.set({ timelineSearchQuery: inp.value });
    const close = document.createElement("button");
    close.type = "button";
    close.className = "oc-tb-btn";
    close.innerHTML = iconSvg("close", 14);
    close.onclick = () => store.set({ timelineSearchOpen: false, timelineSearchQuery: "" });
    sBar.append(inp, close);
    mainCol.appendChild(sBar);
  }

  // Timeline scroll area
  const scroll = document.createElement("div");
  scroll.className = "oc-timeline-scroll";
  scroll.setAttribute("data-opencode-timeline", "1");

  const timeline = document.createElement("div");
  timeline.className = "oc-timeline";

  const messages = st.messages || [];
  const searchFilter = ui.timelineSearchQuery.trim().toLowerCase();

  for (const msg of messages) {
    if (searchFilter && !(msg.content || "").toLowerCase().includes(searchFilter)) continue;

    if (msg.role === "user") {
      const wrap = document.createElement("div");
      wrap.className = "oc-msg-user-wrap";
      wrap.setAttribute("data-opencode-msg", "user");
      const bubble = document.createElement("div");
      bubble.className = "oc-msg-user-bubble";
      const span = document.createElement("span");
      span.textContent = msg.content || "";
      const more = document.createElement("button");
      more.type = "button";
      more.className = "oc-msg-more";
      more.setAttribute("aria-label", "More actions");
      more.title = "Copy or revert to this turn";
      more.innerHTML = iconSvg("dot-grid", 14);
      more.onclick = () => {
        const convId = st.activeDurableId || st.activeSessionId;
        if (convId && msg.entryId && typeof shell.revertTurn === "function") {
          void shell.revertTurn(convId, msg.entryId);
          store.toast("Reverted to turn", "info");
        } else {
          navigator.clipboard?.writeText(msg.content || "").catch(() => {});
          store.toast("Message copied", "success");
        }
      };
      bubble.append(span, more);
      wrap.appendChild(bubble);

      const meta = document.createElement("div");
      meta.className = "oc-msg-user-meta";
      const activeM = (st.models || []).find((m) => m.id === st.activeModel);
      const mLabel = activeM?.model || activeM?.id || st.activeModel || "Model";
      meta.innerHTML = `<span>${escapeHtml(mLabel)}</span><span>${escapeHtml(ui.composerVariant === "Default" ? "Balanced" : ui.composerVariant)}</span>`;
      wrap.appendChild(meta);
      timeline.appendChild(wrap);
      continue;
    }
    if (msg.role === "system" || msg.kind === "notice" || msg.kind === "compaction" || msg.kind === "error" || msg.kind === "retry") {
      const notice = document.createElement("div");
      notice.setAttribute("data-opencode-msg", msg.kind || "notice");
      const isErr = msg.kind === "error";
      const isRetry = msg.kind === "retry";
      notice.style.cssText = isErr
        ? "font-size:12.5px;color:var(--v2-state-fg-danger);background:var(--v2-state-bg-danger);border:1px solid var(--v2-state-border-danger);border-radius:8px;padding:8px 12px;"
        : isRetry
          ? "font-size:12.5px;color:var(--v2-state-fg-warning);background:var(--v2-state-bg-warning);border:1px solid var(--v2-state-border-warning);border-radius:8px;padding:8px 12px;"
          : "font-size:12px;color:var(--v2-text-text-faint);padding:4px 0;border-top:1px solid var(--v2-border-border-muted);";
      notice.textContent =
        isRetry && msg.retry
          ? `Retrying (attempt ${msg.retry.attempt})${msg.retry.message ? `: ${msg.retry.message}` : ""}`
          : msg.content || "";
      timeline.appendChild(notice);
      continue;
    }
    // Assistant message: optional thinking block, grouped tool calls, markdown body, copy action
    const asst = document.createElement("div");
    asst.className = "oc-msg-assistant";
    asst.setAttribute("data-opencode-msg", "assistant");

    if (msg.thinking && msg.thinking.trim()) {
      const tWrap = document.createElement("div");
      tWrap.setAttribute("data-opencode-thought", "1");
      const tBtn = document.createElement("button");
      tBtn.type = "button";
      tBtn.className = "oc-group-summary";
      tBtn.innerHTML = `<strong>Thinking</strong> ${iconSvg("chevron-down", 12)}`;
      const tBody = document.createElement("div");
      tBody.style.cssText =
        "display:none;margin-top:4px;padding:8px 10px;border-radius:6px;background:var(--v2-background-bg-layer-01);color:var(--v2-text-text-muted);font-size:12.5px;white-space:pre-wrap;";
      tBody.textContent = msg.thinking;
      tBtn.onclick = () => {
        tBody.style.display = tBody.style.display === "none" ? "block" : "none";
      };
      tWrap.append(tBtn, tBody);
      asst.appendChild(tWrap);
    }

    if (msg.toolCalls && msg.toolCalls.length > 0) {
      for (const node of renderGroupedToolCalls(msg.toolCalls, store)) {
        asst.appendChild(node);
      }
    }

    if (msg.content && msg.content.trim()) {
      const md = document.createElement("div");
      md.innerHTML = renderMarkdownLite(msg.content);
      asst.appendChild(md);

      const actions = document.createElement("div");
      actions.className = "oc-msg-actions";
      const copyBtn = document.createElement("button");
      copyBtn.type = "button";
      copyBtn.className = "oc-tb-btn";
      copyBtn.title = "Copy response";
      copyBtn.innerHTML = iconSvg("copy", 14);
      copyBtn.onclick = () => {
        navigator.clipboard?.writeText(msg.content || "").catch(() => {});
        store.toast("Response copied", "success");
      };
      actions.appendChild(copyBtn);
      if (msg.tokens && (msg.tokens.input || msg.tokens.output)) {
        const usage = document.createElement("span");
        usage.setAttribute("data-opencode-msg-usage", "1");
        usage.style.cssText = "font-size:11.5px;color:var(--v2-text-text-faint);font-variant-numeric:tabular-nums;";
        const costTxt = typeof msg.cost === "number" && msg.cost > 0 ? ` · $${msg.cost.toFixed(4)}` : "";
        usage.textContent = `${msg.tokens.input || 0} in / ${msg.tokens.output || 0} out${costTxt}`;
        actions.appendChild(usage);
      }
      asst.appendChild(actions);
    }
    timeline.appendChild(asst);
  }

  // Turn diff summary at end of timeline when gitDiff is non-empty
  if (st.gitDiff && st.gitDiff.trim() && messages.length > 0) {
    const fileHeaders = st.gitDiff
      .split("\n")
      .filter((l) => l.startsWith("diff --git "))
      .map((l) => l.split(" b/")[1] || l);
    if (fileHeaders.length > 0) {
      const td = document.createElement("div");
      td.className = "oc-turn-diff";
      td.setAttribute("data-opencode-turn-diff", "1");
      td.innerHTML = `<div style="font-size:11.5px;font-weight:530;color:var(--v2-text-text-faint);">Changed files (${fileHeaders.length})</div>`;
      for (const f of fileHeaders.slice(0, 5)) {
        const row = document.createElement("div");
        row.className = "oc-turn-diff-row";
        row.innerHTML = `<span>${escapeHtml(f)}</span><span style="color:var(--v2-text-text-accent);font-size:12px;">Review</span>`;
        row.onclick = () => store.set({ sidePanelOpen: true, sidePanelTab: "review" });
        td.appendChild(row);
      }
      timeline.appendChild(td);
    }
  }

  scroll.appendChild(timeline);
  mainCol.appendChild(scroll);

  // Composer region
  const compRegion = document.createElement("div");
  compRegion.className = "oc-composer-region";
  renderComposer(compRegion, shell, store);
  mainCol.appendChild(compRegion);

  // Optional bottom terminal pane (default closed)
  if (ui.bottomPanelOpen) {
    const bottom = document.createElement("div");
    bottom.className = "oc-bottom-pane";
    bottom.setAttribute("data-opencode-bottom-pane", "1");
    bottom.innerHTML = `
      <div class="oc-side-tabs" style="justify-content:space-between;">
        <span style="display:inline-flex;align-items:center;gap:6px;font-size:12.5px;font-weight:530;">
          ${iconSvg("terminal", 14)} Terminal
        </span>
      </div>
      <div style="padding:12px;font-family:var(--font-family-mono);font-size:12px;color:var(--v2-text-text-muted);">
        Interactive PTY requires Piggy shell PTY endpoint (see SHELL-REQUESTS.md). Use shell mode (⌘⇧X or !) in the composer to run commands.
      </div>
    `;
    mainCol.appendChild(bottom);
  }

  split.appendChild(mainCol);

  // Optional right side panel (Review, Files, Context, Details — default closed)
  if (ui.sidePanelOpen) {
    const side = document.createElement("aside");
    side.className = "oc-side-region";
    side.setAttribute("data-opencode-side-panel", ui.sidePanelTab);

    const tabs = document.createElement("div");
    tabs.className = "oc-side-tabs";
    for (const t of ["review", "files", "context", "details"] as const) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "oc-tb-btn";
      btn.dataset.active = String(ui.sidePanelTab === t);
      btn.textContent = t.charAt(0).toUpperCase() + t.slice(1);
      btn.onclick = () => store.set({ sidePanelTab: t });
      tabs.appendChild(btn);
    }
    side.appendChild(tabs);

    const content = document.createElement("div");
    content.style.cssText = "flex:1;min-height:0;overflow-y:auto;padding:12px;";
    if (ui.sidePanelTab === "review") {
      const gitBar = document.createElement("div");
      gitBar.setAttribute("data-opencode-review-git-bar", "1");
      gitBar.style.cssText = "display:flex;gap:6px;flex-wrap:wrap;margin-bottom:10px;";
      const mkGitBtn = (label: string, fn: () => Promise<unknown>) => {
        const b = document.createElement("button");
        b.type = "button";
        b.className = "oc-btn-neutral";
        b.textContent = label;
        b.onclick = () => {
          void fn().then(() => store.toast(`Git: ${label}`, "success"));
        };
        return b;
      };
      if (typeof shell.gitStage === "function") gitBar.appendChild(mkGitBtn("Stage all", () => shell.gitStage(".")));
      if (typeof shell.gitUnstage === "function") gitBar.appendChild(mkGitBtn("Unstage all", () => shell.gitUnstage(".")));
      if (typeof shell.gitDiscard === "function") gitBar.appendChild(mkGitBtn("Discard", () => shell.gitDiscard(".")));
      if (typeof shell.gitCommit === "function") {
        gitBar.appendChild(
          mkGitBtn("Commit", () => {
            const m = window.prompt("Commit message:");
            if (!m) return Promise.resolve();
            return shell.gitCommit(m, { stageAll: true });
          })
        );
      }
      content.appendChild(gitBar);
      const diffWrap = document.createElement("div");
      diffWrap.innerHTML = st.gitDiff
        ? `<pre style="margin:0;font-family:var(--font-family-mono);font-size:12px;white-space:pre-wrap;">${escapeHtml(st.gitDiff)}</pre>`
        : `<div style="color:var(--v2-text-text-faint);font-size:12.5px;">No uncommitted changes.</div>`;
      content.appendChild(diffWrap);
    } else if (ui.sidePanelTab === "files") {
      for (const f of (st.workspaceFiles || []).slice(0, 80)) {
        const row = document.createElement("button");
        row.type = "button";
        row.className = "oc-sidebar-action";
        row.innerHTML = `${iconSvg("file-document", 14)}<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(f)}</span>`;
        row.onclick = () => void shell.selectFile(f);
        content.appendChild(row);
      }
    } else if (ui.sidePanelTab === "context") {
      content.innerHTML = `<div style="font-size:12.5px;color:var(--v2-text-text-muted);">Messages: ${messages.length}<br/>Model: ${escapeHtml(st.activeModel || "default")}<br/>Harness: ${escapeHtml(st.activeHarness)}</div>`;
    } else {
      content.innerHTML = `<div style="font-size:12.5px;color:var(--v2-text-text-muted);">Session ID: ${escapeHtml(st.activeSessionId || "draft")}<br/>Working dir: ${escapeHtml(st.cwd)}</div>`;
    }
    side.appendChild(content);
    split.appendChild(side);
  }

  host.appendChild(split);
}
