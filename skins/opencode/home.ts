// Home and New-Session Draft screens for `@piggy/skin-opencode`.

import { escapeHtml, type PiggyShell, type SessionInfo } from "@piggy/app/v1/web";
import { iconSvg } from "./icons";
import type { OpenCodeStore } from "./state";

function projectNameOf(s: SessionInfo, fallbackCwd: string): string {
  if (s.project && s.project.trim()) return s.project.trim();
  const base = (s.cwd || fallbackCwd || "workspace").replace(/\/+$/, "");
  const parts = base.split(/[\\/]/).filter(Boolean);
  return parts[parts.length - 1] || "workspace";
}

function relativeTime(iso?: string): string {
  if (!iso) return "now";
  const ms = Date.now() - Date.parse(iso);
  if (!Number.isFinite(ms) || ms < 60_000) return "just now";
  const mins = Math.floor(ms / 60_000);
  if (mins < 60) return `${mins}m ago`;
  const hrs = Math.floor(mins / 60);
  if (hrs < 24) return `${hrs}h ago`;
  const days = Math.floor(hrs / 24);
  return `${days}d ago`;
}

function dateBucket(iso?: string): string {
  if (!iso) return "Today";
  const diffDays = Math.floor((Date.now() - Date.parse(iso)) / 86_400_000);
  if (!Number.isFinite(diffDays) || diffDays <= 0) return "Today";
  if (diffDays === 1) return "Yesterday";
  if (diffDays <= 7) return "Previous 7 days";
  return "Older";
}

export function renderHomeScreen(
  host: HTMLElement,
  shell: PiggyShell,
  store: OpenCodeStore,
  onOpenSession: (session: SessionInfo) => void,
  onNewSession: () => void
): void {
  const st = shell.getState();
  const ui = store.get();
  const sessions = st.sessions || [];
  const cwdName = (st.cwd || "workspace").split(/[\\/]/).filter(Boolean).pop() || "workspace";

  // Collect projects from sessions + current cwd
  const projectMap = new Map<string, number>();
  projectMap.set(cwdName, 0);
  for (const s of sessions) {
    const p = projectNameOf(s, st.cwd);
    projectMap.set(p, (projectMap.get(p) || 0) + 1);
  }
  const projects = Array.from(projectMap.entries());

  const query = ui.homeSearch.trim().toLowerCase();
  const filtered = sessions.filter((s) => {
    const p = projectNameOf(s, st.cwd);
    if (ui.selectedProject !== "all" && p !== ui.selectedProject) return false;
    if (!query) return true;
    const hay = `${s.title || ""} ${p} ${s.id}`.toLowerCase();
    return hay.includes(query);
  });

  // Group by Pinned first (from DurableConversation.pinned), then relative date bucket
  const pinnedIds = new Set(
    (st.durableConversations || []).filter((c) => Boolean(c.pinned)).map((c) => c.id)
  );
  const grouped = new Map<string, SessionInfo[]>();
  const pinnedItems = filtered.filter((s) => pinnedIds.has(s.id));
  if (pinnedItems.length > 0) {
    grouped.set("Pinned", pinnedItems);
  }
  for (const s of filtered) {
    if (pinnedIds.has(s.id)) continue;
    const b = dateBucket(s.updatedAt);
    const list = grouped.get(b) || [];
    list.push(s);
    grouped.set(b, list);
  }
  host.innerHTML = "";
  const scroll = document.createElement("div");
  scroll.className = "oc-home-scroll";
  scroll.setAttribute("data-opencode-home", "1");

  const grid = document.createElement("div");
  grid.className = "oc-home-grid";

  // Left Projects Column (256px desktop)
  const projCol = document.createElement("aside");
  projCol.className = "oc-home-projects";
  projCol.setAttribute("data-opencode-home-projects", "1");

  const projHdr = document.createElement("div");
  projHdr.className = "oc-home-section-hdr";
  projHdr.innerHTML = `<span>Projects</span>`;
  projCol.appendChild(projHdr);

  const allBtn = document.createElement("button");
  allBtn.type = "button";
  allBtn.className = "oc-project-row";
  allBtn.dataset.active = String(ui.selectedProject === "all");
  allBtn.innerHTML = `${iconSvg("sessions-stack", 15)}<span>All projects</span>`;
  allBtn.onclick = () => store.set({ selectedProject: "all" });
  projCol.appendChild(allBtn);

  for (const [name, count] of projects) {
    const rowWrap = document.createElement("div");
    rowWrap.className = "oc-project-row-wrap";
    rowWrap.dataset.active = String(ui.selectedProject === name);
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "oc-project-row";
    btn.dataset.active = String(ui.selectedProject === name);
    btn.innerHTML = `<span class="oc-avatar">${escapeHtml(name.slice(0, 1))}</span><span class="oc-truncate-flex">${escapeHtml(name)}</span><span class="oc-faint-xs">${count}</span>`;
    btn.onclick = () => store.set({ selectedProject: name });
    const addBtn = document.createElement("button");
    addBtn.type = "button";
    addBtn.className = "oc-project-row-action";
    addBtn.setAttribute("aria-label", "New session");
    addBtn.innerHTML = iconSvg("plus", 14);
    addBtn.onclick = (e) => {
      e.stopPropagation();
      onNewSession();
    };
    rowWrap.append(btn, addBtn);
    projCol.appendChild(rowWrap);
  }

  const utilNav = document.createElement("div");
  utilNav.className = "oc-home-util-nav";
  const settingsBtn = document.createElement("button");
  settingsBtn.type = "button";
  settingsBtn.className = "oc-project-row";
  settingsBtn.innerHTML = `${iconSvg("settings-gear", 15)}<span>Settings</span>`;
  settingsBtn.onclick = () => store.set({ view: "settings" });
  utilNav.appendChild(settingsBtn);

  const newBtn = document.createElement("button");
  newBtn.type = "button";
  newBtn.className = "oc-project-row";
  newBtn.innerHTML = `${iconSvg("plus", 15)}<span>New session</span>`;
  newBtn.onclick = onNewSession;
  utilNav.appendChild(newBtn);
  projCol.appendChild(utilNav);

  // Right Sessions Column (minmax(0, 720px))
  const sessCol = document.createElement("section");
  sessCol.className = "oc-home-sessions";
  sessCol.setAttribute("aria-label", "Recent sessions");
  sessCol.setAttribute("data-opencode-home-sessions", "1");
  const searchBar = document.createElement("div");
  searchBar.className = "oc-home-search-bar";
  searchBar.innerHTML = `${iconSvg("magnifying-glass", 15)}`;
  const searchInput = document.createElement("input");
  searchInput.type = "text";
  searchInput.placeholder = "Search sessions...";
  searchInput.value = ui.homeSearch;
  searchInput.setAttribute("aria-label", "Search sessions");
  searchInput.oninput = () => store.set({ homeSearch: searchInput.value });
  searchBar.appendChild(searchInput);

  const newActionBtn = document.createElement("button");
  newActionBtn.type = "button";
  newActionBtn.className = "oc-btn-neutral";
  newActionBtn.innerHTML = `${iconSvg("plus", 14)}<span>New session</span>`;
  newActionBtn.onclick = onNewSession;
  searchBar.appendChild(newActionBtn);
  sessCol.appendChild(searchBar);

  if (filtered.length === 0) {
    const empty = document.createElement("div");
    empty.className = "oc-home-empty";
    empty.setAttribute("data-opencode-home-empty", "1");
    empty.innerHTML = `
      ${iconSvg("sessions-stack", 24)}
      <div class="oc-empty-title">No sessions yet</div>
      <div class="oc-empty-desc">Start a new PiG session in ${escapeHtml(cwdName)} to begin coding.</div>
    `;
    const startBtn = document.createElement("button");
    startBtn.type = "button";
    startBtn.className = "oc-btn-accent";
    startBtn.textContent = "New session";
    startBtn.onclick = onNewSession;
    empty.appendChild(startBtn);
    sessCol.appendChild(empty);
  } else {
    for (const [bucket, items] of grouped.entries()) {
      const grp = document.createElement("div");
      grp.className = "oc-session-group";
      const hdr = document.createElement("div");
      hdr.className = "oc-session-group-title";
      hdr.textContent = bucket;
      grp.appendChild(hdr);

      for (const s of items) {
        const pName = projectNameOf(s, st.cwd);
        const rowWrap = document.createElement("div");
        rowWrap.className = "oc-project-row-wrap";
        const row = document.createElement("button");
        row.type = "button";
        row.className = "oc-session-row";
        const isPinned = pinnedIds.has(s.id);
        row.setAttribute("data-opencode-session-row", s.id);
        row.dataset.pinned = String(isPinned);
        row.innerHTML = `
          <span class="oc-avatar">${escapeHtml(pName.slice(0, 1))}</span>
          <span class="oc-session-row-title">${escapeHtml(s.title || "Untitled session")}</span>
          ${isPinned ? `<span class="oc-pin-badge" title="Pinned">${iconSvg("pin", 12)}</span>` : ""}
          <span class="oc-session-row-project">${escapeHtml(pName)}</span>
          <span class="oc-session-row-time">${escapeHtml(relativeTime(s.updatedAt))}</span>
        `;
        row.onclick = () => onOpenSession(s);
        rowWrap.appendChild(row);

        if (typeof shell.pinSession === "function") {
          const pinBtn = document.createElement("button");
          pinBtn.type = "button";
          pinBtn.className = "oc-project-row-action";
          pinBtn.dataset.active = String(isPinned);
          pinBtn.setAttribute("aria-label", isPinned ? "Unpin session" : "Pin session");
          pinBtn.title = isPinned ? "Unpin session" : "Pin session";
          pinBtn.innerHTML = iconSvg("pin", 13);
          pinBtn.onclick = async (e) => {
            e.stopPropagation();
            const nextPinned = !isPinned;
            try {
              await shell.pinSession(s.id, nextPinned);
              store.toast(nextPinned ? "Session pinned" : "Session unpinned", "info");
            } catch (err) {
              store.toast(err instanceof Error ? err.message : String(err), "danger");
            }
          };
          rowWrap.appendChild(pinBtn);
        }
        if (typeof shell.renameSession === "function") {
          const renBtn = document.createElement("button");
          renBtn.type = "button";
          renBtn.className = "oc-project-row-action";
          renBtn.setAttribute("aria-label", "Rename session");
          renBtn.title = "Rename session";
          renBtn.innerHTML = iconSvg("pencil-line", 13);
          renBtn.onclick = async (e) => {
            e.stopPropagation();
            const next = window.prompt("Rename session:", s.title || "");
            if (!next || !next.trim()) return;
            try {
              await shell.renameSession(s.id, next.trim());
              store.toast("Session renamed", "success");
            } catch (err) {
              store.toast(err instanceof Error ? err.message : String(err), "danger");
            }
          };
          rowWrap.appendChild(renBtn);
        }
        if (typeof shell.archiveSession === "function") {
          const archBtn = document.createElement("button");
          archBtn.type = "button";
          archBtn.className = "oc-project-row-action";
          archBtn.setAttribute("aria-label", "Archive session");
          archBtn.title = "Archive session";
          archBtn.innerHTML = iconSvg("archive", 13);
          archBtn.onclick = async (e) => {
            e.stopPropagation();
            try {
              await shell.archiveSession(s.id, true);
              store.toast("Session archived", "info");
            } catch (err) {
              store.toast(err instanceof Error ? err.message : String(err), "danger");
            }
          };
          rowWrap.appendChild(archBtn);
        }
        if (typeof shell.deleteSession === "function") {
          const delBtn = document.createElement("button");
          delBtn.type = "button";
          delBtn.className = "oc-project-row-action";
          delBtn.setAttribute("aria-label", "Delete session");
          delBtn.title = "Delete session";
          delBtn.innerHTML = iconSvg("trash", 13);
          delBtn.onclick = async (e) => {
            e.stopPropagation();
            try {
              await shell.deleteSession(s.id);
              store.toast("Session deleted", "warning");
            } catch (err) {
              store.toast(err instanceof Error ? err.message : String(err), "danger");
            }
          };
          rowWrap.appendChild(delBtn);
        }
        grp.appendChild(rowWrap);
      }
    }
  }

  grid.appendChild(projCol);
  grid.appendChild(sessCol);
  scroll.appendChild(grid);
  host.appendChild(scroll);
}

export function renderDraftScreen(
  host: HTMLElement,
  shell: PiggyShell,
  store: OpenCodeStore,
  renderComposerInto: (el: HTMLElement) => void
): void {
  const st = shell.getState();
  const cwdName = (st.cwd || "workspace").split(/[\\/]/).filter(Boolean).pop() || "workspace";

  host.innerHTML = "";
  const wrap = document.createElement("div");
  wrap.className = "oc-draft-wrap";
  wrap.setAttribute("data-opencode-draft", "1");

  const inner = document.createElement("div");
  inner.className = "oc-draft-inner";

  // PiG brand mark + wordmark (replaces upstream product wordmark per branding contract)
  const brand = document.createElement("div");
  brand.className = "oc-draft-brand";
  shell.renderBrandMark(brand, {
    compact: false,
    onClick: () => store.set({ view: "home" }),
  });
  const wm = document.createElement("span");
  wm.className = "oc-draft-wordmark";
  wm.textContent = "PiG";
  brand.appendChild(wm);
  inner.appendChild(brand);

  const compHost = document.createElement("div");
  compHost.style.width = "100%";
  renderComposerInto(compHost);
  inner.appendChild(compHost);

  // Location bar below composer: workspace name & cwd from shell state (no invented branch name)
  const locBar = document.createElement("div");
  locBar.className = "oc-draft-location-bar";
  locBar.setAttribute("data-opencode-draft-location", "1");
  locBar.innerHTML = `
    <div class="oc-draft-loc-left">
      <span class="oc-draft-loc-btn oc-cursor-default">
        <span class="oc-avatar">${escapeHtml(cwdName.slice(0, 1))}</span>
        <span>${escapeHtml(cwdName)}</span>
      </span>
    </div>
    <span class="oc-truncate">${escapeHtml(st.cwd || "")}</span>
  `;
  inner.appendChild(locBar);

  wrap.appendChild(inner);
  host.appendChild(wrap);
}
