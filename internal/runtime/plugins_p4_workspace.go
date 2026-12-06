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
	enabled: boolean;
}

const BUILTIN_CODING_TOOLS: ReadonlyArray<ToolCapability> = [
	{ name: "read", category: "coding", description: "Read files, directories, and line ranges in the workspace", enabled: true },
	{ name: "write", category: "coding", description: "Create or overwrite files in the workspace", enabled: true },
	{ name: "edit", category: "coding", description: "Apply targeted edits to existing workspace files", enabled: true },
	{ name: "bash", category: "coding", description: "Run shell commands, builds, and tests in the workspace", enabled: true },
	{ name: "mcp", category: "bridge", description: "Connect external Model Context Protocol tool servers", enabled: true },
];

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

			const list = document.createElement("div");
			list.style.cssText = "display:flex;flex-direction:column;gap:6px;";

			wrap.append(header, list);
			el.append(wrap);

			let disposed = false;

			const fetchJSON = async (path: string) => {
				if (sh && typeof sh.apiFetch === "function") return sh.apiFetch(path);
				const res = await fetch(path);
				return res.json();
			};

			const selectedBackendId = (): string => {
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				if (st && st.activeHarness) return String(st.activeHarness);
				if (st && st.backend) return String(st.backend);
				if (st && st.harness) return String(st.harness);
				return "pig";
			};

			const renderCapabilities = (backendLabel: string, tools: ReadonlyArray<ToolCapability>) => {
				subEl.textContent = "Backend: " + backendLabel + " · " + tools.length + " capabilities";
				list.innerHTML = "";
				for (const tool of tools) {
					const card = document.createElement("div");
					card.style.cssText =
						"display:flex;align-items:flex-start;justify-content:space-between;gap:8px;" +
						"padding:8px 10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

					const info = document.createElement("div");
					info.style.cssText = "min-width:0;flex:1;";

					const nameRow = document.createElement("div");
					nameRow.style.cssText = "display:flex;align-items:center;gap:6px;margin-bottom:2px;";
					const nameEl = document.createElement("span");
					nameEl.textContent = tool.name;
					nameEl.style.cssText = "font-weight:600;color:var(--text);font-family:monospace;";
					const catEl = document.createElement("span");
					catEl.textContent = tool.category;
					catEl.style.cssText =
						"font-size:10.5px;padding:1px 6px;border-radius:999px;" +
						"border:1px solid var(--border);color:var(--text-muted);background:var(--bg);";
					nameRow.append(nameEl, catEl);

					const descEl = document.createElement("div");
					descEl.textContent = tool.description;
					descEl.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.35;";
					info.append(nameRow, descEl);

					const badge = document.createElement("span");
					badge.textContent = tool.enabled ? "ready" : "off";
					badge.style.cssText =
						"font-size:10.5px;font-weight:700;padding:2px 7px;border-radius:999px;flex-shrink:0;" +
						"border:1px solid " + (tool.enabled ? "var(--ok)" : "var(--border)") + ";" +
						"color:" + (tool.enabled ? "var(--ok)" : "var(--text-muted)") + ";";

					card.append(info, badge);
					list.append(card);
				}
			};

			const load = async () => {
				const backendId = selectedBackendId();
				let backendLabel = backendId;
				const caps: ToolCapability[] = BUILTIN_CODING_TOOLS.map((t) => ({ ...t }));
				try {
					const fleet = await fetchJSON("/api/fleet");
					if (disposed) return;
					const harnesses = Array.isArray(fleet?.harnesses) ? fleet.harnesses : [];
					const active = harnesses.find((h: Record<string, unknown>) => String(h.id || "") === backendId) || harnesses[0];
					if (active) {
						backendLabel = String(active.name || active.id || backendId);
						if (Array.isArray(active.tools)) {
							for (const extra of active.tools) {
								const name = typeof extra === "string" ? extra : String((extra as Record<string, unknown>)?.name || "");
								if (!name || caps.some((c) => c.name === name)) continue;
								caps.push({
									name,
									category: "harness",
									description: typeof extra === "object" && extra && "description" in extra
										? String((extra as Record<string, unknown>).description || "Harness capability")
										: "Provided by " + backendLabel,
									enabled: true,
								});
							}
						}
					}
				} catch {
					if (disposed) return;
				}
				renderCapabilities(backendLabel, caps);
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

const p4ThingsWebTS = `import { defineFacet, getShell, registerView } from "@piggy/app/v1/web";

interface RegisteredThing {
	name: string;
	kind: string;
	route: string;
	description: string;
	isDefault?: boolean;
}

const WORKSPACE_THINGS: ReadonlyArray<RegisteredThing> = [
	{
		name: "Home",
		kind: "home.app",
		route: "home",
		description: "Default workspace landing surface and quick-start prompts",
		isDefault: true,
	},
	{
		name: "Coding",
		kind: "coding.workspace",
		route: "coding",
		description: "Workspace files, git diff, and interactive coding session",
	},
	{
		name: "Sessions",
		kind: "sessions.index",
		route: "coding",
		description: "Unified multi-harness conversation history and active runs",
	},
	{
		name: "Notes",
		kind: "notes.notes",
		route: "notes",
		description: "Persistent workspace scratchpad and shared notebooks",
	},
	{
		name: "Plugins",
		kind: "plugins.catalog",
		route: "plugins",
		description: "Live-reloaded Chord server and browser facets",
	},
];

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
			const titleEl = document.createElement("div");
			titleEl.textContent = "Workspace Objects & Apps";
			titleEl.style.cssText = "font-weight:600;color:var(--text);";
			const countEl = document.createElement("span");
			countEl.textContent = WORKSPACE_THINGS.length + " registered";
			countEl.style.cssText = "font-size:11px;color:var(--text-muted);";
			summary.append(titleEl, countEl);

			const list = document.createElement("div");
			list.style.cssText = "display:flex;flex-direction:column;gap:6px;";

			for (const item of WORKSPACE_THINGS) {
				const btn = document.createElement("button");
				btn.type = "button";
				btn.style.cssText =
					"display:flex;flex-direction:column;gap:3px;text-align:left;width:100%;" +
					"padding:9px 10px;background:var(--bg-elev);border:1px solid var(--border);" +
					"border-radius:8px;cursor:pointer;color:var(--text);";

				const top = document.createElement("div");
				top.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;width:100%;";

				const left = document.createElement("div");
				left.style.cssText = "display:flex;align-items:center;gap:6px;";
				const nameEl = document.createElement("span");
				nameEl.textContent = item.name;
				nameEl.style.cssText = "font-weight:600;color:var(--text);";
				const kindEl = document.createElement("span");
				kindEl.textContent = item.kind;
				kindEl.style.cssText = "font-size:11px;font-family:monospace;color:var(--text-muted);";
				left.append(nameEl, kindEl);

				top.append(left);

				if (item.isDefault) {
					const badge = document.createElement("span");
					badge.textContent = "default";
					badge.style.cssText =
						"font-size:10.5px;font-weight:700;padding:1px 7px;border-radius:999px;" +
						"border:1px solid var(--accent);color:var(--accent);";
					top.append(badge);
				}

				const desc = document.createElement("div");
				desc.textContent = item.description;
				desc.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.35;";

				btn.append(top, desc);
				btn.onclick = () => {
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
							detail: { name: item.name, kind: item.kind, route: item.route },
						}),
					);
				};
				list.append(btn);
			}

			wrap.append(summary, list);
			el.append(wrap);

			return () => {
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

const NOTES_STORAGE_KEY = "piggy.notes.v1";

interface NoteEntry {
	id: string;
	text: string;
	updatedAt: number;
}

function loadNotes(): NoteEntry[] {
	try {
		const raw = localStorage.getItem(NOTES_STORAGE_KEY);
		if (!raw) return [];
		const parsed = JSON.parse(raw);
		if (!Array.isArray(parsed)) return [];
		return parsed
			.filter((n): n is NoteEntry => Boolean(n && typeof n.id === "string" && typeof n.text === "string"))
			.map((n) => ({
				id: n.id,
				text: n.text,
				updatedAt: typeof n.updatedAt === "number" ? n.updatedAt : Date.now(),
			}));
	} catch {
		return [];
	}
}

function saveNotes(notes: NoteEntry[]): void {
	try {
		localStorage.setItem(NOTES_STORAGE_KEY, JSON.stringify(notes));
	} catch {}
}

function makeNoteId(): string {
	return "note_" + Date.now().toString(36) + "_" + Math.random().toString(36).slice(2, 7);
}

export default defineFacet(() => {
	return registerView({
		id: "piggy.notes.scratchpad",
		slot: "inspector",
		title: "Notes",
		order: 100,
		render(el: HTMLElement) {
			el.innerHTML = "";

			let notes: NoteEntry[] = loadNotes();
			let editingId: string | null = null;
			let order: "newest" | "oldest" = "newest";

			const wrap = document.createElement("div");
			wrap.style.cssText = "display:flex;flex-direction:column;gap:10px;padding:10px;font-size:12.5px;color:var(--text);";

			const header = document.createElement("div");
			header.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";
			const titleEl = document.createElement("div");
			titleEl.textContent = "Workspace Notes";
			titleEl.style.cssText = "font-weight:600;color:var(--text);";
			const orderBtn = document.createElement("button");
			orderBtn.type = "button";
			orderBtn.style.cssText =
				"background:var(--bg-elev);color:var(--text-muted);border:1px solid var(--border);" +
				"border-radius:7px;padding:3px 8px;font-size:11px;cursor:pointer;";
			header.append(titleEl, orderBtn);

			const composer = document.createElement("div");
			composer.style.cssText =
				"display:flex;flex-direction:column;gap:6px;padding:8px;" +
				"background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

			const input = document.createElement("textarea");
			input.rows = 3;
			input.placeholder = "Write a quick workspace note...";
			input.style.cssText =
				"width:100%;box-sizing:border-box;resize:vertical;padding:7px 8px;border-radius:6px;" +
				"border:1px solid var(--border);background:var(--bg);color:var(--text);font:inherit;";

			const addRow = document.createElement("div");
			addRow.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";
			const hint = document.createElement("span");
			hint.textContent = "Saved locally in browser";
			hint.style.cssText = "font-size:11px;color:var(--text-muted);";
			const addBtn = document.createElement("button");
			addBtn.type = "button";
			addBtn.textContent = "Add Note";
			addBtn.style.cssText =
				"background:var(--accent);color:var(--on-accent);border:0;border-radius:7px;" +
				"padding:5px 10px;font-size:11.5px;font-weight:700;cursor:pointer;";
			addRow.append(hint, addBtn);
			composer.append(input, addRow);

			const list = document.createElement("div");
			list.style.cssText = "display:flex;flex-direction:column;gap:8px;";

			wrap.append(header, composer, list);
			el.append(wrap);

			const commit = () => {
				saveNotes(notes);
				renderList();
			};

			const createNote = () => {
				const text = input.value.trim();
				if (!text) return;
				notes.push({ id: makeNoteId(), text, updatedAt: Date.now() });
				input.value = "";
				commit();
			};

			addBtn.onclick = createNote;
			input.onkeydown = (ev: KeyboardEvent) => {
				if ((ev.metaKey || ev.ctrlKey) && ev.key === "Enter") {
					ev.preventDefault();
					createNote();
				}
			};

			orderBtn.onclick = () => {
				order = order === "newest" ? "oldest" : "newest";
				renderList();
			};

			const renderList = () => {
				orderBtn.textContent = order === "newest" ? "Order: Newest" : "Order: Oldest";
				list.innerHTML = "";

				if (notes.length === 0) {
					const empty = document.createElement("div");
					empty.textContent = "No notes yet. Add a note above to keep context alongside your workspace.";
					empty.style.cssText =
						"padding:12px;text-align:center;color:var(--text-muted);font-size:12px;" +
						"border:1px dashed var(--border);border-radius:8px;";
					list.append(empty);
					return;
				}

				const sorted = [...notes].sort((a, b) =>
					order === "newest" ? b.updatedAt - a.updatedAt : a.updatedAt - b.updatedAt,
				);

				for (const note of sorted) {
					const card = document.createElement("div");
					card.style.cssText =
						"display:flex;flex-direction:column;gap:6px;padding:9px 10px;" +
						"background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;";

					if (editingId === note.id) {
						const area = document.createElement("textarea");
						area.rows = 3;
						area.value = note.text;
						area.style.cssText =
							"width:100%;box-sizing:border-box;resize:vertical;padding:6px 8px;border-radius:6px;" +
							"border:1px solid var(--accent);background:var(--bg);color:var(--text);font:inherit;";

						const actions = document.createElement("div");
						actions.style.cssText = "display:flex;justify-content:flex-end;gap:6px;";

						const cancelBtn = document.createElement("button");
						cancelBtn.type = "button";
						cancelBtn.textContent = "Cancel";
						cancelBtn.style.cssText =
							"background:var(--bg);color:var(--text-muted);border:1px solid var(--border);" +
							"border-radius:6px;padding:4px 8px;font-size:11px;cursor:pointer;";
						cancelBtn.onclick = () => {
							editingId = null;
							renderList();
						};

						const saveBtn = document.createElement("button");
						saveBtn.type = "button";
						saveBtn.textContent = "Save";
						saveBtn.style.cssText =
							"background:var(--ok);color:var(--on-accent);border:0;border-radius:6px;" +
							"padding:4px 9px;font-size:11px;font-weight:700;cursor:pointer;";
						saveBtn.onclick = () => {
							const next = area.value.trim();
							if (!next) return;
							note.text = next;
							note.updatedAt = Date.now();
							editingId = null;
							commit();
						};

						actions.append(cancelBtn, saveBtn);
						card.append(area, actions);
					} else {
						const body = document.createElement("div");
						body.textContent = note.text;
						body.style.cssText = "white-space:pre-wrap;word-break:break-word;line-height:1.4;color:var(--text);";

						const footer = document.createElement("div");
						footer.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";

						const ts = document.createElement("span");
						ts.textContent = new Date(note.updatedAt).toLocaleString();
						ts.style.cssText = "font-size:10.5px;color:var(--text-muted);";

						const actions = document.createElement("div");
						actions.style.cssText = "display:flex;gap:6px;";

						const editBtn = document.createElement("button");
						editBtn.type = "button";
						editBtn.textContent = "Edit";
						editBtn.style.cssText =
							"background:var(--bg);color:var(--text);border:1px solid var(--border);" +
							"border-radius:6px;padding:3px 8px;font-size:11px;cursor:pointer;";
						editBtn.onclick = () => {
							editingId = note.id;
							renderList();
						};

						const delBtn = document.createElement("button");
						delBtn.type = "button";
						delBtn.textContent = "Delete";
						delBtn.style.cssText =
							"background:var(--bg);color:var(--err);border:1px solid var(--border);" +
							"border-radius:6px;padding:3px 8px;font-size:11px;cursor:pointer;";
						delBtn.onclick = () => {
							notes = notes.filter((n) => n.id !== note.id);
							if (editingId === note.id) editingId = null;
							commit();
						};

						actions.append(editBtn, delBtn);
						footer.append(ts, actions);
						card.append(body, footer);
					}

					list.append(card);
				}
			};

			const onStorage = (ev: StorageEvent) => {
				if (ev.key === NOTES_STORAGE_KEY) {
					notes = loadNotes();
					renderList();
				}
			};
			window.addEventListener("storage", onStorage);

			renderList();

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
