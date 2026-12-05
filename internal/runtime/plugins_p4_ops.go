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
// Existing plugin directories are preserved so live user edits are never overwritten.
func SeedOpsP4Plugins(root string) error {
	return seedOpsPluginSpecs(root, opsP4Plugins)
}

func seedOpsPluginSpecs(root string, specs []CoreP4PluginSpec) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create builtin plugins root %s: %w", root, err)
	}
	for _, spec := range specs {
		pluginDir := filepath.Join(root, spec.ID)
		if info, err := os.Stat(pluginDir); err == nil && info.IsDir() {
			continue
		}
		if err := os.MkdirAll(pluginDir, 0o755); err != nil {
			return fmt.Errorf("create plugin dir %s: %w", spec.ID, err)
		}
		pkgJSON := fmt.Sprintf("{\n  \"name\": %q,\n  \"version\": \"0.1.0\",\n  \"private\": true,\n  \"type\": \"module\",\n  \"description\": %q\n}\n", spec.PackageName, spec.Description)
		if err := os.WriteFile(filepath.Join(pluginDir, "package.json"), []byte(pkgJSON), 0o644); err != nil {
			return fmt.Errorf("write %s/package.json: %w", spec.ID, err)
		}
		if spec.ServerTS != "" {
			if err := os.WriteFile(filepath.Join(pluginDir, "server.ts"), []byte(spec.ServerTS), 0o644); err != nil {
				return fmt.Errorf("write %s/server.ts: %w", spec.ID, err)
			}
		}
		if spec.WebTS != "" {
			if err := os.WriteFile(filepath.Join(pluginDir, "web.ts"), []byte(spec.WebTS), 0o644); err != nil {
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

const p4AdminWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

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
				const res = await fetch(path);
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

			const renderDiagnostics = async () => {
				refreshBtn.disabled = true;
				content.textContent = "Loading runtime diagnostics...";
				try {
					const [rt, health] = await Promise.all([
						fetchJSON("/api/runtime"),
						fetchJSON("/api/health"),
					]);
					if (disposed) return;
					content.innerHTML = "";

					const statusCard = document.createElement("div");
					statusCard.style.cssText =
						"display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:9px;" +
						"background:var(--bg-elev);border:1px solid var(--border);";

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

					const plugins = Array.isArray(rt?.plugins) ? rt.plugins : [];
					const dirtyCount = plugins.filter((p: any) => Boolean(p?.dirty)).length;
					const errCount = plugins.filter((p: any) => Boolean(p?.error)).length;

					const rosterCard = document.createElement("div");
					rosterCard.style.cssText =
						"display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:9px;" +
						"background:var(--bg-elev);border:1px solid var(--border);";

					const rosterHead = document.createElement("div");
					rosterHead.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:6px;";
					const rosterTitle = document.createElement("span");
					rosterTitle.textContent = "Plugin Roster (" + plugins.length + ")";
					rosterTitle.style.cssText = "font-weight:600;color:var(--text);";
					const rosterBadge = makeBadge(
						errCount > 0 ? errCount + " error" : dirtyCount > 0 ? dirtyCount + " dirty" : "healthy",
						errCount > 0 ? "err" : dirtyCount > 0 ? "warn" : "ok",
					);
					rosterHead.append(rosterTitle, rosterBadge);
					rosterCard.append(rosterHead);

					if (plugins.length === 0) {
						const empty = document.createElement("div");
						empty.textContent = "No plugins reported by runtime.";
						empty.style.color = "var(--text-muted)";
						rosterCard.append(empty);
					} else {
						for (const p of plugins) {
							const item = document.createElement("div");
							item.style.cssText =
								"display:flex;align-items:center;justify-content:space-between;gap:8px;" +
								"padding:5px 7px;border-radius:7px;background:var(--bg);border:1px solid var(--border);";
							const name = document.createElement("div");
							name.textContent = String(p?.name || p?.id || "plugin");
							name.style.cssText = "font-family:var(--mono,monospace);font-size:11px;color:var(--text);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";
							const statusText = p?.error ? "error" : p?.dirty ? "dirty" : String(p?.status || "ready");
							const tone = p?.error ? "err" : p?.dirty ? "warn" : "ok";
							item.append(name, makeBadge(statusText, tone));
							rosterCard.append(item);
						}
					}
					content.append(rosterCard);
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
			title.textContent = "Backup & Snapshot Export";
			title.style.cssText = "font-weight:700;font-size:13px;color:var(--text);";

			const storeCard = document.createElement("div");
			storeCard.style.cssText =
				"display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:9px;" +
				"background:var(--bg-elev);border:1px solid var(--border);";

			const dbStatus = document.createElement("div");
			dbStatus.textContent = "Checking Durable SQLite storage...";
			dbStatus.style.color = "var(--text-muted)";

			const dbPathEl = document.createElement("div");
			dbPathEl.style.cssText =
				"font-family:var(--mono,monospace);font-size:11px;padding:6px 8px;border-radius:7px;" +
				"background:var(--bg);border:1px solid var(--border);color:var(--text);word-break:break-all;";
			dbPathEl.textContent = "-";

			storeCard.append(dbStatus, dbPathEl);

			const exportCard = document.createElement("div");
			exportCard.style.cssText =
				"display:flex;flex-direction:column;gap:8px;padding:10px;border-radius:9px;" +
				"background:var(--bg-elev);border:1px solid var(--border);";

			const exportHead = document.createElement("div");
			exportHead.textContent = "Session Snapshot (Client-Side JSON)";
			exportHead.style.cssText = "font-weight:600;color:var(--text);";

			const exportBtn = document.createElement("button");
			exportBtn.type = "button";
			exportBtn.textContent = "Export Current Session JSON";
			exportBtn.style.cssText =
				"padding:7px 10px;border-radius:8px;border:0;cursor:pointer;font-size:12px;font-weight:600;" +
				"background:var(--accent);color:var(--bg);";

			const exportMsg = document.createElement("div");
			exportMsg.style.cssText = "font-size:11.5px;color:var(--text-muted);";

			exportCard.append(exportHead, exportBtn, exportMsg);

			const guideCard = document.createElement("div");
			guideCard.style.cssText =
				"display:flex;flex-direction:column;gap:5px;padding:10px;border-radius:9px;" +
				"background:var(--bg-elev);border:1px solid var(--border);";

			const guideTitle = document.createElement("div");
			guideTitle.textContent = "Backup Guidance";
			guideTitle.style.cssText = "font-weight:600;color:var(--text);";

			const tips = [
				"Use sqlite3 <durablePath> \".backup backup.sqlite\" for a consistent hot backup.",
				"Preserve the plugins directory alongside the Durable SQLite file to restore custom Chord facets.",
				"Exported session JSON captures the active transcript, workspace CWD, and session metadata locally.",
			];
			guideCard.append(guideTitle);
			for (const tip of tips) {
				const li = document.createElement("div");
				li.textContent = "• " + tip;
				li.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.45;";
				guideCard.append(li);
			}

			wrap.append(title, storeCard, exportCard, guideCard);
			el.append(wrap);

			let disposed = false;
			let runtimeSnapshot: any = null;

			const fetchRuntime = async () => {
				try {
					const rt = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/runtime")
						: await fetch("/api/runtime").then((r) => r.json());
					if (disposed) return;
					runtimeSnapshot = rt;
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

			exportBtn.onclick = () => {
				try {
					const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
					const payload = {
						format: "piggy-session-snapshot/v1",
						exportedAt: new Date().toISOString(),
						durablePath: runtimeSnapshot?.durablePath || "",
						sessionId: st?.activeSessionId || "unsaved",
						sessionPath: st?.activeSessionPath || "",
						harness: st?.activeHarness || "",
						cwd: st?.cwd || "",
						messages: Array.isArray(st?.messages) ? st.messages : [],
					};
					const blob = new Blob([JSON.stringify(payload, null, 2)], { type: "application/json" });
					const url = URL.createObjectURL(blob);
					const link = document.createElement("a");
					const safeId = String(payload.sessionId || "session").replace(/[^a-zA-Z0-9._-]+/g, "-");
					link.href = url;
					link.download = "piggy-session-" + safeId + ".json";
					document.body.append(link);
					link.click();
					link.remove();
					URL.revokeObjectURL(url);
					exportMsg.textContent = "Downloaded snapshot (" + payload.messages.length + " messages).";
					exportMsg.style.color = "var(--ok)";
				} catch (err) {
					exportMsg.textContent = "Export failed: " + String(err);
					exportMsg.style.color = "var(--err)";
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

			const actions = document.createElement("div");
			actions.style.cssText = "display:flex;flex-direction:column;gap:8px;";

			const makeButton = (label: string, accent: "primary" | "neutral" | "danger") => {
				const btn = document.createElement("button");
				btn.type = "button";
				btn.textContent = label;
				const bg = accent === "primary" ? "var(--accent)" : "var(--bg-elev)";
				const fg = accent === "primary" ? "var(--bg)" : accent === "danger" ? "var(--err)" : "var(--text)";
				const border = accent === "primary" ? "var(--accent)" : accent === "danger" ? "var(--err)" : "var(--border)";
				btn.style.cssText =
					"width:100%;padding:8px 10px;border-radius:8px;font-size:12px;font-weight:600;cursor:pointer;" +
					"text-align:left;background:" + bg + ";color:" + fg + ";border:1px solid " + border + ";";
				return btn;
			};

			const applyBtn = makeButton("Apply Plugins (piggy apply)", "primary");
			const refreshBtn = makeButton("Refresh Fleet & Sessions", "neutral");
			const stopBtn = makeButton("Stop Active Turn", "danger");

			actions.append(applyBtn, refreshBtn, stopBtn);

			const feedback = document.createElement("div");
			feedback.style.cssText =
				"padding:8px 10px;border-radius:8px;background:var(--bg);border:1px solid var(--border);" +
				"font-size:11.5px;color:var(--text-muted);min-height:20px;word-break:break-word;";
			feedback.textContent = "Ready.";

			wrap.append(title, summary, actions, feedback);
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

			const syncSummary = () => {
				if (disposed) return;
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				const activeRun = st?.activeRunId ? "running (" + st.activeRunId + ")" : "idle";
				const reloads = Number(st?.hotReloadCount ?? sh?.hotReloadCount ?? 0);
				summary.textContent = "Turn: " + activeRun + " · Hot reloads: " + reloads;
			};

			applyBtn.onclick = async () => {
				applyBtn.disabled = true;
				setFeedback("Applying plugin changes...", "warn");
				try {
					let res: any;
					if (sh && typeof sh.applyPlugins === "function") {
						res = await sh.applyPlugins();
					} else {
						const r = await fetch("/api/plugins/apply", { method: "POST" });
						res = await r.json();
					}
					if (disposed) return;
					if (res && res.ok === false) {
						setFeedback("Apply failed: " + String(res.error || "unknown error"), "err");
					} else {
						const count = Array.isArray(res?.reloadedPlugins) ? res.reloadedPlugins.length : 0;
						setFeedback("Plugins applied (" + count + " reloaded).", "ok");
					}
					syncSummary();
				} catch (err) {
					setFeedback("Apply error: " + String(err), "err");
				} finally {
					if (!disposed) applyBtn.disabled = false;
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
				} catch (err) {
					setFeedback("Refresh error: " + String(err), "err");
				} finally {
					if (!disposed) refreshBtn.disabled = false;
				}
			};

			stopBtn.onclick = async () => {
				stopBtn.disabled = true;
				setFeedback("Stopping active turn...", "warn");
				try {
					const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
					const runId = st?.activeRunId ? String(st.activeRunId) : "";
					const r = await fetch("/api/chat/stop", {
						method: "POST",
						headers: { "Content-Type": "application/json" },
						body: JSON.stringify(runId ? { runId } : {}),
					});
					if (!r.ok) {
						throw new Error("HTTP " + r.status);
					}
					if (disposed) return;
					setFeedback(runId ? "Stop requested for run " + runId + "." : "Stop requested.", "ok");
					syncSummary();
				} catch (err) {
					setFeedback("Stop error: " + String(err), "err");
				} finally {
					if (!disposed) stopBtn.disabled = false;
				}
			};

			syncSummary();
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
