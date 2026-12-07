package runtime

import (
	"fmt"
	"os"
	"path/filepath"
)

var opsP4Plugins = []CoreP4PluginSpec{
	{
		ID:          "admin",
		PackageName: "@piggy/admin",
		Description: "Piggy super-admin runtime diagnostics, Chord/Durable status, and plugin roster health",
		ServerTS:    p4AdminServerTS,
		WebTS:       p4AdminWebTS,
	},
	{
		ID:          "backup",
		PackageName: "@piggy/backup",
		Description: "Piggy Durable SQLite backup status, client-side session snapshot export, and recovery guidance",
		ServerTS:    p4BackupServerTS,
		WebTS:       p4BackupWebTS,
	},
	{
		ID:          "control",
		PackageName: "@piggy/control",
		Description: "Piggy owner runtime controls for hot plugin apply, fleet/session refresh, and active turn stop",
		ServerTS:    p4ControlServerTS,
		WebTS:       p4ControlWebTS,
	},
}

// OpsP4Plugins returns the 3 operations apps/p4 plugin specifications in stable order.
func OpsP4Plugins() []CoreP4PluginSpec {
	out := make([]CoreP4PluginSpec, len(opsP4Plugins))
	copy(out, opsP4Plugins)
	return out
}

// OpsP4PluginNames returns the canonical package names of the 3 operations apps/p4 plugins in stable order.
func OpsP4PluginNames() []string {
	names := make([]string, len(opsP4Plugins))
	for i, spec := range opsP4Plugins {
		names[i] = spec.PackageName
	}
	return names
}

// SeedOpsP4Plugins writes the 3 operations apps/p4 Chord plugins under root/<id>/.
// Built-in plugin source files are updated in place via writeFileIfChanged while
// preserving any extra files in the directory. User plugins live in <dataDir>/plugins/.
func SeedOpsP4Plugins(root string) error {
	return seedOpsPluginSpecs(root, opsP4Plugins)
}

func seedOpsPluginSpecs(root string, specs []CoreP4PluginSpec) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create builtin plugins root %s: %w", root, err)
	}
	for _, spec := range specs {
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

// ---------------------------------------------------------------------------
// 1. @piggy/admin (upstream apps/p4/plugins/admin)
// ---------------------------------------------------------------------------

const p4AdminServerTS = `import { bool, constant, defineFacet, local, str } from "@piggy/app/v1";

export const AdminStatus = local("piggy.admin.status", {
	version: 1,
	params: {},
	members: {
		role: str(),
		selfHosting: bool(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(AdminStatus, () => ({
		role: constant("owner"),
		selfHosting: constant(true),
		status: constant("ready"),
	}));
});
`

const p4AdminWebTS = `import { createNotAvailable, defineFacet, registerView, getShell } from "@piggy/app/v1/web";

export default defineFacet(() => {
	return registerView({
		id: "piggy.admin.inspector",
		slot: "inspector",
		title: "Admin",
		order: 110,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText =
				"display:flex;flex-direction:column;gap:10px;padding:10px;font-size:12px;color:var(--text);";

			const header = document.createElement("div");
			header.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";

			const title = document.createElement("div");
			title.textContent = "Admin Diagnostics";
			title.style.cssText = "font-weight:700;font-size:13px;color:var(--text);";

			const refreshBtn = document.createElement("button");
			refreshBtn.type = "button";
			refreshBtn.textContent = "Refresh";
			refreshBtn.style.cssText =
				"padding:4px 9px;border-radius:7px;font-size:11.5px;font-weight:600;cursor:pointer;" +
				"border:1px solid var(--border);background:var(--bg-elev);color:var(--text);";

			header.append(title, refreshBtn);

			const content = document.createElement("div");
			content.style.cssText = "display:flex;flex-direction:column;gap:8px;";

			wrap.append(header, content);
			el.append(wrap);

			let disposed = false;

			const fetchJSON = async (path: string) => {
				if (sh && typeof sh.apiFetch === "function") return sh.apiFetch(path);
				const res = await fetch(path, { headers: { Accept: "application/json" } });
				if (!res.ok) throw new Error(path + " returned HTTP " + res.status);
				return res.json();
			};

			const makeBadge = (text: string, tone: "ok" | "warn" | "err" | "muted") => {
				const b = document.createElement("span");
				b.textContent = text;
				const color =
					tone === "ok"
						? "var(--ok)"
						: tone === "warn"
							? "var(--warn)"
							: tone === "err"
								? "var(--err)"
								: "var(--text-muted)";
				b.style.cssText =
					"font-size:10.5px;font-weight:700;padding:2px 7px;border-radius:999px;" +
					"border:1px solid var(--border);background:var(--bg);color:" + color + ";";
				return b;
			};

			const makeRow = (label: string, value: string, mono = false) => {
				const row = document.createElement("div");
				row.style.cssText = "display:flex;justify-content:space-between;gap:8px;align-items:flex-start;";
				const k = document.createElement("span");
				k.textContent = label;
				k.style.cssText = "color:var(--text-muted);flex-shrink:0;";
				const v = document.createElement("span");
				v.textContent = value;
				v.style.cssText =
					"color:var(--text);text-align:right;word-break:break-all;" +
					(mono ? "font-family:var(--mono,monospace);font-size:11px;" : "");
				row.append(k, v);
				return row;
			};

			const formatIdle = (ms: number) => {
				if (!Number.isFinite(ms) || ms <= 0) return "-";
				if (ms >= 60000) return Math.round(ms / 60000) + "m";
				if (ms >= 1000) return Math.round(ms / 1000) + "s";
				return ms + "ms";
			};

			const renderDiagnostics = async () => {
				refreshBtn.disabled = true;
				content.textContent = "Loading runtime diagnostics...";
				try {
					const [rt, health, workers, ctrl] = await Promise.all([
						fetchJSON("/api/runtime"),
						fetchJSON("/api/health"),
						fetchJSON("/api/workers").catch(() => null),
						fetchJSON("/api/control/plugins").catch(() => null),
					]);
					if (disposed) return;
					content.innerHTML = "";
					// Upstream apps/p4/plugins/admin/plugins-tab.tsx:34,52-66,95-128 & not-available.tsx:9.
					if (ctrl && ctrl.owner === false) {
						content.append(createNotAvailable());
						return;
					}
					if (ctrl && ctrl.marks && Array.isArray(ctrl.marks.base) && ctrl.marks.base.length > 0) {
						const restartCard = document.createElement("div");
						restartCard.dataset.adminRestart = "";
						restartCard.style.cssText =
							"display:flex;flex-direction:column;gap:4px;padding:10px;border-radius:9px;" +
							"background:var(--bg-panel);border:1px solid var(--warn);";
						const rHead = document.createElement("div");
						rHead.textContent = "Restart needed";
						rHead.style.cssText = "font-weight:700;color:var(--warn);";
						const rDesc = document.createElement("div");
						rDesc.textContent = "These base files changed and need a server restart:";
						rDesc.style.cssText = "font-size:11.5px;color:var(--text-muted);";
						restartCard.append(rHead, rDesc);
						for (const file of ctrl.marks.base) {
							const fEl = document.createElement("code");
							fEl.textContent = String(file);
							fEl.style.cssText = "font-size:11px;font-family:var(--mono,monospace);color:var(--text);";
							restartCard.append(fEl);
						}
						content.append(restartCard);
					}

					const statusCard = document.createElement("div");
					statusCard.style.cssText =
						"display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:9px;" +
						"background:var(--bg-panel);border:1px solid var(--border);";

					const badges = document.createElement("div");
					badges.style.cssText = "display:flex;flex-wrap:wrap;gap:6px;margin-bottom:2px;";
					badges.append(
						makeBadge(health?.ok ? "Health OK" : "Health Degraded", health?.ok ? "ok" : "err"),
						makeBadge(rt?.chordActive ? "Chord Live" : "Chord Offline", rt?.chordActive ? "ok" : "warn"),
						makeBadge(rt?.durableActive ? "Durable Live" : "Durable Offline", rt?.durableActive ? "ok" : "warn"),
					);

					statusCard.append(
						badges,
						makeRow("Instance", String(rt?.name || health?.instance || "default")),
						makeRow("Version / PID", String(health?.version || "dev") + " · pid " + String(rt?.pid ?? "-")),
						makeRow("Data Dir", String(rt?.dataDir || "-"), true),
						makeRow("Plugins Dir", String(rt?.pluginsDir || "-"), true),
						makeRow("Chord URL", String(rt?.chordUrl || "inactive"), true),
						makeRow("Durable Sessions", String(rt?.durableSessions ?? 0)),
						makeRow("Active Runs", String(health?.activeRuns ?? 0)),
						makeRow("Applies", String(rt?.applyCount ?? 0)),
					);

					if (rt?.chordError) {
						const errEl = document.createElement("div");
						errEl.textContent = "Chord error: " + String(rt.chordError);
						errEl.style.cssText = "color:var(--err);font-size:11px;word-break:break-word;";
						statusCard.append(errEl);
					}
					if (rt?.durableError) {
						const errEl = document.createElement("div");
						errEl.textContent = "Durable error: " + String(rt.durableError);
						errEl.style.cssText = "color:var(--err);font-size:11px;word-break:break-word;";
						statusCard.append(errEl);
					}
					content.append(statusCard);

					// Chord Workers & Rollout Status card
					const workersCard = document.createElement("div");
					workersCard.style.cssText =
						"display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:9px;" +
						"background:var(--bg-panel);border:1px solid var(--border);";

					const workersHead = document.createElement("div");
					workersHead.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:6px;";
					const workersTitle = document.createElement("span");
					workersTitle.textContent = "Chord Workers & Rollout";
					workersTitle.style.cssText = "font-weight:600;color:var(--text);";
					const workersEnabled = Boolean(workers?.enabled);
					const workerKinds = Array.isArray(workers?.kinds) && workers.kinds.length > 0 ? workers.kinds : ["session"];
					workersHead.append(
						workersTitle,
						makeBadge(workersEnabled ? "Workers Active" : "Workers Idle", workersEnabled ? "ok" : "muted"),
					);

					const rolloutRow = document.createElement("div");
					rolloutRow.style.cssText =
						"display:flex;align-items:center;gap:6px;flex-wrap:wrap;padding:6px 8px;border-radius:7px;" +
						"background:var(--bg-elev);border:1px solid var(--border);font-size:11px;";
					const serverTone = rt?.chordActive ? "ok" : "warn";
					const sessionTone = workersEnabled ? "ok" : "muted";
					const webTone = health?.ok ? "ok" : "warn";
					const arrow = () => {
						const a = document.createElement("span");
						a.textContent = "→";
						a.style.color = "var(--text-muted)";
						return a;
					};
					rolloutRow.append(
						makeBadge("server", serverTone),
						arrow(),
						makeBadge("session", sessionTone),
						arrow(),
						makeBadge("web", webTone),
					);

					workersCard.append(
						workersHead,
						rolloutRow,
						makeRow("Worker Kinds", workerKinds.join(", "), true),
						makeRow("Active Workers", String(workers?.activeWorkers ?? 0)),
						makeRow("Idle Timeout", formatIdle(Number(workers?.idleMs ?? 0))),
					);
					content.append(workersCard);

					const plugins = Array.isArray(rt?.plugins) ? rt.plugins : [];
					const getPluginStatus = (p: any): "clean" | "dirty" | "failed" => {
						const raw = String(p?.status || "").toLowerCase();
						if (p?.error || raw === "error" || raw === "failed") return "failed";
						if (p?.dirty || raw === "dirty") return "dirty";
						return "clean";
					};
					const dirtyCount = plugins.filter((p: any) => getPluginStatus(p) === "dirty").length;
					const errCount = plugins.filter((p: any) => getPluginStatus(p) === "failed").length;

					const rosterCard = document.createElement("div");
					rosterCard.style.cssText =
						"display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:9px;" +
						"background:var(--bg-panel);border:1px solid var(--border);";

					const rosterHead = document.createElement("div");
					rosterHead.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:6px;";
					const rosterTitle = document.createElement("span");
					rosterTitle.textContent = "Plugin Roster (" + plugins.length + ")";
					rosterTitle.style.cssText = "font-weight:600;color:var(--text);";
					const rosterBadge = makeBadge(
						errCount > 0 ? errCount + " failed" : dirtyCount > 0 ? dirtyCount + " dirty" : "healthy",
						errCount > 0 ? "err" : dirtyCount > 0 ? "warn" : "ok",
					);
					rosterHead.append(rosterTitle, rosterBadge);
					rosterCard.append(rosterHead);

					const filterBar = document.createElement("div");
					filterBar.style.cssText = "display:flex;flex-wrap:wrap;gap:5px;";
					const pluginListEl = document.createElement("div");
					pluginListEl.style.cssText = "display:flex;flex-direction:column;gap:5px;";

					let statusFilter: "all" | "clean" | "dirty" | "failed" = "all";
					const expandedPlugins = new Set<string>();

					const renderPluginRoster = () => {
						filterBar.innerHTML = "";
						const filterOptions: ReadonlyArray<{ id: "all" | "clean" | "dirty" | "failed"; label: string }> = [
							{ id: "all", label: "All (" + plugins.length + ")" },
							{ id: "clean", label: "Clean (" + (plugins.length - dirtyCount - errCount) + ")" },
							{ id: "dirty", label: "Dirty (" + dirtyCount + ")" },
							{ id: "failed", label: "Failed (" + errCount + ")" },
						];
						for (const opt of filterOptions) {
							const btn = document.createElement("button");
							btn.type = "button";
							btn.textContent = opt.label;
							const selected = statusFilter === opt.id;
							btn.style.cssText =
								"padding:2px 8px;border-radius:999px;font-size:10.5px;font-weight:600;cursor:pointer;" +
								"border:1px solid " + (selected ? "var(--accent)" : "var(--border)") + ";" +
								"background:" + (selected ? "var(--bg-elev)" : "var(--bg)") + ";" +
								"color:" + (selected ? "var(--accent)" : "var(--text-muted)") + ";";
							btn.onclick = () => {
								statusFilter = opt.id;
								renderPluginRoster();
							};
							filterBar.append(btn);
						}

						pluginListEl.innerHTML = "";
						const visible = plugins.filter((p: any) =>
							statusFilter === "all" ? true : getPluginStatus(p) === statusFilter,
						);
						if (visible.length === 0) {
							const empty = document.createElement("div");
							empty.textContent =
								plugins.length === 0
									? "No plugins reported by runtime."
									: "No plugins match status \"" + statusFilter + "\".";
							empty.style.cssText = "color:var(--text-muted);font-size:11.5px;padding:4px 2px;";
							pluginListEl.append(empty);
							return;
						}

						for (const p of visible) {
							const key = String(p?.name || p?.id || p?.path || "plugin");
							const pStatus = getPluginStatus(p);
							const source = String(p?.source || "builtin") === "user" ? "user" : "builtin";
							const expanded = expandedPlugins.has(key);
							const tone = pStatus === "failed" ? "err" : pStatus === "dirty" ? "warn" : "ok";

							const item = document.createElement("div");
							item.style.cssText =
								"display:flex;flex-direction:column;gap:6px;padding:6px 8px;border-radius:7px;" +
								"background:var(--bg-elev);border:1px solid var(--border);cursor:pointer;";

							const row = document.createElement("div");
							row.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:6px;";

							const left = document.createElement("div");
							left.style.cssText = "display:flex;align-items:center;gap:5px;min-width:0;flex:1;";
							const caret = document.createElement("span");
							caret.textContent = expanded ? "▾" : "▸";
							caret.style.cssText = "font-size:10px;color:var(--text-muted);flex-shrink:0;";
							const name = document.createElement("div");
							name.textContent = key;
							name.style.cssText =
								"font-family:var(--mono,monospace);font-size:11px;color:var(--text);" +
								"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
							left.append(caret, name);

							const rightBadges = document.createElement("div");
							rightBadges.style.cssText = "display:flex;align-items:center;gap:4px;flex-shrink:0;";
							rightBadges.append(makeBadge(source, "muted"), makeBadge(pStatus, tone));

							row.append(left, rightBadges);
							item.append(row);

							if (expanded) {
								const drawer = document.createElement("div");
								drawer.style.cssText =
									"display:flex;flex-direction:column;gap:4px;padding:6px 8px;border-radius:6px;" +
									"background:var(--bg);border:1px solid var(--border);font-size:11px;";
								drawer.append(
									makeRow("Source", source, true),
									makeRow("Status", pStatus, true),
									makeRow("Path", String(p?.path || "-"), true),
								);
								const errMsg = p?.error
									? String(p.error)
									: pStatus === "failed" && rt?.lastApplyError
										? String(rt.lastApplyError)
										: "";
								if (errMsg) {
									const errLine = document.createElement("div");
									errLine.textContent = "Error: " + errMsg;
									errLine.style.cssText =
										"color:var(--err);font-family:var(--mono,monospace);font-size:10.5px;word-break:break-word;margin-top:2px;";
									drawer.append(errLine);
								}
								item.append(drawer);
							}

							item.onclick = () => {
								if (expandedPlugins.has(key)) {
									expandedPlugins.delete(key);
								} else {
									expandedPlugins.add(key);
								}
								renderPluginRoster();
							};

							pluginListEl.append(item);
						}
					};

					rosterCard.append(filterBar, pluginListEl);
					renderPluginRoster();
					content.append(rosterCard);
					// Upstream apps/p4/plugins/admin/plugins-tab.tsx:110-128: Failing now per running host & discovery problems.
					if (ctrl && Array.isArray(ctrl.failures)) {
						const activeFails = ctrl.failures.filter((hf: any) => Array.isArray(hf?.failed) && hf.failed.length > 0);
						if (activeFails.length > 0) {
							const failCard = document.createElement("div");
							failCard.dataset.adminFailing = "";
							failCard.style.cssText =
								"display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:9px;" +
								"background:var(--bg-panel);border:1px solid var(--err);";
							const fTitle = document.createElement("div");
							fTitle.textContent = "Failing now";
							fTitle.style.cssText = "font-weight:700;color:var(--err);";
							failCard.append(fTitle);
							for (const hf of activeFails) {
								for (const fp of hf.failed) {
									const line = document.createElement("div");
									line.textContent = String(fp.plugin || "") + ": " + (Array.isArray(fp.lines) ? fp.lines.join(" ") : "");
									line.style.cssText = "font-size:11px;font-family:var(--mono,monospace);color:var(--text);word-break:break-word;";
									failCard.append(line);
								}
							}
							content.append(failCard);
						}
					}
					if (ctrl && Array.isArray(ctrl.problems) && ctrl.problems.length > 0) {
						const probCard = document.createElement("div");
						probCard.dataset.adminProblems = "";
						probCard.style.cssText =
							"display:flex;flex-direction:column;gap:4px;padding:10px;border-radius:9px;" +
							"background:var(--bg-panel);border:1px solid var(--warn);";
						const pTitle = document.createElement("div");
						pTitle.textContent = "Discovery problems";
						pTitle.style.cssText = "font-weight:700;color:var(--warn);";
						probCard.append(pTitle);
						for (const prob of ctrl.problems) {
							const pLine = document.createElement("div");
							pLine.textContent = String(prob.root || "") + ": " + String(prob.error || "");
							pLine.style.cssText = "font-size:11px;font-family:var(--mono,monospace);color:var(--text);word-break:break-word;";
							probCard.append(pLine);
						}
						content.append(probCard);
					}
				} catch (err) {
					if (!disposed) {
						content.innerHTML = "";
						const errBox = document.createElement("div");
						errBox.textContent = "Failed to load diagnostics: " + String(err);
						errBox.style.cssText =
							"padding:8px 10px;border-radius:8px;background:var(--bg-elev);border:1px solid var(--border);color:var(--err);";
						content.append(errBox);
					}
				} finally {
					if (!disposed) refreshBtn.disabled = false;
				}
			};

			refreshBtn.onclick = () => {
				void renderDiagnostics();
			};
			void renderDiagnostics();

			return () => {
				disposed = true;
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 2. @piggy/backup (upstream apps/p4/plugins/backup)
// ---------------------------------------------------------------------------

const p4BackupServerTS = `import { bool, constant, defineFacet, local, str } from "@piggy/app/v1";

export const BackupStatus = local("piggy.backup.status", {
	version: 1,
	params: {},
	members: {
		format: str(),
		exportable: bool(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(BackupStatus, () => ({
		format: constant("durable-sqlite"),
		exportable: constant(true),
		status: constant("ready"),
	}));
});
`

const p4BackupWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

export default defineFacet(() => {
	return registerView({
		id: "piggy.backup.inspector",
		slot: "inspector",
		title: "Backup",
		order: 120,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText =
				"display:flex;flex-direction:column;gap:10px;padding:10px;font-size:12px;color:var(--text);";

			const title = document.createElement("div");
			title.textContent = "Backup & Restore";
			title.style.cssText = "font-weight:700;font-size:13px;color:var(--text);";

			const storeCard = document.createElement("div");
			storeCard.style.cssText =
				"display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:9px;" +
				"background:var(--bg-panel);border:1px solid var(--border);";

			const dbStatus = document.createElement("div");
			dbStatus.textContent = "Checking Durable SQLite storage...";
			dbStatus.style.color = "var(--text-muted)";

			const dbPathEl = document.createElement("div");
			dbPathEl.style.cssText =
				"font-family:var(--mono,monospace);font-size:11px;padding:6px 8px;border-radius:7px;" +
				"background:var(--bg);border:1px solid var(--border);color:var(--text);word-break:break-all;";
			dbPathEl.textContent = "-";

			storeCard.append(dbStatus, dbPathEl);

			// Full Chord + Durable Backup Export
			const exportCard = document.createElement("div");
			exportCard.style.cssText =
				"display:flex;flex-direction:column;gap:8px;padding:10px;border-radius:9px;" +
				"background:var(--bg-panel);border:1px solid var(--border);";

			const exportHead = document.createElement("div");
			exportHead.textContent = "Export Backup (Chord + Durable)";
			exportHead.style.cssText = "font-weight:600;color:var(--text);";

			const exportDesc = document.createElement("div");
			exportDesc.textContent =
				"Download a full JSON bundle containing Chord app state and Durable metadata as piggy-backup.json.";
			exportDesc.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.4;";

			const exportBtn = document.createElement("button");
			exportBtn.type = "button";
			exportBtn.textContent = "Export Backup JSON";
			exportBtn.style.cssText =
				"padding:7px 10px;border-radius:8px;border:0;cursor:pointer;font-size:12px;font-weight:600;" +
				"background:var(--accent);color:var(--on-accent);";

			const exportMsg = document.createElement("div");
			exportMsg.style.cssText = "font-size:11.5px;color:var(--text-muted);";

			exportCard.append(exportHead, exportDesc, exportBtn, exportMsg);

			// Import Backup Card
			const importCard = document.createElement("div");
			importCard.style.cssText =
				"display:flex;flex-direction:column;gap:8px;padding:10px;border-radius:9px;" +
				"background:var(--bg-panel);border:1px solid var(--border);";

			const importHead = document.createElement("div");
			importHead.textContent = "Import Backup";
			importHead.style.cssText = "font-weight:600;color:var(--text);";

			const importDesc = document.createElement("div");
			importDesc.textContent =
				"Restore a previously exported piggy-backup.json bundle into the active Chord runtime.";
			importDesc.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.4;";

			const fileInput = document.createElement("input");
			fileInput.type = "file";
			fileInput.accept = ".json";
			fileInput.style.cssText =
				"width:100%;box-sizing:border-box;padding:6px 8px;border-radius:7px;font-size:11.5px;" +
				"background:var(--bg);color:var(--text);border:1px solid var(--border);";

			const importBtn = document.createElement("button");
			importBtn.type = "button";
			importBtn.textContent = "Import Backup";
			importBtn.style.cssText =
				"padding:7px 10px;border-radius:8px;cursor:pointer;font-size:12px;font-weight:600;" +
				"background:var(--bg-elev);color:var(--text);border:1px solid var(--border);";

			const importMsg = document.createElement("div");
			importMsg.style.cssText = "font-size:11.5px;color:var(--text-muted);word-break:break-word;";
			importMsg.textContent = "Select a .json backup file to restore.";

			importCard.append(importHead, importDesc, fileInput, importBtn, importMsg);

			const guideCard = document.createElement("div");
			guideCard.style.cssText =
				"display:flex;flex-direction:column;gap:5px;padding:10px;border-radius:9px;" +
				"background:var(--bg-elev);border:1px solid var(--border);";

			const guideTitle = document.createElement("div");
			guideTitle.textContent = "Backup Guidance";
			guideTitle.style.cssText = "font-weight:600;color:var(--text);";

			const tips = [
				"Use sqlite3 <durablePath> \".backup backup.sqlite\" for a consistent hot SQLite backup.",
				"Preserve the plugins directory alongside the Durable SQLite file to restore custom Chord facets.",
				"JSON backups exported via /api/backup/export never include plaintext vault secrets.",
			];
			guideCard.append(guideTitle);
			for (const tip of tips) {
				const li = document.createElement("div");
				li.textContent = "• " + tip;
				li.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.45;";
				guideCard.append(li);
			}

			wrap.append(title, storeCard, exportCard, importCard, guideCard);
			el.append(wrap);

			let disposed = false;

			const fetchRuntime = async () => {
				try {
					const rt = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/runtime")
						: await fetch("/api/runtime").then((r) => r.json());
					if (disposed) return;
					const active = Boolean(rt?.durableActive);
					const count = Number(rt?.durableSessions ?? 0);
					dbStatus.textContent =
						(active ? "Durable SQLite active" : "Durable SQLite offline") +
						" · " + count + " session" + (count === 1 ? "" : "s");
					dbStatus.style.color = active ? "var(--ok)" : "var(--warn)";
					dbPathEl.textContent = String(rt?.durablePath || rt?.dataDir || "not configured");
				} catch (err) {
					if (!disposed) {
						dbStatus.textContent = "Unable to read runtime backup status: " + String(err);
						dbStatus.style.color = "var(--err)";
					}
				}
			};

			exportBtn.onclick = async () => {
				exportBtn.disabled = true;
				exportMsg.textContent = "Exporting backup from /api/backup/export...";
				exportMsg.style.color = "var(--warn)";
				try {
					const exported = await (sh && typeof sh.apiFetch === "function"
						? sh.apiFetch("/api/backup/export")
						: fetch("/api/backup/export", { headers: { Accept: "application/json" } }).then((r) => { if (!r.ok) throw new Error("HTTP " + r.status); return r.json(); }));
					const text = typeof exported === "string" ? exported : JSON.stringify(exported, null, 2);
					if (disposed) return;
					const blob = new Blob([text], { type: "application/json" });
					const url = URL.createObjectURL(blob);
					const link = document.createElement("a");
					link.href = url;
					link.download = "piggy-backup.json";
					document.body.append(link);
					link.click();
					link.remove();
					URL.revokeObjectURL(url);
					exportMsg.textContent = "Downloaded piggy-backup.json (" + blob.size + " bytes).";
					exportMsg.style.color = "var(--ok)";
				} catch (err) {
					if (!disposed) {
						exportMsg.textContent = "Export failed: " + String(err);
						exportMsg.style.color = "var(--err)";
					}
				} finally {
					if (!disposed) exportBtn.disabled = false;
				}
			};

			importBtn.onclick = async () => {
				const file = fileInput.files && fileInput.files[0];
				if (!file) {
					importMsg.textContent = "Choose a .json backup file first.";
					importMsg.style.color = "var(--warn)";
					return;
				}
				importBtn.disabled = true;
				importMsg.textContent = "Importing " + file.name + "...";
				importMsg.style.color = "var(--warn)";
				try {
					const raw = await file.text();
					JSON.parse(raw);
					const data = await (sh && typeof sh.apiFetch === "function"
						? sh.apiFetch("/api/backup/import", { method: "POST", body: raw })
						: fetch("/api/backup/import", {
							method: "POST",
							headers: { "Content-Type": "application/json", Accept: "application/json" },
							body: raw,
						}).then(async (r) => {
							const d = await r.json().catch(() => null);
							if (!r.ok) throw new Error((d && d.error) || ("HTTP " + r.status));
							return d;
						}));
					if (disposed) return;
					const importedKeys = Array.isArray(data?.importedKeys)
						? data.importedKeys.length
						: Number(data?.importedKeys ?? 0);
					importMsg.textContent = "Import complete (" + importedKeys + " keys restored).";
					importMsg.style.color = "var(--ok)";
					fileInput.value = "";
					void fetchRuntime();
				} catch (err) {
					if (!disposed) {
						importMsg.textContent = "Import failed: " + String(err);
						importMsg.style.color = "var(--err)";
					}
				} finally {
					if (!disposed) importBtn.disabled = false;
				}
			};

			void fetchRuntime();

			return () => {
				disposed = true;
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 3. @piggy/control (upstream apps/p4/plugins/control)
// ---------------------------------------------------------------------------

const p4ControlServerTS = `import { bool, constant, defineFacet, local, str } from "@piggy/app/v1";

export const ControlStatus = local("piggy.control.status", {
	version: 1,
	params: {},
	members: {
		applyEnabled: bool(),
		stopEnabled: bool(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(ControlStatus, () => ({
		applyEnabled: constant(true),
		stopEnabled: constant(true),
		status: constant("ready"),
	}));
});
`

const p4ControlWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

export default defineFacet(() => {
	return registerView({
		id: "piggy.control.inspector",
		slot: "inspector",
		title: "Control",
		order: 130,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const fetchJSON = async (path: string) => {
				if (sh && typeof sh.apiFetch === "function") return sh.apiFetch(path);
				const res = await fetch(path, { headers: { Accept: "application/json" } });
				if (!res.ok) throw new Error(path + " returned HTTP " + res.status);
				return res.json();
			};

			const wrap = document.createElement("div");
			wrap.style.cssText =
				"display:flex;flex-direction:column;gap:10px;padding:10px;font-size:12px;color:var(--text);";

			const title = document.createElement("div");
			title.textContent = "Runtime Control";
			title.style.cssText = "font-weight:700;font-size:13px;color:var(--text);";

			const summary = document.createElement("div");
			summary.style.cssText =
				"padding:8px 10px;border-radius:8px;background:var(--bg-elev);border:1px solid var(--border);" +
				"font-size:11.5px;color:var(--text-muted);";

			const activeRunCard = document.createElement("div");
			activeRunCard.style.cssText =
				"display:none;align-items:center;justify-content:space-between;gap:8px;padding:8px 10px;" +
				"border-radius:8px;background:var(--bg-panel);border:1px solid var(--warn);";

			const activeRunInfo = document.createElement("div");
			activeRunInfo.style.cssText = "display:flex;flex-direction:column;gap:2px;min-width:0;flex:1;";
			const activeRunTitle = document.createElement("div");
			activeRunTitle.textContent = "Active Streaming Run";
			activeRunTitle.style.cssText = "font-size:11.5px;font-weight:700;color:var(--warn);";
			const activeRunIdEl = document.createElement("div");
			activeRunIdEl.style.cssText =
				"font-size:11px;font-family:var(--mono,monospace);color:var(--text);" +
				"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
			activeRunInfo.append(activeRunTitle, activeRunIdEl);

			const stopRunBtn = document.createElement("button");
			stopRunBtn.type = "button";
			stopRunBtn.textContent = "Stop Run";
			stopRunBtn.style.cssText =
				"padding:5px 10px;border-radius:7px;font-size:11.5px;font-weight:600;cursor:pointer;" +
				"background:var(--bg-elev);color:var(--err);border:1px solid var(--err);flex-shrink:0;";

			activeRunCard.append(activeRunInfo, stopRunBtn);
			const rolloutCard = document.createElement("div");
			rolloutCard.style.cssText =
				"display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:9px;" +
				"background:var(--bg-panel);border:1px solid var(--border);";

			const rolloutHead = document.createElement("div");
			rolloutHead.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:6px;";
			const rolloutTitle = document.createElement("span");
			rolloutTitle.textContent = "Rollout & Workers";
			rolloutTitle.style.cssText = "font-weight:600;color:var(--text);";
			const rolloutBadge = document.createElement("span");
			rolloutBadge.textContent = "checking...";
			rolloutBadge.style.cssText =
				"font-size:10.5px;font-weight:700;padding:2px 7px;border-radius:999px;" +
				"background:var(--bg);border:1px solid var(--border);color:var(--text-muted);";
			rolloutHead.append(rolloutTitle, rolloutBadge);

			const rolloutPipeline = document.createElement("div");
			rolloutPipeline.style.cssText =
				"font-size:11.5px;color:var(--text);padding:6px 8px;border-radius:7px;" +
				"background:var(--bg-elev);border:1px solid var(--border);font-family:var(--mono,monospace);";
			rolloutPipeline.textContent = "server → session → web";

			const workersDetail = document.createElement("div");
			workersDetail.style.cssText = "font-size:11px;color:var(--text-muted);";
			workersDetail.textContent = "Loading /api/workers...";

			rolloutCard.append(rolloutHead, rolloutPipeline, workersDetail);

			const actions = document.createElement("div");
			actions.style.cssText = "display:flex;flex-direction:column;gap:8px;";

			const makeButton = (label: string, accent: "primary" | "neutral" | "danger") => {
				const btn = document.createElement("button");
				btn.type = "button";
				btn.textContent = label;
				const bg = accent === "primary" ? "var(--accent)" : "var(--bg-elev)";
				const fg = accent === "primary" ? "var(--on-accent)" : accent === "danger" ? "var(--err)" : "var(--text)";
				const border = accent === "primary" ? "var(--accent)" : accent === "danger" ? "var(--err)" : "var(--border)";
				btn.style.cssText =
					"width:100%;padding:8px 10px;border-radius:8px;font-size:12px;font-weight:600;cursor:pointer;" +
					"text-align:left;background:" + bg + ";color:" + fg + ";border:1px solid " + border + ";";
				return btn;
			};

			const applyBtn = makeButton("Hot-Reload Plugins · Apply Plugins (piggy apply)", "primary");
			const refreshRuntimeBtn = makeButton("Refresh Runtime", "neutral");
			const refreshBtn = makeButton("Refresh Fleet & Sessions", "neutral");
			const stopBtn = makeButton("Stop Active Turn", "danger");

			actions.append(applyBtn, refreshRuntimeBtn, refreshBtn, stopBtn);

			const stepsBox = document.createElement("div");
			stepsBox.style.cssText =
				"display:none;flex-direction:column;gap:4px;padding:8px 10px;border-radius:8px;" +
				"background:var(--bg-panel);border:1px solid var(--border);font-size:11px;font-family:var(--mono,monospace);";

			const feedback = document.createElement("div");
			feedback.style.cssText =
				"padding:8px 10px;border-radius:8px;background:var(--bg);border:1px solid var(--border);" +
				"font-size:11.5px;color:var(--text-muted);min-height:20px;word-break:break-word;";
			feedback.textContent = "Ready.";

			wrap.append(title, summary, activeRunCard, rolloutCard, actions, stepsBox, feedback);
			el.append(wrap);

			let disposed = false;

			const setFeedback = (msg: string, tone: "ok" | "warn" | "err" | "muted" = "muted") => {
				if (disposed) return;
				feedback.textContent = msg;
				feedback.style.color =
					tone === "ok"
						? "var(--ok)"
						: tone === "warn"
							? "var(--warn)"
							: tone === "err"
								? "var(--err)"
								: "var(--text-muted)";
			};

			const resetSteps = () => {
				stepsBox.innerHTML = "";
				stepsBox.style.display = "flex";
			};

			const addStep = (label: string, tone: "ok" | "warn" | "err" | "muted" = "muted") => {
				if (disposed) return;
				const row = document.createElement("div");
				const icon = tone === "ok" ? "✓ " : tone === "err" ? "✗ " : tone === "warn" ? "▸ " : "· ";
				row.textContent = icon + label;
				row.style.color =
					tone === "ok"
						? "var(--ok)"
						: tone === "warn"
							? "var(--warn)"
							: tone === "err"
								? "var(--err)"
								: "var(--text-muted)";
				stepsBox.append(row);
			};

			const formatIdle = (ms: number) => {
				if (!Number.isFinite(ms) || ms <= 0) return "-";
				if (ms >= 60000) return Math.round(ms / 60000) + "m";
				if (ms >= 1000) return Math.round(ms / 1000) + "s";
				return ms + "ms";
			};

			const syncRolloutStatus = async () => {
				try {
					const [rt, health, workers] = await Promise.all([
						fetchJSON("/api/runtime"),
						fetchJSON("/api/health"),
						fetchJSON("/api/workers").catch(() => null),
					]);
					if (disposed) return;
					const srvState = rt?.chordActive ? "live" : "offline";
					const sessState = workers?.enabled ? "live" : "idle";
					const webState = health?.ok ? "live" : "degraded";
					rolloutPipeline.textContent =
						"server (" + srvState + ") → session (" + sessState + ") → web (" + webState + ")";

					const activeCount = Number(workers?.activeWorkers ?? 0);
					const kinds = Array.isArray(workers?.kinds) && workers.kinds.length > 0 ? workers.kinds.join(", ") : "session";
					const idleText = formatIdle(Number(workers?.idleMs ?? 0));
					workersDetail.textContent =
						"Workers: " + kinds + " · active: " + activeCount + " · idle timeout: " + idleText;

					const allGood = Boolean(rt?.chordActive && health?.ok);
					rolloutBadge.textContent = allGood ? "Synced" : "Degraded";
					rolloutBadge.style.color = allGood ? "var(--ok)" : "var(--warn)";
					rolloutBadge.style.borderColor = allGood ? "var(--ok)" : "var(--warn)";
				} catch {
					if (!disposed) {
						workersDetail.textContent = "Unable to query /api/workers or /api/runtime.";
						rolloutBadge.textContent = "Offline";
						rolloutBadge.style.color = "var(--err)";
					}
				}
			};

			const syncSummary = () => {
				if (disposed) return;
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				const runId = st?.activeRunId ? String(st.activeRunId) : "";
				const activeRun = runId ? "running (" + runId + ")" : "idle";
				const reloads = Number(st?.hotReloadCount ?? sh?.hotReloadCount ?? 0);
				summary.textContent = "Turn: " + activeRun + " · Hot reloads: " + reloads;
				if (runId) {
					activeRunCard.style.display = "flex";
					activeRunIdEl.textContent = "Run ID: " + runId;
				} else {
					activeRunCard.style.display = "none";
					activeRunIdEl.textContent = "";
				}
			};

			applyBtn.onclick = async () => {
				applyBtn.disabled = true;
				resetSteps();
				addStep("1/3 Posting POST /api/plugins/apply...", "warn");
				setFeedback("Hot-reloading plugins...", "warn");
				try {
					let res: any;
					if (sh && typeof sh.applyPlugins === "function") {
						res = await sh.applyPlugins();
					} else {
						const r = await fetch("/api/plugins/apply", { method: "POST", headers: { "Content-Type": "application/json" } });
						res = await r.json();
					}
					if (disposed) return;
					if (res && res.ok === false) {
						addStep("2/3 Apply rejected: " + String(res.error || "unknown error"), "err");
						setFeedback("Apply failed: " + String(res.error || "unknown error"), "err");
					} else {
						const reloaded = Array.isArray(res?.reloadedPlugins) ? res.reloadedPlugins : [];
						addStep("2/3 Built & reloaded " + reloaded.length + " plugin(s)", "ok");
						addStep("3/3 Syncing runtime & worker rollout status...", "warn");
						await syncRolloutStatus();
						if (disposed) return;
						addStep("Done · Chord facets active", "ok");
						setFeedback("Hot-reload complete (" + reloaded.length + " reloaded).", "ok");
					}
					syncSummary();
				} catch (err) {
					addStep("Hot-reload failed: " + String(err), "err");
					setFeedback("Apply error: " + String(err), "err");
				} finally {
					if (!disposed) applyBtn.disabled = false;
				}
			};

			refreshRuntimeBtn.onclick = async () => {
				refreshRuntimeBtn.disabled = true;
				setFeedback("Refreshing runtime status...", "warn");
				try {
					await syncRolloutStatus();
					if (disposed) return;
					syncSummary();
					setFeedback("Runtime status refreshed.", "ok");
				} catch (err) {
					setFeedback("Runtime refresh error: " + String(err), "err");
				} finally {
					if (!disposed) refreshRuntimeBtn.disabled = false;
				}
			};

			refreshBtn.onclick = async () => {
				refreshBtn.disabled = true;
				setFeedback("Refreshing fleet and sessions...", "warn");
				try {
					if (sh && typeof sh.refreshData === "function") {
						await sh.refreshData();
					} else {
						await Promise.all([
							fetch("/api/fleet"),
							fetch("/api/sessions"),
							fetch("/api/runtime"),
						]);
					}
					if (disposed) return;
					setFeedback("Fleet and sessions refreshed.", "ok");
					syncSummary();
					void syncRolloutStatus();
				} catch (err) {
					setFeedback("Refresh error: " + String(err), "err");
				} finally {
					if (!disposed) refreshBtn.disabled = false;
				}
			};

			const handleStopRun = async () => {
				stopBtn.disabled = true;
				stopRunBtn.disabled = true;
				setFeedback("Stopping active turn...", "warn");
				try {
					const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
					const runId = st?.activeRunId ? String(st.activeRunId) : "";
					if (sh && typeof sh.apiFetch === "function") {
						await sh.apiFetch("/api/chat/stop", { method: "POST", body: JSON.stringify(runId ? { runId } : {}) });
					} else {
						const r = await fetch("/api/chat/stop", {
							method: "POST",
							headers: { "Content-Type": "application/json" },
							body: JSON.stringify(runId ? { runId } : {}),
						});
						if (!r.ok) throw new Error("HTTP " + r.status);
					}
					if (disposed) return;
					setFeedback(runId ? "Stop requested for run " + runId + "." : "Stop requested.", "ok");
					syncSummary();
				} catch (err) {
					setFeedback("Stop error: " + String(err), "err");
				} finally {
					if (!disposed) {
						stopBtn.disabled = false;
						stopRunBtn.disabled = false;
					}
				}
			};
			stopBtn.onclick = () => {
				void handleStopRun();
			};
			stopRunBtn.onclick = () => {
				void handleStopRun();
			};
			syncSummary();
			void syncRolloutStatus();
			const unsub = sh && typeof sh.subscribe === "function" ? sh.subscribe(() => syncSummary()) : null;

			return () => {
				disposed = true;
				if (unsub) unsub();
				el.innerHTML = "";
			};
		},
	});
});
`
