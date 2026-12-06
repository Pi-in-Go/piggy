package runtime

import (
	"fmt"
	"os"
	"path/filepath"
)

// CoreP4PluginSpec defines one seeded built-in core apps/p4 Chord plugin.
type CoreP4PluginSpec struct {
	ID          string
	PackageName string
	Description string
	ServerTS    string
	WebTS       string
}

var coreP4Plugins = []CoreP4PluginSpec{
	{
		ID:          "chrome",
		PackageName: "@piggy/chrome",
		Description: "Piggy topbar chrome shell, brand mark, harness picker, theme toggle, and live reload pill",
		WebTS:       p4ChromeWebTS,
	},
	{
		ID:          "layout",
		PackageName: "@piggy/layout",
		Description: "Piggy responsive 3-pane AppFrame with persisted localStorage grid state and mobile drawer",
		WebTS:       p4LayoutWebTS,
	},
	{
		ID:          "home",
		PackageName: "@piggy/home",
		Description: "Piggy landing surface with status summary and quick-start prompt cards",
		ServerTS:    p4HomeServerTS,
		WebTS:       p4HomeWebTS,
	},
	{
		ID:          "sessions",
		PackageName: "@piggy/sessions",
		Description: "Piggy unified multi-harness session index and project-grouped sidebar rail",
		ServerTS:    p4SessionsServerTS,
		WebTS:       p4SessionsWebTS,
	},
	{
		ID:          "coding",
		PackageName: "@piggy/coding",
		Description: "Piggy workspace inspector with Files, Git Diff, Plugins, and Backends tabs",
		ServerTS:    p4CodingServerTS,
		WebTS:       p4CodingWebTS,
	},
	{
		ID:          "harness",
		PackageName: "@piggy/harness",
		Description: "Piggy local PiG and pluggable harness registry boundary",
		ServerTS:    p4HarnessServerTS,
	},
	{
		ID:          "runner",
		PackageName: "@piggy/runner",
		Description: "Piggy harness turn runner status contract",
		ServerTS:    p4RunnerServerTS,
	},
	{
		ID:          "transcript",
		PackageName: "@piggy/transcript",
		Description: "Piggy streaming conversation timeline and SSE prompt composer",
		WebTS:       p4TranscriptWebTS,
	},
}

// CoreP4PluginNames returns the canonical package names of the 8 core apps/p4 plugins in stable order.
func CoreP4PluginNames() []string {
	names := make([]string, len(coreP4Plugins))
	for i, spec := range coreP4Plugins {
		names[i] = spec.PackageName
	}
	return names
}

// SeedCoreP4Plugins writes the 8 core apps/p4 Chord plugins under root/<id>/.
// Built-in plugin source files are updated in place via writeFileIfChanged while
// preserving any extra files in the directory. User plugins live in <dataDir>/plugins/.
func SeedCoreP4Plugins(root string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create builtin plugins root %s: %w", root, err)
	}
	for _, spec := range coreP4Plugins {
		pluginDir := filepath.Join(root, spec.ID)
		if err := os.MkdirAll(pluginDir, 0o755); err != nil {
			return fmt.Errorf("create plugin dir %s: %w", spec.ID, err)
		}
		pkgJSON := fmt.Sprintf("{\n  \"name\": %q,\n  \"version\": \"0.1.0\",\n  \"private\": true,\n  \"type\": \"module\",\n  \"description\": %q\n}\n", spec.PackageName, spec.Description)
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

// SeedBuiltinPlugins seeds the core apps/p4 Chord plugins under root.
func SeedBuiltinPlugins(root string) error {
	return SeedCoreP4Plugins(root)
}

// ---------------------------------------------------------------------------
// 1. @piggy/chrome (upstream apps/p4/plugins/chrome)
// ---------------------------------------------------------------------------

const p4ChromeWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

const THEME_KEY = "piggy.theme";

const PIG_THEMES: Record<"dark" | "light", Record<string, string>> = {
	dark: {
		"--bg": "#101c1a",
		"--bg-elev": "#172824",
		"--bg-panel": "#172824",
		"--bg-hover": "#1d342b",
		"--bg-active": "#1d342b",
		"--border": "#30463e",
		"--border-strong": "#3f574e",
		"--text": "#e8f4f0",
		"--text-muted": "#a0b5ac",
		"--text-dim": "#7f958c",
		"--accent": "#25c99b",
		"--on-accent": "#101c1a",
		"--accent-soft": "rgba(37, 201, 155, 0.16)",
	},
	light: {
		"--bg": "#ffffff",
		"--bg-elev": "#eef4f1",
		"--bg-panel": "#f3f7f5",
		"--bg-hover": "#e4eee9",
		"--bg-active": "#dce8e2",
		"--border": "#dce5e0",
		"--border-strong": "#b4c5be",
		"--text": "#18302c",
		"--text-muted": "#52645e",
		"--text-dim": "#6f827b",
		"--accent": "#008567",
		"--on-accent": "#ffffff",
		"--accent-soft": "rgba(0, 133, 103, 0.12)",
	},
};

function resolveTheme(): "dark" | "light" {
	try {
		const saved = localStorage.getItem(THEME_KEY);
		if (saved === "light" || saved === "dark") return saved;
	} catch {}
	return window.matchMedia && window.matchMedia("(prefers-color-scheme: light)").matches
		? "light"
		: "dark";
}

function applyThemeTokens(mode: "dark" | "light"): void {
	document.documentElement.setAttribute("data-theme", mode);
	const tokens = PIG_THEMES[mode];
	for (const [k, v] of Object.entries(tokens)) {
		document.documentElement.style.setProperty(k, v);
	}
	const sh = getShell();
	if (sh && typeof sh.registerTheme === "function") {
		sh.registerTheme(tokens);
	}
	try {
		localStorage.setItem(THEME_KEY, mode);
	} catch {}
}

export default defineFacet(() => {
	return registerView({
		id: "piggy.chrome.topbar",
		slot: "chrome",
		title: "Piggy Chrome",
		order: 10,
		render(el: HTMLElement) {
			const sh = getShell();
			let theme = resolveTheme();
			applyThemeTokens(theme);

			el.innerHTML = "";
			const bar = document.createElement("header");
			bar.className = "piggy-chrome-bar";
			const isMacDesktop = typeof navigator !== "undefined" && /Mac/i.test(navigator.platform || navigator.userAgent || "") && !/Chrome|Firefox/i.test(navigator.userAgent || "");
			bar.style.cssText =
				"display:flex;align-items:center;justify-content:space-between;gap:8px;" +
				"height:42px;padding:0 12px 0 " + (isMacDesktop ? "78px" : "12px") + ";" +
				"background:var(--bg-elev);border-bottom:1px solid var(--border);" +
				"flex-shrink:0;user-select:none;overflow:hidden;-webkit-app-region:drag;";

			const left = document.createElement("div");
			left.style.cssText = "display:flex;align-items:center;gap:8px;min-width:0;flex:1;overflow:hidden;-webkit-app-region:no-drag;";

			const drawerBtn = document.createElement("button");
			drawerBtn.type = "button";
			drawerBtn.className = "piggy-btn piggy-mobile-toggle";
			drawerBtn.textContent = "☰";
			drawerBtn.title = "Toggle sessions sidebar";
			drawerBtn.style.cssText =
				"background:transparent;color:var(--text-muted);border:1px solid transparent;" +
				"border-radius:7px;padding:3px 7px;cursor:pointer;font-size:13px;line-height:1;flex-shrink:0;";
			drawerBtn.onclick = () => {
				window.dispatchEvent(new CustomEvent("piggy:toggle-sidebar"));
			};

			const brand = document.createElement("button");
			brand.type = "button";
			brand.title = "Go to Home";
			brand.style.cssText =
				"display:inline-flex;align-items:center;gap:7px;cursor:pointer;flex-shrink:0;" +
				"background:transparent;border:0;padding:2px 4px;border-radius:7px;color:var(--text);";
			brand.onclick = () => {
				if (sh && typeof sh.setRoute === "function") {
					sh.setRoute("home");
				} else if (sh && typeof sh.setState === "function") {
					sh.setState({ activeRoute: "home" });
				}
			};
			const logo = document.createElement("img");
			logo.src = "/logo.png";
			logo.alt = "Piggy";
			logo.width = 22;
			logo.height = 22;
			logo.style.cssText = "image-rendering:pixelated;border-radius:5px;display:block;";
			const title = document.createElement("span");
			title.textContent = "Piggy";
			title.style.cssText = "font-weight:700;font-size:14.5px;letter-spacing:-0.015em;color:var(--text);";
			brand.append(logo, title);

			// App Switcher (WorkspaceSwitcher parity: Home / Coding / Admin)
			const switcher = document.createElement("nav");
			switcher.setAttribute("aria-label", "App switcher");
			switcher.style.cssText =
				"display:inline-flex;align-items:center;gap:2px;padding:2px;border-radius:8px;" +
				"background:var(--bg);border:1px solid var(--border);flex-shrink:0;";
			const routes: Array<{ id: "home" | "coding" | "admin"; label: string }> = [
				{ id: "home", label: "Home" },
				{ id: "coding", label: "Coding" },
				{ id: "admin", label: "Admin" },
			];
			const routeBtns = new Map<string, HTMLButtonElement>();
			for (const r of routes) {
				const btn = document.createElement("button");
				btn.type = "button";
				btn.textContent = r.label;
				btn.style.cssText =
					"border:0;border-radius:6px;padding:3px 9px;font-size:12px;font-weight:600;cursor:pointer;" +
					"background:transparent;color:var(--text-muted);line-height:1.3;";
				btn.onclick = () => {
					if (sh && typeof sh.setRoute === "function") {
						sh.setRoute(r.id);
					} else if (sh && typeof sh.setState === "function") {
						sh.setState({ activeRoute: r.id });
					}
				};
				routeBtns.set(r.id, btn);
				switcher.append(btn);
			}

			// Breadcrumb (hidden on Home)
			const breadcrumb = document.createElement("div");
			breadcrumb.className = "piggy-breadcrumb";
			breadcrumb.style.cssText =
				"display:flex;align-items:center;gap:6px;min-width:0;overflow:hidden;" +
				"font-size:12px;color:var(--text-muted);white-space:nowrap;";
			const crumbSep1 = document.createElement("span");
			crumbSep1.textContent = "/";
			crumbSep1.style.color = "var(--text-dim)";
			const crumbApp = document.createElement("span");
			crumbApp.textContent = "Coding";
			crumbApp.style.cssText = "color:var(--text-muted);font-weight:500;flex-shrink:0;";
			const crumbSep2 = document.createElement("span");
			crumbSep2.textContent = "/";
			crumbSep2.style.color = "var(--text-dim)";
			const crumbTitle = document.createElement("span");
			crumbTitle.className = "piggy-session-badge";
			crumbTitle.textContent = "New session";
			crumbTitle.style.cssText =
				"color:var(--text);font-weight:500;min-width:0;max-width:260px;" +
				"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
			breadcrumb.append(crumbSep1, crumbApp, crumbSep2, crumbTitle);

			// Workspace Switcher Pill (next to Breadcrumb)
			const basenameOf = (p: string): string => {
				const clean = (p || "").replace(/[\\/]+$/, "");
				if (!clean) return "Workspace";
				const parts = clean.split(/[\\/]/);
				return parts[parts.length - 1] || clean;
			};

			const wsBtn = document.createElement("button");
			wsBtn.type = "button";
			wsBtn.className = "piggy-workspace-chip";
			wsBtn.title = "Switch workspace";
			wsBtn.style.cssText =
				"display:inline-flex;align-items:center;gap:5px;max-width:190px;flex-shrink:0;" +
				"background:var(--bg);color:var(--text);border:1px solid var(--border);" +
				"border-radius:999px;padding:3px 9px;font-size:11.5px;font-weight:600;" +
				"cursor:pointer;line-height:1.3;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
			const wsIcon = document.createElement("span");
			wsIcon.textContent = "📁";
			wsIcon.style.flexShrink = "0";
			const wsLabel = document.createElement("span");
			wsLabel.textContent = "Workspace";
			wsLabel.style.cssText = "overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
			wsBtn.append(wsIcon, wsLabel);

			let currentWorkspaceCwd = "";
			const syncWorkspaceChip = (cwdVal: string) => {
				const next = (cwdVal || "").trim();
				if (next) currentWorkspaceCwd = next;
				wsLabel.textContent = currentWorkspaceCwd ? basenameOf(currentWorkspaceCwd) : "Workspace";
				wsBtn.title = currentWorkspaceCwd ? ("Workspace: " + currentWorkspaceCwd) : "Switch workspace";
			};

			let wsPopover: HTMLDivElement | null = null;
			const closeWsPopover = () => {
				if (wsPopover) {
					wsPopover.remove();
					wsPopover = null;
				}
				document.removeEventListener("mousedown", onOutsideWsClick, true);
				document.removeEventListener("keydown", onWsKeyDown, true);
			};
			const onOutsideWsClick = (ev: MouseEvent) => {
				const target = ev.target as Node | null;
				if (!target) return;
				if (wsPopover && wsPopover.contains(target)) return;
				if (wsBtn.contains(target)) return;
				closeWsPopover();
			};
			const onWsKeyDown = (ev: KeyboardEvent) => {
				if (ev.key === "Escape") {
					ev.preventDefault();
					closeWsPopover();
				}
			};

			const openWsPopover = async () => {
				if (wsPopover) {
					closeWsPopover();
					return;
				}
				const rect = wsBtn.getBoundingClientRect();
				const pop = document.createElement("div");
				pop.className = "piggy-workspace-popover";
				pop.style.cssText =
					"position:fixed;z-index:1200;top:" + Math.round(rect.bottom + 6) + "px;" +
					"left:" + Math.max(8, Math.min(Math.round(rect.left), window.innerWidth - 348)) + "px;" +
					"width:340px;max-width:calc(100vw - 16px);background:var(--bg-elev);color:var(--text);" +
					"border:1px solid var(--border-strong, var(--border));border-radius:12px;" +
					"box-shadow:0 12px 32px rgba(0,0,0,0.34);padding:10px;display:flex;flex-direction:column;gap:8px;";

				const popHeader = document.createElement("div");
				popHeader.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";
				const popTitle = document.createElement("span");
				popTitle.textContent = "Workspace";
				popTitle.style.cssText = "font-size:11.5px;font-weight:700;text-transform:uppercase;letter-spacing:0.05em;color:var(--text-muted);";
				popHeader.append(popTitle);

				const inputRow = document.createElement("div");
				inputRow.style.cssText = "display:flex;align-items:center;gap:6px;";
				const pathInput = document.createElement("input");
				pathInput.type = "text";
				pathInput.placeholder = "/path/to/workspace";
				pathInput.value = currentWorkspaceCwd;
				pathInput.style.cssText =
					"flex:1;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--border);" +
					"border-radius:7px;padding:5px 8px;font-family:var(--mono, monospace);font-size:11.5px;outline:none;";
				const goBtn = document.createElement("button");
				goBtn.type = "button";
				goBtn.textContent = "Switch";
				goBtn.style.cssText =
					"background:var(--accent);color:var(--on-accent);border:0;border-radius:7px;" +
					"padding:5px 10px;font-size:11.5px;font-weight:600;cursor:pointer;flex-shrink:0;";
				inputRow.append(pathInput, goBtn);

				const errBox = document.createElement("div");
				errBox.style.cssText = "display:none;font-size:11.5px;color:var(--err, #f4948c);padding:2px 2px;";

				const recentWrap = document.createElement("div");
				recentWrap.style.cssText = "display:flex;flex-direction:column;gap:3px;max-height:220px;overflow-y:auto;";
				const loadingEl = document.createElement("div");
				loadingEl.textContent = "Loading recent workspaces...";
				loadingEl.style.cssText = "font-size:11.5px;color:var(--text-muted);padding:4px 6px;";
				recentWrap.append(loadingEl);

				pop.append(popHeader, inputRow, errBox, recentWrap);
				document.body.append(pop);
				wsPopover = pop;
				document.addEventListener("mousedown", onOutsideWsClick, true);
				document.addEventListener("keydown", onWsKeyDown, true);

				const selectWorkspace = async (targetPath: string) => {
					const trimmedPath = (targetPath || "").trim();
					if (!trimmedPath) return;
					errBox.style.display = "none";
					goBtn.disabled = true;
					try {
						const resp = await fetch("/api/workspace/select", {
							method: "POST",
							headers: { "Content-Type": "application/json" },
							body: JSON.stringify({ path: trimmedPath }),
						});
						const data = await resp.json().catch(() => ({}));
						if (!resp.ok || data.error) {
							errBox.textContent = String(data.error || ("Failed to switch workspace (" + resp.status + ")"));
							errBox.style.display = "block";
							return;
						}
						const nextCwd = String(data.cwd || trimmedPath);
						syncWorkspaceChip(nextCwd);
						if (sh && typeof sh.setState === "function") {
							sh.setState({ cwd: nextCwd, workspaceFiles: [] });
						}
						window.dispatchEvent(new CustomEvent("piggy:workspace-changed", {
							detail: { cwd: nextCwd, recent: Array.isArray(data.recent) ? data.recent : [] },
						}));
						closeWsPopover();
					} catch (err) {
						errBox.textContent = String(err);
						errBox.style.display = "block";
					} finally {
						goBtn.disabled = false;
					}
				};

				const renderRecentList = (activeCwd: string, items: Array<{ path: string; name?: string; lastUsed?: string }>) => {
					recentWrap.innerHTML = "";
					if (!items || items.length === 0) {
						const empty = document.createElement("div");
						empty.textContent = "No recent workspaces yet.";
						empty.style.cssText = "font-size:11.5px;color:var(--text-muted);padding:4px 6px;";
						recentWrap.append(empty);
						return;
					}
					for (const item of items) {
						if (!item || !item.path) continue;
						const isCurrent = item.path === activeCwd;
						const row = document.createElement("div");
						row.style.cssText =
							"display:flex;align-items:center;gap:6px;border-radius:8px;padding:5px 7px;" +
							"background:" + (isCurrent ? "var(--accent-soft)" : "transparent") + ";";
						const pickBtn = document.createElement("button");
						pickBtn.type = "button";
						pickBtn.title = item.path;
						pickBtn.style.cssText =
							"flex:1;min-width:0;text-align:left;background:transparent;border:0;padding:0;" +
							"cursor:pointer;display:flex;flex-direction:column;gap:1px;";
						const nameLine = document.createElement("span");
						nameLine.textContent = (isCurrent ? "● " : "") + (item.name || basenameOf(item.path));
						nameLine.style.cssText =
							"font-size:12px;font-weight:600;color:" + (isCurrent ? "var(--accent)" : "var(--text)") + ";" +
							"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
						const pathLine = document.createElement("span");
						pathLine.textContent = item.path;
						pathLine.style.cssText =
							"font-size:10.5px;font-family:var(--mono, monospace);color:var(--text-dim);" +
							"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
						pickBtn.append(nameLine, pathLine);
						pickBtn.onclick = () => {
							void selectWorkspace(item.path);
						};
						row.append(pickBtn);
						if (!isCurrent) {
							const rmBtn = document.createElement("button");
							rmBtn.type = "button";
							rmBtn.textContent = "×";
							rmBtn.title = "Remove from recent";
							rmBtn.style.cssText =
								"background:transparent;border:0;color:var(--text-dim);cursor:pointer;" +
								"font-size:14px;line-height:1;padding:2px 5px;border-radius:5px;flex-shrink:0;";
							rmBtn.onclick = async (ev) => {
								ev.stopPropagation();
								try {
									const r = await fetch("/api/workspace/recent?path=" + encodeURIComponent(item.path), { method: "DELETE" });
									const d = await r.json().catch(() => ({}));
									if (r.ok) {
										renderRecentList(String(d.cwd || activeCwd), Array.isArray(d.recent) ? d.recent : []);
									}
								} catch {}
							};
							row.append(rmBtn);
						}
						recentWrap.append(row);
					}
				};

				goBtn.onclick = () => {
					void selectWorkspace(pathInput.value);
				};
				pathInput.onkeydown = (ev: KeyboardEvent) => {
					if (ev.key === "Enter") {
						ev.preventDefault();
						void selectWorkspace(pathInput.value);
					}
				};

				try {
					const data = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/workspace/recent")
						: await fetch("/api/workspace/recent").then((r) => r.json());
					if (!wsPopover || disposed) return;
					const activeCwd = String(data?.cwd || currentWorkspaceCwd || "");
					if (activeCwd) {
						syncWorkspaceChip(activeCwd);
						if (!pathInput.value) pathInput.value = activeCwd;
					}
					renderRecentList(activeCwd, Array.isArray(data?.recent) ? data.recent : []);
				} catch {
					if (wsPopover && !disposed) {
						recentWrap.innerHTML = "";
						const fail = document.createElement("div");
						fail.textContent = "Unable to load recent workspaces.";
						fail.style.cssText = "font-size:11.5px;color:var(--text-muted);padding:4px 6px;";
						recentWrap.append(fail);
					}
				}
			};

			wsBtn.onclick = () => {
				void openWsPopover();
			};

			left.append(drawerBtn, brand, switcher, wsBtn, breadcrumb);

			const right = document.createElement("div");
			right.style.cssText = "display:flex;align-items:center;gap:6px;flex-shrink:0;-webkit-app-region:no-drag;";

			// Plugins / Apply chip (keeps "Live Reload" in title for test contract & clarity)
			const reloadBtn = document.createElement("button");
			reloadBtn.type = "button";
			reloadBtn.title = "Live Reload — Run piggy apply to hot-reload Chord plugins";
			reloadBtn.style.cssText =
				"display:inline-flex;align-items:center;gap:6px;background:var(--bg);color:var(--text);" +
				"border:1px solid var(--border);border-radius:999px;padding:3px 10px;font-size:11.5px;" +
				"font-weight:600;cursor:pointer;line-height:1.3;";
			const reloadDot = document.createElement("span");
			reloadDot.style.cssText =
				"width:7px;height:7px;border-radius:999px;background:var(--accent);flex-shrink:0;";
			const reloadLabel = document.createElement("span");
			reloadLabel.textContent = "Plugins · Apply";
			reloadBtn.append(reloadDot, reloadLabel);
			reloadBtn.onclick = async () => {
				reloadBtn.disabled = true;
				reloadLabel.textContent = "Applying...";
				try {
					if (sh && typeof sh.applyPlugins === "function") {
						await sh.applyPlugins();
					} else {
						await fetch("/api/plugins/apply", { method: "POST" });
					}
					reloadLabel.textContent = "Applied";
					setTimeout(() => {
						if (!disposed) syncFromState(sh && typeof sh.getState === "function" ? sh.getState() : undefined);
					}, 1400);
				} catch {
					reloadLabel.textContent = "Apply Failed";
					setTimeout(() => {
						if (!disposed) syncFromState(sh && typeof sh.getState === "function" ? sh.getState() : undefined);
					}, 2000);
				} finally {
					reloadBtn.disabled = false;
				}
			};

			// Connection indicator
			const connChip = document.createElement("span");
			connChip.title = "Connected to local Piggy Chord runtime";
			connChip.style.cssText =
				"display:inline-flex;align-items:center;gap:5px;padding:3px 8px;border-radius:999px;" +
				"font-size:11.5px;color:var(--text-muted);background:transparent;";
			const connDot = document.createElement("span");
			connDot.style.cssText =
				"width:7px;height:7px;border-radius:999px;background:var(--accent);flex-shrink:0;";
			const connText = document.createElement("span");
			connText.textContent = "Connected";
			connChip.append(connDot, connText);

			const themeBtn = document.createElement("button");
			themeBtn.type = "button";
			themeBtn.style.cssText =
				"background:var(--bg);color:var(--text-muted);border:1px solid var(--border);" +
				"border-radius:7px;padding:3px 9px;font-size:11.5px;font-weight:600;cursor:pointer;";
			const syncThemeLabel = () => {
				themeBtn.textContent = theme === "dark" ? "Light" : "Dark";
				themeBtn.title = theme === "dark" ? "Switch to pig.light" : "Switch to pig.dark";
			};
			syncThemeLabel();
			themeBtn.onclick = () => {
				theme = theme === "dark" ? "light" : "dark";
				applyThemeTokens(theme);
				if (sh && typeof sh.setState === "function") {
					sh.setState({ theme });
				}
				syncThemeLabel();
			};

			const inspectorBtn = document.createElement("button");
			inspectorBtn.type = "button";
			inspectorBtn.textContent = "Inspector";
			inspectorBtn.title = "Toggle right workspace inspector";
			inspectorBtn.style.cssText =
				"background:var(--bg);color:var(--text-muted);border:1px solid var(--border);" +
				"border-radius:7px;padding:3px 9px;font-size:11.5px;font-weight:600;cursor:pointer;";
			inspectorBtn.onclick = () => {
				window.dispatchEvent(new CustomEvent("piggy:toggle-inspector"));
			};

			right.append(reloadBtn, connChip, themeBtn, inspectorBtn);
			bar.append(left, right);
			el.append(bar);

			let disposed = false;

			const formatBadgeTitle = (raw: string): string => {
				const t = (raw || "").trim();
				if (!t) return "New session";
				if (/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(t)) {
					return "Session " + t.slice(0, 8);
				}
				return t;
			};

			const syncFromState = (st: Record<string, any> | undefined) => {
				if (!st || disposed) return;
				const route = String(st.activeRoute || "coding");
				const isHome = route === "home";
				const isAdmin = route === "admin" || route === "plugins";
				const activeTabKey = isHome ? "home" : (isAdmin ? "admin" : "coding");

				if (st.theme === "dark" || st.theme === "light") {
					if (theme !== st.theme) {
						theme = st.theme;
						applyThemeTokens(theme);
					}
					syncThemeLabel();
				}

				drawerBtn.style.display = isHome || isAdmin ? "none" : "inline-flex";
				inspectorBtn.style.display = isHome ? "none" : "inline-flex";
				breadcrumb.style.display = isHome ? "none" : "flex";
				if (typeof st.cwd === "string" && st.cwd) {
					syncWorkspaceChip(st.cwd);
				}

				for (const [id, btn] of routeBtns.entries()) {
					const on = id === activeTabKey;
					btn.style.background = on ? "var(--bg-hover)" : "transparent";
					btn.style.color = on ? "var(--accent)" : "var(--text-muted)";
				}
				if (isAdmin) {
					crumbApp.textContent = "Admin";
					crumbSep2.style.display = "none";
					crumbTitle.style.display = "none";
				} else {
					crumbApp.textContent = "Coding";
					crumbSep2.style.display = "inline";
					crumbTitle.style.display = "inline";
					if (st.activeDurableId) {
						const rawTitle = (st.activeSessionTitle && String(st.activeSessionTitle)) ||
							("Durable " + String(st.activeDurableId).slice(0, 8));
						crumbTitle.textContent = "Durable · " + formatBadgeTitle(rawTitle);
						crumbTitle.title = rawTitle + " (" + String(st.activeDurableId) + ")";
					} else if (st.activeSessionId) {
						const found = Array.isArray(st.sessions)
							? st.sessions.find((s: any) => s.id === st.activeSessionId)
							: null;
						const rawTitle = (st.activeSessionTitle && String(st.activeSessionTitle)) ||
							(found && found.title ? String(found.title) : String(st.activeSessionId));
						crumbTitle.textContent = formatBadgeTitle(rawTitle);
						crumbTitle.title = rawTitle;
					} else {
						crumbTitle.textContent = "Start";
						crumbTitle.title = "";
					}
				}

				const pluginCount = Array.isArray(st.runtime?.plugins)
					? st.runtime.plugins.length
					: (Array.isArray(st.loadedPlugins) ? st.loadedPlugins.length : 0);
				const chordActive = st.runtime ? Boolean(st.runtime.chordActive) : true;
				const dirtyList = st.runtime && Array.isArray(st.runtime.dirtyPlugins)
					? st.runtime.dirtyPlugins
					: [];
				reloadDot.style.background = dirtyList.length > 0
					? "var(--warn, #f0c674)"
					: (chordActive ? "var(--accent)" : "var(--text-dim)");
				connDot.style.background = chordActive ? "var(--accent)" : "var(--text-dim)";
				connText.textContent = chordActive ? "Connected" : "Offline";
				if (!reloadBtn.disabled) {
					if (dirtyList.length > 0) {
						reloadLabel.textContent = "Apply (" + dirtyList.length + ")";
						reloadBtn.style.borderColor = "var(--accent)";
						reloadBtn.style.color = "var(--accent)";
					} else {
						reloadLabel.textContent = (pluginCount > 0 ? pluginCount + " plugins" : "Plugins") + " · Apply";
						reloadBtn.style.borderColor = "var(--border)";
						reloadBtn.style.color = "var(--text)";
					}
				}
			};

			if (sh && typeof sh.getState === "function") {
				syncFromState(sh.getState());
			}
			const unsub = sh && typeof sh.subscribe === "function" ? sh.subscribe(syncFromState) : undefined;
			const onWorkspaceChanged = (ev: Event) => {
				const detail = (ev as CustomEvent).detail || {};
				if (detail && typeof detail.cwd === "string" && detail.cwd) {
					syncWorkspaceChip(detail.cwd);
				} else if (sh && typeof sh.getState === "function") {
					const s = sh.getState();
					if (s && s.cwd) syncWorkspaceChip(String(s.cwd));
				}
			};
			window.addEventListener("piggy:workspace-changed", onWorkspaceChanged);
			if (!currentWorkspaceCwd) {
				(sh && typeof sh.apiFetch === "function"
					? sh.apiFetch("/api/workspace/recent")
					: fetch("/api/workspace/recent").then((r) => r.json())
				).then((data: any) => {
					if (!disposed && data && typeof data.cwd === "string" && data.cwd) {
						syncWorkspaceChip(data.cwd);
					}
				}).catch(() => {});
			}

			return () => {
				disposed = true;
				closeWsPopover();
				window.removeEventListener("piggy:workspace-changed", onWorkspaceChanged);
				if (typeof unsub === "function") unsub();
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 2. @piggy/layout (upstream apps/p4/plugins/layout)
// ---------------------------------------------------------------------------

const p4LayoutWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

const GRID_KEY = "piggy.layout.grid";

interface GridState {
	sidebarOpen: boolean;
	inspectorOpen: boolean;
	sidebarWidth: number;
	inspectorWidth: number;
}

function loadGrid(): GridState {
	// Match upstream apps/p4 Coding 2-pane default (18rem/280px left rail + main session view; right inspector opens on demand).
	const defaults: GridState = {
		sidebarOpen: true,
		inspectorOpen: false,
		sidebarWidth: 280,
		inspectorWidth: 340,
	};
	try {
		const raw = localStorage.getItem(GRID_KEY);
		if (!raw) return defaults;
		const parsed = JSON.parse(raw);
		const inspectorOpen = typeof parsed.inspectorOpen === "boolean"
			? parsed.inspectorOpen
			: defaults.inspectorOpen;
		return {
			sidebarOpen: typeof parsed.sidebarOpen === "boolean" ? parsed.sidebarOpen : defaults.sidebarOpen,
			inspectorOpen,
			sidebarWidth: typeof parsed.sidebarWidth === "number" ? parsed.sidebarWidth : defaults.sidebarWidth,
			inspectorWidth: typeof parsed.inspectorWidth === "number" ? parsed.inspectorWidth : defaults.inspectorWidth,
		};
	} catch {
		return defaults;
	}
}

function saveGrid(state: GridState): void {
	try {
		localStorage.setItem(GRID_KEY, JSON.stringify(state));
	} catch {}
}

export default defineFacet(() => {
	return registerView({
		id: "piggy.layout.appframe",
		slot: "layout",
		title: "Piggy AppFrame",
		order: 10,
		render(el: HTMLElement) {
			const sh = getShell();
			const state = loadGrid();
			let mobileDrawerOpen = false;

			el.innerHTML = "";
			const frame = document.createElement("div");
			frame.className = "piggy-app-frame";
			frame.style.cssText =
				"display:grid;height:calc(100dvh - 42px);width:100%;overflow:hidden;position:relative;background:var(--bg);";
			const sidebar = document.createElement("aside");
			sidebar.dataset.slot = "sidebar";
			sidebar.className = "piggy-pane-sidebar";
			sidebar.style.cssText =
				"background:var(--bg-elev);border-right:1px solid var(--border);overflow-y:auto;min-width:0;display:flex;flex-direction:column;";

			const main = document.createElement("main");
			main.dataset.slot = "main";
			main.className = "piggy-pane-main";
			main.style.cssText =
				"display:flex;flex-direction:column;min-width:0;min-height:0;overflow:hidden;background:var(--bg);";

			const homeSlot = document.createElement("section");
			homeSlot.dataset.slot = "home";
			homeSlot.style.cssText = "display:none;flex:1;overflow-y:auto;";

			const transcriptSlot = document.createElement("section");
			transcriptSlot.dataset.slot = "transcript";
			transcriptSlot.style.cssText = "flex:1;min-height:0;overflow-y:auto;display:flex;flex-direction:column;";

			const composerSlot = document.createElement("section");
			composerSlot.dataset.slot = "composer";
			composerSlot.style.cssText = "flex-shrink:0;";

			main.append(homeSlot, transcriptSlot, composerSlot);

			const inspector = document.createElement("aside");
			inspector.dataset.slot = "inspector";
			inspector.className = "piggy-pane-inspector";
			inspector.style.cssText =
				"background:var(--bg-elev);border-left:1px solid var(--border);overflow:hidden;min-width:0;display:flex;flex-direction:column;";

			frame.append(sidebar, main, inspector);
			el.append(frame);

			const getRoute = (): string => {
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				return st && st.activeRoute ? String(st.activeRoute) : "coding";
			};

			const applyGrid = () => {
				const route = getRoute();
				const isHome = route === "home";
				const isAdmin = route === "admin" || route === "plugins";
				if (isHome) {
					frame.style.gridTemplateColumns = "minmax(0, 1fr)";
					main.style.gridColumn = "1";
					sidebar.style.display = "none";
					inspector.style.display = "none";
					return;
				}
				const narrow = window.innerWidth < 900;
				if (narrow) {
					frame.style.gridTemplateColumns = "minmax(0, 1fr)";
					main.style.gridColumn = "1";
					sidebar.style.position = "absolute";
					sidebar.style.top = "0";
					sidebar.style.bottom = "0";
					sidebar.style.left = "0";
					sidebar.style.width = "min(85vw, 300px)";
					sidebar.style.zIndex = "30";
					sidebar.style.display = !isAdmin && mobileDrawerOpen ? "flex" : "none";
					inspector.style.display = "none";
				} else {
					sidebar.style.position = "";
					sidebar.style.top = "";
					sidebar.style.bottom = "";
					sidebar.style.left = "";
					sidebar.style.width = "";
					sidebar.style.zIndex = "";
					const showLeft = !isAdmin && state.sidebarOpen;
					const leftCol = showLeft ? state.sidebarWidth + "px" : "0px";
					const rightCol = state.inspectorOpen ? state.inspectorWidth + "px" : "0px";
					frame.style.gridTemplateColumns = leftCol + " minmax(0, 1fr) " + rightCol;
					sidebar.style.gridColumn = "1";
					main.style.gridColumn = "2";
					inspector.style.gridColumn = "3";
					sidebar.style.display = showLeft ? "flex" : "none";
					inspector.style.display = state.inspectorOpen ? "flex" : "none";
				}
				saveGrid(state);
			};

			const onToggleInspector = () => {
				state.inspectorOpen = !state.inspectorOpen;
				applyGrid();
			};
			const onOpenInspector = () => {
				state.inspectorOpen = true;
				applyGrid();
			};
			const onToggleSidebar = () => {
				if (window.innerWidth < 900) {
					mobileDrawerOpen = !mobileDrawerOpen;
				} else {
					state.sidebarOpen = !state.sidebarOpen;
				}
				applyGrid();
			};
			const onResize = () => applyGrid();

			window.addEventListener("piggy:toggle-inspector", onToggleInspector);
			window.addEventListener("piggy:open-inspector", onOpenInspector);
			window.addEventListener("piggy:toggle-sidebar", onToggleSidebar);
			window.addEventListener("resize", onResize);
			const unsub = sh && typeof sh.subscribe === "function" ? sh.subscribe(() => applyGrid()) : undefined;
			applyGrid();

			return () => {
				window.removeEventListener("piggy:toggle-inspector", onToggleInspector);
				window.removeEventListener("piggy:open-inspector", onOpenInspector);
				window.removeEventListener("piggy:toggle-sidebar", onToggleSidebar);
				window.removeEventListener("resize", onResize);
				if (typeof unsub === "function") unsub();
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 3. @piggy/home (upstream apps/p4/plugins/home)
// ---------------------------------------------------------------------------

const p4HomeServerTS = `import { constant, defineFacet, local, str, bool } from "@piggy/app/v1";

export const HomeInfo = local("piggy.home.info", {
	version: 1,
	params: {},
	members: {
		app: str(),
		title: str(),
		tagline: str(),
		ready: bool(),
	},
});

export default defineFacet((host) => {
	host.serve(HomeInfo, () => ({
		app: constant("piggy"),
		title: constant("Piggy"),
		tagline: constant("Self-hosting multi-harness Pi-in-Go workspace"),
		ready: constant(true),
	}));
});
`

const p4HomeWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

interface AppTile {
	id: string;
	title: string;
	subtitle: string;
	icon: string;
	action: () => void;
}

export default defineFacet(() => {
	return registerView({
		id: "piggy.home.landing",
		slot: "home",
		title: "Piggy Home",
		order: 10,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";
			el.style.cssText = "width:100%;min-height:100%;display:flex;flex-direction:column;background:var(--bg);";

			const container = document.createElement("div");
			container.className = "piggy-home-container";
			container.style.cssText =
				"width:100%;max-width:760px;margin:48px auto;padding:0 24px 48px;display:flex;flex-direction:column;gap:28px;";

			// Clean header with 44x44 /logo.png, Piggy heading, concise subtitle
			const header = document.createElement("div");
			header.style.cssText = "display:flex;align-items:center;gap:14px;";

			const logo = document.createElement("img");
			logo.src = "/logo.png";
			logo.alt = "Piggy";
			logo.width = 44;
			logo.height = 44;
			logo.style.cssText = "image-rendering:pixelated;border-radius:10px;display:block;flex-shrink:0;";

			const headText = document.createElement("div");
			headText.style.cssText = "display:flex;flex-direction:column;gap:3px;min-width:0;";

			const h1 = document.createElement("h1");
			h1.textContent = "Piggy";
			h1.style.cssText = "margin:0;font-size:22px;font-weight:700;letter-spacing:-0.02em;color:var(--text);line-height:1.2;";

			const statusEl = document.createElement("p");
			statusEl.textContent = "PiG · Chord live · Durable SQLite · 20 plugins";
			statusEl.style.cssText = "margin:0;font-size:13px;color:var(--text-muted);";

			headText.append(h1, statusEl);
			header.append(logo, headText);

			// Apps section (AppTiles 3-column responsive grid)
			const appsSection = document.createElement("section");
			appsSection.style.cssText = "display:flex;flex-direction:column;gap:12px;";

			const appsHeading = document.createElement("h2");
			appsHeading.textContent = "Apps";
			appsHeading.style.cssText =
				"margin:0;font-size:13px;font-weight:700;text-transform:uppercase;letter-spacing:0.06em;color:var(--text-muted);";

			const grid = document.createElement("div");
			grid.className = "piggy-app-tiles";
			grid.style.cssText =
				"display:grid;grid-template-columns:repeat(auto-fill,minmax(216px,1fr));gap:12px;";

			const openCodingWithInspector = (viewId: string, tab?: string) => {
				if (sh && typeof sh.setRoute === "function") {
					sh.setRoute("coding");
				}
				setTimeout(() => {
					window.dispatchEvent(new CustomEvent("piggy:open-inspector", { detail: { viewId, tab } }));
				}, 0);
			};

			const openAdminTab = (tab: string) => {
				window.dispatchEvent(new CustomEvent("piggy:open-admin", { detail: { tab } }));
			};

			const tiles: AppTile[] = [
				{
					id: "coding",
					title: "Coding",
					subtitle: "Code & sessions",
					icon: "⌘",
					action: () => {
						if (sh && typeof sh.setRoute === "function") sh.setRoute("coding");
					},
				},
				{
					id: "durable",
					title: "Durable Sessions",
					subtitle: "24/7 resumable & /fork",
					icon: "◈",
					action: () => {
						if (sh && typeof sh.createDurableConversation === "function") {
							void sh.createDurableConversation();
						} else if (sh && typeof sh.setRoute === "function") {
							sh.setRoute("coding");
						}
					},
				},
				{
					id: "notes",
					title: "Notes",
					subtitle: "Workspace scratchpad",
					icon: "✎",
					action: () => openCodingWithInspector("piggy.notes.scratchpad"),
				},
				{
					id: "plugins",
					title: "Plugins & Live Reload",
					subtitle: "20 Chord plugins · piggy apply",
					icon: "⚡",
					action: () => openAdminTab("plugins"),
				},
				{
					id: "files",
					title: "Workspace Files & Diff",
					subtitle: "Browse files & git diff",
					icon: "▤",
					action: () => openCodingWithInspector("piggy.coding.inspector", "files"),
				},
				{
					id: "settings",
					title: "Settings & Providers",
					subtitle: "Models, secrets, backends",
					icon: "⚙",
					action: () => openAdminTab("providers"),
				},
			];

			for (const tile of tiles) {
				const card = document.createElement("button");
				card.type = "button";
				card.className = "piggy-home-tile";
				card.style.cssText =
					"display:flex;flex-direction:column;align-items:flex-start;gap:8px;text-align:left;" +
					"padding:16px;border-radius:12px;cursor:pointer;" +
					"background:var(--bg-elev);border:1px solid var(--border);color:var(--text);";

				const iconEl = document.createElement("span");
				iconEl.textContent = tile.icon;
				iconEl.style.cssText =
					"display:inline-flex;align-items:center;justify-content:center;width:30px;height:30px;" +
					"border-radius:8px;background:var(--accent-soft);color:var(--accent);font-size:15px;font-weight:700;";

				const titleEl = document.createElement("div");
				titleEl.textContent = tile.title;
				titleEl.style.cssText = "font-size:14px;font-weight:600;color:var(--text);line-height:1.3;";

				const subEl = document.createElement("div");
				subEl.textContent = tile.subtitle;
				subEl.style.cssText = "font-size:12px;color:var(--text-muted);line-height:1.4;";

				card.append(iconEl, titleEl, subEl);
				card.onclick = tile.action;
				grid.append(card);
			}

			appsSection.append(appsHeading, grid);

			// Recent sessions section with search, pinned-first ordering, and quick + New Durable
			const recentSection = document.createElement("section");
			recentSection.style.cssText = "display:flex;flex-direction:column;gap:10px;";

			const recentHeader = document.createElement("div");
			recentHeader.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap;";

			const recentHeading = document.createElement("h2");
			recentHeading.textContent = "Recent sessions";
			recentHeading.style.cssText =
				"margin:0;font-size:13px;font-weight:700;text-transform:uppercase;letter-spacing:0.06em;color:var(--text-muted);";

			const newDurableBtn = document.createElement("button");
			newDurableBtn.type = "button";
			newDurableBtn.textContent = "+ New Durable";
			newDurableBtn.title = "Create a new Durable SQLite conversation";
			newDurableBtn.style.cssText =
				"background:var(--accent-soft);color:var(--accent);border:1px solid var(--accent);" +
				"border-radius:7px;padding:4px 10px;font-size:12px;font-weight:600;cursor:pointer;";
			newDurableBtn.onclick = async () => {
				newDurableBtn.disabled = true;
				const prev = newDurableBtn.textContent || "+ New Durable";
				newDurableBtn.textContent = "Creating...";
				try {
					if (sh && typeof sh.createDurableConversation === "function") {
						await sh.createDurableConversation();
					} else {
						await fetch("/api/durable/conversations", {
							method: "POST",
							headers: { "Content-Type": "application/json" },
							body: JSON.stringify({}),
						});
						if (sh && typeof sh.setRoute === "function") sh.setRoute("coding");
					}
				} finally {
					newDurableBtn.disabled = false;
					newDurableBtn.textContent = prev;
				}
			};

			recentHeader.append(recentHeading, newDurableBtn);

			const recentSearch = document.createElement("input");
			recentSearch.type = "search";
			recentSearch.placeholder = "Filter recent sessions...";
			recentSearch.style.cssText =
				"width:100%;background:var(--bg-elev);color:var(--text);border:1px solid var(--border);" +
				"border-radius:8px;padding:7px 11px;font-size:12.5px;outline:none;box-sizing:border-box;";

			const recentList = document.createElement("div");
			recentList.style.cssText = "display:grid;grid-template-columns:repeat(auto-fill,minmax(320px,1fr));gap:8px;";

			recentSection.append(recentHeader, recentSearch, recentList);

			container.append(header, appsSection, recentSection);
			el.append(container);

			let disposed = false;
			let lastState: any = null;

			const loadPinnedSet = (): Set<string> => {
				try {
					const raw = localStorage.getItem("piggy.pinnedSessions");
					if (raw) {
						const parsed = JSON.parse(raw);
						if (Array.isArray(parsed)) {
							return new Set(parsed.filter((v: any) => typeof v === "string" && v));
						}
					}
				} catch {}
				return new Set();
			};

			const formatSessionLabel = (s: any): string => {
				const raw = String(s.title || "").trim();
				const isUUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
				if (raw && !isUUID.test(raw)) return raw;
				const shortId = String(s.id || raw || "session").slice(0, 8);
				return s.project ? (s.project + " · " + shortId) : ("Session " + shortId);
			};

			const renderRecent = (st: any) => {
				if (disposed) return;
				lastState = st;
				recentList.innerHTML = "";
				const pinned = loadPinnedSet();
				const q = recentSearch.value.trim().toLowerCase();
				const items: Array<{ id: string; label: string; meta: string; searchText: string; pinned: boolean; onClick: () => void }> = [];
				const dur = Array.isArray(st?.durableConversations) ? st.durableConversations : [];
				for (const c of dur) {
					const cid = String(c.id || "");
					const label = (c.title && String(c.title).trim()) || ("Durable " + cid.slice(0, 8));
					const meta = "Durable · " + (c.entryCount || 0) + " entries";
					items.push({
						id: cid,
						label,
						meta,
						searchText: (label + " " + meta + " " + cid).toLowerCase(),
						pinned: pinned.has(cid),
						onClick: () => {
							if (sh && typeof sh.selectDurableConversation === "function") {
								void sh.selectDurableConversation(c);
							}
						},
					});
				}
				const sess = Array.isArray(st?.sessions) ? st.sessions : [];
				for (const s of sess) {
					const sid = String(s.id || "");
					const label = formatSessionLabel(s);
					const meta = (s.harness || "pig") + (s.project ? " · " + s.project : "");
					items.push({
						id: sid,
						label,
						meta,
						searchText: (label + " " + meta + " " + sid + " " + String(s.cwd || "")).toLowerCase(),
						pinned: pinned.has(sid),
						onClick: () => {
							if (sh && typeof sh.selectSession === "function") {
								void sh.selectSession(s);
							}
						},
					});
				}
				items.sort((a, b) => (b.pinned ? 1 : 0) - (a.pinned ? 1 : 0));
				const filtered = q ? items.filter((item) => item.searchText.includes(q)) : items;
				recentSection.style.display = "flex";
				if (filtered.length === 0) {
					const empty = document.createElement("div");
					empty.textContent = q ? "No matching sessions." : "No recent sessions yet.";
					empty.style.cssText = "padding:8px 4px;font-size:12.5px;color:var(--text-muted);";
					recentList.append(empty);
					return;
				}
				for (const item of filtered.slice(0, 8)) {
					const row = document.createElement("button");
					row.type = "button";
					row.className = "piggy-recent-row";
					row.style.cssText =
						"display:flex;align-items:center;justify-content:space-between;gap:10px;text-align:left;" +
						"padding:10px 12px;border-radius:10px;cursor:pointer;" +
						"background:var(--bg-elev);border:1px solid " + (item.pinned ? "var(--accent-soft)" : "transparent") + ";color:var(--text);min-width:0;";
					const leftWrap = document.createElement("span");
					leftWrap.style.cssText = "display:flex;align-items:center;gap:6px;min-width:0;flex:1;";
					if (item.pinned) {
						const star = document.createElement("span");
						star.textContent = "★";
						star.title = "Pinned session";
						star.style.cssText = "color:var(--accent);font-size:12px;flex-shrink:0;";
						leftWrap.append(star);
					}
					const titleSpan = document.createElement("span");
					titleSpan.textContent = item.label;
					titleSpan.style.cssText =
						"font-size:13px;font-weight:500;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1;";
					leftWrap.append(titleSpan);
					const metaSpan = document.createElement("span");
					metaSpan.textContent = item.meta;
					metaSpan.style.cssText = "font-size:11.5px;color:var(--text-muted);flex-shrink:0;";
					row.append(leftWrap, metaSpan);
					row.onclick = item.onClick;
					recentList.append(row);
				}
			};

			recentSearch.oninput = () => {
				renderRecent(lastState || (sh && typeof sh.getState === "function" ? sh.getState() : null));
			};
			const syncRuntime = (rt: any) => {
				if (disposed || !rt) return;
				const chordTxt = rt.chordActive ? "Chord live" : "Chord offline";
				const durTxt = rt.durableActive ? "Durable SQLite" : "Durable offline";
				const pluginCount = Array.isArray(rt.plugins) ? rt.plugins.length : 20;
				statusEl.textContent = "PiG · " + chordTxt + " · " + durTxt + " · " + pluginCount + " plugins";
			};

			if (sh && typeof sh.getState === "function") {
				const st = sh.getState();
				syncRuntime(st.runtime);
				renderRecent(st);
			}
			const unsub = sh && typeof sh.subscribe === "function"
				? sh.subscribe((st: any) => {
					syncRuntime(st.runtime);
					renderRecent(st);
				})
				: undefined;

			const loadRuntime = async () => {
				try {
					const rt = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/runtime")
						: await fetch("/api/runtime").then((r) => r.json());
					syncRuntime(rt);
				} catch {}
			};
			void loadRuntime();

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
// 4. @piggy/sessions (upstream apps/p4/plugins/sessions)
// ---------------------------------------------------------------------------

const p4SessionsServerTS = `import { constant, defineFacet, local, num, str } from "@piggy/app/v1";

export const SessionsIndex = local("piggy.sessions.index", {
	version: 1,
	params: {},
	members: {
		source: str(),
		harnesses: str(),
		status: str(),
		count: num(),
	},
});

export default defineFacet((host) => {
	host.serve(SessionsIndex, () => ({
		source: constant("unified-readonly"),
		harnesses: constant("pig,codex,dsh,codewhale,opencode"),
		status: constant("ready"),
		count: constant(0),
	}));
});
`

const p4SessionsWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

interface SessionItem {
	id: string;
	harness: string;
	title: string;
	cwd: string;
	project: string;
	filePath: string;
	updatedAt: string;
	resumable: boolean;
}

interface SessionGroup {
	cwd: string;
	project: string;
	sessions: SessionItem[];
}

interface DurableConvItem {
	id: string;
	parentId?: string;
	forkEntryId?: string;
	entryCount: number;
	createdAt?: string;
	updatedAt?: string;
	title?: string;
	active?: boolean;
}

const HARNESS_BADGES: Record<string, { label: string; color: string }> = {
	pig: { label: "PiG", color: "#25c99b" },
	codex: { label: "Codex", color: "#10b981" },
	dsh: { label: "DSH", color: "#6366f1" },
	codewhale: { label: "CodeWhale", color: "#0ea5e9" },
	opencode: { label: "OpenCode", color: "#f59e0b" },
};
const PINNED_SESSIONS_KEY = "piggy.pinnedSessions";
let persistedSessionFilter = "";

function loadPinnedSessions(): Set<string> {
	try {
		const raw = localStorage.getItem(PINNED_SESSIONS_KEY);
		if (raw) {
			const parsed = JSON.parse(raw);
			if (Array.isArray(parsed)) {
				return new Set(parsed.filter((v: any) => typeof v === "string" && v));
			}
		}
	} catch {}
	return new Set();
}

function savePinnedSessions(pinned: Set<string>): void {
	try {
		localStorage.setItem(PINNED_SESSIONS_KEY, JSON.stringify(Array.from(pinned)));
	} catch {}
}


export default defineFacet(() => {
	return registerView({
		id: "piggy.sessions.rail",
		slot: "sidebar",
		title: "Sessions",
		order: 10,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const header = document.createElement("div");
			header.style.cssText =
				"display:flex;align-items:center;justify-content:space-between;gap:8px;" +
				"padding:10px 12px;border-bottom:1px solid var(--border);";

			const heading = document.createElement("span");
			heading.textContent = "Sessions";
			heading.style.cssText = "font-size:12px;font-weight:700;text-transform:uppercase;letter-spacing:0.05em;color:var(--text-dim);";

			const newBtn = document.createElement("button");
			newBtn.type = "button";
			newBtn.textContent = "+ New";
			newBtn.style.cssText =
				"background:var(--accent);color:var(--on-accent);border:0;border-radius:7px;" +
				"padding:4px 10px;font-size:12px;font-weight:600;cursor:pointer;";
			newBtn.onclick = () => {
				if (sh && typeof sh.setState === "function") {
					sh.setState({
						activeDurableId: null,
						activeSessionId: null,
						activeSessionPath: null,
						activeSessionTitle: null,
						messages: [],
						activeRoute: "coding",
					});
				}
				window.dispatchEvent(new CustomEvent("piggy:session-clear"));
			};
			header.append(heading, newBtn);

			const searchWrap = document.createElement("div");
			searchWrap.style.cssText =
				"display:flex;align-items:center;gap:6px;padding:8px 10px;border-bottom:1px solid var(--border);";
			const search = document.createElement("input");
			search.type = "search";
			search.placeholder = "Filter sessions...";
			search.value = persistedSessionFilter;
			search.setAttribute("aria-label", "Filter sessions");
			search.style.cssText =
				"flex:1;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--border);" +
				"border-radius:8px;padding:6px 9px;font-size:12.5px;outline:none;";
			const countBadge = document.createElement("span");
			countBadge.textContent = "0";
			countBadge.title = "Matching sessions";
			countBadge.style.cssText =
				"font-family:var(--mono);font-size:10.5px;font-weight:700;padding:2px 6px;border-radius:999px;" +
				"background:var(--bg);color:var(--text-dim);border:1px solid var(--border);flex-shrink:0;";
			searchWrap.append(search, countBadge);
			const list = document.createElement("div");
			list.style.cssText = "flex:1;overflow-y:auto;padding:8px;";

			el.append(header, searchWrap, list);

			let groups: SessionGroup[] = [];
			let durableConvs: DurableConvItem[] = (sh && typeof sh.getState === "function" && Array.isArray(sh.getState().durableConversations))
				? sh.getState().durableConversations
				: [];
			let activeID = (sh && typeof sh.getState === "function" && sh.getState().activeSessionId) || "";
			let activeDurableID = (sh && typeof sh.getState === "function" && sh.getState().activeDurableId) || "";
			let disposed = false;
			const pinnedSessions = loadPinnedSessions();
			const togglePin = (sessionId: string) => {
				if (!sessionId) return;
				if (pinnedSessions.has(sessionId)) {
					pinnedSessions.delete(sessionId);
				} else {
					pinnedSessions.add(sessionId);
				}
				savePinnedSessions(pinnedSessions);
				renderList();
			};

			const formatSessionTitle = (s: SessionItem): string => {
				const raw = (s.title || "").trim();
				const isUUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
				if (raw && !isUUID.test(raw)) return raw;
				const shortId = (s.id || raw || "session").slice(0, 8);
				return s.project ? (s.project + " · " + shortId) : ("Session " + shortId);
			};

			const formatDurableTitle = (c: DurableConvItem): string => {
				const raw = (c.title || "").trim();
				if (raw) return raw;
				return "Durable " + (c.id || "").slice(0, 8);
			};

			const openDurable = async (c: DurableConvItem) => {
				activeDurableID = c.id;
				activeID = c.id;
				renderList();
				if (sh && typeof sh.selectDurableConversation === "function") {
					await sh.selectDurableConversation(c);
					return;
				}
				const title = formatDurableTitle(c);
				if (sh && typeof sh.setState === "function") {
					sh.setState({
						activeDurableId: c.id,
						activeSessionId: c.id,
						activeSessionPath: null,
						activeSessionTitle: title,
						activeRoute: "coding",
					});
				}
				try {
					const res = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/durable/conversations/" + encodeURIComponent(c.id) + "/entries")
						: await fetch("/api/durable/conversations/" + encodeURIComponent(c.id) + "/entries").then((r) => r.json());
					const entries = Array.isArray(res?.entries) ? res.entries : [];
					window.dispatchEvent(new CustomEvent("piggy:session-loaded", {
						detail: {
							session: { id: c.id, harness: "pig", title, durable: true },
							durableConversationId: c.id,
							messages: entries.map((e: any) => ({ ...e, entryId: e.id })),
						},
					}));
				} catch {}
			};

			const createDurable = async (btn: HTMLButtonElement) => {
				btn.disabled = true;
				const prevLabel = btn.textContent || "+ Durable";
				btn.textContent = "Creating...";
				try {
					if (sh && typeof sh.createDurableConversation === "function") {
						await sh.createDurableConversation();
						const st = sh.getState();
						if (Array.isArray(st?.durableConversations)) {
							durableConvs = st.durableConversations;
						}
					} else {
						const res = await fetch("/api/durable/conversations", {
							method: "POST",
							headers: { "Content-Type": "application/json" },
							body: JSON.stringify({}),
						}).then((r) => r.json());
						await loadDurable();
						const conv = res?.conversation || (res?.id ? res : null);
						if (conv && conv.id) {
							await openDurable(conv);
						}
					}
				} finally {
					btn.disabled = false;
					btn.textContent = prevLabel;
				}
			};

			const renderList = () => {
				if (disposed) return;
				const q = search.value.trim().toLowerCase();
				list.innerHTML = "";
				let shown = 0;
				let totalSessions = durableConvs.length;
				for (const g of groups) {
					totalSessions += Array.isArray(g.sessions) ? g.sessions.length : 0;
				}
				// Durable Conversations section at top of sidebar
				const durSection = document.createElement("div");
				durSection.style.cssText =
					"margin-bottom:12px;padding-bottom:10px;border-bottom:1px solid var(--border);";

				const durHeader = document.createElement("div");
				durHeader.style.cssText =
					"display:flex;align-items:center;justify-content:space-between;gap:6px;padding:2px 6px 6px;";

				const durTitle = document.createElement("span");
				durTitle.textContent = "Durable";
				durTitle.style.cssText =
					"font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:0.05em;color:var(--accent);";

				const newDurBtn = document.createElement("button");
				newDurBtn.type = "button";
				newDurBtn.textContent = "+ Durable";
				newDurBtn.title = "Create a new Durable SQLite conversation";
				newDurBtn.style.cssText =
					"background:var(--accent-soft);color:var(--accent);border:1px solid var(--accent);" +
					"border-radius:6px;padding:2px 7px;font-size:11px;font-weight:600;cursor:pointer;";
				newDurBtn.onclick = () => {
					void createDurable(newDurBtn);
				};

				durHeader.append(durTitle, newDurBtn);
				durSection.append(durHeader);

				const matchingDur = durableConvs.filter((c) => {
					if (!q) return true;
					return (
						(c.title || "").toLowerCase().includes(q) ||
						(c.id || "").toLowerCase().includes(q) ||
						"durable".includes(q) ||
						(c.parentId ? "fork".includes(q) : false)
					);
				});

				if (matchingDur.length === 0) {
					const emptyDur = document.createElement("div");
					emptyDur.textContent = q ? "No matching durable conversations." : "No durable conversations yet.";
					emptyDur.style.cssText = "padding:4px 8px;font-size:11.5px;color:var(--text-dim);";
					durSection.append(emptyDur);
				} else {
					const byId = new Map<string, DurableConvItem>();
					const childrenByParent = new Map<string, DurableConvItem[]>();
					for (const c of matchingDur) {
						byId.set(c.id, c);
					}
					for (const c of matchingDur) {
						if (c.parentId && byId.has(c.parentId)) {
							const kids = childrenByParent.get(c.parentId);
							if (kids) {
								kids.push(c);
							} else {
								childrenByParent.set(c.parentId, [c]);
							}
						}
					}
					const orderedDur: Array<{ conv: DurableConvItem; depth: number }> = [];
					const visited = new Set<string>();
					const visitDur = (item: DurableConvItem, depth: number) => {
						if (visited.has(item.id)) return;
						visited.add(item.id);
						orderedDur.push({ conv: item, depth });
						const kids = childrenByParent.get(item.id);
						if (kids) {
							for (const child of kids) {
								visitDur(child, depth + 1);
							}
						}
					};
					for (const c of matchingDur) {
						if (!c.parentId || !byId.has(c.parentId)) {
							visitDur(c, 0);
						}
					}
					for (const c of matchingDur) {
						if (!visited.has(c.id)) {
							visitDur(c, 0);
						}
					}

					for (const { conv: c, depth } of orderedDur) {
						shown++;
						const row = document.createElement("button");
						row.type = "button";
						const isActive = activeDurableID !== "" && activeDurableID === c.id;
						const indentPx = Math.min(depth, 4) * 14;
						row.style.cssText =
							"width:" + (indentPx > 0 ? ("calc(100% - " + indentPx + "px)") : "100%") + ";" +
							(indentPx > 0 ? ("margin-left:" + indentPx + "px;") : "") +
							"display:flex;align-items:center;justify-content:space-between;gap:6px;" +
							"text-align:left;padding:7px 8px;margin-bottom:3px;border-radius:8px;cursor:pointer;" +
							"border:1px solid " + (isActive ? "var(--accent)" : "transparent") + ";" +
							"background:" + (isActive ? "var(--accent-soft)" : "transparent") + ";color:var(--text);";

						const leftCol = document.createElement("span");
						leftCol.style.cssText =
							"display:flex;align-items:center;gap:5px;min-width:0;flex:1;overflow:hidden;";

						if (c.parentId) {
							const forkTag = document.createElement("span");
							forkTag.textContent = depth > 0 ? "↳" : "↳ fork";
							forkTag.title = "Forked from " + c.parentId;
							forkTag.style.cssText =
								"font-size:" + (depth > 0 ? "12px" : "10px") + ";font-weight:700;" +
								"color:" + (isActive ? "var(--accent)" : "var(--text-dim)") + ";flex-shrink:0;";
							leftCol.append(forkTag);
						}

						const labelText = formatDurableTitle(c);
						const titleSpan = document.createElement("span");
						titleSpan.textContent = labelText;
						titleSpan.title = labelText + " (" + c.id + ")";
						titleSpan.style.cssText =
							"font-size:12.5px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1;" +
							(isActive ? "font-weight:600;color:var(--accent);" : "");
						leftCol.append(titleSpan);

						const badge = document.createElement("span");
						badge.textContent = "Durable";
						badge.style.cssText =
							"font-size:10px;font-weight:700;padding:1px 6px;border-radius:999px;flex-shrink:0;" +
							"border:1px solid var(--accent);color:var(--accent);background:var(--accent-soft);";

						row.append(leftCol, badge);
						row.onclick = () => {
							void openDurable(c);
						};
						durSection.append(row);
					}
				}
				list.append(durSection);
				const renderSessionRow = (s: SessionItem) => {
					shown++;
					const isPinned = pinnedSessions.has(s.id);
					const isActive = activeDurableID === "" && activeID !== "" && activeID === s.id;
					const row = document.createElement("div");
					row.role = "button";
					row.tabIndex = 0;
					row.style.cssText =
						"width:100%;display:flex;align-items:center;justify-content:space-between;gap:6px;" +
						"text-align:left;padding:7px 8px;margin-bottom:3px;border-radius:8px;cursor:pointer;" +
						"border:1px solid " + (isActive ? "var(--accent)" : "transparent") + ";" +
						"background:" + (isActive ? "var(--accent-soft)" : "transparent") + ";color:var(--text);";

					const pinBtn = document.createElement("button");
					pinBtn.type = "button";
					pinBtn.textContent = isPinned ? "★" : "☆";
					pinBtn.title = isPinned ? "Unpin session" : "Pin session to top";
					pinBtn.setAttribute("aria-label", isPinned ? "Unpin session" : "Pin session");
					pinBtn.setAttribute("aria-pressed", isPinned ? "true" : "false");
					pinBtn.style.cssText =
						"background:transparent;border:0;padding:0 2px;cursor:pointer;font-size:12px;line-height:1;flex-shrink:0;" +
						"color:" + (isPinned ? "var(--accent)" : "var(--text-dim)") + ";" +
						"opacity:" + (isPinned ? "1" : "0.55") + ";";
					pinBtn.onclick = (ev: MouseEvent) => {
						ev.stopPropagation();
						togglePin(s.id);
					};

					const labelText = formatSessionTitle(s);
					const titleSpan = document.createElement("span");
					titleSpan.textContent = labelText;
					titleSpan.title = s.title || s.id;
					titleSpan.style.cssText =
						"font-size:12.5px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1;" +
						(isActive ? "font-weight:600;color:var(--accent);" : "");

					const badgeMeta = HARNESS_BADGES[(s.harness || "pig").toLowerCase()] || {
						label: s.harness || "pig",
						color: "var(--accent)",
					};
					const badge = document.createElement("span");
					badge.textContent = badgeMeta.label;
					badge.style.cssText =
						"font-size:10px;font-weight:700;padding:1px 6px;border-radius:999px;flex-shrink:0;" +
						"border:1px solid " + badgeMeta.color + ";color:" + badgeMeta.color + ";";

					row.append(pinBtn, titleSpan, badge);
					const selectRow = () => {
						activeID = s.id;
						renderList();
						if (sh && typeof sh.selectSession === "function") {
							void sh.selectSession({
								id: s.id,
								harness: s.harness,
								cwd: s.cwd,
								path: s.filePath,
								filePath: s.filePath,
								title: labelText,
								project: s.project,
								updatedAt: s.updatedAt,
							});
						} else if (sh && typeof sh.setState === "function") {
							sh.setState({
								activeSessionId: s.id,
								activeSessionPath: s.filePath || null,
								activeSessionTitle: labelText,
								cwd: s.cwd || undefined,
								activeRoute: "coding",
							});
						}
						window.dispatchEvent(new CustomEvent("piggy:session-select", { detail: s }));
					};
					row.onclick = selectRow;
					row.onkeydown = (ev: KeyboardEvent) => {
						if (ev.key === "Enter" || ev.key === " ") {
							ev.preventDefault();
							selectRow();
						}
					};
					return row;
				};

				const matchesQuery = (s: SessionItem) => {
					if (!q) return true;
					return (
						(s.title || "").toLowerCase().includes(q) ||
						(s.id || "").toLowerCase().includes(q) ||
						(s.project || "").toLowerCase().includes(q) ||
						(s.harness || "").toLowerCase().includes(q) ||
						(s.cwd || "").toLowerCase().includes(q)
					);
				};

				const pinnedList: SessionItem[] = [];
				const seenPinned = new Set<string>();
				for (const g of groups) {
					for (const s of g.sessions || []) {
						if (pinnedSessions.has(s.id) && !seenPinned.has(s.id) && matchesQuery(s)) {
							seenPinned.add(s.id);
							pinnedList.push(s);
						}
					}
				}
				if (pinnedList.length > 0) {
					const pinnedEl = document.createElement("div");
					pinnedEl.style.cssText = "margin-bottom:12px;padding-bottom:8px;border-bottom:1px solid var(--border);";
					const pinnedTitle = document.createElement("div");
					pinnedTitle.textContent = "★ Pinned";
					pinnedTitle.style.cssText =
						"font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:0.05em;" +
						"color:var(--accent);padding:2px 6px 5px;";
					pinnedEl.append(pinnedTitle);
					for (const s of pinnedList) {
						pinnedEl.append(renderSessionRow(s));
					}
					list.append(pinnedEl);
				}

				for (const g of groups) {
					const matching = (g.sessions || []).filter((s) => !pinnedSessions.has(s.id) && matchesQuery(s));
					if (matching.length === 0) continue;

					const groupEl = document.createElement("div");
					groupEl.style.cssText = "margin-bottom:12px;";
					const groupTitle = document.createElement("div");
					groupTitle.textContent = g.project || g.cwd || "(workspace)";
					groupTitle.title = g.cwd || "";
					groupTitle.style.cssText =
						"font-size:11px;font-weight:700;color:var(--text-dim);padding:2px 6px 5px;" +
						"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
					groupEl.append(groupTitle);

					for (const s of matching) {
						groupEl.append(renderSessionRow(s));
					}
					list.append(groupEl);
				}

				countBadge.textContent = q ? (shown + "/" + totalSessions) : String(totalSessions);
				countBadge.style.color = q ? "var(--accent)" : "var(--text-dim)";
				countBadge.style.borderColor = q ? "var(--accent)" : "var(--border)";
				if (shown === 0) {
					const empty = document.createElement("div");
					empty.textContent = q ? "No matching sessions." : "No sessions discovered yet.";
					empty.style.cssText = "padding:16px 8px;text-align:center;font-size:12px;color:var(--text-dim);";
					list.append(empty);
				}
			};

			search.oninput = () => {
				persistedSessionFilter = search.value;
				renderList();
			};
			const onSidebarKeydown = (ev: KeyboardEvent) => {
				if (ev.key === "Escape" && search.value) {
					ev.preventDefault();
					ev.stopPropagation();
					search.value = "";
					persistedSessionFilter = "";
					renderList();
					return;
				}
				if (ev.key === "/" && !ev.ctrlKey && !ev.metaKey && !ev.altKey) {
					const target = ev.target as HTMLElement | null;
					const tag = target ? target.tagName : "";
					if (tag !== "INPUT" && tag !== "TEXTAREA" && !(target && target.isContentEditable)) {
						ev.preventDefault();
						search.focus();
						search.select();
					}
				}
			};
			el.addEventListener("keydown", onSidebarKeydown);

			const loadDurable = async () => {
				try {
					const res = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/durable/conversations")
						: await fetch("/api/durable/conversations").then((r) => r.json());
					if (disposed || !res) return;
					durableConvs = Array.isArray(res.conversations) ? res.conversations : [];
					if (sh && typeof sh.setState === "function") {
						sh.setState({ durableConversations: durableConvs });
					}
					renderList();
				} catch {}
			};

			const loadSessions = async () => {
				try {
					const [sessRes, durRes] = await Promise.all([
						(sh && typeof sh.apiFetch === "function"
							? sh.apiFetch("/api/sessions")
							: fetch("/api/sessions").then((r) => r.json())).catch(() => null),
						(sh && typeof sh.apiFetch === "function"
							? sh.apiFetch("/api/durable/conversations")
							: fetch("/api/durable/conversations").then((r) => r.json())).catch(() => null),
					]);
					if (disposed) return;
					if (sessRes && Array.isArray(sessRes.groups)) {
						groups = sessRes.groups;
					}
					if (durRes && Array.isArray(durRes.conversations)) {
						durableConvs = durRes.conversations;
					}
					renderList();
				} catch {
					if (!disposed) {
						list.textContent = "Unable to load sessions.";
					}
				}
			};
			void loadSessions();
			const unsub = sh && typeof sh.subscribe === "function"
				? sh.subscribe((st: any) => {
					const nextId = st?.activeSessionId || "";
					const nextDurId = st?.activeDurableId || "";
					const nextDurList = Array.isArray(st?.durableConversations) ? st.durableConversations : null;
					let changed = false;
					if (nextId !== activeID) {
						activeID = nextId;
						changed = true;
					}
					if (nextDurId !== activeDurableID) {
						activeDurableID = nextDurId;
						changed = true;
					}
					if (nextDurList && nextDurList !== durableConvs) {
						durableConvs = nextDurList;
						changed = true;
					}
					if (changed) {
						renderList();
					}
				})
				: undefined;
			const onDurableUpdated = () => {
				void loadDurable();
			};
			window.addEventListener("piggy:durable-updated", onDurableUpdated);
			const onWorkspaceChanged = () => {
				void loadSessions();
			};
			window.addEventListener("piggy:workspace-changed", onWorkspaceChanged);

			return () => {
				disposed = true;
				if (typeof unsub === "function") unsub();
				window.removeEventListener("piggy:durable-updated", onDurableUpdated);
				window.removeEventListener("piggy:workspace-changed", onWorkspaceChanged);
				el.removeEventListener("keydown", onSidebarKeydown);
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 5. @piggy/coding (upstream apps/p4/plugins/coding)
// ---------------------------------------------------------------------------

const p4CodingServerTS = `import { constant, defineFacet, local, str } from "@piggy/app/v1";

export const CodingWorkspace = local("piggy.coding.workspace", {
	version: 1,
	params: {},
	members: {
		mode: str(),
		tabs: str(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(CodingWorkspace, () => ({
		mode: constant("coding"),
		tabs: constant("files,diff,plugins,backends"),
		status: constant("ready"),
	}));
});
`

const p4CodingWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

type TabID = "files" | "diff" | "plugins" | "backends";

export default defineFacet(() => {
	return registerView({
		id: "piggy.coding.inspector",
		slot: "inspector",
		title: "Workspace Inspector",
		order: 10,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const tabBar = document.createElement("div");
			tabBar.style.cssText =
				"display:flex;gap:4px;padding:8px 10px;border-bottom:1px solid var(--border);flex-shrink:0;";

			const body = document.createElement("div");
			body.style.cssText = "flex:1;overflow-y:auto;padding:10px;font-size:12.5px;";

			el.append(tabBar, body);

			const initialTab = (globalThis as any).__piggyCodingTab as TabID | undefined;
			let activeTab: TabID = (initialTab && ["files", "diff", "plugins", "backends"].includes(initialTab))
				? initialTab
				: "files";
			let disposed = false;
			const tabs: Array<{ id: TabID; label: string }> = [
				{ id: "files", label: "Files" },
				{ id: "diff", label: "Git Diff" },
				{ id: "plugins", label: "Plugins" },
				{ id: "backends", label: "Backends" },
			];

			const buttons = new Map<TabID, HTMLButtonElement>();
			for (const t of tabs) {
				const btn = document.createElement("button");
				btn.type = "button";
				btn.textContent = t.label;
				btn.style.cssText =
					"flex:1;padding:5px 6px;border-radius:7px;font-size:11.5px;font-weight:600;cursor:pointer;" +
					"border:1px solid var(--border);background:var(--bg-panel);color:var(--text-muted);";
				btn.onclick = () => {
					activeTab = t.id;
					syncTabs();
					void renderTab();
				};
				buttons.set(t.id, btn);
				tabBar.append(btn);
			}

			const syncTabs = () => {
				for (const [id, btn] of buttons.entries()) {
					const on = id === activeTab;
					btn.style.background = on ? "var(--accent-soft)" : "var(--bg-panel)";
					btn.style.color = on ? "var(--accent)" : "var(--text-muted)";
					btn.style.borderColor = on ? "var(--accent)" : "var(--border)";
				}
			};

			const fetchJSON = async (path: string, opts?: RequestInit) => {
				if (sh && typeof sh.apiFetch === "function") return sh.apiFetch(path, opts);
				const res = await fetch(path, opts);
				const data = await res.json().catch(() => null);
				if (!res.ok) {
					throw new Error((data && data.error) ? String(data.error) : ("HTTP " + res.status));
				}
				return data;
			};

			const postJSON = async (path: string, payload: Record<string, any>) => {
				return fetchJSON(path, {
					method: "POST",
					headers: { "Content-Type": "application/json" },
					body: JSON.stringify(payload),
				});
			};

			const currentCWD = (): string => {
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				return st && st.cwd ? String(st.cwd) : "";
			};

			const renderFiles = async () => {
				const cwd = currentCWD();
				const q = cwd ? "?cwd=" + encodeURIComponent(cwd) : "";
				const data = await fetchJSON("/api/workspace/files" + q);
				if (disposed) return;
				body.innerHTML = "";

				const searchInput = document.createElement("input");
				searchInput.type = "search";
				searchInput.placeholder = "Search files or content...";
				searchInput.style.cssText =
					"width:100%;background:var(--bg);color:var(--text);border:1px solid var(--border);" +
					"border-radius:7px;padding:6px 9px;font-size:12px;outline:none;margin-bottom:8px;box-sizing:border-box;";

				const contentMatchesWrap = document.createElement("div");
				contentMatchesWrap.style.cssText = "display:none;flex-direction:column;gap:4px;margin-bottom:10px;";

				const list = document.createElement("div");
				list.style.cssText = "display:flex;flex-direction:column;gap:2px;margin-bottom:10px;";

				const previewHeader = document.createElement("div");
				previewHeader.style.cssText =
					"display:none;font-family:var(--mono);font-size:11px;font-weight:600;color:var(--accent);" +
					"margin-bottom:4px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";

				const preview = document.createElement("pre");
				preview.style.cssText =
					"display:none;background:var(--bg);border:1px solid var(--border);border-radius:8px;" +
					"padding:8px;overflow:auto;max-height:320px;font-family:var(--mono);font-size:11.5px;margin:0;";

				const openFilePreview = async (filePath: string, lineNo?: number) => {
					const fq = "?path=" + encodeURIComponent(filePath) + (cwd ? "&cwd=" + encodeURIComponent(cwd) : "");
					const fp = await fetchJSON("/api/workspace/file" + fq);
					if (disposed) return;
					previewHeader.style.display = "block";
					previewHeader.textContent = lineNo ? (filePath + ":" + lineNo) : filePath;
					preview.style.display = "block";
					preview.textContent = fp?.binary ? "[binary file]" : String(fp?.content || "");
				};

				const files: any[] = Array.isArray(data?.files) ? data.files : [];

				const renderFileList = (filterText: string) => {
					list.innerHTML = "";
					const needle = filterText.trim().toLowerCase();
					const matching = needle
						? files.filter((f: any) => String(f?.path || "").toLowerCase().includes(needle))
						: files;
					if (matching.length === 0) {
						const empty = document.createElement("div");
						empty.textContent = needle ? "No matching filenames." : "No files found.";
						empty.style.cssText = "padding:4px 6px;font-size:11.5px;color:var(--text-muted);";
						list.append(empty);
						return;
					}
					for (const f of matching.slice(0, 120)) {
						const row = document.createElement("button");
						row.type = "button";
						row.textContent = (f.isDir ? "▸ " : "  ") + f.path;
						row.style.cssText =
							"text-align:left;background:transparent;border:0;color:var(--text);padding:3px 6px;" +
							"border-radius:6px;cursor:pointer;font-family:var(--mono);font-size:11.5px;" +
							"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
						if (!f.isDir) {
							row.onclick = () => {
								void openFilePreview(String(f.path));
							};
						}
						list.append(row);
					}
				};

				let searchTimer: number | null = null;
				let searchSeq = 0;

				const runContentSearch = async (query: string) => {
					const seq = ++searchSeq;
					const trimmed = query.trim();
					if (trimmed.length < 2) {
						contentMatchesWrap.style.display = "none";
						contentMatchesWrap.innerHTML = "";
						return;
					}
					contentMatchesWrap.style.display = "flex";
					contentMatchesWrap.innerHTML = "";
					const loading = document.createElement("div");
					loading.textContent = "Searching content...";
					loading.style.cssText = "font-size:11px;color:var(--text-muted);padding:2px 4px;";
					contentMatchesWrap.append(loading);
					try {
						const sq = "?q=" + encodeURIComponent(trimmed) + (cwd ? "&cwd=" + encodeURIComponent(cwd) : "");
						const res = await fetchJSON("/api/workspace/search" + sq);
						if (disposed || seq !== searchSeq) return;
						contentMatchesWrap.innerHTML = "";
						const matches: Array<{ path: string; line: number; text: string }> = Array.isArray(res?.matches)
							? res.matches
							: [];
						const heading = document.createElement("div");
						heading.textContent = "Content matches (" + matches.length + ")";
						heading.style.cssText =
							"font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:0.04em;" +
							"color:var(--accent);padding:2px 4px;";
						contentMatchesWrap.append(heading);
						if (matches.length === 0) {
							const none = document.createElement("div");
							none.textContent = "No content matches.";
							none.style.cssText = "font-size:11.5px;color:var(--text-muted);padding:2px 4px;";
							contentMatchesWrap.append(none);
							return;
						}
						for (const m of matches.slice(0, 40)) {
							const btn = document.createElement("button");
							btn.type = "button";
							btn.style.cssText =
								"display:flex;flex-direction:column;gap:2px;text-align:left;padding:5px 7px;" +
								"border-radius:6px;border:1px solid var(--border);background:var(--bg-panel);" +
								"color:var(--text);cursor:pointer;font-family:var(--mono);font-size:11px;";
							const loc = document.createElement("span");
							loc.textContent = String(m.path || "") + ":" + String(m.line || 0);
							loc.style.cssText = "color:var(--accent);font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
							const snippet = document.createElement("span");
							snippet.textContent = String(m.text || "").trim();
							snippet.style.cssText = "color:var(--text-muted);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
							btn.append(loc, snippet);
							btn.onclick = () => {
								void openFilePreview(String(m.path || ""), Number(m.line || 0) || undefined);
							};
							contentMatchesWrap.append(btn);
						}
					} catch {
						if (disposed || seq !== searchSeq) return;
						contentMatchesWrap.style.display = "none";
						contentMatchesWrap.innerHTML = "";
					}
				};

				searchInput.oninput = () => {
					const val = searchInput.value;
					renderFileList(val);
					if (searchTimer !== null) window.clearTimeout(searchTimer);
					searchTimer = window.setTimeout(() => {
						searchTimer = null;
						void runContentSearch(val);
					}, 200);
				};

				renderFileList("");
				body.append(searchInput, contentMatchesWrap, list, previewHeader, preview);
			};

			const renderDiff = async () => {
				const cwd = currentCWD();
				const baseQ = cwd ? "?cwd=" + encodeURIComponent(cwd) : "";
				const [statusInit, initialDiff] = await Promise.all([
					fetchJSON("/api/workspace/status" + baseQ).catch(() => null),
					fetchJSON("/api/workspace/diff" + baseQ).catch(() => null),
				]);
				if (disposed) return;
				body.innerHTML = "";

				let statusData: any = statusInit;
				let statusFiles: Array<{ path: string; status: string; staged?: boolean }> = Array.isArray(statusData?.files)
					? statusData.files
					: [];
				let selectedFile = "";
				let discardConfirmPath = "";
				let discardTimer: number | null = null;
				let busy = false;
				let commitsExpanded = false;
				let commitsLoaded = false;
				let recentCommits: Array<{ hash: string; subject: string; author: string; date: string }> = [];

				const formatRelativeDate = (raw: string): string => {
					const s = String(raw || "").trim();
					if (!s) return "";
					const ms = Date.parse(s);
					if (!Number.isFinite(ms)) return s;
					const sec = Math.max(0, Math.floor((Date.now() - ms) / 1000));
					if (sec < 60) return "just now";
					const min = Math.floor(sec / 60);
					if (min < 60) return min + "m ago";
					const hr = Math.floor(min / 60);
					if (hr < 24) return hr + "h ago";
					const day = Math.floor(hr / 24);
					if (day < 30) return day + "d ago";
					const mo = Math.floor(day / 30);
					if (mo < 12) return mo + "mo ago";
					return Math.floor(mo / 12) + "y ago";
				};

				const statusHeader = document.createElement("div");
				statusHeader.style.cssText =
					"display:flex;flex-direction:column;gap:8px;margin-bottom:10px;padding:8px 10px;" +
					"background:var(--bg-panel);border:1px solid var(--border);border-radius:8px;";

				const branchRow = document.createElement("div");
				branchRow.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;";

				const branchLeft = document.createElement("div");
				branchLeft.style.cssText = "display:flex;align-items:center;gap:6px;flex-wrap:wrap;";

				const branchBadge = document.createElement("span");
				branchBadge.style.cssText =
					"display:inline-flex;align-items:center;font-family:var(--mono);font-size:11px;font-weight:700;" +
					"padding:2px 8px;border-radius:999px;background:var(--accent-soft);color:var(--accent);" +
					"border:1px solid var(--accent);";

				const stateLabel = document.createElement("span");
				stateLabel.style.cssText = "font-size:11px;color:var(--text-muted);font-weight:600;";

				branchLeft.append(branchBadge, stateLabel);

				const bulkActions = document.createElement("div");
				bulkActions.style.cssText = "display:flex;align-items:center;gap:4px;";

				const makeMiniBtn = (label: string, titleText: string): HTMLButtonElement => {
					const btn = document.createElement("button");
					btn.type = "button";
					btn.textContent = label;
					btn.title = titleText;
					btn.style.cssText =
						"font-size:10.5px;font-weight:600;padding:2px 7px;border-radius:6px;cursor:pointer;" +
						"border:1px solid var(--border);background:var(--bg);color:var(--text);";
					return btn;
				};

				const stageAllBtn = makeMiniBtn("Stage All", "Stage all changes");
				const unstageAllBtn = makeMiniBtn("Unstage All", "Unstage all staged changes");
				bulkActions.append(stageAllBtn, unstageAllBtn);

				branchRow.append(branchLeft, bulkActions);

				const filesWrap = document.createElement("div");
				filesWrap.style.cssText = "display:flex;flex-direction:column;gap:4px;";

				const commitForm = document.createElement("form");
				commitForm.style.cssText = "display:flex;align-items:center;gap:6px;padding-top:4px;border-top:1px solid var(--border);";

				const commitInput = document.createElement("input");
				commitInput.type = "text";
				commitInput.placeholder = "Commit message...";
				commitInput.setAttribute("aria-label", "Commit message");
				commitInput.style.cssText =
					"flex:1;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--border);" +
					"border-radius:6px;padding:4px 8px;font-size:11.5px;outline:none;";

				const commitBtn = document.createElement("button");
				commitBtn.type = "submit";
				commitBtn.textContent = "Commit";
				commitBtn.style.cssText =
					"background:var(--accent);color:var(--on-accent);border:0;border-radius:6px;" +
					"padding:4px 10px;font-size:11.5px;font-weight:600;cursor:pointer;flex-shrink:0;";

				commitForm.append(commitInput, commitBtn);

				const feedbackEl = document.createElement("div");
				feedbackEl.style.cssText = "display:none;font-size:11px;font-family:var(--mono);padding:2px 4px;border-radius:4px;";
				let feedbackTimer: number | null = null;

				const showFeedback = (msg: string, isError: boolean) => {
					if (feedbackTimer !== null) {
						window.clearTimeout(feedbackTimer);
						feedbackTimer = null;
					}
					feedbackEl.textContent = msg;
					feedbackEl.style.display = "block";
					feedbackEl.style.color = isError ? "var(--diff-del-fg, #f4a19a)" : "var(--diff-add-fg, #7fe0bf)";
					feedbackEl.style.background = isError ? "var(--diff-del-bg, #3a2220)" : "var(--diff-add-bg, #12342a)";
					feedbackTimer = window.setTimeout(() => {
						feedbackTimer = null;
						if (!disposed) feedbackEl.style.display = "none";
					}, isError ? 5000 : 3500);
				};

				statusHeader.append(branchRow, filesWrap, commitForm, feedbackEl);

				const diffContainer = document.createElement("div");

				const commitsWrap = document.createElement("div");
				commitsWrap.style.cssText =
					"margin-top:10px;background:var(--bg-panel);border:1px solid var(--border);border-radius:8px;overflow:hidden;";

				const commitsToggle = document.createElement("button");
				commitsToggle.type = "button";
				commitsToggle.style.cssText =
					"width:100%;display:flex;align-items:center;justify-content:space-between;gap:8px;" +
					"padding:7px 10px;background:transparent;border:0;color:var(--text);cursor:pointer;" +
					"font-size:11.5px;font-weight:600;text-align:left;";

				const commitsListEl = document.createElement("div");
				commitsListEl.style.cssText = "display:none;flex-direction:column;gap:4px;padding:0 10px 8px;border-top:1px solid var(--border);";

				commitsWrap.append(commitsToggle, commitsListEl);

				const paintDiffText = (diffText: string) => {
					diffContainer.innerHTML = "";
					if (!diffText.trim()) {
						const empty = document.createElement("div");
						empty.textContent = selectedFile ? ("No diff for " + selectedFile + ".") : "Working tree clean.";
						empty.style.cssText = "color:var(--text-muted);font-size:12px;padding:4px 2px;";
						diffContainer.append(empty);
						return;
					}
					const pre = document.createElement("div");
					pre.style.cssText =
						"font-family:var(--mono);font-size:11.5px;background:var(--bg);border:1px solid var(--border);" +
						"border-radius:8px;padding:8px;overflow-x:auto;";
					for (const line of diffText.split("\n")) {
						const row = document.createElement("div");
						row.textContent = line || " ";
						row.style.whiteSpace = "pre";
						if (line.startsWith("+") && !line.startsWith("+++")) {
							row.style.color = "var(--diff-add-fg, #7fe0bf)";
							row.style.background = "var(--diff-add-bg, #12342a)";
						} else if (line.startsWith("-") && !line.startsWith("---")) {
							row.style.color = "var(--diff-del-fg, #f4a19a)";
							row.style.background = "var(--diff-del-bg, #3a2220)";
						} else if (line.startsWith("@@")) {
							row.style.color = "var(--diff-hunk-fg, #8fbaff)";
						}
						pre.append(row);
					}
					diffContainer.append(pre);
				};

				const loadFilteredDiff = async (filePath: string) => {
					selectedFile = filePath;
					renderStatusUI();
					diffContainer.textContent = "Loading diff...";
					const params: string[] = [];
					if (cwd) params.push("cwd=" + encodeURIComponent(cwd));
					if (filePath) params.push("file=" + encodeURIComponent(filePath));
					const dq = params.length > 0 ? ("?" + params.join("&")) : "";
					try {
						const d = await fetchJSON("/api/workspace/diff" + dq);
						if (disposed) return;
						paintDiffText(String(d?.diff || ""));
					} catch (err) {
						if (!disposed) diffContainer.textContent = "Error: " + String(err);
					}
				};

				const renderCommitsUI = () => {
					const arrow = commitsExpanded ? "▾" : "▸";
					const suffix = commitsLoaded ? (" (" + recentCommits.length + ")") : "";
					commitsToggle.textContent = arrow + " Recent Commits" + suffix;
					commitsListEl.style.display = commitsExpanded ? "flex" : "none";
					if (!commitsExpanded) return;
					commitsListEl.innerHTML = "";
					if (!commitsLoaded) {
						const loading = document.createElement("div");
						loading.textContent = "Loading commits...";
						loading.style.cssText = "font-size:11px;color:var(--text-muted);padding-top:6px;";
						commitsListEl.append(loading);
						return;
					}
					if (recentCommits.length === 0) {
						const none = document.createElement("div");
						none.textContent = "No commits found.";
						none.style.cssText = "font-size:11px;color:var(--text-muted);padding-top:6px;";
						commitsListEl.append(none);
						return;
					}
					for (const c of recentCommits) {
						const row = document.createElement("div");
						row.style.cssText =
							"display:flex;align-items:baseline;justify-content:space-between;gap:8px;padding-top:6px;" +
							"font-size:11.5px;border-bottom:1px solid var(--border);padding-bottom:4px;";
						const left = document.createElement("div");
						left.style.cssText = "display:flex;align-items:baseline;gap:6px;min-width:0;flex:1;overflow:hidden;";
						const hashEl = document.createElement("span");
						hashEl.textContent = String(c.hash || "").slice(0, 8);
						hashEl.style.cssText = "font-family:var(--mono);font-size:10.5px;font-weight:700;color:var(--accent);flex-shrink:0;";
						const subjEl = document.createElement("span");
						subjEl.textContent = String(c.subject || "");
						subjEl.title = String(c.subject || "");
						subjEl.style.cssText = "overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:var(--text);";
						left.append(hashEl, subjEl);

						const meta = document.createElement("span");
						const rel = formatRelativeDate(c.date);
						meta.textContent = (c.author ? (c.author + (rel ? " · " : "")) : "") + rel;
						meta.title = c.date || "";
						meta.style.cssText = "font-size:10.5px;color:var(--text-muted);white-space:nowrap;flex-shrink:0;";
						row.append(left, meta);
						commitsListEl.append(row);
					}
				};

				const loadRecentCommits = async () => {
					const params = ["limit=10"];
					if (cwd) params.push("cwd=" + encodeURIComponent(cwd));
					try {
						const res = await fetchJSON("/api/workspace/git/log?" + params.join("&"));
						if (disposed) return;
						recentCommits = Array.isArray(res?.commits) ? res.commits : [];
						commitsLoaded = true;
						renderCommitsUI();
					} catch {
						if (disposed) return;
						recentCommits = [];
						commitsLoaded = true;
						renderCommitsUI();
					}
				};

				commitsToggle.onclick = () => {
					commitsExpanded = !commitsExpanded;
					renderCommitsUI();
					if (commitsExpanded && !commitsLoaded) {
						void loadRecentCommits();
					}
				};

				const applyStatus = (nextStatus: any) => {
					if (nextStatus && typeof nextStatus === "object") {
						statusData = nextStatus;
						statusFiles = Array.isArray(nextStatus.files) ? nextStatus.files : [];
						if (selectedFile && !statusFiles.some((f) => f.path === selectedFile)) {
							selectedFile = "";
						}
					}
				};

				const runGitAction = async (
					endpoint: string,
					payload: Record<string, any>,
					onSuccess?: (res: any) => void
				) => {
					if (busy) return;
					busy = true;
					renderStatusUI();
					try {
						const bodyPayload = cwd ? { ...payload, cwd } : payload;
						const res = await postJSON(endpoint, bodyPayload);
						if (disposed) return;
						if (res?.status) {
							applyStatus(res.status);
						} else {
							const refreshed = await fetchJSON("/api/workspace/status" + baseQ).catch(() => null);
							if (!disposed && refreshed) applyStatus(refreshed);
						}
						if (onSuccess) onSuccess(res);
						await loadFilteredDiff(selectedFile);
					} catch (err) {
						if (!disposed) {
							showFeedback("Git error: " + String(err), true);
						}
					} finally {
						busy = false;
						if (!disposed) renderStatusUI();
					}
				};

				stageAllBtn.onclick = () => {
					void runGitAction("/api/workspace/git/stage", { path: "" });
				};
				unstageAllBtn.onclick = () => {
					void runGitAction("/api/workspace/git/unstage", { path: "" });
				};

				commitForm.onsubmit = (ev: Event) => {
					ev.preventDefault();
					const msg = commitInput.value.trim();
					if (!msg || busy) return;
					void runGitAction("/api/workspace/git/commit", { message: msg, stageAll: false }, (res) => {
						commitInput.value = "";
						const hash = String(res?.hash || "").slice(0, 8);
						showFeedback(hash ? ("Committed " + hash) : "Committed", false);
						if (commitsLoaded || commitsExpanded) {
							void loadRecentCommits();
						}
					});
				};

				const statusColor = (code: string): string => {
					const c = code.trim().toUpperCase();
					if (c.includes("A") || c === "?") return "var(--diff-add-fg, #7fe0bf)";
					if (c.includes("D")) return "var(--diff-del-fg, #f4a19a)";
					return "var(--warn, #f0c674)";
				};

				const renderStatusUI = () => {
					const branchName = String(statusData?.branch || "HEAD");
					branchBadge.textContent = "⎇ " + branchName;
					const stagedCount = statusFiles.filter((f) => Boolean(f.staged)).length;
					stateLabel.textContent = statusFiles.length > 0
						? (statusFiles.length + (statusFiles.length === 1 ? " changed" : " changed") +
							(stagedCount > 0 ? (" · " + stagedCount + " staged") : ""))
						: (statusData?.dirty ? "Dirty" : "Clean");

					stageAllBtn.disabled = busy || statusFiles.length === 0;
					unstageAllBtn.disabled = busy || stagedCount === 0;
					commitBtn.disabled = busy || !commitInput.value.trim();

					filesWrap.innerHTML = "";
					if (statusFiles.length === 0) {
						return;
					}

					const allBtn = document.createElement("button");
					allBtn.type = "button";
					const allActive = selectedFile === "";
					allBtn.textContent = "All changes (" + statusFiles.length + ")";
					allBtn.style.cssText =
						"align-self:flex-start;font-family:var(--mono);font-size:11px;padding:2px 8px;border-radius:999px;cursor:pointer;" +
						"border:1px solid " + (allActive ? "var(--accent)" : "var(--border)") + ";" +
						"background:" + (allActive ? "var(--accent-soft)" : "var(--bg)") + ";" +
						"color:" + (allActive ? "var(--accent)" : "var(--text)") + ";";
					allBtn.onclick = () => {
						void loadFilteredDiff("");
					};
					filesWrap.append(allBtn);

					for (const f of statusFiles) {
						const active = selectedFile === f.path;
						const row = document.createElement("div");
						row.style.cssText =
							"display:flex;align-items:center;justify-content:space-between;gap:6px;padding:3px 6px;" +
							"border-radius:6px;border:1px solid " + (active ? "var(--accent)" : "var(--border)") + ";" +
							"background:" + (active ? "var(--accent-soft)" : "var(--bg)") + ";";

						const fileBtn = document.createElement("button");
						fileBtn.type = "button";
						fileBtn.title = (f.staged ? "Staged · " : "") + f.path;
						fileBtn.style.cssText =
							"flex:1;min-width:0;display:flex;align-items:center;gap:6px;background:transparent;border:0;" +
							"padding:0;cursor:pointer;text-align:left;color:" + (active ? "var(--accent)" : "var(--text)") + ";" +
							"font-family:var(--mono);font-size:11px;overflow:hidden;";

						const codeStr = String(f.status || "M").trim() || "M";
						const codeBadge = document.createElement("span");
						codeBadge.textContent = codeStr;
						codeBadge.style.cssText =
							"font-weight:700;flex-shrink:0;width:14px;text-align:center;color:" + statusColor(codeStr) + ";";

						const pathSpan = document.createElement("span");
						pathSpan.textContent = f.path;
						pathSpan.style.cssText = "overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1;";

						fileBtn.append(codeBadge, pathSpan);
						if (f.staged) {
							const stagedBadge = document.createElement("span");
							stagedBadge.textContent = "staged";
							stagedBadge.style.cssText =
								"font-size:9.5px;font-weight:700;padding:0 5px;border-radius:999px;flex-shrink:0;" +
								"background:var(--accent-soft);color:var(--accent);border:1px solid var(--accent);";
							fileBtn.append(stagedBadge);
						}
						fileBtn.onclick = () => {
							const next = selectedFile === f.path ? "" : f.path;
							void loadFilteredDiff(next);
						};

						const actions = document.createElement("div");
						actions.style.cssText = "display:flex;align-items:center;gap:4px;flex-shrink:0;";

						const stageBtn = document.createElement("button");
						stageBtn.type = "button";
						stageBtn.disabled = busy;
						stageBtn.textContent = f.staged ? "-" : "+";
						stageBtn.title = f.staged ? ("Unstage " + f.path) : ("Stage " + f.path);
						stageBtn.style.cssText =
							"font-family:var(--mono);font-size:11px;font-weight:700;min-width:20px;height:20px;" +
							"padding:0 5px;border-radius:5px;cursor:pointer;border:1px solid var(--border);" +
							"background:var(--bg-panel);color:var(--text);";
						stageBtn.onclick = (ev: MouseEvent) => {
							ev.stopPropagation();
							const ep = f.staged ? "/api/workspace/git/unstage" : "/api/workspace/git/stage";
							void runGitAction(ep, { path: f.path });
						};

						const isConfirming = discardConfirmPath === f.path;
						const discardBtn = document.createElement("button");
						discardBtn.type = "button";
						discardBtn.disabled = busy;
						discardBtn.textContent = isConfirming ? "Discard?" : "✕";
						discardBtn.title = isConfirming ? ("Click again to discard " + f.path) : ("Discard changes to " + f.path);
						discardBtn.style.cssText =
							"font-family:var(--mono);font-size:10.5px;font-weight:700;min-width:20px;height:20px;" +
							"padding:0 5px;border-radius:5px;cursor:pointer;" +
							"border:1px solid " + (isConfirming ? "var(--diff-del-fg, #f4a19a)" : "var(--border)") + ";" +
							"background:" + (isConfirming ? "var(--diff-del-bg, #3a2220)" : "var(--bg-panel)") + ";" +
							"color:" + (isConfirming ? "var(--diff-del-fg, #f4a19a)" : "var(--text-muted)") + ";";
						discardBtn.onclick = (ev: MouseEvent) => {
							ev.stopPropagation();
							if (discardConfirmPath !== f.path) {
								discardConfirmPath = f.path;
								if (discardTimer !== null) window.clearTimeout(discardTimer);
								discardTimer = window.setTimeout(() => {
									discardTimer = null;
									if (discardConfirmPath === f.path) {
										discardConfirmPath = "";
										if (!disposed) renderStatusUI();
									}
								}, 4000);
								renderStatusUI();
								return;
							}
							discardConfirmPath = "";
							if (discardTimer !== null) {
								window.clearTimeout(discardTimer);
								discardTimer = null;
							}
							void runGitAction("/api/workspace/git/discard", { path: f.path });
						};

						actions.append(stageBtn, discardBtn);
						row.append(fileBtn, actions);
						filesWrap.append(row);
					}
				};

				commitInput.oninput = () => {
					commitBtn.disabled = busy || !commitInput.value.trim();
				};

				renderStatusUI();
				renderCommitsUI();
				body.append(statusHeader, diffContainer, commitsWrap);
				paintDiffText(String(initialDiff?.diff || ""));
			};

			let lastRolloutSteps: string[] = [];

			const renderPlugins = async () => {
				const [rt, pl] = await Promise.all([fetchJSON("/api/runtime"), fetchJSON("/api/plugins")]);
				if (disposed) return;
				body.innerHTML = "";

				const summary = document.createElement("div");
				summary.style.cssText =
					"display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;" +
					"padding:8px 10px;margin-bottom:10px;background:var(--bg-panel);" +
					"border:1px solid var(--border);border-radius:8px;";
				const metaWrap = document.createElement("div");
				metaWrap.style.cssText = "display:flex;flex-direction:column;gap:4px;min-width:0;";
				const meta = document.createElement("div");
				meta.textContent =
					(rt?.chordActive ? "Chord active" : "Chord inactive") +
					" · " +
					(rt?.durableActive ? "Durable active" : "Durable inactive");
				metaWrap.append(meta);

				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				const workersInfo = rt?.workers || st?.runtime?.workers;
				if (workersInfo?.enabled) {
					const wBadge = document.createElement("span");
					const kinds = Array.isArray(workersInfo.kinds) && workersInfo.kinds.length > 0
						? workersInfo.kinds.join(", ")
						: "session";
					wBadge.textContent = "Workers: " + kinds;
					wBadge.style.cssText =
						"display:inline-flex;align-self:flex-start;font-size:10.5px;font-weight:700;" +
						"padding:1px 7px;border-radius:999px;background:var(--accent-soft);color:var(--accent);" +
						"border:1px solid var(--accent);";
					metaWrap.append(wBadge);
				}

				const rolloutSteps = lastRolloutSteps.length > 0
					? lastRolloutSteps
					: (Array.isArray(st?.lastApplySteps) ? st.lastApplySteps : []);
				const rolloutEl = document.createElement("div");
				rolloutEl.style.cssText = "font-size:11px;font-family:var(--mono);color:var(--text-muted);";
				if (rolloutSteps.length > 0) {
					rolloutEl.textContent = "Rollout: " + rolloutSteps.join(" → ");
					metaWrap.append(rolloutEl);
				}

				const applyBtn = document.createElement("button");
				applyBtn.type = "button";
				applyBtn.textContent = "Apply Changes";
				applyBtn.style.cssText =
					"background:var(--accent);color:var(--on-accent);border:0;border-radius:7px;" +
					"padding:5px 10px;font-size:11.5px;font-weight:600;cursor:pointer;";
				applyBtn.onclick = async () => {
					applyBtn.disabled = true;
					applyBtn.textContent = "Applying...";
					rolloutEl.textContent = "Rollout: server → session → web";
					if (!rolloutEl.parentElement) metaWrap.append(rolloutEl);
					try {
						let res: any = null;
						if (sh && typeof sh.applyPlugins === "function") {
							res = await sh.applyPlugins();
						} else {
							res = await fetch("/api/plugins/apply", { method: "POST" }).then((r) => r.json());
						}
						if (Array.isArray(res?.steps) && res.steps.length > 0) {
							lastRolloutSteps = res.steps.map(String);
						} else {
							lastRolloutSteps = ["server", "session", "web"];
						}
						await renderPlugins();
					} finally {
						applyBtn.disabled = false;
					}
				};
				summary.append(metaWrap, applyBtn);
				body.append(summary);
				const plugins = Array.isArray(pl?.plugins) ? pl.plugins : [];
				for (const p of plugins) {
					const card = document.createElement("div");
					card.style.cssText =
						"display:flex;align-items:center;justify-content:space-between;gap:8px;" +
						"padding:7px 9px;margin-bottom:6px;background:var(--bg-panel);" +
						"border:1px solid var(--border);border-radius:8px;";
					const nameEl = document.createElement("div");
					nameEl.textContent = p.name + " (" + p.source + ")";
					nameEl.style.fontFamily = "var(--mono)";
					const badge = document.createElement("span");
					badge.textContent = p.dirty ? "dirty" : (p.status || "clean");
					badge.style.cssText =
						"font-size:10.5px;font-weight:700;padding:1px 7px;border-radius:999px;" +
						"background:" + (p.dirty ? "rgba(240,198,116,0.2)" : "var(--accent-soft)") + ";" +
						"color:" + (p.dirty ? "var(--warn, #f0c674)" : "var(--accent)") + ";";
					card.append(nameEl, badge);
					body.append(card);
				}
			};

			const renderBackends = async () => {
				const data = await fetchJSON("/api/fleet");
				if (disposed) return;
				body.innerHTML = "";
				const harnesses = Array.isArray(data?.harnesses) ? data.harnesses : [];
				if (harnesses.length === 0) {
					body.textContent = "No pig-* binaries detected in ~/.local/bin.";
					return;
				}
				for (const h of harnesses) {
					const card = document.createElement("div");
					card.style.cssText =
						"padding:8px 10px;margin-bottom:6px;background:var(--bg-panel);" +
						"border:1px solid var(--border);border-radius:8px;";
					const head = document.createElement("div");
					head.textContent = (h.name || h.id) + " (" + h.id + ")";
					head.style.cssText = "font-weight:600;color:var(--text);margin-bottom:2px;";
					const desc = document.createElement("div");
					desc.textContent = h.description || h.binaryPath || "";
					desc.style.cssText = "font-size:11.5px;color:var(--text-muted);";
					card.append(head, desc);
					body.append(card);
				}
			};

			const renderTab = async () => {
				body.textContent = "Loading...";
				try {
					if (activeTab === "files") await renderFiles();
					else if (activeTab === "diff") await renderDiff();
					else if (activeTab === "plugins") await renderPlugins();
					else await renderBackends();
				} catch (err) {
					if (!disposed) body.textContent = "Error: " + String(err);
				}
			};

			const onCodingTab = (ev: Event) => {
				const detail = (ev as CustomEvent).detail || {};
				if (detail.tab && ["files", "diff", "plugins", "backends"].includes(detail.tab)) {
					activeTab = detail.tab as TabID;
					syncTabs();
					void renderTab();
				}
			};
			window.addEventListener("piggy:coding-tab", onCodingTab);
			const onWorkspaceChanged = () => {
				void renderTab();
			};
			window.addEventListener("piggy:workspace-changed", onWorkspaceChanged);

			syncTabs();
			void renderTab();

			return () => {
				disposed = true;
				window.removeEventListener("piggy:coding-tab", onCodingTab);
				window.removeEventListener("piggy:workspace-changed", onWorkspaceChanged);
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 6. @piggy/harness (upstream apps/p4/plugins/harness)
// ---------------------------------------------------------------------------

const p4HarnessServerTS = `import { constant, defineFacet, local, str, bool } from "@piggy/app/v1";

export const HarnessRegistry = local("piggy.harness.registry", {
	version: 1,
	params: {},
	members: {
		defaultHarness: str(),
		boundary: str(),
		pluggable: bool(),
	},
});

export default defineFacet((host) => {
	host.serve(HarnessRegistry, () => ({
		defaultHarness: constant("pig"),
		boundary: constant("local-pig-cli"),
		pluggable: constant(true),
	}));
});
`

// ---------------------------------------------------------------------------
// 7. @piggy/runner (upstream apps/p4/plugins/runner)
// ---------------------------------------------------------------------------

const p4RunnerServerTS = `import { constant, defineFacet, local, num, str } from "@piggy/app/v1";

export const RunnerStatus = local("piggy.runner.status", {
	version: 1,
	params: {},
	members: {
		runState: str(),
		activeRuns: num(),
		mode: str(),
	},
});

export default defineFacet((host) => {
	host.serve(RunnerStatus, () => ({
		runState: constant("idle"),
		activeRuns: constant(0),
		mode: constant("local-sse"),
	}));
});
`

// ---------------------------------------------------------------------------
// 8. @piggy/transcript (upstream apps/p4/plugins/transcript)
// ---------------------------------------------------------------------------

const p4TranscriptWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

interface ToolCallItem {
	id: string;
	name: string;
	args: string;
	result: string;
	status: "running" | "ok" | "err";
}

interface TurnItem {
	id: string;
	entryId?: string;
	role: "user" | "assistant";
	harness: string;
	text: string;
	thinking: string;
	tools: ToolCallItem[];
	error: string;
	timestamp?: string;
}

const transcriptState: {
	turns: TurnItem[];
	activeRunId: string;
	streaming: boolean;
	listeners: Set<() => void>;
} = {
	turns: [],
	activeRunId: "",
	streaming: false,
	listeners: new Set(),
};

function notifyTranscript(): void {
	for (const fn of transcriptState.listeners) {
		try {
			fn();
		} catch {}
	}
}

function escapeHTML(raw: string): string {
	return raw
		.replace(/&/g, "&amp;")
		.replace(/</g, "&lt;")
		.replace(/>/g, "&gt;")
		.replace(/"/g, "&quot;");
}

function renderBasicMarkdown(text: string): string {
	const normalized = text.replace(/\r\n/g, "\n");
	const codeBlocks: string[] = [];
	const inlineCodes: string[] = [];

	const withCodeBlocks = escapeHTML(normalized).replace(
		/` + "```" + `([a-zA-Z0-9_-]*)[ \t]*\n?([\s\S]*?)` + "```" + `/g,
		(_m, lang, code) => {
			const idx = codeBlocks.length;
			const trimmedCode = String(code).replace(/\n$/, "");
			const cls = lang ? ' class="language-' + lang + '"' : "";
			const copyBtnHTML =
				'<button type="button" class="pg-code-copy" title="Copy code block" ' +
				'style="position:absolute;top:6px;right:6px;background:var(--bg-elev);color:var(--text-muted);' +
				'border:1px solid var(--border);border-radius:5px;padding:2px 7px;font-size:10.5px;font-weight:600;cursor:pointer;line-height:1.3;">Copy</button>';
			codeBlocks.push('<pre class="pg-code" style="position:relative;">' + copyBtnHTML + '<code' + cls + ">" + trimmedCode + "</code></pre>");
			return "\n@@CB" + idx + "@@\n";
		},
	);

	const withInlineCodes = withCodeBlocks.replace(/` + "`([^`\\n]+)`" + `/g, (_m, code) => {
		const idx = inlineCodes.length;
		inlineCodes.push("<code>" + code + "</code>");
		return "@@IC" + idx + "@@";
	});

	const formatInline = (s: string): string =>
		s
			.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>')
			.replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
			.replace(/(^|[^*])\*([^*\n]+)\*(?!\*)/g, "$1<em>$2</em>");

	const lines = withInlineCodes.split("\n");
	const out: string[] = [];
	let i = 0;
	while (i < lines.length) {
		const line = lines[i];
		const cbMatch = line.match(/^@@CB(\d+)@@$/);
		if (cbMatch) {
			out.push(line);
			i++;
			continue;
		}
		const h3 = line.match(/^###\s+(.+)$/);
		if (h3) {
			out.push("<h3>" + formatInline(h3[1]) + "</h3>");
			i++;
			continue;
		}
		const h2 = line.match(/^##\s+(.+)$/);
		if (h2) {
			out.push("<h2>" + formatInline(h2[1]) + "</h2>");
			i++;
			continue;
		}
		const h1 = line.match(/^#\s+(.+)$/);
		if (h1) {
			out.push("<h1>" + formatInline(h1[1]) + "</h1>");
			i++;
			continue;
		}
		if (/^&gt;\s?/.test(line)) {
			const qLines: string[] = [];
			while (i < lines.length && /^&gt;\s?/.test(lines[i])) {
				qLines.push(formatInline(lines[i].replace(/^&gt;\s?/, "")));
				i++;
			}
			out.push("<blockquote>" + qLines.join("<br>") + "</blockquote>");
			continue;
		}
		if (/^[-*]\s+/.test(line)) {
			const items: string[] = [];
			while (i < lines.length && /^[-*]\s+/.test(lines[i])) {
				items.push("<li>" + formatInline(lines[i].replace(/^[-*]\s+/, "")) + "</li>");
				i++;
			}
			out.push("<ul>" + items.join("") + "</ul>");
			continue;
		}
		if (/^\d+\.\s+/.test(line)) {
			const items: string[] = [];
			while (i < lines.length && /^\d+\.\s+/.test(lines[i])) {
				items.push("<li>" + formatInline(lines[i].replace(/^\d+\.\s+/, "")) + "</li>");
				i++;
			}
			out.push("<ol>" + items.join("") + "</ol>");
			continue;
		}
		const paraLines: string[] = [];
		while (
			i < lines.length &&
			!/^@@CB(\d+)@@$/.test(lines[i]) &&
			!/^#{1,3}\s+/.test(lines[i]) &&
			!/^&gt;\s?/.test(lines[i]) &&
			!/^[-*]\s+/.test(lines[i]) &&
			!/^\d+\.\s+/.test(lines[i])
		) {
			paraLines.push(formatInline(lines[i]));
			i++;
		}
		const joined = paraLines.join("<br>").replace(/^(<br>)+|(<br>)+$/g, "");
		if (joined) out.push(joined);
	}

	return out
		.join("\n")
		.replace(/@@IC(\d+)@@/g, (_m, idx) => inlineCodes[Number(idx)] || "")
		.replace(/@@CB(\d+)@@/g, (_m, idx) => codeBlocks[Number(idx)] || "");
}

async function forkFromEntry(conversationId: string, entryId: string): Promise<void> {
	const sh = getShell();
	if (!conversationId || !entryId) return;
	if (sh && typeof sh.forkDurableConversation === "function") {
		await sh.forkDurableConversation(conversationId, entryId);
		return;
	}
	const res = await fetch("/api/durable/conversations/" + encodeURIComponent(conversationId) + "/fork", {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify({ entryId }),
	}).then((r) => r.json());
	const conv = res?.conversation || (res?.id ? res : null);
	if (conv && conv.id && sh && typeof sh.selectDurableConversation === "function") {
		await sh.selectDurableConversation(conv);
	}
}

async function sendPromptSSE(prompt: string): Promise<void> {
	const trimmed = prompt.trim();
	if (!trimmed || transcriptState.streaming) return;

	const sh = getShell();
	const st = sh && typeof sh.getState === "function" ? sh.getState() : ({} as any);
	const durableConversationId = (st && st.activeDurableId) ? String(st.activeDurableId) : "";

	if (trimmed === "/fork") {
		if (!durableConversationId) return;
		const latestEntry = [...transcriptState.turns].reverse().find((t) => Boolean(t.entryId));
		if (!latestEntry || !latestEntry.entryId) return;
		await forkFromEntry(durableConversationId, latestEntry.entryId);
		return;
	}

	const harness = (st && st.activeHarness) ? String(st.activeHarness) : "pig";
	const cwd = (st && st.cwd) ? String(st.cwd) : "";
	const sessionPath = (st && st.activeSessionPath) ? String(st.activeSessionPath) : "";
	const model = (st && st.activeModel) ? String(st.activeModel) : "";
	const thinking = (() => {
		if (st && typeof st.activeThinking === "string" && st.activeThinking) return st.activeThinking;
		try { return localStorage.getItem("piggy.thinking") || ""; } catch { return ""; }
	})();
	if (sh && typeof sh.setRoute === "function" && st && st.activeRoute !== "coding") {
		sh.setRoute("coding");
	}

	transcriptState.turns.push({
		id: "u-" + Date.now(),
		role: "user",
		harness,
		text: trimmed,
		thinking: "",
		tools: [],
		error: "",
		timestamp: new Date().toISOString(),
	});

	const assistantTurn: TurnItem = {
		id: "a-" + Date.now(),
		role: "assistant",
		harness,
		text: "",
		thinking: "",
		tools: [],
		error: "",
		timestamp: new Date().toISOString(),
	};
	transcriptState.turns.push(assistantTurn);
	transcriptState.streaming = true;
	transcriptState.activeRunId = "";
	if (sh && typeof sh.setState === "function") {
		sh.setState({ streaming: true, activeRunId: null, activeRoute: "coding" });
	}
	notifyTranscript();

	try {
		const resp = await fetch("/api/chat/stream", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ harness, prompt: trimmed, cwd, sessionPath, model, thinking, durableConversationId }),
		});
		const runHeader = resp.headers.get("X-Piggy-Run-ID");
		if (runHeader) {
			transcriptState.activeRunId = runHeader;
			if (sh && typeof sh.setState === "function") {
				sh.setState({ activeRunId: runHeader });
			}
		}
		if (!resp.ok || !resp.body) {
			let errMsg = "Stream request failed (" + resp.status + ")";
			try {
				const rawErr = await resp.text();
				if (rawErr) {
					try {
						const parsed = JSON.parse(rawErr);
						if (parsed && typeof parsed.error === "string" && parsed.error.trim()) {
							errMsg = parsed.error.trim();
						} else if (parsed && typeof parsed.message === "string" && parsed.message.trim()) {
							errMsg = parsed.message.trim();
						} else {
							errMsg = rawErr.slice(0, 300);
						}
					} catch {
						errMsg = rawErr.slice(0, 300);
					}
				}
			} catch {}
			assistantTurn.error = errMsg;
			return;
		}

		const reader = resp.body.getReader();
		const decoder = new TextDecoder();
		let buf = "";

		while (true) {
			const { value, done } = await reader.read();
			if (done) break;
			buf += decoder.decode(value, { stream: true });
			let idx = buf.indexOf("\n\n");
			while (idx !== -1) {
				const frame = buf.slice(0, idx);
				buf = buf.slice(idx + 2);
				idx = buf.indexOf("\n\n");

				let dataLine = "";
				for (const line of frame.split("\n")) {
					if (line.startsWith("data:")) {
						dataLine += line.slice(5).trim();
					}
				}
				if (!dataLine) continue;
				try {
					const ev = JSON.parse(dataLine);
					if (ev.runId) transcriptState.activeRunId = String(ev.runId);
					if (ev.type === "text_delta" && ev.text) {
						assistantTurn.text += String(ev.text);
					} else if (ev.type === "thinking_delta" && ev.text) {
						assistantTurn.thinking += String(ev.text);
					} else if (ev.type === "tool_start") {
						assistantTurn.tools.push({
							id: String(ev.toolId || ("tool-" + assistantTurn.tools.length)),
							name: String(ev.toolName || "tool"),
							args: String(ev.args || ""),
							result: "",
							status: "running",
						});
					} else if (ev.type === "tool_end") {
						const match = assistantTurn.tools.find((t) => t.id === ev.toolId) ||
							assistantTurn.tools[assistantTurn.tools.length - 1];
						if (match) {
							match.result = String(ev.result || "");
							match.status = ev.isError ? "err" : "ok";
						}
					} else if (ev.type === "error" && ev.error) {
						assistantTurn.error = String(ev.error);
					}
					notifyTranscript();
				} catch {}
			}
		}
	} catch (err) {
		assistantTurn.error = String(err);
	} finally {
		transcriptState.streaming = false;
		transcriptState.activeRunId = "";
		if (sh && typeof sh.setState === "function") {
			sh.setState({ streaming: false, activeRunId: null });
		}
		notifyTranscript();
		if (!assistantTurn.error && durableConversationId && sh && typeof sh.selectDurableConversation === "function") {
			void sh.selectDurableConversation(durableConversationId);
		}
	}
}

async function stopActiveRun(): Promise<void> {
	const runId = transcriptState.activeRunId;
	try {
		await fetch("/api/chat/stop", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ runId }),
		});
	} catch {}
}

function parseToolArgs(raw: string): Record<string, any> | null {
	if (!raw) return null;
	const trimmed = raw.trim();
	if (!trimmed.startsWith("{")) return null;
	try {
		const parsed = JSON.parse(trimmed);
		return parsed && typeof parsed === "object" ? parsed : null;
	} catch {
		return null;
	}
}

function createStatusPill(status: string): HTMLElement {
	const pill = document.createElement("span");
	pill.textContent = status;
	const bg = status === "err"
		? "rgba(244,148,140,0.18)"
		: (status === "running" ? "rgba(240,198,116,0.18)" : "var(--accent-soft, rgba(37,201,155,0.16))");
	const fg = status === "err"
		? "var(--err, #f4948c)"
		: (status === "running" ? "var(--warn, #f0c674)" : "var(--accent, #25c99b)");
	pill.style.cssText =
		"font-family:var(--pg-font-mono, monospace);font-size:10.5px;font-weight:700;" +
		"padding:1px 7px;border-radius:999px;flex-shrink:0;text-transform:lowercase;" +
		"background:" + bg + ";color:" + fg + ";";
	return pill;
}

function copyTextToClipboard(text: string, onDone: () => void): void {
	if (!text) return;
	if (navigator.clipboard && typeof navigator.clipboard.writeText === "function") {
		navigator.clipboard.writeText(text).then(onDone).catch(() => {});
		return;
	}
	try {
		const tmp = document.createElement("textarea");
		tmp.value = text;
		document.body.appendChild(tmp);
		tmp.select();
		document.execCommand("copy");
		tmp.remove();
		onDone();
	} catch {}
}

function createToolCopyButton(getText: () => string, title: string): HTMLButtonElement {
	const btn = document.createElement("button");
	btn.type = "button";
	btn.textContent = "Copy";
	btn.title = title;
	btn.style.cssText =
		"background:transparent;color:var(--text-muted);border:1px solid var(--border);" +
		"border-radius:5px;padding:1px 6px;font-size:10.5px;font-weight:600;cursor:pointer;flex-shrink:0;";
	btn.onclick = (ev: MouseEvent) => {
		ev.preventDefault();
		ev.stopPropagation();
		copyTextToClipboard(getText(), () => {
			btn.textContent = "Copied";
			window.setTimeout(() => { btn.textContent = "Copy"; }, 1400);
		});
	};
	return btn;
}

function renderBashToolCard(tc: ToolCallItem): HTMLElement {
	const card = document.createElement("div");
	card.className = "pg-tool-card pg-tool-card-bash";
	card.style.cssText =
		"border:1px solid var(--border);border-radius:10px;overflow:hidden;" +
		"background:var(--bg-elev);font-size:12px;";

	const argsObj = parseToolArgs(tc.args);
	const cmd = String(argsObj?.command || argsObj?.cmd || argsObj?.script || tc.args || "").trim();

	const header = document.createElement("div");
	header.style.cssText =
		"display:flex;align-items:center;justify-content:space-between;gap:8px;" +
		"padding:6px 10px;background:var(--bg-hover);border-bottom:1px solid var(--border);";

	const cmdEl = document.createElement("code");
	cmdEl.textContent = "$ " + (cmd || tc.name);
	cmdEl.title = cmd || tc.name;
	cmdEl.style.cssText =
		"font-family:var(--pg-font-mono, monospace);font-size:11.5px;font-weight:600;color:var(--text);" +
		"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;min-width:0;flex:1;";

	const right = document.createElement("div");
	right.style.cssText = "display:flex;align-items:center;gap:6px;flex-shrink:0;";
	const copyPayload = tc.result ? (cmd ? ("$ " + cmd + "\n" + tc.result) : tc.result) : (cmd || tc.name);
	right.append(
		createToolCopyButton(() => copyPayload, "Copy command and output"),
		createStatusPill(tc.status),
	);

	header.append(cmdEl, right);
	card.append(header);

	if (tc.result) {
		const pre = document.createElement("pre");
		pre.textContent = tc.result;
		pre.style.cssText =
			"margin:0;padding:8px 10px;background:#0b1412;color:#d6e9e2;" +
			"font-family:var(--pg-font-mono, monospace);font-size:11px;line-height:1.45;" +
			"max-height:200px;overflow:auto;white-space:pre-wrap;word-break:break-word;";
		card.append(pre);
	}
	return card;
}

function renderFileToolCard(tc: ToolCallItem): HTMLElement {
	const card = document.createElement("details");
	card.className = "pg-tool-card pg-tool-card-file";
	card.open = tc.status === "err" || tc.name.toLowerCase() === "edit";
	card.style.cssText =
		"border:1px solid var(--border);border-radius:10px;overflow:hidden;" +
		"background:var(--bg-elev);font-size:12px;";

	const argsObj = parseToolArgs(tc.args);
	const filePath = String(argsObj?.path || argsObj?.file_path || argsObj?.filePath || argsObj?.file || "").trim();
	const previewText = tc.result || (argsObj && typeof argsObj.content === "string" ? argsObj.content : "") || tc.args;

	const summary = document.createElement("summary");
	summary.style.cssText =
		"display:flex;align-items:center;justify-content:space-between;gap:8px;cursor:pointer;" +
		"padding:6px 10px;list-style:none;user-select:none;";

	const left = document.createElement("div");
	left.style.cssText = "display:flex;align-items:center;gap:7px;min-width:0;flex:1;";

	const opBadge = document.createElement("span");
	opBadge.textContent = tc.name;
	opBadge.style.cssText =
		"font-family:var(--pg-font-mono, monospace);font-size:10.5px;font-weight:700;" +
		"padding:1px 6px;border-radius:5px;background:var(--bg-hover);color:var(--accent);flex-shrink:0;";

	const pathBadge = document.createElement("code");
	pathBadge.textContent = filePath || "(file)";
	pathBadge.title = filePath;
	pathBadge.style.cssText =
		"font-family:var(--pg-font-mono, monospace);font-size:11.5px;color:var(--text);" +
		"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;min-width:0;";

	left.append(opBadge, pathBadge);

	const right = document.createElement("div");
	right.style.cssText = "display:flex;align-items:center;gap:6px;flex-shrink:0;";
	right.append(
		createToolCopyButton(() => previewText || filePath || tc.name, "Copy file preview"),
		createStatusPill(tc.status),
	);

	summary.append(left, right);
	card.append(summary);

	if (previewText) {
		const body = document.createElement("div");
		body.style.cssText =
			"border-top:1px solid var(--border);background:var(--bg);padding:6px 0;" +
			"font-family:var(--pg-font-mono, monospace);font-size:11px;line-height:1.45;" +
			"max-height:220px;overflow:auto;";
		const lines = previewText.split("\n").slice(0, 80);
		const showGutter = lines.length > 1;
		const looksDiff = lines.some((l) => l.startsWith("@@") || l.startsWith("+++") || l.startsWith("---")) ||
			(lines.some((l) => l.startsWith("+") && !l.startsWith("+++")) && lines.some((l) => l.startsWith("-") && !l.startsWith("---")));
		for (let i = 0; i < lines.length; i++) {
			const line = lines[i];
			const row = document.createElement("div");
			let rowBg = "";
			let rowFg = "var(--text-muted)";
			let rowWeight = "";
			if (looksDiff) {
				if (line.startsWith("+") && !line.startsWith("+++")) {
					rowBg = "background:rgba(37,201,155,0.14);";
					rowFg = "var(--accent, #25c99b)";
				} else if (line.startsWith("-") && !line.startsWith("---")) {
					rowBg = "background:rgba(244,148,140,0.14);";
					rowFg = "var(--err, #f4948c)";
				} else if (line.startsWith("@@")) {
					rowFg = "var(--text-dim)";
					rowWeight = "font-weight:600;";
				}
			}
			if (showGutter) {
				row.style.cssText = "display:flex;align-items:flex-start;" + rowBg + "color:" + rowFg + ";" + rowWeight;
				const gutter = document.createElement("span");
				gutter.textContent = String(i + 1);
				gutter.style.cssText =
					"user-select:none;flex-shrink:0;min-width:34px;padding:0 8px 0 6px;text-align:right;" +
					"color:var(--text-dim);opacity:0.65;border-right:1px solid var(--border);margin-right:8px;" +
					"font-variant-numeric:tabular-nums;";
				const codeSpan = document.createElement("span");
				codeSpan.textContent = line || " ";
				codeSpan.style.cssText = "flex:1;min-width:0;padding-right:10px;white-space:pre-wrap;word-break:break-word;";
				row.append(gutter, codeSpan);
			} else {
				row.textContent = line || " ";
				row.style.cssText = "padding:0 10px;white-space:pre-wrap;word-break:break-word;" + rowBg + "color:" + rowFg + ";" + rowWeight;
			}
			body.append(row);
		}
		card.append(body);
	}
	return card;
}

function renderSearchToolCard(tc: ToolCallItem): HTMLElement {
	const card = document.createElement("details");
	card.className = "pg-tool-card pg-tool-card-search";
	card.style.cssText =
		"border:1px solid var(--border);border-radius:10px;overflow:hidden;" +
		"background:var(--bg-elev);font-size:12px;";

	const argsObj = parseToolArgs(tc.args);
	const query = String(argsObj?.pattern || argsObj?.query || argsObj?.glob || argsObj?.path || tc.args || "").trim();
	const resultLines = tc.result ? tc.result.split("\n").filter((l) => l.trim().length > 0) : [];

	const summary = document.createElement("summary");
	summary.style.cssText =
		"display:flex;align-items:center;justify-content:space-between;gap:8px;cursor:pointer;" +
		"padding:6px 10px;list-style:none;user-select:none;";

	const left = document.createElement("div");
	left.style.cssText = "display:flex;align-items:center;gap:7px;min-width:0;flex:1;";

	const opBadge = document.createElement("span");
	opBadge.textContent = tc.name;
	opBadge.style.cssText =
		"font-family:var(--pg-font-mono, monospace);font-size:10.5px;font-weight:700;" +
		"padding:1px 6px;border-radius:5px;background:var(--bg-hover);color:var(--text-muted);flex-shrink:0;";

	const queryPill = document.createElement("code");
	queryPill.textContent = query || "*";
	queryPill.title = query;
	queryPill.style.cssText =
		"font-family:var(--pg-font-mono, monospace);font-size:11px;padding:1px 7px;border-radius:999px;" +
		"background:var(--bg);border:1px solid var(--border);color:var(--text);" +
		"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:320px;";

	const countSpan = document.createElement("span");
	countSpan.textContent = resultLines.length + (resultLines.length === 1 ? " match" : " matches");
	countSpan.style.cssText = "font-size:11px;color:var(--text-dim);flex-shrink:0;";

	left.append(opBadge, queryPill, countSpan);
	summary.append(left, createStatusPill(tc.status));
	card.append(summary);

	if (tc.result) {
		const pre = document.createElement("pre");
		pre.textContent = tc.result;
		pre.style.cssText =
			"margin:0;padding:8px 10px;border-top:1px solid var(--border);background:var(--bg);" +
			"font-family:var(--pg-font-mono, monospace);font-size:11px;line-height:1.45;" +
			"max-height:180px;overflow:auto;white-space:pre-wrap;color:var(--text-muted);";
		card.append(pre);
	}
	return card;
}

function renderFallbackToolCard(tc: ToolCallItem): HTMLElement {
	const tcDetails = document.createElement("details");
	tcDetails.style.cssText =
		"padding:5px 10px;border:1px solid var(--border);border-radius:9px;" +
		"background:var(--bg-elev);font-size:12px;";
	const tcSummary = document.createElement("summary");
	tcSummary.textContent = tc.name + " · " + tc.status;
	tcSummary.style.cssText =
		"cursor:pointer;font-family:var(--pg-font-mono, monospace);font-size:11.5px;font-weight:600;color:" +
		(tc.status === "err" ? "var(--err, #f4948c)" : "var(--text-muted)") + ";";
	tcDetails.append(tcSummary);
	if (tc.args) {
		const argsPre = document.createElement("pre");
		argsPre.textContent = tc.args;
		argsPre.style.cssText =
			"margin:6px 0 0;padding:6px 8px;background:var(--bg);border-radius:6px;" +
			"max-height:120px;overflow:auto;font-size:11px;white-space:pre-wrap;color:var(--text-muted);";
		tcDetails.append(argsPre);
	}
	if (tc.result) {
		const resPre = document.createElement("pre");
		resPre.textContent = tc.result;
		resPre.style.cssText =
			"margin:6px 0 0;padding:6px 8px;background:var(--bg);border-radius:6px;" +
			"max-height:180px;overflow:auto;font-size:11px;white-space:pre-wrap;";
		tcDetails.append(resPre);
	}
	return tcDetails;
}

function mountToolCard(tc: ToolCallItem, sh: any): HTMLElement {
	const spec = sh && typeof sh.getToolCard === "function"
		? (sh.getToolCard(tc.name) || sh.getToolCard(tc.name.toLowerCase()))
		: null;
	if (spec && typeof spec.render === "function") {
		const host = document.createElement("div");
		host.className = "pg-tool-card-host";
		try {
			spec.render(host, tc);
			if (host.childNodes.length > 0) {
				return host;
			}
		} catch {}
	} else if (typeof spec === "function") {
		const host = document.createElement("div");
		host.className = "pg-tool-card-host";
		try {
			const ret = spec.length >= 2 ? spec(host, tc) : spec(tc);
			if (ret instanceof HTMLElement) return ret;
			if (host.childNodes.length > 0) return host;
		} catch {}
	}
	return renderFallbackToolCard(tc);
}

export default defineFacet(() => {
	const shRoot: any = getShell();
	const cardDisposers: Array<() => void> = [];
	if (shRoot && typeof shRoot.registerToolCard === "function") {
		const reg = (id: string, names: string[], order: number, fn: (tc: ToolCallItem) => HTMLElement) => {
			const set = new Set(names.map((n) => n.toLowerCase()));
			const d = shRoot.registerToolCard({
				id,
				order,
				match: (toolName: string) => set.has(String(toolName || "").toLowerCase()),
				render(el: HTMLElement, tool: ToolCallItem) {
					el.innerHTML = "";
					el.append(fn(tool));
				},
			});
			if (typeof d === "function") cardDisposers.push(d);
		};
		reg("piggy.toolcard.bash", ["bash", "shell", "sh", "exec", "run_command"], 80, renderBashToolCard);
		reg("piggy.toolcard.file", ["read", "write", "edit", "read_file", "write_file", "edit_file"], 80, renderFileToolCard);
		reg("piggy.toolcard.search", ["grep", "glob", "search", "find"], 80, renderSearchToolCard);
	}

	const disposeTimeline = registerView({
		id: "piggy.transcript.timeline",
		slot: "transcript",
		title: "Transcript",
		order: 10,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";
			el.style.cssText = "flex:1;min-height:0;display:flex;flex-direction:column;overflow:hidden;position:relative;";

			// Minimal SessionHeader (upstream session-header.tsx)
			const sessionHeader = document.createElement("div");
			sessionHeader.className = "piggy-session-header";
			sessionHeader.style.cssText =
				"display:flex;align-items:center;justify-content:space-between;gap:10px;" +
				"padding:9px 20px;border-bottom:1px solid var(--border);background:var(--bg);flex-shrink:0;";

			const shLeft = document.createElement("div");
			shLeft.style.cssText = "display:flex;align-items:center;gap:8px;min-width:0;flex:1;";

			const statusDot = document.createElement("span");
			statusDot.style.cssText =
				"width:8px;height:8px;border-radius:999px;background:var(--accent);flex-shrink:0;";

			const shTitle = document.createElement("span");
			shTitle.textContent = "New session";
			shTitle.style.cssText =
				"font-size:13.5px;font-weight:600;color:var(--text);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";

			const shPill = document.createElement("span");
			shPill.style.cssText =
				"display:none;font-size:10.5px;font-weight:700;padding:1px 7px;border-radius:999px;flex-shrink:0;" +
				"border:1px solid var(--accent);color:var(--accent);background:var(--accent-soft);";

			let activeParentId = "";
			const shParentBtn = document.createElement("button");
			shParentBtn.type = "button";
			shParentBtn.textContent = "↑ Parent";
			shParentBtn.title = "Jump to parent conversation";
			shParentBtn.style.cssText =
				"display:none;align-items:center;font-size:10.5px;font-weight:700;padding:1px 8px;border-radius:999px;flex-shrink:0;" +
				"border:1px solid var(--border);background:var(--bg-elev);color:var(--text);cursor:pointer;";
			shParentBtn.onclick = () => {
				if (activeParentId && sh && typeof sh.selectDurableConversation === "function") {
					void sh.selectDurableConversation(activeParentId);
				}
			};

			shLeft.append(statusDot, shTitle, shPill, shParentBtn);

			const shRight = document.createElement("div");
			shRight.style.cssText = "display:flex;align-items:center;gap:6px;flex-shrink:0;position:relative;";

			let searchBarOpen = false;
			let transcriptSearchQuery = "";
			let settingsOpen = false;
			let deleteConfirmArmed = false;

			const shSearchToggleBtn = document.createElement("button");
			shSearchToggleBtn.type = "button";
			shSearchToggleBtn.textContent = "🔍";
			shSearchToggleBtn.title = "Search transcript";
			shSearchToggleBtn.setAttribute("aria-label", "Search transcript");
			shSearchToggleBtn.style.cssText =
				"background:transparent;color:var(--text-muted);border:1px solid var(--border);" +
				"border-radius:7px;padding:3px 8px;font-size:11.5px;font-weight:600;cursor:pointer;";

			const shSettingsBtn = document.createElement("button");
			shSettingsBtn.type = "button";
			shSettingsBtn.textContent = "⚙";
			shSettingsBtn.title = "Session settings";
			shSettingsBtn.setAttribute("aria-label", "Session settings");
			shSettingsBtn.style.cssText =
				"display:none;background:transparent;color:var(--text-muted);border:1px solid var(--border);" +
				"border-radius:7px;padding:3px 8px;font-size:12px;font-weight:600;cursor:pointer;";

			const settingsPopover = document.createElement("div");
			settingsPopover.className = "piggy-session-settings-popover";
			settingsPopover.style.cssText =
				"display:none;position:absolute;top:calc(100% + 6px);right:0;z-index:40;width:260px;" +
				"padding:10px;border-radius:10px;background:var(--bg-elev);border:1px solid var(--border);" +
				"box-shadow:0 8px 24px rgba(0,0,0,0.35);flex-direction:column;gap:8px;";

			const renameLabel = document.createElement("div");
			renameLabel.textContent = "Conversation title";
			renameLabel.style.cssText = "font-size:11px;font-weight:700;color:var(--text-muted);text-transform:uppercase;letter-spacing:0.04em;";

			const renameRow = document.createElement("div");
			renameRow.style.cssText = "display:flex;gap:6px;align-items:center;";

			const renameInput = document.createElement("input");
			renameInput.type = "text";
			renameInput.placeholder = "Conversation title...";
			renameInput.style.cssText =
				"flex:1;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--border);" +
				"border-radius:6px;padding:5px 8px;font-size:12px;outline:none;";

			const renameSaveBtn = document.createElement("button");
			renameSaveBtn.type = "button";
			renameSaveBtn.textContent = "Save";
			renameSaveBtn.style.cssText =
				"background:var(--accent);color:var(--on-accent);border:0;border-radius:6px;" +
				"padding:5px 10px;font-size:11.5px;font-weight:600;cursor:pointer;flex-shrink:0;";

			renameRow.append(renameInput, renameSaveBtn);

			const exportRow = document.createElement("div");
			exportRow.style.cssText = "display:flex;gap:6px;";

			const exportMdBtn = document.createElement("button");
			exportMdBtn.type = "button";
			exportMdBtn.textContent = "Export .md";
			exportMdBtn.style.cssText =
				"flex:1;background:var(--bg);color:var(--text);border:1px solid var(--border);" +
				"border-radius:6px;padding:5px 8px;font-size:11.5px;font-weight:600;cursor:pointer;";

			const exportJsonBtn = document.createElement("button");
			exportJsonBtn.type = "button";
			exportJsonBtn.textContent = "Export .json";
			exportJsonBtn.style.cssText =
				"flex:1;background:var(--bg);color:var(--text);border:1px solid var(--border);" +
				"border-radius:6px;padding:5px 8px;font-size:11.5px;font-weight:600;cursor:pointer;";

			exportRow.append(exportMdBtn, exportJsonBtn);

			const deleteBtn = document.createElement("button");
			deleteBtn.type = "button";
			deleteBtn.textContent = "Delete / Archive conversation";
			deleteBtn.style.cssText =
				"width:100%;background:rgba(244,148,140,0.12);color:var(--err, #f4948c);" +
				"border:1px solid var(--err, #f4948c);border-radius:6px;padding:5px 8px;" +
				"font-size:11.5px;font-weight:600;cursor:pointer;";

			const settingsMsg = document.createElement("div");
			settingsMsg.style.cssText = "display:none;font-size:11px;color:var(--text-muted);";

			settingsPopover.append(renameLabel, renameRow, exportRow, deleteBtn, settingsMsg);

			const shInspectorBtn = document.createElement("button");
			shInspectorBtn.type = "button";
			shInspectorBtn.textContent = "Workspace";
			shInspectorBtn.title = "Toggle workspace inspector";
			shInspectorBtn.style.cssText =
				"background:transparent;color:var(--text-muted);border:1px solid var(--border);" +
				"border-radius:7px;padding:3px 9px;font-size:11.5px;font-weight:600;cursor:pointer;";
			shInspectorBtn.onclick = () => {
				window.dispatchEvent(new CustomEvent("piggy:toggle-inspector"));
			};
			shRight.append(shSearchToggleBtn, shSettingsBtn, shInspectorBtn, settingsPopover);

			sessionHeader.append(shLeft, shRight);

			// Compact toggleable in-transcript search bar
			const searchBar = document.createElement("div");
			searchBar.className = "piggy-transcript-search";
			searchBar.style.cssText =
				"display:none;align-items:center;gap:8px;padding:7px 20px;" +
				"border-bottom:1px solid var(--border);background:var(--bg-elev);flex-shrink:0;";

			const searchInput = document.createElement("input");
			searchInput.type = "search";
			searchInput.placeholder = "Search turns in this transcript...";
			searchInput.style.cssText =
				"flex:1;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--border);" +
				"border-radius:7px;padding:5px 10px;font-size:12.5px;outline:none;";

			const searchCount = document.createElement("span");
			searchCount.textContent = "";
			searchCount.style.cssText = "font-size:11.5px;color:var(--text-muted);font-weight:600;flex-shrink:0;";

			const searchCloseBtn = document.createElement("button");
			searchCloseBtn.type = "button";
			searchCloseBtn.textContent = "✕";
			searchCloseBtn.title = "Close search";
			searchCloseBtn.style.cssText =
				"background:transparent;color:var(--text-muted);border:1px solid var(--border);" +
				"border-radius:6px;padding:2px 7px;font-size:11px;cursor:pointer;flex-shrink:0;";

			searchBar.append(searchInput, searchCount, searchCloseBtn);

			const timeline = document.createElement("div");
			timeline.style.cssText =
				"flex:1;min-height:0;overflow-y:auto;padding:24px 20px;display:flex;flex-direction:column;gap:20px;";
			const jumpLatestBtn = document.createElement("button");
			jumpLatestBtn.type = "button";
			jumpLatestBtn.className = "pg-jump-latest";
			jumpLatestBtn.textContent = "↓ Jump to latest";
			jumpLatestBtn.title = "Scroll to latest message";
			jumpLatestBtn.style.cssText =
				"display:none;align-items:center;gap:5px;position:absolute;right:20px;bottom:16px;z-index:10;" +
				"padding:6px 12px;border-radius:999px;cursor:pointer;font-size:12px;font-weight:600;" +
				"background:var(--bg-elev);color:var(--accent);border:1px solid var(--accent);" +
				"box-shadow:0 4px 14px rgba(0,0,0,0.35);";
			jumpLatestBtn.onclick = () => {
				timeline.scrollTo({ top: timeline.scrollHeight, behavior: "smooth" });
			};

			el.append(sessionHeader, searchBar, timeline, jumpLatestBtn);

			const closeSettings = () => {
				settingsOpen = false;
				deleteConfirmArmed = false;
				deleteBtn.textContent = "Delete / Archive conversation";
				settingsPopover.style.display = "none";
				settingsMsg.style.display = "none";
			};

			const getActiveDurableId = (): string => {
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				return st && st.activeDurableId ? String(st.activeDurableId) : "";
			};

			shSettingsBtn.onclick = (ev: MouseEvent) => {
				ev.stopPropagation();
				const durId = getActiveDurableId();
				if (!durId) return;
				if (settingsOpen) {
					closeSettings();
					return;
				}
				settingsOpen = true;
				deleteConfirmArmed = false;
				deleteBtn.textContent = "Delete / Archive conversation";
				settingsMsg.style.display = "none";
				renameInput.value = shTitle.textContent || "";
				settingsPopover.style.display = "flex";
				renameInput.focus();
				renameInput.select();
			};

			settingsPopover.onclick = (ev: MouseEvent) => {
				ev.stopPropagation();
			};

			const doRenameDurable = async () => {
				const durId = getActiveDurableId();
				const nextTitle = renameInput.value.trim();
				if (!durId || !nextTitle) return;
				renameSaveBtn.disabled = true;
				renameSaveBtn.textContent = "Saving...";
				settingsMsg.style.display = "none";
				try {
					const resp = await fetch("/api/durable/conversations/" + encodeURIComponent(durId), {
						method: "PATCH",
						headers: { "Content-Type": "application/json" },
						body: JSON.stringify({ title: nextTitle }),
					});
					if (!resp.ok) {
						throw new Error("Rename failed (" + resp.status + ")");
					}
					const data = await resp.json().catch(() => ({}));
					const updatedConv = data?.conversation;
					const finalTitle = (updatedConv && updatedConv.title) ? String(updatedConv.title) : nextTitle;
					if (sh && typeof sh.getState === "function" && typeof sh.setState === "function") {
						const st = sh.getState() || {};
						const list = Array.isArray(st.durableConversations)
							? st.durableConversations.map((c: any) =>
								c && c.id === durId ? { ...c, ...(updatedConv || {}), title: finalTitle } : c
							)
							: st.durableConversations;
						sh.setState({ activeSessionTitle: finalTitle, durableConversations: list });
					}
					shTitle.textContent = finalTitle;
					window.dispatchEvent(new CustomEvent("piggy:durable-updated", { detail: { id: durId } }));
					settingsMsg.textContent = "Saved.";
					settingsMsg.style.display = "block";
				} catch (err) {
					settingsMsg.textContent = String(err);
					settingsMsg.style.display = "block";
				} finally {
					renameSaveBtn.disabled = false;
					renameSaveBtn.textContent = "Save";
				}
			};

			renameSaveBtn.onclick = () => {
				void doRenameDurable();
			};
			renameInput.onkeydown = (ev: KeyboardEvent) => {
				if (ev.key === "Enter") {
					ev.preventDefault();
					void doRenameDurable();
				} else if (ev.key === "Escape") {
					ev.preventDefault();
					closeSettings();
				}
			};

			const triggerExport = async (format: "md" | "json") => {
				const durId = getActiveDurableId();
				if (!durId) return;
				const url = "/api/durable/conversations/" + encodeURIComponent(durId) + "/export?format=" + format;
				try {
					const resp = await fetch(url);
					if (!resp.ok) throw new Error("Export failed (" + resp.status + ")");
					const blob = await resp.blob();
					const dlUrl = URL.createObjectURL(blob);
					const a = document.createElement("a");
					a.href = dlUrl;
					a.download = "conversation-" + durId.slice(0, 8) + "." + format;
					document.body.appendChild(a);
					a.click();
					a.remove();
					window.setTimeout(() => URL.revokeObjectURL(dlUrl), 1000);
				} catch (err) {
					settingsMsg.textContent = String(err);
					settingsMsg.style.display = "block";
				}
			};

			exportMdBtn.onclick = () => {
				void triggerExport("md");
			};
			exportJsonBtn.onclick = () => {
				void triggerExport("json");
			};

			deleteBtn.onclick = async () => {
				const durId = getActiveDurableId();
				if (!durId) return;
				if (!deleteConfirmArmed) {
					deleteConfirmArmed = true;
					deleteBtn.textContent = "Click again to confirm delete";
					return;
				}
				deleteBtn.disabled = true;
				deleteBtn.textContent = "Deleting...";
				try {
					const resp = await fetch("/api/durable/conversations/" + encodeURIComponent(durId), {
						method: "DELETE",
					});
					if (!resp.ok) throw new Error("Delete failed (" + resp.status + ")");
					closeSettings();
					if (sh && typeof sh.getState === "function" && typeof sh.setState === "function") {
						const st = sh.getState() || {};
						const list = Array.isArray(st.durableConversations)
							? st.durableConversations.filter((c: any) => c && c.id !== durId)
							: [];
						sh.setState({
							activeDurableId: null,
							activeSessionId: null,
							activeSessionPath: null,
							activeSessionTitle: null,
							messages: [],
							durableConversations: list,
						});
					}
					window.dispatchEvent(new CustomEvent("piggy:session-clear"));
					window.dispatchEvent(new CustomEvent("piggy:durable-updated", { detail: { id: durId, deleted: true } }));
				} catch (err) {
					settingsMsg.textContent = String(err);
					settingsMsg.style.display = "block";
				} finally {
					deleteBtn.disabled = false;
					deleteConfirmArmed = false;
					deleteBtn.textContent = "Delete / Archive conversation";
				}
			};

			const onDocClick = () => {
				if (settingsOpen) closeSettings();
			};

			const toggleSearchBar = (force?: boolean) => {
				searchBarOpen = typeof force === "boolean" ? force : !searchBarOpen;
				searchBar.style.display = searchBarOpen ? "flex" : "none";
				shSearchToggleBtn.style.background = searchBarOpen ? "var(--accent-soft)" : "transparent";
				shSearchToggleBtn.style.color = searchBarOpen ? "var(--accent)" : "var(--text-muted)";
				shSearchToggleBtn.style.borderColor = searchBarOpen ? "var(--accent)" : "var(--border)";
				if (searchBarOpen) {
					searchInput.focus();
					searchInput.select();
				} else if (transcriptSearchQuery) {
					transcriptSearchQuery = "";
					searchInput.value = "";
					searchCount.textContent = "";
					renderedCount = 0;
					renderTurns();
				}
			};

			shSearchToggleBtn.onclick = () => toggleSearchBar();
			searchCloseBtn.onclick = () => toggleSearchBar(false);
			searchInput.oninput = () => {
				transcriptSearchQuery = searchInput.value.trim();
				renderedCount = 0;
				renderTurns();
			};
			searchInput.onkeydown = (ev: KeyboardEvent) => {
				if (ev.key === "Escape") {
					ev.preventDefault();
					toggleSearchBar(false);
				}
			};

			const formatShortTime = (raw?: string): string => {
				if (!raw) return "";
				try {
					const d = new Date(raw);
					if (isNaN(d.getTime())) return "";
					return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
				} catch {
					return "";
				}
			};

			const syncHeader = () => {
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				const isStreaming = Boolean(transcriptState.streaming || (st && st.streaming));
				statusDot.style.animation = isStreaming ? "pg-pulse 1.1s ease-in-out infinite" : "none";
				statusDot.title = isStreaming ? "Streaming response" : "Ready";

				const hasActive = Boolean(st?.activeDurableId || st?.activeSessionId || transcriptState.turns.length > 0);
				sessionHeader.style.display = hasActive ? "flex" : "none";
				if (!hasActive) {
					closeSettings();
					searchBar.style.display = "none";
					return;
				}
				searchBar.style.display = searchBarOpen ? "flex" : "none";

				if (st?.activeDurableId) {
					const conv = Array.isArray(st.durableConversations)
						? st.durableConversations.find((c: any) => c.id === st.activeDurableId)
						: null;
					shTitle.textContent = (st.activeSessionTitle && String(st.activeSessionTitle)) ||
						("Durable " + String(st.activeDurableId).slice(0, 8));
					shPill.textContent = conv?.parentId ? "Durable · ↳ fork" : "Durable";
					shPill.style.display = "inline-flex";
					shSettingsBtn.style.display = "inline-flex";
					if (conv?.parentId) {
						activeParentId = String(conv.parentId);
						shParentBtn.title = "Jump to parent conversation (" + activeParentId + ")";
						shParentBtn.style.display = "inline-flex";
					} else {
						activeParentId = "";
						shParentBtn.style.display = "none";
					}
				} else if (st?.activeSessionId) {
					shTitle.textContent = (st.activeSessionTitle && String(st.activeSessionTitle)) || String(st.activeSessionId);
					shPill.style.display = "none";
					shSettingsBtn.style.display = "none";
					closeSettings();
					activeParentId = "";
					shParentBtn.style.display = "none";
				} else {
					shTitle.textContent = "New session";
					shPill.style.display = "none";
					shSettingsBtn.style.display = "none";
					closeSettings();
					activeParentId = "";
					shParentBtn.style.display = "none";
				}
			};

			let visibleLimit = 60;
			let renderedCount = 0;
			let renderedLastId = "";
			let renderedLastWrap: HTMLElement | null = null;
			let renderedCol: HTMLElement | null = null;

			const isNearBottom = (): boolean => {
				return timeline.scrollHeight - timeline.scrollTop - timeline.clientHeight < 80;
			};

			const syncJumpLatest = () => {
				if (transcriptState.turns.length === 0) {
					jumpLatestBtn.style.display = "none";
					return;
				}
				const distanceFromBottom = timeline.scrollHeight - timeline.scrollTop - timeline.clientHeight;
				jumpLatestBtn.style.display = distanceFromBottom > 160 ? "inline-flex" : "none";
			};

			const fillAssistantBody = (wrap: HTMLElement, turn: TurnItem, shNow: any, isLastTurn: boolean) => {
				// Remove all children after the header (index 0)
				while (wrap.children.length > 1) {
					wrap.lastElementChild?.remove();
				}
				if (turn.thinking) {
					const details = document.createElement("details");
					details.style.cssText =
						"align-self:flex-start;max-width:100%;padding:5px 10px;border:1px solid var(--border);" +
						"border-radius:9px;background:var(--bg-elev);font-size:12px;color:var(--text-muted);";
					const summary = document.createElement("summary");
					summary.textContent = "Thinking";
					summary.style.cssText = "cursor:pointer;font-weight:600;user-select:none;";
					const pre = document.createElement("pre");
					pre.textContent = turn.thinking;
					pre.style.cssText =
						"white-space:pre-wrap;margin:8px 0 2px;font-family:var(--pg-font-mono, monospace);font-size:11.5px;color:var(--text-muted);";
					details.append(summary, pre);
					wrap.append(details);
				}

				if (turn.tools.length > 0) {
					const toolsRow = document.createElement("div");
					toolsRow.style.cssText = "display:flex;flex-direction:column;gap:6px;";
					for (const tc of turn.tools) {
						toolsRow.append(mountToolCard(tc, shNow));
					}
					wrap.append(toolsRow);
				}

				const prose = document.createElement("div");
				prose.className = "pg-prose";
				prose.style.cssText =
					"color:var(--text);font-size:14px;line-height:1.6;word-break:break-word;";
				prose.innerHTML = renderBasicMarkdown(turn.text || (transcriptState.streaming ? "..." : ""));
				wrap.append(prose);

				if (turn.error) {
					const errBox = document.createElement("div");
					errBox.textContent = turn.error;
					errBox.style.cssText =
						"padding:8px 12px;border-radius:8px;border:1px solid var(--err, #f4948c);" +
						"background:rgba(244,148,140,0.12);color:var(--err, #f4948c);font-size:12.5px;";
					wrap.append(errBox);
				}
				const isFinished = !transcriptState.streaming || !isLastTurn;
				if (isFinished && turn.text) {
					const footer = document.createElement("div");
					footer.style.cssText = "display:flex;align-items:center;gap:6px;margin-top:2px;";

					const copyBtn = document.createElement("button");
					copyBtn.type = "button";
					copyBtn.textContent = "Copy";
					copyBtn.title = "Copy markdown answer";
					copyBtn.style.cssText =
						"background:transparent;color:var(--text-muted);border:1px solid var(--border);" +
						"border-radius:6px;padding:2px 8px;font-size:11px;font-weight:600;cursor:pointer;";
					copyBtn.onclick = () => {
						copyTextToClipboard(turn.text, () => {
							copyBtn.textContent = "Copied";
							window.setTimeout(() => { copyBtn.textContent = "Copy"; }, 1400);
						});
					};
					const quoteBtn = document.createElement("button");
					quoteBtn.type = "button";
					quoteBtn.textContent = "Quote";
					quoteBtn.title = "Quote this answer in composer";
					quoteBtn.style.cssText =
						"background:transparent;color:var(--text-muted);border:1px solid var(--border);" +
						"border-radius:6px;padding:2px 8px;font-size:11px;font-weight:600;cursor:pointer;";
					quoteBtn.onclick = () => {
						const ta = document.querySelector<HTMLTextAreaElement>("textarea");
						if (!ta) return;
						const quoted = turn.text.trim().split("\n").map((l) => "> " + l).join("\n") + "\n\n";
						ta.value = ta.value ? (ta.value.replace(/\s+$/, "") + "\n\n" + quoted) : quoted;
						ta.dispatchEvent(new Event("input", { bubbles: true }));
						ta.focus();
						ta.selectionStart = ta.selectionEnd = ta.value.length;
					};

					footer.append(copyBtn, quoteBtn);
					wrap.append(footer);
				}
			};

			const buildTurnElement = (turn: TurnItem, shNow: any, activeDurId: string, isLastTurn: boolean): HTMLElement => {
				const isUser = turn.role === "user";
				const wrap = document.createElement("article");
				wrap.dataset.turnId = turn.id;
				wrap.style.cssText = isUser
					? "align-self:flex-end;max-width:78%;display:flex;flex-direction:column;align-items:flex-end;gap:5px;"
					: "align-self:flex-start;width:100%;max-width:780px;display:flex;flex-direction:column;gap:8px;";

				const head = document.createElement("div");
				head.style.cssText =
					"display:flex;align-items:center;gap:8px;font-size:11.5px;color:var(--text-dim);";

				const headLabel = document.createElement("span");
				headLabel.textContent = isUser ? "You" : ("Assistant · " + turn.harness);
				headLabel.style.fontWeight = "600";
				head.append(headLabel);

				const timeText = formatShortTime(turn.timestamp);
				if (timeText) {
					const timeSpan = document.createElement("span");
					timeSpan.textContent = timeText;
					timeSpan.style.fontSize = "11px";
					head.append(timeSpan);
				}

				if (activeDurId && turn.entryId) {
					const forkBtn = document.createElement("button");
					forkBtn.type = "button";
					forkBtn.textContent = "Fork";
					forkBtn.title = "Fork durable conversation from this turn";
					forkBtn.style.cssText =
						"background:transparent;color:var(--text-muted);border:1px solid var(--border);" +
						"border-radius:6px;padding:1px 7px;font-size:10.5px;font-weight:600;cursor:pointer;";
					forkBtn.onclick = async () => {
						forkBtn.disabled = true;
						forkBtn.textContent = "Forking...";
						try {
							await forkFromEntry(activeDurId, turn.entryId!);
						} catch {
							forkBtn.disabled = false;
							forkBtn.textContent = "Fork";
						}
					};
					head.append(forkBtn);
				}

				wrap.append(head);

				if (isUser) {
					const bubble = document.createElement("div");
					bubble.style.cssText =
						"padding:10px 14px;border-radius:14px 14px 4px 14px;" +
						"background:var(--bg-hover);border:1px solid var(--border);" +
						"color:var(--text);font-size:14px;line-height:1.55;word-break:break-word;";
					bubble.innerHTML = renderBasicMarkdown(turn.text);
					wrap.append(bubble);
				} else {
					fillAssistantBody(wrap, turn, shNow, isLastTurn);
				}
				return wrap;
			};

			const highlightMatchesInElement = (root: HTMLElement, needleLower: string): number => {
				if (!needleLower) return 0;
				const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
				const textNodes: Text[] = [];
				let node = walker.nextNode();
				while (node) {
					const parent = node.parentElement;
					if (parent && parent.tagName !== "BUTTON" && parent.tagName !== "MARK") {
						if ((node.nodeValue || "").toLowerCase().includes(needleLower)) {
							textNodes.push(node as Text);
						}
					}
					node = walker.nextNode();
				}
				let count = 0;
				const qLen = needleLower.length;
				for (const tn of textNodes) {
					const raw = tn.nodeValue || "";
					const lower = raw.toLowerCase();
					let pos = 0;
					let idx = lower.indexOf(needleLower, pos);
					if (idx === -1) continue;
					const frag = document.createDocumentFragment();
					while (idx !== -1) {
						if (idx > pos) {
							frag.append(document.createTextNode(raw.slice(pos, idx)));
						}
						const mark = document.createElement("mark");
						mark.textContent = raw.slice(idx, idx + qLen);
						mark.style.cssText =
							"background:var(--accent-soft);color:var(--accent);border-radius:3px;padding:0 2px;font-weight:600;";
						frag.append(mark);
						count++;
						pos = idx + qLen;
						idx = lower.indexOf(needleLower, pos);
					}
					if (pos < raw.length) {
						frag.append(document.createTextNode(raw.slice(pos)));
					}
					tn.parentNode?.replaceChild(frag, tn);
				}
				return count;
			};

			const turnMatchesQuery = (t: TurnItem, qLower: string): boolean => {
				if (!qLower) return true;
				if ((t.text || "").toLowerCase().includes(qLower)) return true;
				if ((t.thinking || "").toLowerCase().includes(qLower)) return true;
				if ((t.error || "").toLowerCase().includes(qLower)) return true;
				for (const tc of t.tools || []) {
					if (
						(tc.name || "").toLowerCase().includes(qLower) ||
						(tc.args || "").toLowerCase().includes(qLower) ||
						(tc.result || "").toLowerCase().includes(qLower)
					) {
						return true;
					}
				}
				return false;
			};

			const renderTurns = (preserveScroll?: boolean) => {
				syncHeader();
				const turns = transcriptState.turns;
				const shNow = getShell();
				const qLower = transcriptSearchQuery.toLowerCase();
				const stickToBottom = !preserveScroll && !qLower && (renderedCount === 0 || isNearBottom());

				// Fast incremental streaming patch: update only the last assistant turn in place
				if (
					!preserveScroll &&
					!qLower &&
					turns.length > 0 &&
					turns.length === renderedCount &&
					renderedLastWrap &&
					renderedCol &&
					renderedCol.isConnected &&
					turns[turns.length - 1].id === renderedLastId &&
					turns[turns.length - 1].role === "assistant"
				) {
					fillAssistantBody(renderedLastWrap, turns[turns.length - 1], shNow, true);
					if (stickToBottom) {
						timeline.scrollTop = timeline.scrollHeight;
					}
					syncJumpLatest();
					return;
				}
				const prevScrollHeight = preserveScroll ? timeline.scrollHeight : 0;
				const prevScrollTop = preserveScroll ? timeline.scrollTop : 0;

				timeline.innerHTML = "";
				renderedCol = null;
				renderedLastWrap = null;
				renderedCount = turns.length;
				renderedLastId = turns.length > 0 ? turns[turns.length - 1].id : "";

				if (turns.length === 0) {
					// Upstream apps/p4 clean Start screen
					const empty = document.createElement("div");
					empty.style.cssText =
						"margin:auto;max-width:440px;width:100%;text-align:center;display:flex;flex-direction:column;align-items:center;gap:14px;padding:24px 12px;";

					const logo = document.createElement("img");
					logo.src = "/logo.png";
					logo.alt = "Piggy";
					logo.width = 40;
					logo.height = 40;
					logo.style.cssText = "image-rendering:pixelated;border-radius:9px;opacity:0.95;";

					const heading = document.createElement("h2");
					heading.textContent = "Pick a session or start a new one";
					heading.style.cssText = "margin:0;font-size:16px;font-weight:600;color:var(--text);letter-spacing:-0.01em;";

					const sub = document.createElement("p");
					sub.textContent = "Select a conversation from the left rail, or type below to start coding.";
					sub.style.cssText = "margin:0;font-size:13px;color:var(--text-muted);line-height:1.5;";

					const actions = document.createElement("div");
					actions.style.cssText = "display:flex;align-items:center;gap:8px;margin-top:4px;flex-wrap:wrap;justify-content:center;";

					const newSessionBtn = document.createElement("button");
					newSessionBtn.type = "button";
					newSessionBtn.textContent = "+ New Session";
					newSessionBtn.style.cssText =
						"background:var(--accent);color:var(--on-accent);border:0;border-radius:8px;" +
						"padding:7px 14px;font-size:12.5px;font-weight:600;cursor:pointer;";
					newSessionBtn.onclick = () => {
						const ta = document.querySelector<HTMLTextAreaElement>("textarea");
						if (ta) ta.focus();
					};

					const newDurableBtn = document.createElement("button");
					newDurableBtn.type = "button";
					newDurableBtn.textContent = "+ Durable";
					newDurableBtn.style.cssText =
						"background:var(--bg-elev);color:var(--accent);border:1px solid var(--accent);" +
						"border-radius:8px;padding:7px 14px;font-size:12.5px;font-weight:600;cursor:pointer;";
					newDurableBtn.onclick = () => {
						if (sh && typeof sh.createDurableConversation === "function") {
							void sh.createDurableConversation();
						}
					};

					actions.append(newSessionBtn, newDurableBtn);
					empty.append(logo, heading, sub, actions);
					timeline.append(empty);
					syncJumpLatest();
					return;
				}

				const col = document.createElement("div");
				col.style.cssText = "max-width:780px;width:100%;margin:0 auto;display:flex;flex-direction:column;gap:20px;";
				renderedCol = col;

				const activeDurId = (shNow && typeof shNow.getState === "function" && shNow.getState().activeDurableId) || "";
				if (qLower) {
					let totalMatches = 0;
					let matchedTurns = 0;
					for (let idx = 0; idx < turns.length; idx++) {
						const turn = turns[idx];
						if (!turnMatchesQuery(turn, qLower)) continue;
						matchedTurns++;
						const isLastTurn = idx === turns.length - 1;
						const wrap = buildTurnElement(turn, shNow, activeDurId, isLastTurn);
						totalMatches += highlightMatchesInElement(wrap, qLower);
						col.append(wrap);
					}
					if (matchedTurns === 0) {
						const noMatch = document.createElement("div");
						noMatch.textContent = 'No turns match "' + transcriptSearchQuery + '".';
						noMatch.style.cssText = "padding:24px 12px;text-align:center;font-size:13px;color:var(--text-muted);";
						col.append(noMatch);
					}
					const displayCount = totalMatches > 0 ? totalMatches : matchedTurns;
					searchCount.textContent = displayCount + (displayCount === 1 ? " match" : " matches");
					timeline.append(col);
				} else {
					searchCount.textContent = "";
					const hiddenCount = Math.max(0, turns.length - visibleLimit);
					if (hiddenCount > 0) {
						const showEarlierBtn = document.createElement("button");
						showEarlierBtn.type = "button";
						showEarlierBtn.textContent = "Show earlier turns (" + hiddenCount + " hidden)";
						showEarlierBtn.style.cssText =
							"align-self:center;background:var(--bg-elev);color:var(--text-muted);" +
							"border:1px solid var(--border);border-radius:999px;padding:5px 14px;" +
							"font-size:12px;font-weight:600;cursor:pointer;";
						showEarlierBtn.onclick = () => {
							visibleLimit += 60;
							renderTurns(true);
						};
						col.append(showEarlierBtn);
					}

					const startIdx = Math.max(0, turns.length - visibleLimit);
					for (let idx = startIdx; idx < turns.length; idx++) {
						const turn = turns[idx];
						const isLastTurn = idx === turns.length - 1;
						const wrap = buildTurnElement(turn, shNow, activeDurId, isLastTurn);
						if (isLastTurn) {
							renderedLastWrap = wrap;
						}
						col.append(wrap);
					}
					timeline.append(col);
				}

				if (preserveScroll) {
					const delta = timeline.scrollHeight - prevScrollHeight;
					timeline.scrollTop = prevScrollTop + Math.max(0, delta);
				} else if (stickToBottom) {
					timeline.scrollTop = timeline.scrollHeight;
				}
				syncJumpLatest();
			};

			const mapMessagesToTurns = (msgs: any[], harness: string): TurnItem[] => {
				return msgs
					.filter((m: any) => m && (m.role === "user" || m.role === "assistant"))
					.map((m: any, idx: number) => ({
						id: String(m.id || ("hist-" + idx)),
						entryId: m.entryId ? String(m.entryId) : undefined,
						role: m.role === "user" ? "user" : "assistant",
						harness: String(m.harness || harness || "pig"),
						text: String(m.text ?? m.content ?? ""),
						thinking: m.thinking ? String(m.thinking) : "",
						timestamp: m.timestamp ? String(m.timestamp) : "",
						tools: Array.isArray(m.tools || m.toolCalls)
							? (m.tools || m.toolCalls).map((t: any, ti: number) => ({
								id: String(t.id || ("tool-" + idx + "-" + ti)),
								name: String(t.name || "tool"),
								args: String(t.args ?? t.input ?? ""),
								result: String(t.result ?? t.output ?? ""),
								status: t.status === "error" || t.status === "err"
									? "err"
									: (t.status === "pending" || t.status === "running" ? "running" : "ok"),
							}))
							: [],
						error: "",
					}));
			};

			if (sh && typeof sh.getState === "function") {
				const st = sh.getState();
				if (transcriptState.turns.length === 0 && Array.isArray(st.messages) && st.messages.length > 0) {
					transcriptState.turns = mapMessagesToTurns(st.messages, st.activeHarness || "pig");
				}
			}

			const onSendPrompt = (ev: Event) => {
				const detail = (ev as CustomEvent).detail;
				if (detail && detail.prompt) {
					void sendPromptSSE(String(detail.prompt));
				}
			};
			const onClear = () => {
				visibleLimit = 60;
				renderedCount = 0;
				transcriptState.turns = [];
				notifyTranscript();
			};
			const onSessionLoaded = (ev: Event) => {
				const detail = (ev as CustomEvent).detail || {};
				const msgs = Array.isArray(detail.messages) ? detail.messages : [];
				const h = (detail.session && detail.session.harness) ? String(detail.session.harness) : "pig";
				visibleLimit = 60;
				renderedCount = 0;
				transcriptState.turns = mapMessagesToTurns(msgs, h);
				notifyTranscript();
			};

			const onTimelineClick = (ev: MouseEvent) => {
				const target = ev.target as HTMLElement | null;
				const copyBtn = target && typeof target.closest === "function"
					? target.closest<HTMLButtonElement>("button.pg-code-copy")
					: null;
				if (!copyBtn) return;
				ev.preventDefault();
				ev.stopPropagation();
				const pre = copyBtn.closest("pre.pg-code");
				const codeEl = pre ? pre.querySelector("code") : null;
				const codeText = codeEl ? (codeEl.textContent || "") : "";
				copyTextToClipboard(codeText, () => {
					copyBtn.textContent = "Copied";
					window.setTimeout(() => { copyBtn.textContent = "Copy"; }, 1400);
				});
			};

			const unsubShell = sh && typeof sh.subscribe === "function" ? sh.subscribe(() => syncHeader()) : undefined;
			transcriptState.listeners.add(renderTurns);
			timeline.addEventListener("scroll", syncJumpLatest, { passive: true });
			timeline.addEventListener("click", onTimelineClick);
			document.addEventListener("click", onDocClick);
			window.addEventListener("piggy:send-prompt", onSendPrompt);
			window.addEventListener("piggy:session-clear", onClear);
			window.addEventListener("piggy:session-loaded", onSessionLoaded);
			renderTurns();

			return () => {
				if (typeof unsubShell === "function") unsubShell();
				transcriptState.listeners.delete(renderTurns);
				timeline.removeEventListener("scroll", syncJumpLatest);
				timeline.removeEventListener("click", onTimelineClick);
				document.removeEventListener("click", onDocClick);
				window.removeEventListener("piggy:send-prompt", onSendPrompt);
				window.removeEventListener("piggy:session-clear", onClear);
				window.removeEventListener("piggy:session-loaded", onSessionLoaded);
				el.innerHTML = "";
			};
		},
	});

	const disposeComposer = registerView({
		id: "piggy.transcript.composer",
		slot: "composer",
		title: "Composer",
		order: 10,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText = "background:var(--bg);padding:8px 20px 14px;";

			const inner = document.createElement("div");
			inner.style.cssText = "max-width:780px;margin:0 auto;display:flex;flex-direction:column;gap:8px;";

			// Floating rounded SessionComposer box + autocomplete wrapper
			const boxWrap = document.createElement("div");
			boxWrap.style.cssText = "position:relative;";

			const acPopup = document.createElement("div");
			acPopup.className = "pg-composer-ac";
			acPopup.style.cssText =
				"display:none;position:absolute;left:0;right:0;bottom:calc(100% + 6px);z-index:60;" +
				"background:var(--bg-elev);border:1px solid var(--border-strong, var(--border));" +
				"border-radius:12px;box-shadow:0 10px 28px rgba(0,0,0,0.32);max-height:240px;" +
				"overflow-y:auto;padding:4px;";

			const box = document.createElement("div");
			box.style.cssText =
				"display:flex;align-items:center;gap:8px;" +
				"background:var(--bg-elev);border:1px solid var(--border);border-radius:14px;padding:10px 12px;";
			const textarea = document.createElement("textarea");
			textarea.rows = 1;
			textarea.placeholder = "Ask Piggy anything... (Enter to send, Shift+Enter for newline)";
			textarea.style.cssText =
				"flex:1;border:0;background:transparent;color:var(--text);font-family:var(--pg-font-sans, sans-serif);" +
				"font-size:14px;line-height:24px;height:28px;padding:2px 4px;margin:0;box-sizing:border-box;max-height:180px;resize:none;outline:none;overflow-y:auto;";

			const getDraftKey = (st?: any): string => {
				const s = st || (sh && typeof sh.getState === "function" ? sh.getState() : null);
				return "piggy.draft:" + ((s && (s.activeDurableId || s.activeSessionId)) || "new");
			};
			let currentDraftKey = getDraftKey();
			let draftTimer: number | null = null;

			const resizeTextarea = () => {
				textarea.style.height = "28px";
				textarea.style.height = Math.min(180, Math.max(28, textarea.scrollHeight)) + "px";
			};

			const saveDraftNow = (key: string, val: string) => {
				try {
					if (val) {
						localStorage.setItem(key, val);
					} else {
						localStorage.removeItem(key);
					}
				} catch {}
			};

			const loadDraft = (key: string) => {
				currentDraftKey = key;
				let saved = "";
				try {
					saved = localStorage.getItem(key) || "";
				} catch {}
				textarea.value = saved;
				resizeTextarea();
			};

			loadDraft(currentDraftKey);
			// Prompt history recall (last 50 sent prompts in localStorage["piggy.promptHistory"])
			const PROMPT_HISTORY_KEY = "piggy.promptHistory";
			const PROMPT_HISTORY_MAX = 50;
			const loadPromptHistory = (): string[] => {
				try {
					const raw = localStorage.getItem(PROMPT_HISTORY_KEY);
					if (!raw) return [];
					const parsed = JSON.parse(raw);
					if (Array.isArray(parsed)) {
						return parsed.filter((x) => typeof x === "string" && x.trim().length > 0).slice(-PROMPT_HISTORY_MAX);
					}
				} catch {}
				return [];
			};
			const savePromptHistory = (list: string[]) => {
				try {
					localStorage.setItem(PROMPT_HISTORY_KEY, JSON.stringify(list.slice(-PROMPT_HISTORY_MAX)));
				} catch {}
			};
			let promptHistory: string[] = loadPromptHistory();
			let historyIdx = -1;
			let historyDraft = "";

			const recordPromptHistory = (text: string) => {
				const trimmed = text.trim();
				if (!trimmed) return;
				if (promptHistory.length === 0 || promptHistory[promptHistory.length - 1] !== trimmed) {
					promptHistory.push(trimmed);
					if (promptHistory.length > PROMPT_HISTORY_MAX) {
						promptHistory = promptHistory.slice(-PROMPT_HISTORY_MAX);
					}
					savePromptHistory(promptHistory);
				}
				historyIdx = -1;
				historyDraft = "";
			};

			// Slash-command & @file autocomplete popup state
			interface AcItem {
				kind: "slash" | "file";
				label: string;
				detail: string;
				instant?: boolean;
				run?: () => void;
				insertText?: string;
			}

			const executeSlashAction = (cmd: string) => {
				if (draftTimer !== null) {
					window.clearTimeout(draftTimer);
					draftTimer = null;
				}
				saveDraftNow(currentDraftKey, "");
				textarea.value = "";
				textarea.style.height = "28px";
				historyIdx = -1;
				historyDraft = "";
				closeAc();
				if (cmd === "/new") {
					if (sh && typeof sh.setState === "function") {
						sh.setState({
							activeDurableId: null,
							activeSessionId: null,
							activeSessionPath: null,
							activeSessionTitle: null,
							messages: [],
							activeRoute: "coding",
						});
					}
					window.dispatchEvent(new CustomEvent("piggy:session-clear"));
				} else if (cmd === "/durable") {
					if (sh && typeof sh.createDurableConversation === "function") {
						void sh.createDurableConversation();
					} else if (sh && typeof sh.setRoute === "function") {
						sh.setRoute("coding");
					}
				} else if (cmd === "/home") {
					if (sh && typeof sh.setRoute === "function") {
						sh.setRoute("home");
					} else if (sh && typeof sh.setState === "function") {
						sh.setState({ activeRoute: "home" });
					}
				} else if (cmd === "/admin") {
					window.dispatchEvent(new CustomEvent("piggy:open-admin", { detail: { tab: "plugins" } }));
				} else if (cmd === "/secrets") {
					window.dispatchEvent(new CustomEvent("piggy:open-admin", { detail: { tab: "secrets" } }));
				} else if (cmd === "/providers") {
					window.dispatchEvent(new CustomEvent("piggy:open-admin", { detail: { tab: "providers" } }));
				} else if (cmd === "/notes") {
					window.dispatchEvent(new CustomEvent("piggy:open-inspector", { detail: { viewId: "piggy.notes.scratchpad" } }));
				} else if (cmd === "/theme") {
					const cur = sh && typeof sh.getState === "function" ? sh.getState()?.theme : null;
					const isLight = cur === "light" || document.documentElement.getAttribute("data-theme") === "light";
					const nextTheme = isLight ? "dark" : "light";
					if (sh && typeof sh.setState === "function") {
						sh.setState({ theme: nextTheme });
					}
				} else if (cmd === "/inspector") {
					window.dispatchEvent(new CustomEvent("piggy:toggle-inspector"));
				} else if (cmd === "/apply") {
					if (sh && typeof sh.applyPlugins === "function") {
						void sh.applyPlugins();
					} else {
						void fetch("/api/plugins/apply", { method: "POST" });
					}
				}
			};

			const SLASH_COMMANDS: AcItem[] = [
				{ kind: "slash", label: "/new", detail: "Start a new session", instant: true, run: () => executeSlashAction("/new") },
				{ kind: "slash", label: "/durable", detail: "Create a new durable session", instant: true, run: () => executeSlashAction("/durable") },
				{ kind: "slash", label: "/fork", detail: "Fork the current durable session", instant: false, insertText: "/fork" },
				{ kind: "slash", label: "/clear", detail: "Clear conversation context", instant: false, insertText: "/clear" },
				{ kind: "slash", label: "/home", detail: "Navigate to Home", instant: true, run: () => executeSlashAction("/home") },
				{ kind: "slash", label: "/admin", detail: "Open Admin & Plugins", instant: true, run: () => executeSlashAction("/admin") },
				{ kind: "slash", label: "/secrets", detail: "Open Secrets manager", instant: true, run: () => executeSlashAction("/secrets") },
				{ kind: "slash", label: "/providers", detail: "Open Providers & Models", instant: true, run: () => executeSlashAction("/providers") },
				{ kind: "slash", label: "/notes", detail: "Open Workspace Notes scratchpad", instant: true, run: () => executeSlashAction("/notes") },
				{ kind: "slash", label: "/theme", detail: "Toggle dark / light theme", instant: true, run: () => executeSlashAction("/theme") },
				{ kind: "slash", label: "/inspector", detail: "Toggle right workspace inspector", instant: true, run: () => executeSlashAction("/inspector") },
				{ kind: "slash", label: "/apply", detail: "Hot-reload Chord plugins", instant: true, run: () => executeSlashAction("/apply") },
			];

			let acOpen = false;
			let acItems: AcItem[] = [];
			let acIndex = 0;
			let acAtStart = -1;
			let acAtEnd = -1;
			let cachedFilesCwd = "";
			let cachedFiles: string[] = [];
			let fetchingFiles = false;
			let composerDisposed = false;

			const closeAc = () => {
				acOpen = false;
				acItems = [];
				acIndex = 0;
				acAtStart = -1;
				acAtEnd = -1;
				acPopup.style.display = "none";
				acPopup.innerHTML = "";
			};

			const normalizeFilePaths = (rawList: any[]): string[] => {
				const out: string[] = [];
				for (const entry of rawList) {
					if (typeof entry === "string" && entry) {
						out.push(entry);
					} else if (entry && typeof entry.path === "string" && entry.path && !entry.isDir) {
						out.push(entry.path);
					}
				}
				return out;
			};

			const ensureWorkspaceFiles = (): string[] => {
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				const cwd = st && st.cwd ? String(st.cwd) : "";
				if (st && Array.isArray(st.workspaceFiles) && st.workspaceFiles.length > 0) {
					const normalized = normalizeFilePaths(st.workspaceFiles);
					if (normalized.length > 0) {
						cachedFilesCwd = cwd;
						cachedFiles = normalized;
						return cachedFiles;
					}
				}
				if (cachedFiles.length > 0 && cachedFilesCwd === cwd) {
					return cachedFiles;
				}
				if (!fetchingFiles) {
					fetchingFiles = true;
					const q = cwd ? "?cwd=" + encodeURIComponent(cwd) : "";
					const req = sh && typeof sh.apiFetch === "function"
						? sh.apiFetch("/api/workspace/files" + q)
						: fetch("/api/workspace/files" + q).then((r) => r.json());
					req.then((data: any) => {
						fetchingFiles = false;
						if (composerDisposed) return;
						const files = Array.isArray(data?.files) ? normalizeFilePaths(data.files) : [];
						cachedFilesCwd = cwd;
						cachedFiles = files;
						if (sh && typeof sh.setState === "function" && files.length > 0) {
							sh.setState({ workspaceFiles: files });
						}
						updateAc();
					}).catch(() => {
						fetchingFiles = false;
					});
				}
				return cachedFiles;
			};

			const acceptAcItem = (item: AcItem) => {
				if (!item) return;
				if (item.kind === "slash") {
					if (item.instant && typeof item.run === "function") {
						item.run();
						return;
					}
					const text = item.insertText || item.label;
					textarea.value = text;
					textarea.selectionStart = text.length;
					textarea.selectionEnd = text.length;
					resizeTextarea();
					saveDraftNow(currentDraftKey, textarea.value);
					closeAc();
					textarea.focus();
					return;
				}
				const before = textarea.value.slice(0, acAtStart >= 0 ? acAtStart : textarea.selectionStart);
				const after = textarea.value.slice(acAtEnd >= 0 ? acAtEnd : textarea.selectionStart);
				const insertion = "@" + item.label + " ";
				textarea.value = before + insertion + after;
				const nextPos = before.length + insertion.length;
				textarea.selectionStart = nextPos;
				textarea.selectionEnd = nextPos;
				resizeTextarea();
				saveDraftNow(currentDraftKey, textarea.value);
				closeAc();
				textarea.focus();
			};

			const renderAcPopup = () => {
				if (!acOpen || acItems.length === 0) {
					acPopup.style.display = "none";
					acPopup.innerHTML = "";
					return;
				}
				acPopup.innerHTML = "";
				acPopup.style.display = "block";
				const head = document.createElement("div");
				head.style.cssText =
					"display:flex;align-items:center;justify-content:space-between;padding:4px 8px 5px;" +
					"font-size:10.5px;color:var(--text-dim);border-bottom:1px solid var(--border);margin-bottom:3px;";
				const headLeft = document.createElement("span");
				headLeft.textContent = acItems[0].kind === "slash" ? "Slash commands" : "Workspace files";
				headLeft.style.fontWeight = "600";
				const headRight = document.createElement("span");
				headRight.textContent = "↑↓ · Tab/Enter · Esc";
				head.append(headLeft, headRight);
				acPopup.append(head);

				acItems.forEach((item, idx) => {
					const row = document.createElement("button");
					row.type = "button";
					const active = idx === acIndex;
					row.style.cssText =
						"width:100%;display:flex;align-items:center;justify-content:space-between;gap:10px;" +
						"text-align:left;border:0;border-radius:8px;padding:6px 8px;cursor:pointer;" +
						"background:" + (active ? "var(--accent-soft)" : "transparent") + ";" +
						"color:" + (active ? "var(--accent)" : "var(--text)") + ";";
					const leftSpan = document.createElement("span");
					leftSpan.textContent = item.kind === "file" ? ("@" + item.label) : item.label;
					leftSpan.style.cssText =
						"font-family:var(--mono, monospace);font-size:12px;font-weight:600;" +
						"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
					const rightSpan = document.createElement("span");
					rightSpan.textContent = item.detail;
					rightSpan.style.cssText =
						"font-size:11px;color:var(--text-muted);flex-shrink:0;white-space:nowrap;";
					row.append(leftSpan, rightSpan);
					row.onmouseenter = () => {
						if (acIndex !== idx) {
							acIndex = idx;
							renderAcPopup();
						}
					};
					row.onmousedown = (ev) => {
						ev.preventDefault();
						acceptAcItem(item);
					};
					acPopup.append(row);
					if (active) {
						try { row.scrollIntoView({ block: "nearest" }); } catch {}
					}
				});
			};

			const updateAc = () => {
				const val = textarea.value;
				const cursor = typeof textarea.selectionStart === "number" ? textarea.selectionStart : val.length;

				// 1. Slash command mode when input starts with "/" and has no whitespace yet
				if (val.startsWith("/") && !/\s/.test(val)) {
					const needle = val.toLowerCase();
					const matched = SLASH_COMMANDS.filter((c) => c.label.toLowerCase().startsWith(needle));
					if (matched.length > 0) {
						acOpen = true;
						acItems = matched;
						if (acIndex >= acItems.length) acIndex = 0;
						acAtStart = 0;
						acAtEnd = val.length;
						renderAcPopup();
						return;
					}
					closeAc();
					return;
				}

				// 2. @file mode anywhere in the prompt at cursor
				const before = val.slice(0, cursor);
				const atMatch = /(?:^|\s)@([^\s@]*)$/.exec(before);
				if (atMatch) {
					const prefix = (atMatch[1] || "").toLowerCase();
					const files = ensureWorkspaceFiles();
					const starts: string[] = [];
					const contains: string[] = [];
					for (const p of files) {
						const lower = p.toLowerCase();
						if (!prefix || lower.startsWith(prefix)) {
							starts.push(p);
						} else if (lower.includes(prefix)) {
							contains.push(p);
						}
					}
					const combined = starts.concat(contains).slice(0, 14);
					if (combined.length > 0) {
						acOpen = true;
						acItems = combined.map((p) => ({
							kind: "file",
							label: p,
							detail: "file",
						}));
						if (acIndex >= acItems.length) acIndex = 0;
						acAtStart = cursor - (atMatch[1] || "").length - 1;
						acAtEnd = cursor;
						renderAcPopup();
						return;
					}
				}

				closeAc();
			};

			const onWorkspaceChanged = () => {
				cachedFiles = [];
				cachedFilesCwd = "";
			};
			window.addEventListener("piggy:workspace-changed", onWorkspaceChanged);

			textarea.oninput = () => {
				historyIdx = -1;
				resizeTextarea();
				updateAc();
				if (draftTimer !== null) window.clearTimeout(draftTimer);
				const keySnap = currentDraftKey;
				const valSnap = textarea.value;
				draftTimer = window.setTimeout(() => {
					draftTimer = null;
					saveDraftNow(keySnap, valSnap);
				}, 180);
			};
			const sendBtn = document.createElement("button");
			sendBtn.type = "button";
			sendBtn.textContent = "Send";
			sendBtn.style.cssText =
				"background:var(--accent);color:var(--on-accent);border:0;border-radius:9px;" +
				"padding:6px 14px;font-size:12.5px;font-weight:600;cursor:pointer;flex-shrink:0;";

			const stopBtn = document.createElement("button");
			stopBtn.type = "button";
			stopBtn.textContent = "Stop";
			stopBtn.style.cssText =
				"display:none;background:var(--err, #f4948c);color:#ffffff;border:0;border-radius:9px;" +
				"padding:6px 12px;font-size:12.5px;font-weight:600;cursor:pointer;flex-shrink:0;";

			// Subtle footer row: Model + Backend pickers (upstream rule: composer is the one place for model/backend)
			const toolbar = document.createElement("div");
			toolbar.style.cssText =
				"display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;padding:0 4px;";

			const pickers = document.createElement("div");
			pickers.style.cssText = "display:flex;align-items:center;gap:12px;flex-wrap:wrap;min-width:0;";

			const modelWrap = document.createElement("div");
			modelWrap.style.cssText = "display:flex;align-items:center;gap:6px;min-width:0;";

			const modelLabel = document.createElement("span");
			modelLabel.textContent = "Model:";
			modelLabel.style.cssText = "font-size:11.5px;color:var(--text-muted);font-weight:600;flex-shrink:0;";

			const modelSelect = document.createElement("select");
			modelSelect.title = "Select model";
			modelSelect.style.cssText =
				"background:var(--bg-elev);color:var(--text);border:1px solid var(--border);" +
				"border-radius:7px;padding:3px 8px;font-size:12px;cursor:pointer;max-width:300px;outline:none;";

			const harnessWrap = document.createElement("div");
			harnessWrap.style.cssText = "display:flex;align-items:center;gap:6px;min-width:0;";

			const harnessLabel = document.createElement("span");
			harnessLabel.textContent = "Backend:";
			harnessLabel.style.cssText = "font-size:11.5px;color:var(--text-muted);font-weight:600;flex-shrink:0;";

			const harnessSelect = document.createElement("select");
			harnessSelect.title = "Select backend harness";
			harnessSelect.style.cssText =
				"background:var(--bg-elev);color:var(--text);border:1px solid var(--border);" +
				"border-radius:7px;padding:3px 8px;font-size:12px;cursor:pointer;max-width:200px;outline:none;";
			const thinkingWrap = document.createElement("div");
			thinkingWrap.style.cssText = "display:flex;align-items:center;gap:6px;min-width:0;";

			const thinkingLabel = document.createElement("span");
			thinkingLabel.textContent = "Thinking:";
			thinkingLabel.style.cssText = "font-size:11.5px;color:var(--text-muted);font-weight:600;flex-shrink:0;";

			const thinkingSelect = document.createElement("select");
			thinkingSelect.title = "Select thinking level";
			thinkingSelect.style.cssText =
				"background:var(--bg-elev);color:var(--text);border:1px solid var(--border);" +
				"border-radius:7px;padding:3px 8px;font-size:12px;cursor:pointer;max-width:130px;outline:none;";
			for (const lvl of [
				{ value: "", label: "Default" },
				{ value: "off", label: "off" },
				{ value: "minimal", label: "minimal" },
				{ value: "low", label: "low" },
				{ value: "medium", label: "medium" },
				{ value: "high", label: "high" },
				{ value: "xhigh", label: "xhigh" },
			]) {
				const opt = document.createElement("option");
				opt.value = lvl.value;
				opt.textContent = lvl.label;
				thinkingSelect.append(opt);
			}
			try {
				const savedThinking = localStorage.getItem("piggy.thinking") || "";
				if (Array.from(thinkingSelect.options).some((o) => o.value === savedThinking)) {
					thinkingSelect.value = savedThinking;
				}
			} catch {}
			thinkingSelect.onchange = () => {
				const val = thinkingSelect.value;
				try { localStorage.setItem("piggy.thinking", val); } catch {}
				if (sh && typeof sh.setState === "function") {
					sh.setState({ activeThinking: val } as any);
				}
			};

			const syncModels = (st: any) => {
				const list = Array.isArray(st?.models) ? st.models : [];
				const active = typeof st?.activeModel === "string" ? st.activeModel : "";
				modelSelect.innerHTML = "";
				const defOpt = document.createElement("option");
				defOpt.value = "";
				defOpt.textContent = "Default";
				modelSelect.append(defOpt);
				for (const m of list) {
					if (!m || !m.id) continue;
					const opt = document.createElement("option");
					opt.value = String(m.id);
					opt.textContent = String(m.id) + (m.context ? " (" + m.context + ")" : "");
					modelSelect.append(opt);
				}
				if (active && !Array.from(modelSelect.options).some((o) => o.value === active)) {
					const custom = document.createElement("option");
					custom.value = active;
					custom.textContent = active;
					modelSelect.append(custom);
				}
				modelSelect.value = active;
			};

			const syncHarnesses = (st: any) => {
				const list = Array.isArray(st?.harnesses) ? st.harnesses : [];
				const active = (st && st.activeHarness) ? String(st.activeHarness) : "pig";
				harnessSelect.innerHTML = "";
				let hasPig = false;
				for (const h of list) {
					if (!h || !h.id) continue;
					const opt = document.createElement("option");
					opt.value = String(h.id);
					opt.textContent = h.name ? (h.id + " (" + h.name + ")") : String(h.id);
					if (h.id === "pig") hasPig = true;
					harnessSelect.append(opt);
				}
				if (!hasPig) {
					const opt = document.createElement("option");
					opt.value = "pig";
					opt.textContent = "pig";
					harnessSelect.prepend(opt);
				}
				harnessSelect.value = Array.from(harnessSelect.options).some((o) => o.value === active)
					? active
					: "pig";
			};

			modelSelect.onchange = () => {
				const val = modelSelect.value;
				if (sh && typeof sh.setModel === "function") {
					sh.setModel(val);
				} else {
					try { localStorage.setItem("piggy.model", val); } catch {}
					if (sh && typeof sh.setState === "function") {
						sh.setState({ activeModel: val });
					}
				}
			};

			harnessSelect.onchange = () => {
				const val = harnessSelect.value || "pig";
				if (sh && typeof sh.setHarness === "function") {
					sh.setHarness(val);
				} else if (sh && typeof sh.setState === "function") {
					sh.setState({ activeHarness: val });
				}
				window.dispatchEvent(new CustomEvent("piggy:harness-change", { detail: { harness: val } }));
			};

			modelWrap.append(modelLabel, modelSelect);
			harnessWrap.append(harnessLabel, harnessSelect);
			thinkingWrap.append(thinkingLabel, thinkingSelect);
			pickers.append(modelWrap, harnessWrap, thinkingWrap);
			toolbar.append(pickers);

			const submit = () => {
				const val = textarea.value;
				if (!val.trim() || transcriptState.streaming) return;
				recordPromptHistory(val);
				closeAc();
				if (draftTimer !== null) {
					window.clearTimeout(draftTimer);
					draftTimer = null;
				}
				saveDraftNow(currentDraftKey, "");
				textarea.value = "";
				textarea.style.height = "28px";
				void sendPromptSSE(val);
			};

			sendBtn.onclick = submit;
			stopBtn.onclick = () => {
				void stopActiveRun();
			};
			textarea.onkeydown = (e: KeyboardEvent) => {
				if (e.isComposing) return;
				if (acOpen && acItems.length > 0) {
					if (e.key === "ArrowDown") {
						e.preventDefault();
						acIndex = (acIndex + 1) % acItems.length;
						renderAcPopup();
						return;
					}
					if (e.key === "ArrowUp") {
						e.preventDefault();
						acIndex = (acIndex - 1 + acItems.length) % acItems.length;
						renderAcPopup();
						return;
					}
					if (e.key === "Tab" || (e.key === "Enter" && !e.shiftKey)) {
						e.preventDefault();
						acceptAcItem(acItems[acIndex]);
						return;
					}
					if (e.key === "Escape") {
						e.preventDefault();
						closeAc();
						return;
					}
				}
				if (e.key === "ArrowUp" && !e.shiftKey && !e.altKey && !e.ctrlKey && !e.metaKey) {
					const pos = typeof textarea.selectionStart === "number" ? textarea.selectionStart : 0;
					const onFirstLine = textarea.value === "" || !textarea.value.slice(0, pos).includes("\n");
					const recalling = historyIdx !== -1 && textarea.value === promptHistory[historyIdx];
					if ((onFirstLine || recalling) && promptHistory.length > 0) {
						e.preventDefault();
						if (historyIdx === -1) {
							historyDraft = textarea.value;
							historyIdx = promptHistory.length - 1;
						} else if (historyIdx > 0) {
							historyIdx--;
						}
						textarea.value = promptHistory[historyIdx];
						resizeTextarea();
						const nextPos = textarea.value.includes("\n") ? 0 : textarea.value.length;
						textarea.selectionStart = nextPos;
						textarea.selectionEnd = nextPos;
						return;
					}
				}
				if (e.key === "ArrowDown" && !e.shiftKey && !e.altKey && !e.ctrlKey && !e.metaKey && historyIdx !== -1) {
					const endPos = typeof textarea.selectionEnd === "number" ? textarea.selectionEnd : textarea.value.length;
					const onLastLine = !textarea.value.slice(endPos).includes("\n");
					const recalling = textarea.value === promptHistory[historyIdx];
					if (onLastLine || recalling) {
						e.preventDefault();
						if (historyIdx < promptHistory.length - 1) {
							historyIdx++;
							textarea.value = promptHistory[historyIdx];
						} else {
							historyIdx = -1;
							textarea.value = historyDraft;
							historyDraft = "";
						}
						resizeTextarea();
						textarea.selectionStart = textarea.value.length;
						textarea.selectionEnd = textarea.value.length;
						return;
					}
				}
				if (e.key === "Enter" && !e.shiftKey) {
					e.preventDefault();
					submit();
				} else if (e.key === "Escape" && textarea.value === "" && transcriptState.streaming) {
					e.preventDefault();
					void stopActiveRun();
				}
			};

			const syncControls = () => {
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				const isStreaming = Boolean(transcriptState.streaming || (st && st.streaming));
				sendBtn.disabled = isStreaming;
				sendBtn.style.opacity = isStreaming ? "0.6" : "1";
				stopBtn.style.display = isStreaming ? "inline-block" : "none";
			};

			if (sh && typeof sh.getState === "function") {
				const st = sh.getState();
				syncModels(st);
				syncHarnesses(st);
			}
			const unsub = sh && typeof sh.subscribe === "function"
				? sh.subscribe((st: any) => {
					syncModels(st);
					syncHarnesses(st);
					syncControls();
					const nextKey = getDraftKey(st);
					if (nextKey !== currentDraftKey) {
						if (draftTimer !== null) {
							window.clearTimeout(draftTimer);
							draftTimer = null;
						}
						saveDraftNow(currentDraftKey, textarea.value);
						loadDraft(nextKey);
					}
				})
				: undefined;

			transcriptState.listeners.add(syncControls);
			syncControls();

			box.append(textarea, stopBtn, sendBtn);
			boxWrap.append(acPopup, box);
			inner.append(boxWrap, toolbar);
			wrap.append(inner);
			el.append(wrap);

			return () => {
				composerDisposed = true;
				closeAc();
				window.removeEventListener("piggy:workspace-changed", onWorkspaceChanged);
				if (draftTimer !== null) {
					window.clearTimeout(draftTimer);
					draftTimer = null;
				}
				saveDraftNow(currentDraftKey, textarea.value);
				if (typeof unsub === "function") unsub();
				transcriptState.listeners.delete(syncControls);
				el.innerHTML = "";
			};
		},
	});

	return () => {
		for (const d of cardDisposers) {
			try { d(); } catch {}
		}
		disposeTimeline();
		disposeComposer();
	};
});
`
