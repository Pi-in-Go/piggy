// Chat transcript & composer rendering for the Hermes Desktop skin.
// Implements:
// - Sticky user bubbles, inter-agent inbound notices, inline stop button
// - Assistant markdown prose, code blocks, GFM tables, response action bar
// - Thinking/Reasoning accordion disclosure
// - Quiet scaffold rows for folded consecutive read/search tool runs (`Explored N files`)
// - Tool card variants: file edit diff (+N/-M), terminal/command, web/browser, memory-legendary, generic
// - System slash output, steer note, background result, content refused, structured ErrorCard
// - PendingApprovalStack (Allow once, Session, Always, Deny + keyboard shortcuts)
// - Composer dock: collapsible status stack, prompt queue, attachment chips, model & reasoning pills,
//   @ / trigger completions, Up/Down prompt history, Esc cancel, send/stop/queue morphing.

import { escapeHtml, type ChatMessage, type PiggyShell, type ShellState } from "@piggy/app/v1/web";
import { ICONS } from "./icons";
import type { HermesStore } from "./state";

const READ_SEARCH_TOOLS = new Set([
  "read",
  "read_file",
  "list_files",
  "search_files",
  "glob",
  "grep",
  "web_search",
  "web_extract",
  "session_search_recall",
]);

const EDIT_TOOLS = new Set(["edit", "edit_file", "write", "write_file", "patch", "apply_patch"]);
const TERMINAL_TOOLS = new Set(["bash", "terminal", "execute_code", "shell", "run_command"]);
const MEMORY_TOOLS = new Set(["memory", "memory_write", "save_memory", "skill_write"]);

function toolVariant(name: string): "edit" | "terminal" | "memory" | "web" | "explore" | "generic" {
  const n = name.toLowerCase();
  if (EDIT_TOOLS.has(n)) return "edit";
  if (TERMINAL_TOOLS.has(n)) return "terminal";
  if (MEMORY_TOOLS.has(n) || n.includes("memory")) return "memory";
  if (n.startsWith("browser_") || n.startsWith("web_")) return "web";
  if (READ_SEARCH_TOOLS.has(n)) return "explore";
  return "generic";
}

function summarizeToolCall(tc: { name: string; input?: string }): string {
  const n = tc.name;
  let target = "";
  if (tc.input) {
    try {
      const parsed = JSON.parse(tc.input);
      target = parsed.path || parsed.file_path || parsed.command || parsed.query || parsed.pattern || parsed.url || "";
    } catch {
      target = tc.input.slice(0, 72);
    }
  }
  const clean = String(target).replace(/\s+/g, " ").trim();
  const short = clean.length > 68 ? clean.slice(0, 65) + "…" : clean;
  return short ? `${n} · ${short}` : n;
}

function renderSimpleMarkdown(raw: string): string {
  const text = String(raw || "");
  if (!text) return "";
  // Extract fenced code blocks first so their contents stay verbatim.
  const blocks: string[] = [];
  const placeholder = (i: number) => `@@CODE_BLOCK_${i}@@`;
  const stripped = text.replace(/```([a-zA-Z0-9_-]*)\n([\s\S]*?)```/g, (_m, lang, code) => {
    const idx = blocks.length;
    blocks.push(`<pre data-lang="${escapeHtml(lang || "text")}"><code>${escapeHtml(code.replace(/\n$/, ""))}</code></pre>`);
    return placeholder(idx);
  });

  const paragraphs = stripped.split(/\n{2,}/).map((para) => {
    const trimmed = para.trim();
    if (!trimmed) return "";
    if (/^@@CODE_BLOCK_\d+@@$/.test(trimmed)) return trimmed;
    // Basic GFM table detection
    if (trimmed.includes("|") && trimmed.split("\n").length >= 2 && /^\|?[\s:-]+\|/.test(trimmed.split("\n")[1])) {
      const rows = trimmed.split("\n").filter((r) => r.trim());
      const headers = rows[0].split("|").map((c) => c.trim()).filter(Boolean);
      const bodyRows = rows.slice(2).map((r) => r.split("|").map((c) => c.trim()).filter(Boolean));
      return `<div style="overflow-x:auto;margin:6px 0;"><table style="border-collapse:collapse;width:100%;font-size:0.75rem;"><thead><tr>${headers
        .map((h) => `<th style="text-align:left;padding:4px 8px;border:1px solid var(--dt-border);background:var(--dt-card);">${escapeHtml(h)}</th>`)
        .join("")}</tr></thead><tbody>${bodyRows
        .map(
          (cols) =>
            `<tr>${cols
              .map((c) => `<td style="padding:4px 8px;border:1px solid var(--dt-border);">${escapeHtml(c)}</td>`)
              .join("")}</tr>`
        )
        .join("")}</tbody></table></div>`;
    }
    let html = escapeHtml(trimmed)
      .replace(/`([^`]+)`/g, "<code>$1</code>")
      .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
      .replace(/\*([^*]+)\*/g, "<em>$1</em>")
      .replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noopener" style="color:var(--dt-primary);text-decoration:underline;">$1</a>')
      .replace(/\n/g, "<br>");
    return `<p>${html}</p>`;
  });

  let joined = paragraphs.filter(Boolean).join("");
  blocks.forEach((b, idx) => {
    joined = joined.replace(placeholder(idx), b);
  });
  return joined;
}

function renderToolOutputBody(tc: { name: string; input?: string; output?: string }, variant: string, hideDiffs: boolean): string {
  const out = tc.output || "";
  if (variant === "edit" && !hideDiffs && (out.includes("\n+") || out.includes("\n-") || (tc.input && tc.input.includes("old")))) {
    const lines = (out || tc.input || "").split("\n").slice(0, 80);
    return lines
      .map((line) => {
        if (line.startsWith("+") && !line.startsWith("+++")) {
          return `<span class="hd-diff-add">${escapeHtml(line)}</span>`;
        }
        if (line.startsWith("-") && !line.startsWith("---")) {
          return `<span class="hd-diff-del">${escapeHtml(line)}</span>`;
        }
        return `<span>${escapeHtml(line)}\n</span>`;
      })
      .join("");
  }
  const parts: string[] = [];
  if (tc.input) parts.push(`Arguments:\n${tc.input}`);
  if (out) parts.push(`Output:\n${out}`);
  return escapeHtml(parts.join("\n\n") || "(no output)");
}

export function renderChatPane(
  container: HTMLElement,
  shell: PiggyShell,
  shellState: ShellState,
  store: HermesStore
): void {
  const s = store.get();
  container.innerHTML = "";
  container.className = "hd-chat-pane";
  container.setAttribute("data-hermes-chat", "1");

  // Optional Find-in-page bar (Cmd+F)
  if (s.findBarOpen) {
    const findBar = document.createElement("div");
    findBar.className = "hd-find-bar";
    findBar.setAttribute("data-hermes-find-bar", "1");
    const inp = document.createElement("input");
    inp.type = "text";
    inp.className = "hd-search-input";
    inp.style.width = "180px";
    inp.placeholder = "Find in transcript…";
    inp.value = s.findQuery;
    inp.oninput = () => store.set({ findQuery: inp.value });
    inp.onkeydown = (e) => {
      if (e.key === "Escape") store.set({ findBarOpen: false, findQuery: "" });
    };
    const matchCount = s.findQuery.trim()
      ? shellState.messages.filter((m) =>
          (m.content || "").toLowerCase().includes(s.findQuery.trim().toLowerCase())
        ).length
      : 0;
    const countSpan = document.createElement("span");
    countSpan.style.cssText = "font-size:0.6875rem;color:var(--ui-text-tertiary);";
    countSpan.textContent = s.findQuery.trim() ? `${matchCount} match${matchCount === 1 ? "" : "es"}` : "";
    const closeBtn = document.createElement("button");
    closeBtn.type = "button";
    closeBtn.className = "hd-icon-btn";
    closeBtn.innerHTML = ICONS.close(12);
    closeBtn.onclick = () => store.set({ findBarOpen: false, findQuery: "" });
    findBar.append(inp, countSpan, closeBtn);
    container.appendChild(findBar);
    setTimeout(() => inp.focus(), 0);
  }

  // Transcript scroll viewport
  const scroll = document.createElement("div");
  scroll.className = "hd-transcript-scroll";
  scroll.setAttribute("data-hermes-transcript", "1");

  const threadCol = document.createElement("div");
  threadCol.className = "hd-thread-col";

  const messages = shellState.messages || [];
  if (messages.length === 0) {
    // Upstream empty new-session view is a clean open canvas above the full-width composer.
    const empty = document.createElement("div");
    empty.setAttribute("data-hermes-empty", "1");
    empty.style.cssText = "flex:1;min-height:0;";
    threadCol.appendChild(empty);
  } else {
    const queryLower = s.findBarOpen && s.findQuery.trim() ? s.findQuery.trim().toLowerCase() : "";
    for (let i = 0; i < messages.length; i++) {
      const msg = messages[i];
      if (queryLower && !(msg.content || "").toLowerCase().includes(queryLower)) {
        continue;
      }
      threadCol.appendChild(renderMessageItem(msg, i, shell, shellState, store));
    }
  }

  // Streaming / Loading indicator
  if (shellState.streaming) {
    const loading = document.createElement("div");
    loading.className = "hd-scaffold-row";
    loading.setAttribute("data-hermes-loading", "1");
    loading.innerHTML = `${ICONS.sparkles(13)}<span>Agent is working…</span>`;
    threadCol.appendChild(loading);
  }

  scroll.appendChild(threadCol);
  container.appendChild(scroll);

  // Scroll-to-bottom floating pill when scrolled up
  const scrollBtn = document.createElement("button");
  scrollBtn.type = "button";
  scrollBtn.className = "hd-scroll-bottom-btn";
  scrollBtn.setAttribute("data-hermes-scroll-bottom", "1");
  scrollBtn.style.display = "none";
  scrollBtn.innerHTML = `${ICONS.arrowDown(12)}<span>Scroll to bottom</span>`;
  scrollBtn.onclick = () => {
    scroll.scrollTop = scroll.scrollHeight;
    scrollBtn.style.display = "none";
  };
  scroll.onscroll = () => {
    const dist = scroll.scrollHeight - scroll.scrollTop - scroll.clientHeight;
    scrollBtn.style.display = dist > 80 ? "inline-flex" : "none";
  };
  container.appendChild(scrollBtn);

  // Pending Approval / Clarify / Form Stack wired to live PiggyShell interactive API
  const shellPending =
    typeof shell.getPendingRequests === "function"
      ? shell.getPendingRequests()
      : shellState.pendingRequests || [];
  if (shellPending.length > 0 || s.pendingApprovals.length > 0) {
    const stack = document.createElement("section");
    stack.className = "hd-approval-stack";
    stack.setAttribute("data-hermes-approval-stack", "1");

    for (const req of shellPending) {
      const card = document.createElement("div");
      card.className = req.kind === "approval" ? "hd-approval-card" : "hd-clarify-card";
      card.setAttribute("data-request-id", req.id);
      card.setAttribute("data-request-kind", req.kind);

      const titleText = req.title || (req.kind === "approval" ? `Approve ${req.toolName || "action"}` : "Input requested");
      const detailText = req.prompt || req.toolArgs || "";
      card.innerHTML = `
        <div style="display:flex;align-items:center;gap:6px;font-size:0.75rem;font-weight:600;">
          ${req.kind === "approval" ? ICONS.shield(14) : ICONS.message(14)}
          <span>${escapeHtml(titleText)}</span>
        </div>
        ${
          detailText
            ? `<pre style="margin:0;padding:6px 8px;border-radius:4px;background:var(--dt-card);border:1px solid var(--dt-border);font-family:var(--dt-font-mono);font-size:0.72rem;overflow-x:auto;">${escapeHtml(
                detailText
              )}</pre>`
            : ""
        }
      `;

      if (req.kind === "approval") {
        const reasonInput = document.createElement("input");
        reasonInput.type = "text";
        reasonInput.className = "hd-search-input";
        reasonInput.style.cssText =
          "border:1px solid var(--dt-border);border-radius:4px;padding:4px 8px;background:var(--dt-input);font-size:0.72rem;";
        reasonInput.placeholder = "Optional deny reason (max 500 chars)…";
        reasonInput.maxLength = 500;

        const actions = document.createElement("div");
        actions.className = "hd-approval-actions";
        for (const [label, choice, cls] of [
          ["Allow once", "once", "hd-btn hd-btn-primary"],
          ["Allow session", "session", "hd-btn"],
          ["Always", "always", "hd-btn"],
          ["Deny", "deny", "hd-btn hd-btn-danger"],
        ] as const) {
          const b = document.createElement("button");
          b.type = "button";
          b.className = cls;
          b.textContent = label;
          b.onclick = () => {
            void shell.respondApproval(req.id, choice, choice === "deny" ? reasonInput.value.trim() || undefined : undefined);
          };
          actions.appendChild(b);
        }
        card.append(reasonInput, actions);
      } else if (req.kind === "clarify" || req.kind === "question") {
        const actions = document.createElement("div");
        actions.className = "hd-approval-actions";
        for (const opt of req.options || []) {
          const b = document.createElement("button");
          b.type = "button";
          b.className = "hd-btn";
          b.textContent = opt.label;
          b.onclick = () => void shell.respondClarify(req.id, opt.id || opt.label);
          actions.appendChild(b);
        }
        const freeInput = document.createElement("input");
        freeInput.type = "text";
        freeInput.className = "hd-search-input";
        freeInput.style.cssText =
          "border:1px solid var(--dt-border);border-radius:4px;padding:4px 8px;background:var(--dt-input);font-size:0.72rem;flex:1;";
        freeInput.placeholder = "Type your answer…";
        freeInput.onkeydown = (e) => {
          if (e.key === "Enter" && freeInput.value.trim()) {
            void shell.respondClarify(req.id, freeInput.value.trim());
          }
        };
        const sendAns = document.createElement("button");
        sendAns.type = "button";
        sendAns.className = "hd-btn hd-btn-primary";
        sendAns.textContent = "Submit";
        sendAns.onclick = () => void shell.respondClarify(req.id, freeInput.value.trim());
        const skipBtn = document.createElement("button");
        skipBtn.type = "button";
        skipBtn.className = "hd-btn";
        skipBtn.textContent = "Skip";
        skipBtn.onclick = () => void shell.cancelRequest(req.id);
        actions.append(freeInput, sendAns, skipBtn);
        card.appendChild(actions);
      } else {
        // Form / elicitation request
        const formInput = document.createElement("input");
        formInput.type = "text";
        formInput.className = "hd-search-input";
        formInput.style.cssText =
          "border:1px solid var(--dt-border);border-radius:4px;padding:4px 8px;background:var(--dt-input);font-size:0.72rem;";
        formInput.placeholder = "Enter JSON or value…";
        const actions = document.createElement("div");
        actions.className = "hd-approval-actions";
        const submitForm = document.createElement("button");
        submitForm.type = "button";
        submitForm.className = "hd-btn hd-btn-primary";
        submitForm.textContent = "Submit Form";
        submitForm.onclick = () => {
          let vals: Record<string, unknown> = { value: formInput.value };
          try {
            const parsed = JSON.parse(formInput.value);
            if (parsed && typeof parsed === "object") vals = parsed as Record<string, unknown>;
          } catch {}
          void shell.respondForm(req.id, vals);
        };
        const cancelBtn = document.createElement("button");
        cancelBtn.type = "button";
        cancelBtn.className = "hd-btn";
        cancelBtn.textContent = "Cancel";
        cancelBtn.onclick = () => void shell.cancelRequest(req.id);
        actions.append(submitForm, cancelBtn);
        card.append(formInput, actions);
      }
      stack.appendChild(card);
    }

    for (const req of s.pendingApprovals) {
      const card = document.createElement("div");
      card.className = "hd-approval-card";
      card.innerHTML = `
        <div style="display:flex;align-items:center;gap:6px;font-size:0.75rem;font-weight:600;">
          ${ICONS.shield(14)}
          <span>${escapeHtml(req.title)}</span>
        </div>
        <pre style="margin:0;padding:6px 8px;border-radius:4px;background:var(--dt-card);border:1px solid var(--dt-border);font-family:var(--dt-font-mono);font-size:0.72rem;overflow-x:auto;">${escapeHtml(req.command)}</pre>
      `;
      const actions = document.createElement("div");
      actions.className = "hd-approval-actions";
      const respond = (choice: string) => {
        store.set({ pendingApprovals: store.get().pendingApprovals.filter((r) => r.id !== req.id) });
        store.notify(`Approval "${req.title}": ${choice}`);
      };
      for (const [label, choice, cls] of [
        ["Allow once", "once", "hd-btn hd-btn-primary"],
        ["Allow session", "session", "hd-btn"],
        ["Always", "always", "hd-btn"],
        ["Deny", "deny", "hd-btn hd-btn-danger"],
      ] as const) {
        const b = document.createElement("button");
        b.type = "button";
        b.className = cls;
        b.textContent = label;
        b.onclick = () => respond(choice);
        actions.appendChild(b);
      }
      card.appendChild(actions);
      stack.appendChild(card);
    }
    container.appendChild(stack);
  }
  // Composer Dock
  container.appendChild(renderComposerDock(shell, shellState, store));

  // Keep transcript scrolled to bottom on new messages
  requestAnimationFrame(() => {
    scroll.scrollTop = scroll.scrollHeight;
  });
}

function renderMessageItem(
  msg: ChatMessage,
  idx: number,
  shell: PiggyShell,
  shellState: ShellState,
  store: HermesStore
): HTMLElement {
  const s = store.get();

  // System, error, retry, compaction, notice messages
  if (msg.role === "system" || msg.kind === "error" || msg.kind === "retry" || msg.kind === "compaction" || msg.kind === "notice") {
    const isErr = msg.kind === "error" || /error|failed|exception|rate.?limit/i.test(msg.content);
    if (isErr) {
      const card = document.createElement("div");
      card.className = "hd-error-card";
      card.setAttribute("data-hermes-error-card", "1");
      card.innerHTML = `
        <div style="display:flex;align-items:center;gap:6px;font-weight:600;color:var(--dt-destructive);">
          ${ICONS.alert(14)}<span>Turn error</span>
        </div>
        <div>${escapeHtml(msg.content)}</div>
      `;
      const row = document.createElement("div");
      row.style.cssText = "display:flex;gap:6px;margin-top:2px;";
      const retryBtn = document.createElement("button");
      retryBtn.type = "button";
      retryBtn.className = "hd-btn";
      retryBtn.textContent = "Retry";
      retryBtn.onclick = () => {
        const lastUser = [...shellState.messages].reverse().find((m) => m.role === "user");
        if (lastUser) shell.sendPrompt(lastUser.content);
      };
      const switchModelBtn = document.createElement("button");
      switchModelBtn.type = "button";
      switchModelBtn.className = "hd-btn";
      switchModelBtn.textContent = "Switch model";
      switchModelBtn.onclick = () => store.set({ overlay: "model-picker" });
      row.append(retryBtn, switchModelBtn);
      card.appendChild(row);
      return card;
    }
    const note = document.createElement("div");
    note.className = "hd-system-note";
    note.setAttribute("data-role", "system");
    note.innerHTML = `${ICONS.compass(13)}<div>${renderSimpleMarkdown(msg.content)}</div>`;
    return note;
  }

  // User message bubble (sticky)
  if (msg.role === "user") {
    const wrap = document.createElement("div");
    wrap.className = "hd-user-turn";
    wrap.setAttribute("data-role", "user");
    wrap.setAttribute("data-message-id", msg.id || String(idx));

    const bubble = document.createElement("div");
    bubble.className = "hd-user-bubble";

    const body = document.createElement("div");
    body.className = "hd-prose";
    body.innerHTML = renderSimpleMarkdown(msg.content);

    const meta = document.createElement("div");
    meta.className = "hd-user-meta";
    const ts = document.createElement("span");
    ts.textContent = msg.timestamp ? new Date(msg.timestamp).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) : "";
    meta.appendChild(ts);

    const rightControls = document.createElement("div");
    rightControls.style.cssText = "display:flex;align-items:center;gap:4px;";
    if (shellState.streaming && idx === shellState.messages.length - 1) {
      const stopBtn = document.createElement("button");
      stopBtn.type = "button";
      stopBtn.className = "hd-icon-btn";
      stopBtn.title = "Stop turn";
      stopBtn.innerHTML = `${ICONS.stop(11)}<span>Stop</span>`;
      stopBtn.onclick = () => shell.stopRun(shellState.activeRunId || undefined);
      rightControls.appendChild(stopBtn);
    }
    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "hd-icon-btn";
    editBtn.textContent = "Edit";
    editBtn.onclick = () => {
      store.set({ draft: msg.content });
      store.notify("Loaded message into composer for edit");
    };
    rightControls.appendChild(editBtn);
    meta.appendChild(rightControls);

    bubble.append(body, meta);
    wrap.appendChild(bubble);
    return wrap;
  }

  // Assistant turn: optional thinking disclosure + folded tool scaffold rows + markdown prose + action bar
  const turn = document.createElement("div");
  turn.className = "hd-assistant-turn";
  turn.setAttribute("data-role", "assistant");
  turn.setAttribute("data-message-id", msg.id || String(idx));

  // 1. Thinking/Reasoning disclosure
  if (msg.thinking && s.showReasoning) {
    const thinkKey = `think:${msg.id || idx}`;
    const isOpen = Boolean(s.expandedThinking[thinkKey]);
    const wrap = document.createElement("div");
    wrap.className = "hd-scaffold-group";
    const row = document.createElement("button");
    row.type = "button";
    row.className = "hd-scaffold-row";
    row.setAttribute("aria-expanded", String(isOpen));
    row.innerHTML = `${isOpen ? ICONS.chevronDown(12) : ICONS.chevronRight(12)} ${ICONS.brain(12)} <span>${
      msg.streaming ? "Thinking…" : "Thought briefly"
    }</span>`;
    row.onclick = () =>
      store.set({ expandedThinking: { ...store.get().expandedThinking, [thinkKey]: !isOpen } });
    wrap.appendChild(row);
    if (isOpen) {
      const pre = document.createElement("div");
      pre.className = "hd-tool-body";
      pre.style.border = "1px solid var(--ui-stroke-tertiary)";
      pre.style.borderRadius = "5px";
      pre.textContent = msg.thinking;
      wrap.appendChild(pre);
    }
    turn.appendChild(wrap);
  }

  // 2. Tool calls with quiet scaffold folding for consecutive read/search calls
  if (msg.toolCalls && msg.toolCalls.length > 0 && s.showToolActivity) {
    const groupWrap = document.createElement("div");
    groupWrap.className = "hd-scaffold-group";
    let tIdx = 0;
    while (tIdx < msg.toolCalls.length) {
      const tc = msg.toolCalls[tIdx];
      const variant = toolVariant(tc.name);

      // Fold consecutive explore (read/search) tool calls into one quiet summary row
      if (variant === "explore") {
        let end = tIdx;
        while (end < msg.toolCalls.length && toolVariant(msg.toolCalls[end].name) === "explore") {
          end++;
        }
        const count = end - tIdx;
        if (count >= 2) {
          const groupKey = `grp:${msg.id || idx}:${tIdx}`;
          const open = Boolean(s.expandedGroups[groupKey]);
          const summaryRow = document.createElement("button");
          summaryRow.type = "button";
          summaryRow.className = "hd-scaffold-row";
          summaryRow.setAttribute("data-hermes-tool-group", "1");
          summaryRow.innerHTML = `${open ? ICONS.chevronDown(12) : ICONS.chevronRight(12)} ${ICONS.search(12)} <span>Explored ${count} files</span>`;
          summaryRow.onclick = () =>
            store.set({ expandedGroups: { ...store.get().expandedGroups, [groupKey]: !open } });
          groupWrap.appendChild(summaryRow);
          if (open) {
            for (let k = tIdx; k < end; k++) {
              groupWrap.appendChild(renderSingleToolCard(msg.toolCalls[k], `${msg.id || idx}:${k}`, store));
            }
          }
          tIdx = end;
          continue;
        }
      }

      groupWrap.appendChild(renderSingleToolCard(tc, `${msg.id || idx}:${tIdx}`, store));
      tIdx++;
    }
    turn.appendChild(groupWrap);
  }

  // 3. Markdown prose
  if (msg.content) {
    const prose = document.createElement("div");
    prose.className = "hd-prose";
    prose.innerHTML = renderSimpleMarkdown(msg.content);
    turn.appendChild(prose);
  }

  // 3b. ChangedFilesCard summary at bottom of settled turn when edit tools ran
  const editedFiles = (msg.toolCalls || [])
    .filter((tc) => toolVariant(tc.name) === "edit")
    .map((tc) => {
      let p = tc.name;
      if (tc.input) {
        try {
          const parsed = JSON.parse(tc.input);
          p = parsed.path || parsed.file_path || p;
        } catch {}
      }
      const lines = (tc.output || "").split("\n");
      const adds = tc.diffStats?.additions ?? lines.filter((l) => l.startsWith("+") && !l.startsWith("+++")).length;
      const dels = tc.diffStats?.deletions ?? lines.filter((l) => l.startsWith("-") && !l.startsWith("---")).length;
      return { path: String(p), adds, dels };
    });
  if (!msg.streaming && editedFiles.length > 0) {
    const cf = document.createElement("div");
    cf.className = "hd-changed-files-card";
    cf.setAttribute("data-hermes-changed-files", "1");
    cf.innerHTML = `<div style="font-weight:600;color:var(--ui-text-secondary);">Changed files (${editedFiles.length})</div>`;
    for (const f of editedFiles) {
      const row = document.createElement("button");
      row.type = "button";
      row.className = "hd-file-row";
      row.innerHTML = `${ICONS.file(12)}<span style="flex:1;overflow:hidden;text-overflow:ellipsis;">${escapeHtml(f.path)}</span><span style="color:var(--ui-green);font-family:var(--dt-font-mono);">+${f.adds}</span><span style="color:var(--ui-red);font-family:var(--dt-font-mono);">-${f.dels}</span>`;
      row.onclick = () => store.set({ rightOpen: true, rightTab: "review" });
      cf.appendChild(row);
    }
    turn.appendChild(cf);
  }
  // 4. Assistant message action bar (Copy, Regenerate, Fork)
  if (!msg.streaming) {
    const actions = document.createElement("div");
    actions.className = "hd-msg-actions";

    const copyBtn = document.createElement("button");
    copyBtn.type = "button";
    copyBtn.className = "hd-icon-btn";
    copyBtn.title = "Copy response";
    copyBtn.innerHTML = `${ICONS.copy(12)}<span>Copy</span>`;
    copyBtn.onclick = () => {
      navigator.clipboard?.writeText(msg.content || "").catch(() => {});
      store.notify("Copied response to clipboard");
    };
    actions.appendChild(copyBtn);

    const regenBtn = document.createElement("button");
    regenBtn.type = "button";
    regenBtn.className = "hd-icon-btn";
    regenBtn.title = "Regenerate";
    regenBtn.innerHTML = `${ICONS.refresh(12)}<span>Regenerate</span>`;
    regenBtn.onclick = () => {
      const prevUser = shellState.messages.slice(0, idx).reverse().find((m) => m.role === "user");
      if (prevUser) shell.sendPrompt(prevUser.content);
    };
    actions.appendChild(regenBtn);

    if (shellState.activeDurableId && msg.entryId) {
      const forkBtn = document.createElement("button");
      forkBtn.type = "button";
      forkBtn.className = "hd-icon-btn";
      forkBtn.title = "Branch in new chat";
      forkBtn.innerHTML = `${ICONS.gitBranch(12)}<span>Branch</span>`;
      forkBtn.onclick = () => {
        void shell.revertTurn(shellState.activeDurableId!, msg.entryId!);
      };
      actions.appendChild(forkBtn);
    }

    // Transcript detail metadata (tokens & cost from new ShellState ChatMessage fields)
    if (msg.tokens || typeof msg.cost === "number") {
      const metaParts: string[] = [];
      if (msg.tokens) {
        const totalTok = (msg.tokens.input || 0) + (msg.tokens.output || 0);
        if (totalTok > 0) metaParts.push(`${totalTok.toLocaleString()} tok`);
      }
      if (typeof msg.cost === "number" && msg.cost > 0) {
        metaParts.push(`$${msg.cost.toFixed(4)}`);
      }
      if (metaParts.length > 0) {
        const metaSpan = document.createElement("span");
        metaSpan.setAttribute("data-hermes-msg-usage", "1");
        metaSpan.style.cssText = "margin-left:auto;font-size:0.6875rem;color:var(--ui-text-quaternary);font-family:var(--dt-font-mono);";
        metaSpan.textContent = metaParts.join(" · ");
        actions.appendChild(metaSpan);
      }
    }

    turn.appendChild(actions);
  }

  return turn;
}

function renderSingleToolCard(
  tc: { id?: string; name: string; input?: string; output?: string; status?: string },
  key: string,
  store: HermesStore
): HTMLElement {
  const s = store.get();
  const lower = tc.name.toLowerCase();

  // Suppress inline todo tool calls (hoisted to status stack)
  if (lower === "todo" || lower === "todo_write") {
    const span = document.createElement("div");
    span.style.display = "none";
    span.setAttribute("data-hermes-todo-hoisted", "1");
    return span;
  }

  // Interactive ClarifyTool card
  if (lower === "clarify" || lower === "ask_user") {
    const card = document.createElement("div");
    card.className = "hd-clarify-card";
    card.setAttribute("data-hermes-clarify-card", "1");
    let question = tc.input || "Clarification requested";
    let choices: string[] = [];
    try {
      const parsed = JSON.parse(tc.input || "{}");
      if (parsed.question) question = String(parsed.question);
      if (Array.isArray(parsed.choices)) choices = parsed.choices.map(String);
    } catch {}
    card.innerHTML = `<div style="font-weight:600;">${escapeHtml(question)}</div>`;
    if (choices.length > 0) {
      const row = document.createElement("div");
      row.style.cssText = "display:flex;flex-wrap:wrap;gap:6px;";
      for (const c of choices) {
        const b = document.createElement("button");
        b.type = "button";
        b.className = "hd-btn";
        b.textContent = c;
        b.onclick = () => store.set({ draft: c });
        row.appendChild(b);
      }
      card.appendChild(row);
    }
    return card;
  }

  const variant = toolVariant(tc.name);
  const open = Boolean(s.expandedTools[key]);
  const isErr = tc.status === "err" || tc.status === "error";
  const isRunning = tc.status === "running";

  const card = document.createElement("div");
  card.className = "hd-tool-card";
  card.setAttribute("data-variant", variant);
  card.setAttribute("data-tool-name", tc.name);

  const header = document.createElement("button");
  header.type = "button";
  header.className = "hd-scaffold-row";
  header.setAttribute("aria-expanded", String(open));

  const icon =
    variant === "terminal"
      ? ICONS.terminal(12)
      : variant === "memory"
      ? ICONS.brain(12)
      : variant === "web"
      ? ICONS.globe(12)
      : variant === "edit"
      ? ICONS.file(12)
      : ICONS.search(12);

  const statusBadge = isRunning
    ? `<span style="margin-left:auto;color:var(--dt-primary);">running</span>`
    : isErr
    ? `<span style="margin-left:auto;color:var(--dt-destructive);">error</span>`
    : `<span style="margin-left:auto;color:var(--ui-text-quaternary);">${ICONS.check(11)}</span>`;

  header.innerHTML = `${open ? ICONS.chevronDown(12) : ICONS.chevronRight(12)} ${icon} <span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(
    summarizeToolCall(tc)
  )}</span>${statusBadge}`;

  header.onclick = () => store.set({ expandedTools: { ...store.get().expandedTools, [key]: !open } });
  card.appendChild(header);

  if (open) {
    const body = document.createElement("div");
    body.className = "hd-tool-body";
    body.innerHTML = renderToolOutputBody(tc, variant, s.hideCodeDiffs);
    card.appendChild(body);
  }
  return card;
}

function renderComposerDock(shell: PiggyShell, shellState: ShellState, store: HermesStore): HTMLElement {
  const s = store.get();
  const dock = document.createElement("div");
  dock.className = "hd-composer-dock";
  dock.setAttribute("data-hermes-composer", "1");

  const inner = document.createElement("div");
  inner.className = "hd-composer-inner";

  // 1. Collapsible ComposerStatusStack drawer (shown only when git diff exists or session has messages)
  const diffLines = (shellState.gitDiff || "").split("\n").filter((l) => l.startsWith("diff --git ")).length;
  if (diffLines > 0 || (shellState.messages || []).length > 0) {
    const stack = document.createElement("div");
    stack.className = "hd-status-stack";
    stack.setAttribute("data-hermes-status-stack", "1");
    const cwdBase = (shellState.cwd || ".").split(/[\\/]/).filter(Boolean).pop() || "workspace";
    const bar = document.createElement("div");
    bar.className = "hd-status-stack-bar";
    bar.innerHTML = `
      <span style="display:inline-flex;align-items:center;gap:6px;">
        ${ICONS.gitBranch(12)}
        <span>${escapeHtml(cwdBase)}</span>
        <span style="color:var(--ui-text-tertiary);">${diffLines > 0 ? `${diffLines} changed` : "clean"}</span>
      </span>
      <span style="display:inline-flex;align-items:center;gap:6px;color:var(--ui-text-tertiary);">
        <span>${escapeHtml(shellState.activeHarness || "pig-hermes")}</span>
        ${s.statusStackExpanded ? ICONS.chevronDown(12) : ICONS.chevronRight(12)}
      </span>
    `;
    bar.onclick = () => store.set({ statusStackExpanded: !store.get().statusStackExpanded });
    stack.appendChild(bar);
    if (s.statusStackExpanded) {
      const detail = document.createElement("div");
      detail.style.cssText =
        "padding:6px 10px;border-top:1px solid var(--ui-stroke-quaternary);display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:0.72rem;";
      detail.innerHTML = `<span style="font-family:var(--dt-font-mono);color:var(--ui-text-tertiary);overflow:hidden;text-overflow:ellipsis;">${escapeHtml(
        shellState.cwd || "."
      )}</span>`;
      const revBtn = document.createElement("button");
      revBtn.type = "button";
      revBtn.className = "hd-btn";
      revBtn.textContent = "Open Review";
      revBtn.onclick = () => store.set({ rightOpen: true, rightTab: "review" });
      detail.appendChild(revBtn);
      stack.appendChild(detail);
    }
    inner.appendChild(stack);
  }
  // 2. Prompt Queue panel (when follow-up prompts are queued while streaming)
  if (s.queue.length > 0) {
    const qBar = document.createElement("div");
    qBar.className = "hd-queue-bar";
    qBar.setAttribute("data-hermes-queue", "1");
    for (const item of s.queue) {
      const row = document.createElement("div");
      row.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";
      row.innerHTML = `<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">Queued: ${escapeHtml(
        item.text
      )}</span>`;
      const rmBtn = document.createElement("button");
      rmBtn.type = "button";
      rmBtn.className = "hd-icon-btn";
      rmBtn.innerHTML = ICONS.close(11);
      rmBtn.onclick = () => store.set({ queue: store.get().queue.filter((q) => q.id !== item.id) });
      row.appendChild(rmBtn);
      qBar.appendChild(row);
    }
    inner.appendChild(qBar);
  }

  // 3. Composer Input Surface
  const surface = document.createElement("div");
  surface.className = "hd-composer-surface";

  // Attachments bar
  if (s.attachments.length > 0) {
    const attBar = document.createElement("div");
    attBar.className = "hd-composer-attachments";
    for (const att of s.attachments) {
      const chip = document.createElement("span");
      chip.className = "hd-chip";
      chip.innerHTML = `${ICONS.paperclip(11)}<span>${escapeHtml(att.label)}</span>`;
      const rm = document.createElement("button");
      rm.type = "button";
      rm.className = "hd-icon-btn";
      rm.style.height = "16px";
      rm.innerHTML = ICONS.close(10);
      rm.onclick = () =>
        store.set({ attachments: store.get().attachments.filter((a) => a.id !== att.id) });
      chip.appendChild(rm);
      attBar.appendChild(chip);
    }
    surface.appendChild(attBar);
  }

  const row = document.createElement("div");
  row.className = "hd-composer-row";

  // Left "+" attachment menu button
  const plusBtn = document.createElement("button");
  plusBtn.type = "button";
  plusBtn.className = "hd-tb-btn";
  plusBtn.title = "Attach context (@file, URL)";
  plusBtn.innerHTML = ICONS.plus(14);
  plusBtn.onclick = (e) => {
    const rect = plusBtn.getBoundingClientRect();
    store.set({
      contextMenu: {
        x: rect.left,
        y: Math.max(12, rect.top - 96),
        items: [
          {
            id: "attach-selected-file",
            label: shellState.selectedFile ? `Attach ${shellState.selectedFile}` : "Attach workspace file (@)",
            onSelect: () => {
              const target = shellState.selectedFile || shellState.workspaceFiles[0];
              if (!target) {
                store.notify("No workspace files available to attach", "warn");
                return;
              }
              store.set({
                attachments: [
                  ...store.get().attachments,
                  { id: String(Date.now()), kind: "file", label: `@${target}`, value: target },
                ],
              });
            },
          },
          {
            id: "attach-url",
            label: "Add URL reference…",
            onSelect: () => {
              const url = window.prompt("Enter URL to attach:");
              if (url && url.trim()) {
                store.set({
                  attachments: [
                    ...store.get().attachments,
                    { id: String(Date.now()), kind: "url", label: url.trim(), value: url.trim() },
                  ],
                });
              }
            },
          },
        ],
      },
    });
    e.stopPropagation();
  };

  // Textarea (upstream wording with PiG's name, never upstream product name)
  const ta = document.createElement("textarea");
  ta.className = "hd-composer-textarea";
  ta.setAttribute("data-hermes-composer-input", "1");
  ta.placeholder = shellState.streaming ? "Send follow-up" : "Give PiG a task";
  ta.rows = 1;
  ta.value = s.draft;
  const autoResize = () => {
    ta.style.height = "auto";
    ta.style.height = Math.min(150, Math.max(26, ta.scrollHeight)) + "px";
  };
  setTimeout(autoResize, 0);

  const submitCurrent = () => {
    const raw = ta.value.trim();
    const curAtts = store.get().attachments;
    if (!raw && curAtts.length === 0) return;

    const prefix = curAtts.map((a) => (a.kind === "file" ? `\`@${a.value}\`` : a.value)).join(" ");
    const fullText = prefix ? `${prefix}\n${raw}`.trim() : raw;

    if (shellState.streaming) {
      if (shellState.activeRunId && typeof shell.steerRun === "function") {
        void shell.steerRun(shellState.activeRunId, fullText, "steer");
        store.set({ draft: "", attachments: [] });
        store.notify("Steered active run");
        return;
      }
      store.set({
        queue: [...store.get().queue, { id: String(Date.now()), text: fullText, createdAt: Date.now() }],
        draft: "",
        attachments: [],
      });
      store.notify("Queued prompt for next turn");
      return;
    }

    const hist = [...store.get().promptHistory, raw].slice(-40);
    store.set({ draft: "", attachments: [], promptHistory: hist, historyIndex: -1 });
    void shell.sendPrompt(fullText, {
      harness: shellState.activeHarness,
      model: shellState.activeModel,
      cwd: shellState.cwd,
      durableConversationId: shellState.activeDurableId || undefined,
      interactive: true,
    });
  };

  ta.oninput = () => {
    store.set({ draft: ta.value });
    autoResize();
  };

  ta.onkeydown = (e) => {
    if (e.isComposing) return;
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      submitCurrent();
      return;
    }
    if (e.key === "Escape" && shellState.streaming) {
      e.preventDefault();
      shell.stopRun(shellState.activeRunId || undefined);
      return;
    }
    // Up/Down prompt history browsing when cursor is on first/last line
    if (e.key === "ArrowUp" && ta.selectionStart === 0 && !ta.value.includes("\n")) {
      const hist = store.get().promptHistory;
      if (hist.length > 0) {
        e.preventDefault();
        const nextIdx = store.get().historyIndex < 0 ? hist.length - 1 : Math.max(0, store.get().historyIndex - 1);
        store.set({ historyIndex: nextIdx, draft: hist[nextIdx] });
      }
    } else if (e.key === "ArrowDown" && store.get().historyIndex >= 0) {
      const hist = store.get().promptHistory;
      e.preventDefault();
      const nextIdx = store.get().historyIndex + 1;
      if (nextIdx >= hist.length) {
        store.set({ historyIndex: -1, draft: "" });
      } else {
        store.set({ historyIndex: nextIdx, draft: hist[nextIdx] });
      }
    }
  };

  // Large paste (> 2400 chars) converts to attachment chip
  ta.onpaste = (e) => {
    const text = e.clipboardData?.getData("text/plain") || "";
    if (text.length > 2400) {
      e.preventDefault();
      store.set({
        attachments: [
          ...store.get().attachments,
          { id: String(Date.now()), kind: "text", label: `Pasted text (${text.length} chars)`, value: text },
        ],
      });
      store.notify("Large paste attached as text chip");
    }
  };

  // Right controls: Upstream-style ghost ModelPill (dim spinner+chevron when unknown, model name when known),
  // ReasoningPill (shown only when model known), Mic, Voice/Send
  const controls = document.createElement("div");
  controls.className = "hd-composer-controls";

  const models = shellState.models || [];
  const activeModelObj = models.find((m) => m.id === shellState.activeModel);
  const hasModel = Boolean(shellState.activeModel && shellState.activeModel.trim());
  const activeModelLabel = activeModelObj?.model || shellState.activeModel || "";

  const modelPill = document.createElement("button");
  modelPill.type = "button";
  modelPill.className = "hd-pill-btn";
  modelPill.setAttribute("aria-label", hasModel ? `Model: ${activeModelLabel}` : "Select model");
  modelPill.setAttribute("data-hermes-model-pill", "1");
  modelPill.innerHTML = hasModel
    ? `<span style="overflow:hidden;text-overflow:ellipsis;">${escapeHtml(activeModelLabel)}</span>${ICONS.chevronDown(10)}`
    : `<span style="opacity:0.5;">⠋</span>${ICONS.chevronDown(10)}`;
  modelPill.onclick = (e) => {
    const rect = modelPill.getBoundingClientRect();
    const items =
      models.length > 0
        ? models.map((m) => ({
            id: `mod:${m.id}`,
            label: m.model || m.id,
            shortcut: m.provider || "",
            checked: m.id === shellState.activeModel,
            onSelect: () => shell.setModel(m.id),
          }))
        : [{ id: "mod:none", label: "Open model picker…", onSelect: () => store.set({ overlay: "model-picker" }) }];
    store.set({
      contextMenu: {
        x: Math.max(8, rect.left - 40),
        y: Math.max(12, rect.top - Math.min(240, items.length * 28 + 16)),
        items,
      },
    });
    e.stopPropagation();
  };
  controls.appendChild(modelPill);

  const effortLabels: Record<string, string> = {
    off: "Off",
    low: "Low",
    medium: "Medium",
    high: "High",
    xhigh: "Max",
  };
  if (hasModel) {
    const reasonPill = document.createElement("button");
    reasonPill.type = "button";
    reasonPill.className = "hd-pill-btn";
    reasonPill.setAttribute("aria-label", `Effort: ${effortLabels[s.reasoningEffort] || s.reasoningEffort}`);
    reasonPill.setAttribute("data-hermes-reasoning-pill", "1");
    reasonPill.innerHTML = `<span>${escapeHtml(effortLabels[s.reasoningEffort] || s.reasoningEffort)}</span>${ICONS.chevronDown(10)}`;
    reasonPill.onclick = (e) => {
      const rect = reasonPill.getBoundingClientRect();
      const levels = ["off", "low", "medium", "high", "xhigh"] as const;
      store.set({
        contextMenu: {
          x: Math.max(8, rect.left - 20),
          y: Math.max(12, rect.top - 160),
          items: levels.map((lvl) => ({
            id: `eff:${lvl}`,
            label: effortLabels[lvl],
            checked: s.reasoningEffort === lvl,
            onSelect: () => store.set({ reasoningEffort: lvl }),
          })),
        },
      });
      e.stopPropagation();
    };
    controls.appendChild(reasonPill);
  }
  const micBtn = document.createElement("button");
  micBtn.type = "button";
  micBtn.className = "hd-tb-btn";
  micBtn.title = "Dictation";
  micBtn.innerHTML = ICONS.mic(14);
  micBtn.onclick = () => store.notify("Voice dictation requires host audio API");
  controls.appendChild(micBtn);

  const sendBtn = document.createElement("button");
  sendBtn.type = "button";
  sendBtn.className = "hd-send-btn";
  const hasPayload = Boolean(s.draft.trim() || s.attachments.length > 0);
  const isStop = shellState.streaming && !hasPayload;
  const isVoiceIdle = !shellState.streaming && !hasPayload;
  sendBtn.setAttribute("data-stop", String(isStop));
  sendBtn.style.borderRadius = isVoiceIdle ? "50%" : "4px";
  if (isVoiceIdle) {
    sendBtn.style.background = "var(--ui-text-quaternary)";
    sendBtn.style.color = "var(--dt-background)";
  }
  sendBtn.title = isStop ? "Stop (Esc)" : isVoiceIdle ? "Start voice conversation" : shellState.streaming ? "Queue message" : "Send (Enter)";
  sendBtn.innerHTML = isStop ? ICONS.stop(12) : isVoiceIdle ? ICONS.voiceWave(14) : ICONS.send(14);
  sendBtn.onclick = () => {
    if (isStop) shell.stopRun(shellState.activeRunId || undefined);
    else if (isVoiceIdle) store.notify("Voice conversation requires host audio API");
    else submitCurrent();
  };
  controls.appendChild(sendBtn);
  // Inline @file and /command completion popover
  surface.style.position = "relative";
  const draftTail = s.draft.split(/\s+/).pop() || "";
  if (draftTail.startsWith("@") && (shellState.workspaceFiles || []).length > 0) {
    const needle = draftTail.slice(1).toLowerCase();
    const matches = (shellState.workspaceFiles || []).filter((f) => f.toLowerCase().includes(needle)).slice(0, 8);
    if (matches.length > 0) {
      const pop = document.createElement("div");
      pop.className = "hd-trigger-popover";
      pop.setAttribute("data-hermes-at-popover", "1");
      for (const f of matches) {
        const b = document.createElement("button");
        b.type = "button";
        b.className = "hd-ctx-item";
        b.textContent = `@${f}`;
        b.onclick = () => {
          const trimmed = s.draft.slice(0, s.draft.length - draftTail.length);
          store.set({
            draft: trimmed,
            attachments: [...store.get().attachments, { id: String(Date.now()), kind: "file", label: `@${f}`, value: f }],
          });
        };
        pop.appendChild(b);
      }
      surface.appendChild(pop);
    }
  } else if (draftTail.startsWith("/") && draftTail.length >= 1) {
    const cmds = [
      { cmd: "/new", desc: "Start a new session" },
      { cmd: "/theme", desc: "Switch theme preset" },
      { cmd: "/settings", desc: "Open settings" },
      { cmd: "/review", desc: "Open git review pane" },
      { cmd: "/terminal", desc: "Toggle bottom terminal" },
    ].filter((c) => c.cmd.startsWith(draftTail.toLowerCase()));
    if (cmds.length > 0) {
      const pop = document.createElement("div");
      pop.className = "hd-trigger-popover";
      pop.setAttribute("data-hermes-slash-popover", "1");
      for (const c of cmds) {
        const b = document.createElement("button");
        b.type = "button";
        b.className = "hd-ctx-item";
        b.innerHTML = `<span>${escapeHtml(c.cmd)}</span><span class="hd-kbd">${escapeHtml(c.desc)}</span>`;
        b.onclick = () => {
          store.set({ draft: "" });
          if (c.cmd === "/new") shell.createDurableConversation({ title: "New session", cwd: shellState.cwd, model: shellState.activeModel });
          else if (c.cmd === "/theme") store.set({ overlay: "palette", palettePage: "theme", paletteQuery: "" });
          else if (c.cmd === "/settings") store.set({ overlay: "settings" });
          else if (c.cmd === "/review") store.set({ rightOpen: true, rightTab: "review" });
          else if (c.cmd === "/terminal") store.set({ terminalOpen: !store.get().terminalOpen });
        };
        pop.appendChild(b);
      }
      surface.appendChild(pop);
    }
  }

  row.append(plusBtn, ta, controls);
  surface.appendChild(row);
  inner.appendChild(surface);
  dock.appendChild(inner);
  return dock;
}
