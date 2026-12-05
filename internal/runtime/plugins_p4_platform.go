package runtime

import (
	"fmt"
	"os"
	"path/filepath"
)

var platformP4Plugins = []CoreP4PluginSpec{
	{
		ID:          "environments",
		PackageName: "@piggy/environments",
		Description: "Piggy execution environments: local machine, active workspace cwd, and pluggable remote/sandbox slots",
		ServerTS:    p4EnvironmentsServerTS,
		WebTS:       p4EnvironmentsWebTS,
	},
	{
		ID:          "providers",
		PackageName: "@piggy/providers",
		Description: "Piggy LLM provider catalog, model routing slots, and active harness backend overview",
		ServerTS:    p4ProvidersServerTS,
		WebTS:       p4ProvidersWebTS,
	},
	{
		ID:          "secrets",
		PackageName: "@piggy/secrets",
		Description: "Piggy redacted secrets vault contract and masked credential slot inspector",
		ServerTS:    p4SecretsServerTS,
		WebTS:       p4SecretsWebTS,
	},
	{
		ID:          "sign-in",
		PackageName: "@piggy/sign-in",
		Description: "Piggy local owner session contract, identity badge, and single-use owner-link info",
		ServerTS:    p4SignInServerTS,
		WebTS:       p4SignInWebTS,
	},
}

// PlatformP4Plugins returns a copy of the 4 platform apps/p4 plugin specs in stable order.
func PlatformP4Plugins() []CoreP4PluginSpec {
	out := make([]CoreP4PluginSpec, len(platformP4Plugins))
	copy(out, platformP4Plugins)
	return out
}

// PlatformP4PluginNames returns the canonical package names of the 4 platform apps/p4 plugins in stable order.
func PlatformP4PluginNames() []string {
	names := make([]string, len(platformP4Plugins))
	for i, spec := range platformP4Plugins {
		names[i] = spec.PackageName
	}
	return names
}

// SeedPlatformP4Plugins writes the 4 platform apps/p4 Chord plugins under root/<id>/.
// Existing plugin directories are preserved so live user edits are never overwritten.
func SeedPlatformP4Plugins(root string) error {
	return seedPlatformPluginSpecs(root, platformP4Plugins)
}

func seedPlatformPluginSpecs(root string, specs []CoreP4PluginSpec) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create platform plugins root %s: %w", root, err)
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
// 1. @piggy/environments (upstream apps/p4/plugins/environments)
// ---------------------------------------------------------------------------

const p4EnvironmentsServerTS = `import { constant, defineFacet, local, num, str } from "@piggy/app/v1";

export const EnvironmentsList = local("piggy.environments.list", {
	version: 1,
	params: {},
	members: {
		defaultEnv: str(),
		count: num(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(EnvironmentsList, () => ({
		defaultEnv: constant("local"),
		count: constant(1),
		status: constant("ready"),
	}));
});
`

const p4EnvironmentsWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

interface EnvSlot {
	id: string;
	name: string;
	kind: string;
	detail: string;
	status: "ready" | "pluggable";
}

const PLUGGABLE_SLOTS: EnvSlot[] = [
	{
		id: "ssh",
		name: "SSH Remote Host",
		kind: "remote",
		detail: "Connect a remote Linux/macOS host over SSH with workspace sync.",
		status: "pluggable",
	},
	{
		id: "sandbox",
		name: "Isolated Sandbox",
		kind: "sandbox",
		detail: "Ephemeral container or VM execution slot with bounded filesystem access.",
		status: "pluggable",
	},
];

export default defineFacet(() => {
	return registerView({
		id: "piggy.environments.inspector",
		slot: "inspector",
		title: "Environments",
		order: 40,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText =
				"display:flex;flex-direction:column;gap:10px;padding:10px;font-size:12.5px;color:var(--text);";

			const header = document.createElement("div");
			header.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";

			const title = document.createElement("div");
			title.textContent = "Execution Environments";
			title.style.cssText = "font-weight:700;font-size:13px;color:var(--text);";

			const pill = document.createElement("span");
			pill.textContent = "default: local";
			pill.style.cssText =
				"font-size:10.5px;font-weight:700;padding:2px 8px;border-radius:999px;" +
				"background:var(--bg-elev);border:1px solid var(--border);color:var(--ok);";

			header.append(title, pill);

			// Local machine card ("This device")
			const localCard = document.createElement("div");
			localCard.style.cssText =
				"padding:10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:10px;" +
				"display:flex;flex-direction:column;gap:6px;";

			const localHead = document.createElement("div");
			localHead.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";

			const localName = document.createElement("div");
			localName.textContent = "This device (local)";
			localName.style.cssText = "font-weight:600;color:var(--text);";

			const localStatus = document.createElement("span");
			localStatus.textContent = "ready";
			localStatus.style.cssText =
				"font-size:10.5px;font-weight:700;padding:1px 7px;border-radius:999px;" +
				"background:var(--bg);border:1px solid var(--ok);color:var(--ok);";

			localHead.append(localName, localStatus);

			const cwdLabel = document.createElement("div");
			cwdLabel.textContent = "Active workspace cwd";
			cwdLabel.style.cssText = "font-size:11px;color:var(--text-muted);";

			const cwdValue = document.createElement("code");
			cwdValue.style.cssText =
				"display:block;padding:6px 8px;border-radius:6px;background:var(--bg);" +
				"border:1px solid var(--border);color:var(--accent);font-size:11.5px;" +
				"overflow:hidden;text-overflow:ellipsis;white-space:nowrap;";

			const updateCWD = (cwd?: string) => {
				const st = sh && typeof sh.getState === "function" ? sh.getState() : null;
				const active = cwd || (st && st.cwd ? String(st.cwd) : "") || "(host default)";
				cwdValue.textContent = active;
				cwdValue.title = active;
			};
			updateCWD();

			localCard.append(localHead, cwdLabel, cwdValue);

			// Pluggable remote / sandbox slots
			const slotsHeading = document.createElement("div");
			slotsHeading.textContent = "Pluggable Remote & Sandbox Slots";
			slotsHeading.style.cssText =
				"font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:0.04em;" +
				"color:var(--text-muted);margin-top:2px;";

			const slotsList = document.createElement("div");
			slotsList.style.cssText = "display:flex;flex-direction:column;gap:6px;";

			for (const slot of PLUGGABLE_SLOTS) {
				const card = document.createElement("div");
				card.style.cssText =
					"padding:8px 10px;background:var(--bg-elev);border:1px dashed var(--border);border-radius:8px;";

				const row = document.createElement("div");
				row.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:3px;";

				const nameEl = document.createElement("span");
				nameEl.textContent = slot.name;
				nameEl.style.cssText = "font-weight:600;color:var(--text);";

				const tag = document.createElement("span");
				tag.textContent = slot.kind;
				tag.style.cssText =
					"font-size:10.5px;padding:1px 7px;border-radius:999px;" +
					"background:var(--bg);border:1px solid var(--border);color:var(--text-muted);";

				const desc = document.createElement("div");
				desc.textContent = slot.detail;
				desc.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.4;";

				row.append(nameEl, tag);
				card.append(row, desc);
				slotsList.append(card);
			}

			wrap.append(header, localCard, slotsHeading, slotsList);
			el.append(wrap);

			let disposed = false;
			let unsub: (() => void) | null = null;
			if (sh && typeof sh.subscribe === "function") {
				unsub = sh.subscribe((st) => {
					if (!disposed) updateCWD(st?.cwd);
				});
			}

			const syncFromRuntime = async () => {
				try {
					const rt = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/runtime")
						: await fetch("/api/runtime").then((r) => r.json());
					if (disposed || !rt) return;
					if (rt.workspaceDir && (!sh?.getState?.()?.cwd)) {
						updateCWD(String(rt.workspaceDir));
					}
				} catch {
					// Ignore transient runtime fetch errors; local state remains visible.
				}
			};
			void syncFromRuntime();

			return () => {
				disposed = true;
				if (unsub) unsub();
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 2. @piggy/providers (upstream apps/p4/plugins/providers)
// ---------------------------------------------------------------------------

const p4ProvidersServerTS = `import { constant, defineFacet, local, num, str } from "@piggy/app/v1";

export const ProvidersCatalog = local("piggy.providers.catalog", {
	version: 1,
	params: {},
	members: {
		defaultProvider: str(),
		count: num(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(ProvidersCatalog, () => ({
		defaultProvider: constant("pig"),
		count: constant(6),
		status: constant("ready"),
	}));
});
`

const p4ProvidersWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

interface ProviderSlot {
	id: string;
	name: string;
	route: string;
	auth: string;
}

const PROVIDER_SLOTS: ProviderSlot[] = [
	{ id: "pig", name: "PiG Local Harness", route: "default", auth: "local-process" },
	{ id: "anthropic", name: "Anthropic", route: "claude-*", auth: "OAuth / API key" },
	{ id: "openai", name: "OpenAI", route: "gpt-* / o*", auth: "OAuth / API key" },
	{ id: "google", name: "Google Gemini", route: "gemini-*", auth: "API key" },
	{ id: "github-copilot", name: "GitHub Copilot", route: "copilot/*", auth: "OAuth / Token" },
	{ id: "openrouter", name: "OpenRouter", route: "openrouter/*", auth: "OAuth / API key" },
];

export default defineFacet(() => {
	return registerView({
		id: "piggy.providers.inspector",
		slot: "inspector",
		title: "Providers",
		order: 50,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText =
				"display:flex;flex-direction:column;gap:10px;padding:10px;font-size:12.5px;color:var(--text);";

			const header = document.createElement("div");
			header.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";

			const title = document.createElement("div");
			title.textContent = "Model Providers & Routing";
			title.style.cssText = "font-weight:700;font-size:13px;color:var(--text);";

			const badge = document.createElement("span");
			badge.textContent = "default: pig";
			badge.style.cssText =
				"font-size:10.5px;font-weight:700;padding:2px 8px;border-radius:999px;" +
				"background:var(--bg-elev);border:1px solid var(--border);color:var(--accent);";

			header.append(title, badge);

			const slotsList = document.createElement("div");
			slotsList.style.cssText = "display:flex;flex-direction:column;gap:6px;";

			for (const p of PROVIDER_SLOTS) {
				const card = document.createElement("div");
				card.style.cssText =
					"padding:8px 10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;" +
					"display:flex;align-items:center;justify-content:space-between;gap:8px;";

				const left = document.createElement("div");
				const nameEl = document.createElement("div");
				nameEl.textContent = p.name;
				nameEl.style.cssText = "font-weight:600;color:var(--text);";
				const metaEl = document.createElement("div");
				metaEl.textContent = "route: " + p.route + " · " + p.auth;
				metaEl.style.cssText = "font-size:11px;color:var(--text-muted);";
				left.append(nameEl, metaEl);

				const idPill = document.createElement("span");
				idPill.textContent = p.id;
				idPill.style.cssText =
					"font-size:10.5px;font-weight:600;padding:1px 7px;border-radius:999px;" +
					"background:var(--bg);border:1px solid var(--border);" +
					"color:" + (p.id === "pig" ? "var(--ok)" : "var(--text-muted)") + ";";

				card.append(left, idPill);
				slotsList.append(card);
			}

			const fleetHeading = document.createElement("div");
			fleetHeading.textContent = "Active Harness Backends (/api/fleet)";
			fleetHeading.style.cssText =
				"font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:0.04em;" +
				"color:var(--text-muted);margin-top:2px;";

			const fleetList = document.createElement("div");
			fleetList.textContent = "Loading harness fleet...";
			fleetList.style.cssText = "display:flex;flex-direction:column;gap:6px;color:var(--text-muted);";

			wrap.append(header, slotsList, fleetHeading, fleetList);
			el.append(wrap);

			let disposed = false;
			const loadFleet = async () => {
				try {
					const data = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/fleet")
						: await fetch("/api/fleet").then((r) => r.json());
					if (disposed) return;
					fleetList.innerHTML = "";
					const activeId = sh && typeof sh.getState === "function" ? sh.getState()?.activeHarness : "";
					const harnesses = Array.isArray(data?.harnesses) ? data.harnesses : [];
					if (harnesses.length === 0) {
						fleetList.textContent = "No harness binaries reported by /api/fleet.";
						return;
					}
					for (const h of harnesses) {
						const isActive = Boolean(activeId && h.id === activeId);
						const row = document.createElement("div");
						row.style.cssText =
							"padding:8px 10px;background:var(--bg-elev);border-radius:8px;" +
							"border:1px solid " + (isActive ? "var(--accent)" : "var(--border)") + ";";

						const top = document.createElement("div");
						top.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";

						const hName = document.createElement("span");
						hName.textContent = (h.name || h.id) + " (" + h.id + ")";
						hName.style.cssText = "font-weight:600;color:var(--text);";

						const hStatus = document.createElement("span");
						hStatus.textContent = isActive ? "active" : "available";
						hStatus.style.cssText =
							"font-size:10.5px;font-weight:700;padding:1px 7px;border-radius:999px;" +
							"background:var(--bg);border:1px solid " + (isActive ? "var(--ok)" : "var(--border)") + ";" +
							"color:" + (isActive ? "var(--ok)" : "var(--text-muted)") + ";";

						const desc = document.createElement("div");
						desc.textContent = h.description || h.binaryPath || "Local harness backend";
						desc.style.cssText = "font-size:11px;color:var(--text-muted);margin-top:2px;";

						top.append(hName, hStatus);
						row.append(top, desc);
						fleetList.append(row);
					}
				} catch {
					if (!disposed) {
						fleetList.textContent = "Unable to query /api/fleet.";
						fleetList.style.color = "var(--err)";
					}
				}
			};
			void loadFleet();

			return () => {
				disposed = true;
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 3. @piggy/secrets (upstream apps/p4/plugins/secrets)
// ---------------------------------------------------------------------------

const p4SecretsServerTS = `import { constant, defineFacet, local, bool, str } from "@piggy/app/v1";

export const SecretsVault = local("piggy.secrets.vault", {
	version: 1,
	params: {},
	members: {
		backend: str(),
		locked: bool(),
		redacted: bool(),
	},
});

export default defineFacet((host) => {
	host.serve(SecretsVault, () => ({
		backend: constant("local-env"),
		locked: constant(false),
		redacted: constant(true),
	}));
});
`

const p4SecretsWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

interface SecretSlot {
	envKey: string;
	provider: string;
	scope: string;
}

const CREDENTIAL_SLOTS: SecretSlot[] = [
	{ envKey: "ANTHROPIC_API_KEY", provider: "Anthropic", scope: "model-provider" },
	{ envKey: "OPENAI_API_KEY", provider: "OpenAI", scope: "model-provider" },
	{ envKey: "GEMINI_API_KEY", provider: "Google Gemini", scope: "model-provider" },
	{ envKey: "GITHUB_TOKEN", provider: "GitHub / Copilot", scope: "oauth-or-pat" },
	{ envKey: "OPENROUTER_API_KEY", provider: "OpenRouter", scope: "model-provider" },
];

export default defineFacet(() => {
	return registerView({
		id: "piggy.secrets.inspector",
		slot: "inspector",
		title: "Secrets",
		order: 60,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText =
				"display:flex;flex-direction:column;gap:10px;padding:10px;font-size:12.5px;color:var(--text);";

			const header = document.createElement("div");
			header.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:8px;";

			const title = document.createElement("div");
			title.textContent = "Secrets Vault";
			title.style.cssText = "font-weight:700;font-size:13px;color:var(--text);";

			const stateBadge = document.createElement("span");
			stateBadge.textContent = "local-env · unlocked";
			stateBadge.style.cssText =
				"font-size:10.5px;font-weight:700;padding:2px 8px;border-radius:999px;" +
				"background:var(--bg-elev);border:1px solid var(--ok);color:var(--ok);";

			header.append(title, stateBadge);

			const notice = document.createElement("div");
			notice.textContent =
				"Redacted custody mode active: credential slots are resolved server-side and raw secret values are never exposed to the browser.";
			notice.style.cssText =
				"padding:8px 10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;" +
				"font-size:11.5px;color:var(--text-muted);line-height:1.4;";

			const list = document.createElement("div");
			list.style.cssText = "display:flex;flex-direction:column;gap:6px;";

			for (const slot of CREDENTIAL_SLOTS) {
				const card = document.createElement("div");
				card.style.cssText =
					"padding:8px 10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;" +
					"display:flex;align-items:center;justify-content:space-between;gap:8px;";

				const left = document.createElement("div");
				const keyEl = document.createElement("div");
				keyEl.textContent = slot.envKey;
				keyEl.style.cssText = "font-weight:600;font-size:12px;color:var(--text);";

				const subEl = document.createElement("div");
				subEl.textContent = slot.provider + " · " + slot.scope;
				subEl.style.cssText = "font-size:11px;color:var(--text-muted);";

				left.append(keyEl, subEl);

				const mask = document.createElement("span");
				mask.textContent = "•••••••• (redacted)";
				mask.style.cssText =
					"font-size:10.5px;font-weight:600;padding:2px 7px;border-radius:999px;" +
					"background:var(--bg);border:1px solid var(--border);color:var(--warn);white-space:nowrap;";

				card.append(left, mask);
				list.append(card);
			}

			const footer = document.createElement("div");
			footer.textContent = "Vault backend: local-env (redacted: true)";
			footer.style.cssText = "font-size:11px;color:var(--text-muted);";

			wrap.append(header, notice, list, footer);
			el.append(wrap);

			let disposed = false;
			const checkRuntime = async () => {
				try {
					const rt = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/runtime")
						: await fetch("/api/runtime").then((r) => r.json());
					if (disposed || !rt) return;
					if (rt.chordActive === false) {
						footer.textContent = "Vault backend: local-env (redacted: true · runtime offline)";
					}
				} catch {
					// Keep default redacted summary.
				}
			};
			void checkRuntime();

			return () => {
				disposed = true;
				el.innerHTML = "";
			};
		},
	});
});
`

// ---------------------------------------------------------------------------
// 4. @piggy/sign-in (upstream apps/p4/plugins/sign-in)
// ---------------------------------------------------------------------------

const p4SignInServerTS = `import { constant, defineFacet, local, bool, str } from "@piggy/app/v1";

export const SignInSession = local("piggy.signin.session", {
	version: 1,
	params: {},
	members: {
		principal: str(),
		authMode: str(),
		signedIn: bool(),
	},
});

export default defineFacet((host) => {
	host.serve(SignInSession, () => ({
		principal: constant("owner"),
		authMode: constant("local-owner"),
		signedIn: constant(true),
	}));
});
`

const p4SignInWebTS = `import { defineFacet, registerView, getShell } from "@piggy/app/v1/web";

export default defineFacet(() => {
	return registerView({
		id: "piggy.signin.inspector",
		slot: "inspector",
		title: "Sign-In",
		order: 70,
		render(el: HTMLElement) {
			const sh = getShell();
			el.innerHTML = "";

			const wrap = document.createElement("div");
			wrap.style.cssText =
				"display:flex;flex-direction:column;gap:10px;padding:10px;font-size:12.5px;color:var(--text);";

			// Subtle owner-identity badge card
			const identityCard = document.createElement("div");
			identityCard.style.cssText =
				"padding:10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:10px;" +
				"display:flex;align-items:center;justify-content:space-between;gap:10px;";

			const left = document.createElement("div");
			left.style.cssText = "display:flex;align-items:center;gap:8px;";

			const avatar = document.createElement("span");
			avatar.textContent = "O";
			avatar.style.cssText =
				"width:26px;height:26px;border-radius:999px;display:inline-flex;align-items:center;" +
				"justify-content:center;font-weight:700;font-size:12px;" +
				"background:var(--bg);border:1px solid var(--accent);color:var(--accent);flex-shrink:0;";

			const who = document.createElement("div");
			const principalEl = document.createElement("div");
			principalEl.textContent = "owner";
			principalEl.style.cssText = "font-weight:700;color:var(--text);";
			const modeEl = document.createElement("div");
			modeEl.textContent = "authMode: local-owner";
			modeEl.style.cssText = "font-size:11px;color:var(--text-muted);";
			who.append(principalEl, modeEl);

			left.append(avatar, who);

			const statusPill = document.createElement("span");
			statusPill.textContent = "Signed in";
			statusPill.style.cssText =
				"font-size:10.5px;font-weight:700;padding:2px 8px;border-radius:999px;" +
				"background:var(--bg);border:1px solid var(--ok);color:var(--ok);white-space:nowrap;";

			identityCard.append(left, statusPill);

			// Session details
			const sessionCard = document.createElement("div");
			sessionCard.style.cssText =
				"padding:9px 10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;" +
				"display:flex;flex-direction:column;gap:4px;";

			const sessionTitle = document.createElement("div");
			sessionTitle.textContent = "Local Owner Session";
			sessionTitle.style.cssText = "font-weight:600;font-size:12px;color:var(--text);";

			const sessionDetail = document.createElement("div");
			sessionDetail.textContent =
				"Authenticated as this machine's local owner over the loopback workspace session.";
			sessionDetail.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.4;";

			sessionCard.append(sessionTitle, sessionDetail);

			// Single-use owner-link info (matching upstream sign-in/owner.ts)
			const linkCard = document.createElement("div");
			linkCard.style.cssText =
				"padding:9px 10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:8px;" +
				"display:flex;flex-direction:column;gap:4px;";

			const linkTitle = document.createElement("div");
			linkTitle.textContent = "Single-Use Owner Link";
			linkTitle.style.cssText = "font-weight:600;font-size:12px;color:var(--text);";

			const linkDetail = document.createElement("div");
			linkDetail.textContent =
				"Generate a single-use, 10-minute owner sign-in link from the local CLI socket (owner-link). Issuing a fresh link revokes any previous unused link.";
			linkDetail.style.cssText = "font-size:11.5px;color:var(--text-muted);line-height:1.4;";

			const linkMeta = document.createElement("div");
			linkMeta.textContent = "Provider: owner · TTL: 10m · Single use";
			linkMeta.style.cssText = "font-size:11px;color:var(--accent);margin-top:2px;";

			linkCard.append(linkTitle, linkDetail, linkMeta);

			wrap.append(identityCard, sessionCard, linkCard);
			el.append(wrap);

			let disposed = false;
			const syncStatus = async () => {
				try {
					const rt = sh && typeof sh.apiFetch === "function"
						? await sh.apiFetch("/api/runtime")
						: await fetch("/api/runtime").then((r) => r.json());
					if (disposed || !rt) return;
					if (rt.chordActive === false) {
						statusPill.textContent = "Local only";
						statusPill.style.color = "var(--warn)";
						statusPill.style.borderColor = "var(--warn)";
					}
				} catch {
					// Keep local owner session status.
				}
			};
			void syncStatus();

			return () => {
				disposed = true;
				el.innerHTML = "";
			};
		},
	});
});
`
