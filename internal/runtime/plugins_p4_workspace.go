package runtime

import (
	"fmt"
	"os"
	"path/filepath"
)

var workspaceP4Plugins = []CoreP4PluginSpec{
	{
		ID:          "tools",
		PackageName: "@piggy/tools",
		Description: "Piggy active coding tools registry and harness capability inspector",
		ServerTS:    p4ToolsServerTS,
		WebTS:       p4ToolsWebTS,
	},
	{
		ID:          "things",
		PackageName: "@piggy/things",
		Description: "Piggy workspace objects and default app registry",
		ServerTS:    p4ThingsServerTS,
		WebTS:       p4ThingsWebTS,
	},
	{
		ID:          "notes",
		PackageName: "@piggy/notes",
		Description: "Piggy workspace scratchpad and persistent notes notebook",
		ServerTS:    p4NotesServerTS,
		WebTS:       p4NotesWebTS,
	},
	{
		ID:          "host-bridge",
		PackageName: "@piggy/host-bridge",
		Description: "Piggy browser and mygo desktop host metadata, safe-area insets, title sync, and shortcut bridge",
		ServerTS:    p4HostBridgeServerTS,
		WebTS:       p4HostBridgeWebTS,
	},
}

// WorkspaceP4Plugins returns the 4 workspace & desktop apps/p4 Chord plugin specs in stable order.
func WorkspaceP4Plugins() []CoreP4PluginSpec {
	out := make([]CoreP4PluginSpec, len(workspaceP4Plugins))
	copy(out, workspaceP4Plugins)
	return out
}

// WorkspaceP4PluginNames returns the canonical package names of the 4 workspace & desktop apps/p4 plugins.
func WorkspaceP4PluginNames() []string {
	names := make([]string, len(workspaceP4Plugins))
	for i, spec := range workspaceP4Plugins {
		names[i] = spec.PackageName
	}
	return names
}

// SeedWorkspaceP4Plugins writes the 4 workspace & desktop apps/p4 Chord plugins under root/<id>/.
// Built-in plugin source files are updated in place via writeFileIfChanged while preserving any extra files.
func SeedWorkspaceP4Plugins(root string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create workspace plugins root %s: %w", root, err)
	}
	for _, spec := range workspaceP4Plugins {
		pluginDir := filepath.Join(root, spec.ID)
		if err := os.MkdirAll(pluginDir, 0o755); err != nil {
			return fmt.Errorf("create plugin dir %s: %w", spec.ID, err)
		}
		pkgJSON := fmt.Sprintf(
			"{\n  \"name\": %q,\n  \"version\": \"0.1.0\",\n  \"private\": true,\n  \"type\": \"module\",\n  \"description\": %q\n}\n",
			spec.PackageName,
			spec.Description,
		)
		if err := writeFileIfChanged(filepath.Join(pluginDir, "package.json"), []byte(pkgJSON), 0o644); err != nil {
			return fmt.Errorf("write %s/package.json: %w", spec.ID, err)
		}
		if spec.ServerTS != "" {
			if err := writeFileIfChanged(filepath.Join(pluginDir, "server.ts"), []byte(spec.ServerTS), 0o644); err != nil {
				return fmt.Errorf("write %s/server.ts: %w", spec.ID, err)
			}
		}
		if spec.WebTS != "" {
			if err := writeFileIfChanged(filepath.Join(pluginDir, "web.ts"), []byte(spec.WebTS), 0o644); err != nil {
				return fmt.Errorf("write %s/web.ts: %w", spec.ID, err)
			}
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// 1. @piggy/tools (upstream apps/p4/plugins/tools)
// ---------------------------------------------------------------------------

const p4ToolsServerTS = `import { bool, constant, defineFacet, local, num, str } from "@piggy/app/v1";

export const ToolsRegistry = local("piggy.tools.registry", {
	version: 1,
	params: {},
	members: {
		builtinCount: num(),
		mcpEnabled: bool(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(ToolsRegistry, () => ({
		builtinCount: constant(4),
		mcpEnabled: constant(true),
		status: constant("ready"),
	}));
});
`

const p4ToolsWebTS = `import { defineFacet, getShell, registerView } from "@piggy/app/v1/web";

interface ToolCapability {
	name: string;
	category: string;
	description: string;
	schema: string;
	enabled: boolean;
}

type ToolTickKey = "read" | "write" | "edit" | "bash" | "mcp";
type ToolTicks = Record<ToolTickKey, boolean>;

const TOOL_TICK_KEYS: ReadonlyArray<ToolTickKey> = ["read", "write", "edit", "bash", "mcp"];
const TOOL_TICKS_STORAGE_KEY = "piggy.tools.ticks.v1";

const DEFAULT_TOOL_TICKS: ToolTicks = {
	read: true,
	write: true,
	edit: true,
	bash: true,
	mcp: true,
};

const BUILTIN_CODING_TOOLS: ReadonlyArray<ToolCapability> = [
	{
		name: "read",
		category: "coding",
		description: "Read files, directories, and line ranges in the workspace",
		schema: "{ path: string, offset?: number, limit?: number } -> file content or directory listing",
		enabled: true,
	},
	{
		name: "write",
		category: "coding",
		description: "Create or overwrite files in the workspace",
		schema: "{ path: string, content: string } -> bytes written",
		enabled: true,
	},
	{
		name: "edit",
		category: "coding",
		description: "Apply targeted edits to existing workspace files",
		schema: "{ path: string, oldText: string, newText: string } -> patched diff",
		enabled: true,
	},
	{
		name: "bash",
		category: "coding",
		description: "Run shell commands, builds, and tests in the workspace",
		schema: "{ command: string, cwd?: string, timeoutMs?: number } -> stdout, stderr, exitCode",
		enabled: true,
	},
	{
		name: "mcp",
		category: "bridge",
		description: "Connect external Model Context Protocol tool servers",
		schema: "{ server: string, tool: string, arguments?: Record<string, unknown> } -> MCP tool result",
		enabled: true,
	},
];

function loadLocalTicks(): ToolTicks {
	try {
		const raw = localStorage.getItem(TOOL_TICKS_STORAGE_KEY);
		if (!raw) return { ...DEFAULT_TOOL_TICKS };
		const parsed = JSON.parse(raw) as Partial<ToolTicks>;
		return {
			read: typeof parsed.read === "boolean" ? parsed.read : true,
			write: typeof parsed.write === "boolean" ? parsed.write : true,
			edit: typeof parsed.edit === "boolean" ? parsed.edit : true,
			bash: typeof parsed.bash === "boolean" ? parsed.bash : true,
			mcp: typeof parsed.mcp === "boolean" ? parsed.mcp : true,
		};
	} catch {
		return { ...DEFAULT_TOOL_TICKS };
	}
}

function saveLocalTicks(ticks: ToolTicks): void {
	try {
		localStorage.setItem(TOOL_TICKS_STORAGE_KEY, JSON.stringify(ticks));
	} catch {
		// ignore storage quota errors
	}
}

function isTickKey(name: string): name is ToolTickKey {
	return name === "read" || name === "write" || name === "edit" || name === "bash" || name === "mcp";
}

export default defineFacet(() => {
	return registerView({
		id: "piggy.tools.inspector",
		slot: "inspector",
		title: "Tools",
		order: 80,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText = "display:flex;flex-direction:column;gap:8px;padding:10px;font-size:12.5px;color:var(--text);";

			const header = document.createElement("div");
			header.style.cssText =
				"display:flex;align-items:center;justify-content:space-between;gap:8px;" +
				"padding:8px 10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

			const titleBox = document.createElement("div");
			const titleEl = document.createElement("div");
			titleEl.textContent = "Active Tool Capabilities";
			titleEl.style.cssText = "font-weight:600;color:var(--text);";
			const subEl = document.createElement("div");
			subEl.textContent = "Backend: detecting...";
			subEl.style.cssText = "font-size:11.5px;color:var(--text-muted);margin-top:2px;";
			titleBox.append(titleEl, subEl);

			const refreshBtn = document.createElement("button");
			refreshBtn.type = "button";
			refreshBtn.textContent = "Refresh";
			refreshBtn.style.cssText =
				"background:var(--bg);color:var(--text);border:1px solid var(--border);" +
				"border-radius:7px;padding:4px 9px;font-size:11.5px;font-weight:600;cursor:pointer;";

			header.append(titleBox, refreshBtn);

			// Agent Tool-Tick Policy card
			const policyCard = document.createElement("div");
			policyCard.style.cssText =
				"display:flex;flex-direction:column;gap:6px;padding:8px 10px;" +
				"background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

			const policyHead = document.createElement("div");
			policyHead.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:6px;";
			const policyTitle = document.createElement("span");
			policyTitle.textContent = "Agent Tool Policy";
			policyTitle.style.cssText = "font-size:11.5px;font-weight:600;color:var(--text);";
			const policyStatus = document.createElement("span");
			policyStatus.textContent = "syncing...";
			policyStatus.style.cssText = "font-size:10.5px;color:var(--text-muted);";
			policyHead.append(policyTitle, policyStatus);

			const pillsRow = document.createElement("div");
			pillsRow.style.cssText = "display:flex;flex-wrap:wrap;gap:6px;";

			policyCard.append(policyHead, pillsRow);

			// Search filter input
			const searchInput = document.createElement("input");
			searchInput.type = "search";
			searchInput.placeholder = "Filter tools by name, category, or capability...";
			searchInput.style.cssText =
				"width:100%;box-sizing:border-box;padding:6px 9px;border-radius:7px;font-size:12px;" +
				"background:var(--bg);color:var(--text);border:1px solid var(--border);outline:none;";

			const list = document.createElement("div");
			list.style.cssText = "display:flex;flex-direction:column;gap:6px;";

			wrap.append(header, policyCard, searchInput, list);
			el.append(wrap);

			let disposed = false;
			let ticks: ToolTicks = loadLocalTicks();
			let currentBackendLabel = "pig";
			let allCapabilities: ToolCapability[] = BUILTIN_CODING_TOOLS.map((t) => ({ ...t }));
			let searchQuery = "";
			const expandedTools = new Set<string>();

			const fetchJSON = async (path: string, init?: RequestInit) => {
				if (sh && typeof sh.apiFetch === "function") return sh.apiFetch(path, init);
				const res = await fetch(path, init);
				if (!res.ok) throw new Error(path + " returned HTTP " + res.status);
				return res.json();
			};

			const selectedBackendId = (): string => {
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				if (st && st.activeHarness) return String(st.activeHarness);
				if (st && st.backend) return String(st.backend);
				if (st && st.harness) return String(st.harness);
				return "pig";
			};

			const setPolicyStatus = (msg: string, tone: "ok" | "warn" | "muted" = "muted") => {
				policyStatus.textContent = msg;
				policyStatus.style.color =
					tone === "ok" ? "var(--ok)" : tone === "warn" ? "var(--warn)" : "var(--text-muted)";
			};

			const persistTicks = async (nextTicks: ToolTicks) => {
				ticks = { ...nextTicks };
				saveLocalTicks(ticks);
				renderPolicyPills();
				renderCapabilities();
				setPolicyStatus("saving...", "muted");
				try {
					const res = await fetchJSON("/api/tools", {
						method: "PUT",
						headers: { "Content-Type": "application/json", Accept: "application/json" },
						body: JSON.stringify({ ticks }),
					});
					if (disposed) return;
					if (res && res.ticks && typeof res.ticks === "object") {
						for (const key of TOOL_TICK_KEYS) {
							if (typeof res.ticks[key] === "boolean") {
								ticks[key] = res.ticks[key];
							}
						}
						saveLocalTicks(ticks);
						renderPolicyPills();
						renderCapabilities();
					}
					setPolicyStatus("saved", "ok");
				} catch {
					if (!disposed) setPolicyStatus("saved locally (offline)", "warn");
				}
			};

			const renderPolicyPills = () => {
				pillsRow.innerHTML = "";
				for (const key of TOOL_TICK_KEYS) {
					const enabled = Boolean(ticks[key]);
					const pill = document.createElement("button");
					pill.type = "button";
					pill.textContent = (enabled ? "✓ " : "✕ ") + key;
					pill.setAttribute("aria-pressed", enabled ? "true" : "false");
					pill.style.cssText =
						"padding:3px 9px;border-radius:999px;font-size:11px;font-weight:600;cursor:pointer;" +
						"font-family:var(--mono,monospace);" +
						"border:1px solid " + (enabled ? "var(--ok)" : "var(--border)") + ";" +
						"background:" + (enabled ? "var(--bg)" : "transparent") + ";" +
						"color:" + (enabled ? "var(--ok)" : "var(--text-muted)") + ";";
					pill.onclick = () => {
						void persistTicks({ ...ticks, [key]: !enabled });
					};
					pillsRow.append(pill);
				}
			};

			const renderCapabilities = () => {
				const q = searchQuery.trim().toLowerCase();
				const filtered = allCapabilities.filter((tool) => {
					if (!q) return true;
					return (
						tool.name.toLowerCase().includes(q) ||
						tool.category.toLowerCase().includes(q) ||
						tool.description.toLowerCase().includes(q) ||
						tool.schema.toLowerCase().includes(q)
					);
				});

				const enabledCount = allCapabilities.filter((t) =>
					isTickKey(t.name) ? Boolean(ticks[t.name]) : t.enabled,
				).length;
				subEl.textContent =
					"Backend: " + currentBackendLabel + " · " + enabledCount + "/" + allCapabilities.length + " enabled";

				list.innerHTML = "";
				if (filtered.length === 0) {
					const empty = document.createElement("div");
					empty.textContent = "No tools match \"" + searchQuery.trim() + "\".";
					empty.style.cssText =
						"padding:10px;border-radius:8px;background:var(--bg-elev);border:1px solid var(--border);" +
						"color:var(--text-muted);font-size:11.5px;";
					list.append(empty);
					return;
				}

				for (const tool of filtered) {
					const isEnabled = isTickKey(tool.name) ? Boolean(ticks[tool.name]) : tool.enabled;
					const isExpanded = expandedTools.has(tool.name);

					const card = document.createElement("div");
					card.style.cssText =
						"display:flex;flex-direction:column;gap:6px;padding:8px 10px;cursor:pointer;" +
						"background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

					const topRow = document.createElement("div");
					topRow.style.cssText = "display:flex;align-items:flex-start;justify-content:space-between;gap:8px;";

					const info = document.createElement("div");
					info.style.cssText = "min-width:0;flex:1;";

					const nameRow = document.createElement("div");
					nameRow.style.cssText = "display:flex;align-items:center;gap:6px;margin-bottom:2px;";
					const caret = document.createElement("span");
					caret.textContent = isExpanded ? "▾" : "▸";
					caret.style.cssText = "font-size:10px;color:var(--text-muted);";
					const nameEl = document.createElement("span");
					nameEl.textContent = tool.name;
					nameEl.style.cssText = "font-weight:600;color:var(--text);font-family:monospace;";
					const catEl = document.createElement("span");
					catEl.textContent = tool.category;
					catEl.style.cssText =
						"font-size:10.5px;padding:1px 6px;border-radius:999px;" +
						"border:1px solid var(--border);color:var(--text-muted);background:var(--bg);";
					nameRow.append(caret, nameEl, catEl);

					const descEl = document.createElement("div");
					descEl.textContent = tool.description;
					descEl.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.35;";
					info.append(nameRow, descEl);

					const badge = document.createElement("span");
					badge.textContent = isEnabled ? "ready" : "off";
					badge.style.cssText =
						"font-size:10.5px;font-weight:700;padding:2px 7px;border-radius:999px;flex-shrink:0;" +
						"border:1px solid " + (isEnabled ? "var(--ok)" : "var(--border)") + ";" +
						"color:" + (isEnabled ? "var(--ok)" : "var(--text-muted)") + ";";

					topRow.append(info, badge);
					card.append(topRow);

					if (isExpanded) {
						const details = document.createElement("div");
						details.style.cssText =
							"display:flex;flex-direction:column;gap:4px;padding:7px 8px;border-radius:6px;" +
							"background:var(--bg);border:1px solid var(--border);font-size:11px;";
						const schemaLabel = document.createElement("div");
						schemaLabel.textContent = "Capability Schema";
						schemaLabel.style.cssText = "font-weight:600;color:var(--text-muted);font-size:10.5px;";
						const schemaVal = document.createElement("div");
						schemaVal.textContent = tool.schema;
						schemaVal.style.cssText =
							"font-family:var(--mono,monospace);color:var(--text);word-break:break-word;line-height:1.4;";
						details.append(schemaLabel, schemaVal);
						card.append(details);
					}

					card.onclick = () => {
						if (expandedTools.has(tool.name)) {
							expandedTools.delete(tool.name);
						} else {
							expandedTools.add(tool.name);
						}
						renderCapabilities();
					};

					list.append(card);
				}
			};

			const load = async () => {
				const backendId = selectedBackendId();
				let backendLabel = backendId;
				const caps: ToolCapability[] = BUILTIN_CODING_TOOLS.map((t) => ({ ...t }));

				const [fleetRes, toolsRes] = await Promise.allSettled([
					fetchJSON("/api/fleet"),
					fetchJSON("/api/tools"),
				]);
				if (disposed) return;

				if (toolsRes.status === "fulfilled" && toolsRes.value && typeof toolsRes.value.ticks === "object") {
					const remote = toolsRes.value.ticks as Partial<ToolTicks>;
					for (const key of TOOL_TICK_KEYS) {
						if (typeof remote[key] === "boolean") {
							ticks[key] = remote[key] as boolean;
						}
					}
					saveLocalTicks(ticks);
					setPolicyStatus("synced", "ok");
				} else {
					ticks = loadLocalTicks();
					setPolicyStatus("local policy", "warn");
				}

				if (fleetRes.status === "fulfilled") {
					const fleet = fleetRes.value;
					const harnesses = Array.isArray(fleet?.harnesses) ? fleet.harnesses : [];
					const active =
						harnesses.find((h: Record<string, unknown>) => String(h.id || "") === backendId) || harnesses[0];
					if (active) {
						backendLabel = String(active.name || active.id || backendId);
						if (Array.isArray(active.tools)) {
							for (const extra of active.tools) {
								const name =
									typeof extra === "string"
										? extra
										: String((extra as Record<string, unknown>)?.name || "");
								if (!name || caps.some((c) => c.name === name)) continue;
								const extraObj =
									typeof extra === "object" && extra ? (extra as Record<string, unknown>) : null;
								caps.push({
									name,
									category: "harness",
									description:
										extraObj && extraObj.description
											? String(extraObj.description)
											: "Provided by " + backendLabel,
									schema:
										extraObj && extraObj.schema
											? typeof extraObj.schema === "string"
												? extraObj.schema
												: JSON.stringify(extraObj.schema)
											: "Harness-provided tool (" + backendLabel + ")",
									enabled: true,
								});
							}
						}
					}
				}

				currentBackendLabel = backendLabel;
				allCapabilities = caps;
				renderPolicyPills();
				renderCapabilities();
			};

			searchInput.oninput = () => {
				searchQuery = searchInput.value;
				renderCapabilities();
			};

			refreshBtn.onclick = () => {
				void load();
			};

			let unsub: (() => void) | undefined;
			if (sh && typeof sh.subscribe === "function") {
				unsub = sh.subscribe(() => {
					if (!disposed) void load();
				});
			}

			renderPolicyPills();
			void load();

			return () => {
				disposed = true;
				if (typeof unsub === "function") unsub();
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 2. @piggy/things (upstream apps/p4/plugins/things)
// ---------------------------------------------------------------------------

const p4ThingsServerTS = `import { constant, defineFacet, local, num, str } from "@piggy/app/v1";

export const ThingsRegistry = local("piggy.things.registry", {
	version: 1,
	params: {},
	members: {
		defaultApp: str(),
		kindCount: num(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(ThingsRegistry, () => ({
		defaultApp: constant("home.app"),
		kindCount: constant(5),
		status: constant("ready"),
	}));
});
`

const p4ThingsWebTS = `import { createActionError, createFoldedRows, defineFacet, getShell, nameOfThing, openAddThingSheet, openInviteSheet, openManageDialog, openMoveDialog, openSettingsSheet, openSheetFrame, openThingViaViewHost, openWhoIsHereSheet, openWhoMaySheet, registerView } from "@piggy/app/v1/web";

interface WorkspaceThing {
	id: string;
	name: string;
	kind: string;
	route: string;
	description: string;
	pinned?: boolean;
}

const THINGS_STORAGE_KEY = "piggy.things.v1";

const DEFAULT_WORKSPACE_THINGS: ReadonlyArray<WorkspaceThing> = [
	{
		id: "home",
		name: "Home",
		kind: "home.app",
		route: "home",
		description: "Default workspace landing surface and quick-start prompts",
		pinned: true,
	},
	{
		id: "coding",
		name: "Coding",
		kind: "coding.workspace",
		route: "coding",
		description: "Workspace files, git diff, and interactive coding session",
		pinned: true,
	},
	{
		id: "sessions",
		name: "Sessions",
		kind: "sessions.index",
		route: "coding",
		description: "Unified multi-harness conversation history and active runs",
		pinned: false,
	},
	{
		id: "notes",
		name: "Notes",
		kind: "notes.notes",
		route: "notes",
		description: "Persistent workspace scratchpad and shared notebooks",
		pinned: false,
	},
	{
		id: "plugins",
		name: "Plugins",
		kind: "plugins.catalog",
		route: "plugins",
		description: "Live-reloaded Chord server and browser facets",
		pinned: false,
	},
];

function makeThingId(): string {
	return "thing_" + Date.now().toString(36) + "_" + Math.random().toString(36).slice(2, 6);
}

function loadLocalThings(): WorkspaceThing[] {
	try {
		const raw = localStorage.getItem(THINGS_STORAGE_KEY);
		if (!raw) return DEFAULT_WORKSPACE_THINGS.map((t) => ({ ...t }));
		const parsed = JSON.parse(raw);
		if (Array.isArray(parsed) && parsed.length > 0) {
			return parsed.map((item: Partial<WorkspaceThing>) => ({
				id: String(item.id || makeThingId()),
				name: String(item.name || "Untitled"),
				kind: String(item.kind || "workspace.object"),
				route: String(item.route || "home"),
				description: String(item.description || ""),
				pinned: Boolean(item.pinned),
			}));
		}
	} catch {
		// fall through to defaults
	}
	return DEFAULT_WORKSPACE_THINGS.map((t) => ({ ...t }));
}

function saveLocalThings(things: ReadonlyArray<WorkspaceThing>): void {
	try {
		localStorage.setItem(THINGS_STORAGE_KEY, JSON.stringify(things));
	} catch {
		// ignore storage quota errors
	}
}

export default defineFacet(() => {
	return registerView({
		id: "piggy.things.inspector",
		slot: "inspector",
		title: "Things",
		order: 90,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText = "display:flex;flex-direction:column;gap:8px;padding:10px;font-size:12.5px;color:var(--text);";

			const summary = document.createElement("div");
			summary.style.cssText =
				"display:flex;align-items:center;justify-content:space-between;gap:8px;" +
				"padding:8px 10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

			const titleGroup = document.createElement("div");
			const titleEl = document.createElement("div");
			titleEl.textContent = "Workspace Objects & Apps";
			titleEl.style.cssText = "font-weight:600;color:var(--text);";
			const countEl = document.createElement("div");
			countEl.textContent = "loading...";
			countEl.style.cssText = "font-size:11px;color:var(--text-muted);margin-top:1px;";
			titleGroup.append(titleEl, countEl);

			const newBtn = document.createElement("button");
			newBtn.type = "button";
			newBtn.textContent = "+ New Thing";
			newBtn.style.cssText =
				"padding:4px 9px;border-radius:7px;border:1px solid var(--accent);cursor:pointer;" +
				"font-size:11.5px;font-weight:600;background:var(--accent);color:var(--on-accent);flex-shrink:0;";

			summary.append(titleGroup, newBtn);

			// Inline Create Form
			const createForm = document.createElement("form");
			createForm.style.cssText =
				"display:none;flex-direction:column;gap:6px;padding:9px 10px;border-radius:8px;" +
				"background:var(--bg-panel);border:1px solid var(--border);";

			const makeInput = (placeholder: string, defaultValue = "") => {
				const inp = document.createElement("input");
				inp.type = "text";
				inp.placeholder = placeholder;
				inp.value = defaultValue;
				inp.style.cssText =
					"width:100%;box-sizing:border-box;padding:5px 8px;border-radius:6px;font-size:11.5px;" +
					"background:var(--bg);color:var(--text);border:1px solid var(--border);outline:none;";
				return inp;
			};

			const nameInput = makeInput("Name (e.g. Deploy Runbook)");
			nameInput.required = true;
			const kindInput = makeInput("Kind (e.g. workspace.app, notes.notes)", "workspace.object");
			const routeInput = makeInput("Route (home, coding, notes, plugins)", "home");
			const descInput = makeInput("Short description");

			const formActions = document.createElement("div");
			formActions.style.cssText = "display:flex;align-items:center;justify-content:flex-end;gap:6px;margin-top:2px;";

			const cancelBtn = document.createElement("button");
			cancelBtn.type = "button";
			cancelBtn.textContent = "Cancel";
			cancelBtn.style.cssText =
				"padding:4px 9px;border-radius:6px;font-size:11.5px;cursor:pointer;" +
				"background:var(--bg);color:var(--text-muted);border:1px solid var(--border);";

			const submitBtn = document.createElement("button");
			submitBtn.type = "submit";
			submitBtn.textContent = "Create";
			submitBtn.style.cssText =
				"padding:4px 10px;border-radius:6px;font-size:11.5px;font-weight:600;cursor:pointer;" +
				"background:var(--accent);color:var(--on-accent);border:0;";

			formActions.append(cancelBtn, submitBtn);
			createForm.append(nameInput, kindInput, routeInput, descInput, formActions);

			// Search & Kind filter bar
			const searchInput = document.createElement("input");
			searchInput.type = "search";
			searchInput.placeholder = "Search things by name, kind, or route...";
			searchInput.style.cssText =
				"width:100%;box-sizing:border-box;padding:6px 9px;border-radius:7px;font-size:12px;" +
				"background:var(--bg);color:var(--text);border:1px solid var(--border);outline:none;";

			const kindBar = document.createElement("div");
			kindBar.style.cssText = "display:flex;flex-wrap:wrap;gap:5px;";

			const list = document.createElement("div");
			list.style.cssText = "display:flex;flex-direction:column;gap:6px;";

			// Upstream apps/p4/plugins/things/what-is-here.tsx:37-160 & folded-rows.tsx:20-70 & from-label.tsx:14-30.
			const managedBar = document.createElement("label");
			managedBar.style.cssText =
				"display:flex;align-items:center;justify-content:space-between;gap:8px;padding:6px 9px;" +
				"border-radius:8px;background:var(--bg-elev);border:1px solid var(--border);font-size:11.5px;color:var(--text);cursor:pointer;";
			const showsLbl = document.createElement("span");
			showsLbl.textContent = "Show things from above";
			const showsInput = document.createElement("input");
			showsInput.type = "checkbox";
			showsInput.checked = true;
			showsInput.dataset.thingsShowsThings = "";
			managedBar.append(showsLbl, showsInput);
			// Upstream apps/p4/plugins/things/manage-dialog.tsx:12-28, who-is-here.tsx:57, share-and-ticks.tsx:62, invite-dialog.tsx:28.
			const peopleActions = document.createElement("div");
			peopleActions.style.cssText = "display:flex;flex-wrap:wrap;gap:6px;";
			const addThingBtn = document.createElement("button");
			addThingBtn.type = "button";
			addThingBtn.dataset.thingsOpenAdd = "";
			addThingBtn.textContent = "Add";
			addThingBtn.style.cssText = "padding:4px 9px;border-radius:6px;font-size:11.5px;font-weight:600;cursor:pointer;background:var(--bg-elev);color:var(--text);border:1px solid var(--border);";
			addThingBtn.onclick = () => openAddThingSheet({ triggerEl: addThingBtn, onAdded: () => { void loadManaged(); void loadThings(); } });
			const whatIsHereBtn = document.createElement("button");
			whatIsHereBtn.type = "button";
			whatIsHereBtn.dataset.thingsOpenWhat = "";
			whatIsHereBtn.textContent = "What is here";
			whatIsHereBtn.style.cssText = "padding:4px 9px;border-radius:6px;font-size:11.5px;font-weight:600;cursor:pointer;background:var(--bg-elev);color:var(--text);border:1px solid var(--border);";
			whatIsHereBtn.onclick = () => openManageDialog({ workspace: "", part: "what", triggerEl: whatIsHereBtn, onChanged: () => { void loadManaged(); void loadThings(); } });
			const settingsBtn = document.createElement("button");
			settingsBtn.type = "button";
			settingsBtn.dataset.thingsOpenSettings = "";
			settingsBtn.textContent = "Settings";
			settingsBtn.style.cssText = "padding:4px 9px;border-radius:6px;font-size:11.5px;font-weight:600;cursor:pointer;background:var(--bg-elev);color:var(--text);border:1px solid var(--border);";
			settingsBtn.onclick = () => openSettingsSheet({ target: { kind: "workspace", workspace: "" }, triggerEl: settingsBtn, onChanged: () => { void loadManaged(); void loadThings(); } });
			const whoIsHereBtn = document.createElement("button");
			whoIsHereBtn.type = "button";
			whoIsHereBtn.dataset.thingsOpenPeople = "";
			whoIsHereBtn.textContent = "Who is here";
			whoIsHereBtn.style.cssText = "padding:4px 9px;border-radius:6px;font-size:11.5px;font-weight:600;cursor:pointer;background:var(--bg-elev);color:var(--text);border:1px solid var(--border);";
			whoIsHereBtn.onclick = () => openWhoIsHereSheet("", whoIsHereBtn);
			const whoMayBtn = document.createElement("button");
			whoMayBtn.type = "button";
			whoMayBtn.dataset.thingsOpenShare = "";
			whoMayBtn.textContent = "Who may";
			whoMayBtn.style.cssText = "padding:4px 9px;border-radius:6px;font-size:11.5px;font-weight:600;cursor:pointer;background:var(--bg-elev);color:var(--text);border:1px solid var(--border);";
			whoMayBtn.onclick = () => openWhoMaySheet("", "", "Who may", whoMayBtn);
			const inviteBtn = document.createElement("button");
			inviteBtn.type = "button";
			inviteBtn.dataset.thingsOpenInvite = "";
			inviteBtn.textContent = "Invite";
			inviteBtn.style.cssText = "padding:4px 9px;border-radius:6px;font-size:11.5px;font-weight:600;cursor:pointer;background:var(--bg-elev);color:var(--text);border:1px solid var(--border);";
			inviteBtn.onclick = () => openInviteSheet("", "Pi", inviteBtn);
			const moveBtn = document.createElement("button");
			moveBtn.type = "button";
			moveBtn.dataset.thingsOpenMove = "";
			moveBtn.textContent = "Move";
			moveBtn.style.cssText = "padding:4px 9px;border-radius:6px;font-size:11.5px;font-weight:600;cursor:pointer;background:var(--bg-elev);color:var(--text);border:1px solid var(--border);";
			moveBtn.onclick = async () => {
				try {
					const root = await requestJSON("/api/things/workspaces");
					const children: Array<{ workspace: string; kind: string; name: string }> = Array.isArray(root?.children) ? root.children : [];
					if (!root?.info?.workspace || children.length === 0) {
						actionErr.set("No child workspaces to move.");
						return;
					}
					actionErr.clear();
					const first = children[0];
					openMoveDialog({
						parent: root.info.workspace,
						workspace: first.workspace,
						kind: first.kind,
						name: first.name,
						triggerEl: moveBtn,
						onMoved: () => { void loadManaged(); },
					});
				} catch (err: any) {
					actionErr.set(err?.message ? String(err.message) : String(err));
				}
			};
			peopleActions.append(addThingBtn, whatIsHereBtn, settingsBtn, whoIsHereBtn, whoMayBtn, inviteBtn, moveBtn);
			const actionErr = createActionError();
			wrap.append(summary, managedBar, peopleActions, actionErr.el, searchInput, kindBar, list);
			el.append(wrap);

			let disposed = false;
			let things: WorkspaceThing[] = loadLocalThings();
			let searchQuery = "";
			let activeKind = "all";
			let offlineMode = false;
			interface ManagedMeta {
				here: boolean;
				from?: string;
				hidden: boolean;
				letIn: boolean;
				onlyHere: boolean;
			}
			let managedById = new Map<string, ManagedMeta>();
			const loadManaged = async () => {
				try {
					const snap = await requestJSON("/api/things/managed");
					if (disposed || !snap) return;
					showsInput.checked = Boolean(snap.showsThings);
					const nextMap = new Map<string, ManagedMeta>();
					for (const row of [...(snap.here || []), ...(snap.above || [])]) {
						if (row && row.id) {
							nextMap.set(String(row.id), {
								here: Boolean(row.here),
								from: row.from ? String(row.from) : undefined,
								hidden: Boolean(row.hidden),
								letIn: row.letIn !== false,
								onlyHere: Boolean(row.onlyHere),
							});
						}
					}
					managedById = nextMap;
					renderList();
				} catch {}
			};
			showsInput.onchange = async () => {
				const nextVal = showsInput.checked;
				showsInput.disabled = true;
				try {
					await requestJSON("/api/things/managed", {
						method: "PATCH",
						headers: { "Content-Type": "application/json", Accept: "application/json" },
						body: JSON.stringify({ showsThings: nextVal }),
					});
					actionErr.clear();
				} catch (err: any) {
					showsInput.checked = !nextVal;
					actionErr.set(err?.message ? String(err.message) : String(err));
				} finally {
					showsInput.disabled = false;
				}
			};

			const requestJSON = async (path: string, init?: RequestInit) => {
				if (sh && typeof sh.apiFetch === "function") return sh.apiFetch(path, init);
				const res = await fetch(path, init);
				if (!res.ok) throw new Error(path + " returned HTTP " + res.status);
				return res.json();
			};

			const openThing = (item: WorkspaceThing) => {
				if (item.route === "notes") {
					window.dispatchEvent(
						new CustomEvent("piggy:open-inspector", {
							detail: { viewId: "piggy.notes.scratchpad" },
						}),
					);
				} else if (sh && typeof sh.setRoute === "function") {
					sh.setRoute(item.route);
				}
				window.dispatchEvent(
					new CustomEvent("piggy:open-thing", {
						detail: { id: item.id, name: item.name, kind: item.kind, route: item.route },
					}),
				);
			};

			const renderKindFilters = () => {
				kindBar.innerHTML = "";
				const kinds = Array.from(new Set(things.map((t) => t.kind).filter(Boolean))).sort();
				if (activeKind !== "all" && !kinds.includes(activeKind)) {
					activeKind = "all";
				}
				const choices = ["all", ...kinds];
				for (const kind of choices) {
					const pill = document.createElement("button");
					pill.type = "button";
					pill.textContent = kind === "all" ? "All" : kind;
					const selected = activeKind === kind;
					pill.style.cssText =
						"padding:2px 8px;border-radius:999px;font-size:10.5px;font-weight:600;cursor:pointer;" +
						"border:1px solid " + (selected ? "var(--accent)" : "var(--border)") + ";" +
						"background:" + (selected ? "var(--bg-elev)" : "var(--bg)") + ";" +
						"color:" + (selected ? "var(--accent)" : "var(--text-muted)") + ";";
					pill.onclick = () => {
						activeKind = kind;
						renderKindFilters();
						renderList();
					};
					kindBar.append(pill);
				}
			};

			const renderList = () => {
				countEl.textContent =
					things.length + " registered" + (offlineMode ? " · local fallback" : "");
				list.innerHTML = "";

				const q = searchQuery.trim().toLowerCase();
				const filtered = things.filter((item) => {
					if (activeKind !== "all" && item.kind !== activeKind) return false;
					if (!q) return true;
					return (
						item.name.toLowerCase().includes(q) ||
						item.kind.toLowerCase().includes(q) ||
						item.route.toLowerCase().includes(q) ||
						item.description.toLowerCase().includes(q)
					);
				});

				const rowsEl = createFoldedRows({
					hold: { kind: "ready", rows: filtered },
					order: (a, b) => {
						const pinDiff = Number(Boolean(b.pinned)) - Number(Boolean(a.pinned));
						return pinDiff !== 0 ? pinDiff : a.name.localeCompare(b.name);
					},
					hidden: (item) => Boolean(managedById.get(item.id)?.hidden),
					empty: "No workspace things match the current filter.",
					marker: "inspector",
					render: (item) => {
						const li = document.createElement("li");
						const card = document.createElement("div");
						card.style.cssText =
							"display:flex;flex-direction:column;gap:4px;padding:8px 10px;" +
							"background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

						const top = document.createElement("div");
						top.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:6px;";

						const openBtn = document.createElement("button");
						openBtn.type = "button";
						openBtn.style.cssText =
							"display:flex;align-items:center;gap:6px;flex:1;min-width:0;text-align:left;" +
							"background:transparent;border:0;padding:0;cursor:pointer;color:var(--text);";

						const nameEl = document.createElement("span");
						nameEl.textContent = nameOfThing(item.kind, item.name);
						nameEl.style.cssText =
							"font-weight:600;color:var(--text);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
						const kindEl = document.createElement("span");
						kindEl.textContent = item.kind;
						kindEl.style.cssText =
							"font-size:10.5px;font-family:monospace;color:var(--text-muted);flex-shrink:0;";
						openBtn.append(nameEl, kindEl);
						openBtn.onclick = () => openThing(item);

						const controls = document.createElement("div");
						controls.style.cssText = "display:flex;align-items:center;gap:4px;flex-shrink:0;";

						const pinBtn = document.createElement("button");
						pinBtn.type = "button";
						pinBtn.title = item.pinned ? "Unpin" : "Pin";
						pinBtn.textContent = item.pinned ? "★" : "☆";
						pinBtn.style.cssText =
							"padding:2px 6px;border-radius:6px;border:1px solid var(--border);cursor:pointer;" +
							"background:var(--bg);font-size:11.5px;color:" +
							(item.pinned ? "var(--warn)" : "var(--text-muted)") + ";";
						pinBtn.onclick = () => { void togglePin(item); };

						const delBtn = document.createElement("button");
						delBtn.type = "button";
						delBtn.textContent = "Delete";
						delBtn.style.cssText =
							"padding:2px 7px;border-radius:6px;border:1px solid var(--border);cursor:pointer;" +
							"background:var(--bg);font-size:10.5px;color:var(--err);";
						delBtn.onclick = () => { void deleteThing(item); };

						const meta = managedById.get(item.id);
						const fromEl = document.createElement("span");
						if (meta && !meta.here) {
							fromEl.dataset.thingsFrom = "above";
							fromEl.textContent = meta.from ? ("from " + meta.from) : "from above";
						} else {
							fromEl.dataset.thingsFrom = "here";
							fromEl.textContent = "set here";
						}
						fromEl.style.cssText = "font-size:10px;color:var(--text-dim);flex-shrink:0;";

						const itemSettingsBtn = document.createElement("button");
						itemSettingsBtn.type = "button";
						itemSettingsBtn.dataset.thingsItemSettings = item.id;
						itemSettingsBtn.title = "Settings";
						itemSettingsBtn.textContent = "⚙";
						itemSettingsBtn.style.cssText =
							"padding:2px 6px;border-radius:6px;border:1px solid var(--border);cursor:pointer;" +
							"background:var(--bg);font-size:11px;color:var(--text-muted);";
						itemSettingsBtn.onclick = () => openSettingsSheet({
							target: { kind: "thing", workspace: "", thing: item.id },
							triggerEl: itemSettingsBtn,
							onChanged: () => { void loadManaged(); void loadThings(); },
						});
						controls.append(fromEl, itemSettingsBtn, pinBtn, delBtn);
						top.append(openBtn, controls);

						const desc = document.createElement("div");
						desc.textContent = item.description || ("Opens route: " + item.route);
						desc.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.35;cursor:pointer;";
						desc.onclick = () => openThing(item);

						card.append(top, desc);
						li.append(card);
						return li;
					},
				});
				if (rowsEl) list.append(rowsEl);
			};

			const loadThings = async () => {
				try {
					const data = await requestJSON("/api/things");
					if (disposed) return;
					if (data && Array.isArray(data.things)) {
						things = data.things.map((item: Partial<WorkspaceThing>) => ({
							id: String(item.id || makeThingId()),
							name: String(item.name || "Untitled"),
							kind: String(item.kind || "workspace.object"),
							route: String(item.route || "home"),
							description: String(item.description || ""),
							pinned: Boolean(item.pinned),
						}));
						offlineMode = false;
						saveLocalThings(things);
					} else {
						things = loadLocalThings();
						offlineMode = true;
					}
				} catch {
					if (disposed) return;
					things = loadLocalThings();
					offlineMode = true;
				}
				renderKindFilters();
				renderList();
			};

			const createThing = async (payload: Omit<WorkspaceThing, "id">) => {
				try {
					const res = await requestJSON("/api/things", {
						method: "POST",
						headers: { "Content-Type": "application/json", Accept: "application/json" },
						body: JSON.stringify(payload),
					});
					if (disposed) return;
					if (res && Array.isArray(res.things)) {
						things = res.things;
					} else {
						const created = (res && res.thing ? res.thing : res) as Partial<WorkspaceThing>;
						things = [
							...things,
							{
								id: String(created?.id || makeThingId()),
								name: String(created?.name || payload.name),
								kind: String(created?.kind || payload.kind),
								route: String(created?.route || payload.route),
								description: String(created?.description || payload.description),
								pinned: Boolean(created?.pinned),
							},
						];
					}
					offlineMode = false;
					actionErr.clear();
				} catch (err: any) {
					if (disposed) return;
					actionErr.set(err?.message ? String(err.message) : String(err));
					offlineMode = true;
				}
				renderKindFilters();
				renderList();
			};

			const togglePin = async (item: WorkspaceThing) => {
				const nextPinned = !item.pinned;
				things = things.map((t) => (t.id === item.id ? { ...t, pinned: nextPinned } : t));
				saveLocalThings(things);
				renderList();
				try {
					await requestJSON("/api/things/" + encodeURIComponent(item.id), {
						method: "PATCH",
						headers: { "Content-Type": "application/json", Accept: "application/json" },
						body: JSON.stringify({ pinned: nextPinned }),
					});
					if (!disposed) { offlineMode = false; actionErr.clear(); }
				} catch (err: any) {
					if (!disposed) {
						actionErr.set(err?.message ? String(err.message) : String(err));
						offlineMode = true;
					}
				}
			};

			const deleteThing = async (item: WorkspaceThing) => {
				things = things.filter((t) => t.id !== item.id);
				saveLocalThings(things);
				renderKindFilters();
				renderList();
				try {
					await requestJSON("/api/things/" + encodeURIComponent(item.id), {
						method: "DELETE",
						headers: { Accept: "application/json" },
					});
					if (!disposed) { offlineMode = false; actionErr.clear(); }
				} catch (err: any) {
					if (!disposed) {
						actionErr.set(err?.message ? String(err.message) : String(err));
						offlineMode = true;
					}
				}
			};

			let activeCreateSheet: { close: () => void } | null = null;
			newBtn.onclick = () => {
				if (activeCreateSheet) {
					activeCreateSheet.close();
					activeCreateSheet = null;
					return;
				}
				createForm.style.display = "flex";
				activeCreateSheet = openSheetFrame({
					title: "Add to Workspace",
					children: createForm,
					triggerEl: newBtn,
					onClose: () => {
						activeCreateSheet = null;
					},
				});
				nameInput.focus();
			};

			cancelBtn.onclick = () => {
				if (activeCreateSheet) {
					activeCreateSheet.close();
					activeCreateSheet = null;
				}
			};

			createForm.onsubmit = (ev) => {
				ev.preventDefault();
				const name = nameInput.value.trim();
				if (!name) return;
				const kind = kindInput.value.trim() || "workspace.object";
				const route = routeInput.value.trim() || "home";
				const description = descInput.value.trim();
				nameInput.value = "";
				descInput.value = "";
				if (activeCreateSheet) {
					activeCreateSheet.close();
					activeCreateSheet = null;
				}
				void createThing({ name, kind, route, description, pinned: false });
			};

			searchInput.oninput = () => {
				searchQuery = searchInput.value;
				renderList();
			};

			renderKindFilters();
			renderList();
			void loadThings();
			void loadManaged();

			return () => {
				disposed = true;
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 3. @piggy/notes (upstream apps/p4/plugins/notes)
// ---------------------------------------------------------------------------

const p4NotesServerTS = `import { constant, defineFacet, local, str } from "@piggy/app/v1";

export const NotesStore = local("piggy.notes.store", {
	version: 1,
	params: {},
	members: {
		storage: str(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(NotesStore, () => ({
		storage: constant("localStorage"),
		status: constant("ready"),
	}));
});
`

const p4NotesWebTS = `import { defineFacet, registerView } from "@piggy/app/v1/web";

const NOTES_STORAGE_KEY = "piggy.notes.v2";
const LEGACY_V1_KEY = "piggy.notes.v1";
const LEGACY_SCRATCHPAD_KEY = "piggy.notes.scratchpad";

interface NoteDoc {
	id: string;
	title: string;
	body: string;
	updatedAt: number;
}

interface NotesState {
	activeId: string;
	notes: NoteDoc[];
}

function makeNoteId(): string {
	return "note_" + Date.now().toString(36) + "_" + Math.random().toString(36).slice(2, 7);
}

function createDefaultNote(title = "Scratchpad", body = ""): NoteDoc {
	return {
		id: makeNoteId(),
		title,
		body,
		updatedAt: Date.now(),
	};
}

function loadNotesState(): NotesState {
	try {
		const raw = localStorage.getItem(NOTES_STORAGE_KEY);
		if (raw) {
			const parsed = JSON.parse(raw);
			const list: NoteDoc[] = Array.isArray(parsed?.notes)
				? parsed.notes
						.filter((n: unknown): n is Record<string, unknown> => Boolean(n && typeof n === "object"))
						.map((n: Record<string, unknown>, idx: number) => ({
							id: typeof n.id === "string" && n.id ? n.id : makeNoteId(),
							title: typeof n.title === "string" && n.title.trim() ? n.title.trim() : "Note " + (idx + 1),
							body: typeof n.body === "string" ? n.body : typeof n.text === "string" ? n.text : "",
							updatedAt: typeof n.updatedAt === "number" ? n.updatedAt : Date.now(),
						}))
				: [];
			if (list.length > 0) {
				const activeId =
					typeof parsed?.activeId === "string" && list.some((n) => n.id === parsed.activeId)
						? parsed.activeId
						: list[0].id;
				return { activeId, notes: list };
			}
		}
	} catch {}

	const migrated: NoteDoc[] = [];

	// Auto-migrate legacy scratchpad string into a "Scratchpad" note.
	try {
		const legacyScratch = localStorage.getItem(LEGACY_SCRATCHPAD_KEY);
		if (legacyScratch && legacyScratch.trim()) {
			migrated.push(createDefaultNote("Scratchpad", legacyScratch));
		}
	} catch {}

	// Auto-migrate legacy piggy.notes.v1 array entries.
	try {
		const legacyV1 = localStorage.getItem(LEGACY_V1_KEY);
		if (legacyV1) {
			const parsed = JSON.parse(legacyV1);
			if (Array.isArray(parsed)) {
				let idx = 1;
				for (const item of parsed) {
					if (!item || typeof item.text !== "string") continue;
					const firstLine = item.text.split(/\r?\n/)[0]?.trim() || "";
					const title = firstLine ? firstLine.slice(0, 32) : "Note " + idx;
					migrated.push({
						id: typeof item.id === "string" && item.id ? item.id : makeNoteId(),
						title,
						body: item.text,
						updatedAt: typeof item.updatedAt === "number" ? item.updatedAt : Date.now(),
					});
					idx++;
				}
			}
		}
	} catch {}

	if (migrated.length === 0) {
		migrated.push(createDefaultNote("Scratchpad", ""));
	}

	const state: NotesState = { activeId: migrated[0].id, notes: migrated };
	saveNotesState(state);
	return state;
}

function saveNotesState(state: NotesState): void {
	try {
		localStorage.setItem(NOTES_STORAGE_KEY, JSON.stringify(state));
	} catch {}
}

function slugifyFilename(title: string): string {
	const clean = title
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, "-")
		.replace(/^-+|-+$/g, "");
	return (clean || "note") + ".md";
}

function countWords(text: string): number {
	const trimmed = text.trim();
	if (!trimmed) return 0;
	return trimmed.split(/\s+/).length;
}

export default defineFacet(() => {
	return registerView({
		id: "piggy.notes.scratchpad",
		slot: "inspector",
		title: "Notes",
		order: 100,
		render(el: HTMLElement) {
			el.innerHTML = "";

			let state: NotesState = loadNotesState();

			const wrap = document.createElement("div");
			wrap.style.cssText =
				"display:flex;flex-direction:column;gap:8px;padding:10px;font-size:12.5px;color:var(--text);height:100%;box-sizing:border-box;";

			// Top header + New Note
			const header = document.createElement("div");
			header.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";

			const titleEl = document.createElement("div");
			titleEl.textContent = "Workspace Notes";
			titleEl.style.cssText = "font-weight:700;font-size:13px;color:var(--text);";

			const newBtn = document.createElement("button");
			newBtn.type = "button";
			newBtn.textContent = "+ New Note";
			newBtn.style.cssText =
				"background:var(--accent);color:var(--on-accent);border:0;border-radius:7px;" +
				"padding:5px 10px;font-size:11.5px;font-weight:700;cursor:pointer;flex-shrink:0;";

			header.append(titleEl, newBtn);

			// Switcher row (dropdown + chips)
			const switcherRow = document.createElement("div");
			switcherRow.style.cssText = "display:flex;align-items:center;gap:6px;";

			const noteSelect = document.createElement("select");
			noteSelect.setAttribute("aria-label", "Select note");
			noteSelect.style.cssText =
				"flex:1;min-width:0;padding:5px 8px;border-radius:7px;font-size:12px;font-weight:600;" +
				"background:var(--bg-elev);color:var(--text);border:1px solid var(--border);cursor:pointer;";

			const renameBtn = document.createElement("button");
			renameBtn.type = "button";
			renameBtn.textContent = "Rename";
			renameBtn.style.cssText =
				"background:var(--bg-elev);color:var(--text);border:1px solid var(--border);" +
				"border-radius:7px;padding:5px 8px;font-size:11.5px;font-weight:600;cursor:pointer;flex-shrink:0;";

			const deleteBtn = document.createElement("button");
			deleteBtn.type = "button";
			deleteBtn.textContent = "Delete";
			deleteBtn.style.cssText =
				"background:var(--bg-elev);color:var(--err);border:1px solid var(--border);" +
				"border-radius:7px;padding:5px 8px;font-size:11.5px;font-weight:600;cursor:pointer;flex-shrink:0;";

			switcherRow.append(noteSelect, renameBtn, deleteBtn);

			// Inline rename bar (hidden by default)
			const renameRow = document.createElement("div");
			renameRow.style.cssText =
				"display:none;align-items:center;gap:6px;padding:6px 8px;border-radius:7px;" +
				"background:var(--bg-elev);border:1px solid var(--accent);";

			const renameInput = document.createElement("input");
			renameInput.type = "text";
			renameInput.placeholder = "Note title...";
			renameInput.style.cssText =
				"flex:1;min-width:0;padding:4px 7px;border-radius:6px;font-size:12px;" +
				"background:var(--bg);color:var(--text);border:1px solid var(--border);";

			const renameSaveBtn = document.createElement("button");
			renameSaveBtn.type = "button";
			renameSaveBtn.textContent = "Save";
			renameSaveBtn.style.cssText =
				"background:var(--accent);color:var(--on-accent);border:0;border-radius:6px;" +
				"padding:4px 9px;font-size:11px;font-weight:700;cursor:pointer;";

			const renameCancelBtn = document.createElement("button");
			renameCancelBtn.type = "button";
			renameCancelBtn.textContent = "Cancel";
			renameCancelBtn.style.cssText =
				"background:var(--bg);color:var(--text-muted);border:1px solid var(--border);" +
				"border-radius:6px;padding:4px 8px;font-size:11px;cursor:pointer;";

			renameRow.append(renameInput, renameSaveBtn, renameCancelBtn);

			// Sidebar chips strip for quick switching
			const chipsRow = document.createElement("div");
			chipsRow.style.cssText =
				"display:flex;flex-wrap:wrap;gap:5px;max-height:76px;overflow-y:auto;";

			// Editor textarea
			const editor = document.createElement("textarea");
			editor.rows = 12;
			editor.placeholder = "Write markdown notes for this workspace...";
			editor.style.cssText =
				"width:100%;flex:1;min-height:180px;box-sizing:border-box;resize:vertical;padding:9px 10px;" +
				"border-radius:8px;border:1px solid var(--border);background:var(--bg-elev);color:var(--text);" +
				"font-family:var(--mono,monospace);font-size:12px;line-height:1.5;";

			// Footer: live word/char count + timestamp + Download .md
			const footer = document.createElement("div");
			footer.style.cssText =
				"display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;";

			const statsEl = document.createElement("div");
			statsEl.style.cssText = "font-size:11px;color:var(--text-muted);";

			const downloadBtn = document.createElement("button");
			downloadBtn.type = "button";
			downloadBtn.textContent = "Download .md";
			downloadBtn.style.cssText =
				"background:var(--bg-elev);color:var(--text);border:1px solid var(--border);" +
				"border-radius:7px;padding:4px 9px;font-size:11.5px;font-weight:600;cursor:pointer;";

			footer.append(statsEl, downloadBtn);

			wrap.append(header, switcherRow, renameRow, chipsRow, editor, footer);
			el.append(wrap);

			const getActiveNote = (): NoteDoc => {
				const found = state.notes.find((n) => n.id === state.activeId);
				if (found) return found;
				if (state.notes.length === 0) {
					const fresh = createDefaultNote("Scratchpad", "");
					state.notes.push(fresh);
				}
				state.activeId = state.notes[0].id;
				return state.notes[0];
			};

			const updateStats = (note: NoteDoc) => {
				const words = countWords(note.body);
				const chars = note.body.length;
				const ts = new Date(note.updatedAt).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
				statsEl.textContent =
					words + (words === 1 ? " word" : " words") + " · " +
					chars + (chars === 1 ? " char" : " chars") + " · saved " + ts;
			};

			const closeRename = () => {
				renameRow.style.display = "none";
			};

			const openRename = () => {
				const active = getActiveNote();
				renameInput.value = active.title;
				renameRow.style.display = "flex";
				renameInput.focus();
				renameInput.select();
			};

			const renderAll = () => {
				const active = getActiveNote();

				// Populate select dropdown
				noteSelect.innerHTML = "";
				for (const note of state.notes) {
					const opt = document.createElement("option");
					opt.value = note.id;
					opt.textContent = note.title;
					if (note.id === active.id) opt.selected = true;
					noteSelect.append(opt);
				}

				// Populate quick-switch chips
				chipsRow.innerHTML = "";
				for (const note of state.notes) {
					const chip = document.createElement("button");
					chip.type = "button";
					chip.textContent = note.title;
					const isActive = note.id === active.id;
					chip.style.cssText =
						"padding:3px 9px;border-radius:999px;font-size:11px;font-weight:600;cursor:pointer;" +
						"max-width:140px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" +
						(isActive
							? "background:var(--accent);color:var(--on-accent);border:1px solid var(--accent);"
							: "background:var(--bg-elev);color:var(--text-muted);border:1px solid var(--border);");
					chip.onclick = () => {
						closeRename();
						state.activeId = note.id;
						saveNotesState(state);
						renderAll();
					};
					chipsRow.append(chip);
				}

				if (editor.value !== active.body) {
					editor.value = active.body;
				}
				deleteBtn.disabled = state.notes.length <= 1;
				deleteBtn.style.opacity = state.notes.length <= 1 ? "0.45" : "1";
				updateStats(active);
			};

			const commitRename = () => {
				const nextTitle = renameInput.value.trim();
				if (nextTitle) {
					const active = getActiveNote();
					active.title = nextTitle;
					active.updatedAt = Date.now();
					saveNotesState(state);
				}
				closeRename();
				renderAll();
			};

			noteSelect.onchange = () => {
				closeRename();
				state.activeId = noteSelect.value;
				saveNotesState(state);
				renderAll();
			};

			newBtn.onclick = () => {
				closeRename();
				const next = createDefaultNote("Note " + (state.notes.length + 1), "");
				state.notes.unshift(next);
				state.activeId = next.id;
				saveNotesState(state);
				renderAll();
				openRename();
			};

			renameBtn.onclick = () => {
				if (renameRow.style.display === "flex") {
					closeRename();
				} else {
					openRename();
				}
			};
			renameSaveBtn.onclick = commitRename;
			renameCancelBtn.onclick = closeRename;
			renameInput.onkeydown = (ev: KeyboardEvent) => {
				if (ev.key === "Enter") {
					ev.preventDefault();
					commitRename();
				} else if (ev.key === "Escape") {
					ev.preventDefault();
					closeRename();
				}
			};

			deleteBtn.onclick = () => {
				if (state.notes.length <= 1) return;
				closeRename();
				const active = getActiveNote();
				state.notes = state.notes.filter((n) => n.id !== active.id);
				state.activeId = state.notes[0].id;
				saveNotesState(state);
				renderAll();
			};

			editor.oninput = () => {
				const active = getActiveNote();
				active.body = editor.value;
				active.updatedAt = Date.now();
				saveNotesState(state);
				updateStats(active);
			};

			downloadBtn.onclick = () => {
				const active = getActiveNote();
				const md = "# " + active.title + "\n\n" + active.body + (active.body.endsWith("\n") ? "" : "\n");
				const blob = new Blob([md], { type: "text/markdown;charset=utf-8" });
				const url = URL.createObjectURL(blob);
				const a = document.createElement("a");
				a.href = url;
				a.download = slugifyFilename(active.title);
				document.body.append(a);
				a.click();
				a.remove();
				URL.revokeObjectURL(url);
			};

			const onStorage = (ev: StorageEvent) => {
				if (ev.key === NOTES_STORAGE_KEY) {
					state = loadNotesState();
					renderAll();
				}
			};
			window.addEventListener("storage", onStorage);

			renderAll();

			return () => {
				window.removeEventListener("storage", onStorage);
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 4. @piggy/host-bridge (upstream apps/p4/plugins/host-bridge)
// ---------------------------------------------------------------------------

const p4HostBridgeServerTS = `import { bool, constant, defineFacet, local, str } from "@piggy/app/v1";

export const HostBridgeInfo = local("piggy.hostbridge.info", {
	version: 1,
	params: {},
	members: {
		shell: str(),
		safeArea: bool(),
		floatingControls: bool(),
		singleInstance: bool(),
		nativeMenu: bool(),
		systemTray: bool(),
		deepLinks: bool(),
	},
});

export default defineFacet((host) => {
	host.serve(HostBridgeInfo, () => ({
		shell: constant("mygo"),
		safeArea: constant(true),
		floatingControls: constant(true),
		singleInstance: constant(true),
		nativeMenu: constant(true),
		systemTray: constant(true),
		deepLinks: constant(true),
	}));
});
`

const p4HostBridgeWebTS = `import { defineFacet, getShell, registerView } from "@piggy/app/v1/web";
const SAFE_AREA_PROPS = [
	"--safe-area-inset-top",
	"--safe-area-inset-right",
	"--safe-area-inset-bottom",
	"--safe-area-inset-left",
] as const;

interface SafeAreaInsets {
	top: number;
	right: number;
	bottom: number;
	left: number;
}

function detectHostShell(): string {
	const w = window as unknown as Record<string, unknown>;
	if (w.__MYGO__ || w.mygo) return "mygo";
	const webkit = w.webkit as { messageHandlers?: Record<string, unknown> } | undefined;
	if (webkit?.messageHandlers?.mygo || webkit?.messageHandlers?.hostBridge) return "mygo";
	if (typeof navigator !== "undefined" && /mygo/i.test(navigator.userAgent || "")) return "mygo";
	return "browser";
}

function readSafeAreaInsets(): SafeAreaInsets {
	const insets: SafeAreaInsets = { top: 0, right: 0, bottom: 0, left: 0 };
	const w = window as unknown as {
		__PIGGY_SAFE_AREA__?: Partial<SafeAreaInsets>;
	};
	if (w.__PIGGY_SAFE_AREA__) {
		insets.top = Number(w.__PIGGY_SAFE_AREA__.top) || 0;
		insets.right = Number(w.__PIGGY_SAFE_AREA__.right) || 0;
		insets.bottom = Number(w.__PIGGY_SAFE_AREA__.bottom) || 0;
		insets.left = Number(w.__PIGGY_SAFE_AREA__.left) || 0;
		return insets;
	}
	const nav = navigator as unknown as {
		windowControlsOverlay?: { visible?: boolean; getTitlebarAreaRect?: () => DOMRect };
	};
	if (nav?.windowControlsOverlay?.visible && typeof nav.windowControlsOverlay.getTitlebarAreaRect === "function") {
		const rect = nav.windowControlsOverlay.getTitlebarAreaRect();
		if (rect) {
			insets.top = Math.max(0, Math.round(rect.y || 0));
			insets.left = Math.max(0, Math.round(rect.x || 0));
		}
	}
	return insets;
}

export default defineFacet(() => {
	const sh = getShell();
	const root = document.documentElement;

	const prevHostShell = root.dataset.hostShell;
	const prevTitle = document.title;
	const prevProps = new Map<string, string>();
	for (const prop of SAFE_AREA_PROPS) {
		prevProps.set(prop, root.style.getPropertyValue(prop));
	}

	const hostShell = detectHostShell();
	root.dataset.hostShell = hostShell;

	const applySafeArea = () => {
		const insets = readSafeAreaInsets();
		root.style.setProperty("--safe-area-inset-top", insets.top + "px");
		root.style.setProperty("--safe-area-inset-right", insets.right + "px");
		root.style.setProperty("--safe-area-inset-bottom", insets.bottom + "px");
		root.style.setProperty("--safe-area-inset-left", insets.left + "px");
	};

	const syncTitle = () => {
		const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
		const route = st && (st.activeRoute || st.route) ? String(st.activeRoute || st.route) : "";
		const nextTitle = route ? "Piggy · " + route.charAt(0).toUpperCase() + route.slice(1) : "Piggy";
		if (document.title !== nextTitle) {
			document.title = nextTitle;
		}
		window.dispatchEvent(new CustomEvent("piggy:host-title", { detail: { title: nextTitle, shell: hostShell } }));
		if (window.parent && window.parent !== window) {
			try {
				window.parent.postMessage({ type: "piggy:host-title", title: nextTitle, shell: hostShell }, "*");
			} catch {}
		}
	};

	const onKeyDown = (ev: KeyboardEvent) => {
		if (!(ev.metaKey || ev.ctrlKey)) return;
		const key = ev.key.toLowerCase();
		let shortcut: string | null = null;
		if (key === "k") shortcut = "command-palette";
		else if (key === "b") shortcut = "toggle-sidebar";
		else if (key === "n" && !ev.shiftKey) shortcut = "new-session";
		else if (key === "r" && ev.shiftKey) shortcut = "apply-plugins";
		if (!shortcut) return;

		const detail = {
			shortcut,
			key,
			metaKey: ev.metaKey,
			ctrlKey: ev.ctrlKey,
			shiftKey: ev.shiftKey,
			shell: hostShell,
		};
		window.dispatchEvent(new CustomEvent("piggy:host-shortcut", { detail }));
		if (window.parent && window.parent !== window) {
			try {
				window.parent.postMessage({ type: "piggy:host-shortcut", ...detail }, "*");
			} catch {}
		}
	};

	const onResize = () => applySafeArea();
	const onRouteChange = () => syncTitle();

	applySafeArea();
	syncTitle();

	window.addEventListener("resize", onResize);
	window.addEventListener("popstate", onRouteChange);
	window.addEventListener("hashchange", onRouteChange);
	window.addEventListener("keydown", onKeyDown);

	const wco = (navigator as unknown as {
		windowControlsOverlay?: EventTarget;
	})?.windowControlsOverlay;
	if (wco && typeof wco.addEventListener === "function") {
		wco.addEventListener("geometrychange", onResize);
	}

	let unsub: (() => void) | undefined;
	if (sh && typeof sh.subscribe === "function") {
		unsub = sh.subscribe(() => {
			syncTitle();
		});
	}

	const isDesktopHost = hostShell === "mygo";
	const capabilities: ReadonlyArray<{ label: string; detail: string; active: boolean }> = [
		{ label: "Single-Instance Lock", detail: "Focus existing window & forward args", active: isDesktopHost },
		{ label: "Native Menu Bar", detail: "File, Edit, View, Window shortcuts", active: isDesktopHost },
		{ label: "System Tray", detail: "Quick switch & quit menu bar item", active: isDesktopHost },
		{ label: "pig:// Deep Links", detail: "home, coding, admin, session, durable", active: isDesktopHost },
	];

	const unregView = registerView({
		id: "piggy.hostbridge.inspector",
		slot: "inspector",
		title: "Host",
		order: 110,
		render(el: HTMLElement) {
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText = "display:flex;flex-direction:column;gap:8px;padding:10px;font-size:12.5px;color:var(--text);";

			const header = document.createElement("div");
			header.style.cssText =
				"display:flex;align-items:center;justify-content:space-between;gap:8px;" +
				"padding:8px 10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

			const titleBox = document.createElement("div");
			const titleEl = document.createElement("div");
			titleEl.textContent = "Desktop Host Bridge";
			titleEl.style.cssText = "font-weight:600;color:var(--text);";
			const subEl = document.createElement("div");
			subEl.textContent = "Shell: " + hostShell + (isDesktopHost ? " (native desktop)" : " (web browser)");
			subEl.style.cssText = "font-size:11.5px;color:var(--text-muted);margin-top:2px;";
			titleBox.append(titleEl, subEl);

			const badge = document.createElement("span");
			badge.textContent = isDesktopHost ? "Native" : "Browser";
			badge.style.cssText =
				"padding:2px 8px;border-radius:999px;font-size:11px;font-weight:600;" +
				"border:1px solid var(--border);background:var(--bg);" +
				(isDesktopHost ? "color:var(--accent);" : "color:var(--text-muted);");
			header.append(titleBox, badge);

			const list = document.createElement("div");
			list.style.cssText = "display:flex;flex-direction:column;gap:6px;";
			for (const cap of capabilities) {
				const row = document.createElement("div");
				row.style.cssText =
					"display:flex;align-items:center;justify-content:space-between;gap:8px;" +
					"padding:7px 9px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";
				const left = document.createElement("div");
				const nameEl = document.createElement("div");
				nameEl.textContent = cap.label;
				nameEl.style.cssText = "font-weight:600;font-size:12px;color:var(--text);";
				const descEl = document.createElement("div");
				descEl.textContent = cap.detail;
				descEl.style.cssText = "font-size:11px;color:var(--text-muted);margin-top:1px;";
				left.append(nameEl, descEl);

				const status = document.createElement("span");
				status.textContent = cap.active ? "Active" : "Desktop only";
				status.style.cssText =
					"font-size:11px;font-weight:600;white-space:nowrap;" +
					(cap.active ? "color:var(--accent);" : "color:var(--text-muted);");
				row.append(left, status);
				list.append(row);
			}

			const actions = document.createElement("div");
			actions.style.cssText =
				"display:flex;flex-direction:column;gap:6px;padding:8px 10px;" +
				"background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

			const testBtn = document.createElement("button");
			testBtn.type = "button";
			testBtn.textContent = "Test pig://admin/secrets";
			testBtn.style.cssText =
				"background:var(--bg);color:var(--text);border:1px solid var(--border);" +
				"border-radius:7px;padding:6px 10px;font-size:12px;font-weight:600;cursor:pointer;text-align:left;";

			const statusEl = document.createElement("div");
			statusEl.textContent = "Dispatches piggy:deeplink into the active shell.";
			statusEl.style.cssText = "font-size:11px;color:var(--text-muted);";

			testBtn.onclick = () => {
				const detail = { url: "pig://admin/secrets", route: "admin", tab: "secrets" };
				window.dispatchEvent(new CustomEvent("piggy:deeplink", { detail }));
				statusEl.textContent = "Dispatched pig://admin/secrets";
			};

			actions.append(testBtn, statusEl);
			wrap.append(header, list, actions);
			el.append(wrap);
		},
	});

	return () => {
		if (typeof unregView === "function") unregView();
		window.removeEventListener("resize", onResize);
		window.removeEventListener("popstate", onRouteChange);
		window.removeEventListener("hashchange", onRouteChange);
		window.removeEventListener("keydown", onKeyDown);
		if (wco && typeof wco.removeEventListener === "function") {
			wco.removeEventListener("geometrychange", onResize);
		}
		if (typeof unsub === "function") unsub();

		if (prevHostShell === undefined) {
			delete root.dataset.hostShell;
		} else {
			root.dataset.hostShell = prevHostShell;
		}
		for (const prop of SAFE_AREA_PROPS) {
			const prev = prevProps.get(prop) || "";
			if (prev) {
				root.style.setProperty(prop, prev);
			} else {
				root.style.removeProperty(prop);
			}
		}
		document.title = prevTitle;
	};
});
`
