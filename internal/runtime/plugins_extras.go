package runtime

import (
	"fmt"
	"os"
	"path/filepath"
)

var extrasPlugins = []CoreP4PluginSpec{
	{
		ID:          "git-workbench",
		PackageName: "@piggy/git-workbench",
		Description: "Piggy Git diff & commit workbench palette action, shortcut hint, and status facet",
		ServerTS:    extraGitWorkbenchServerTS,
		WebTS:       extraGitWorkbenchWebTS,
	},
	{
		ID:          "workspaces",
		PackageName: "@piggy/workspaces",
		Description: "Piggy workspace switcher palette action, shortcut help, and recent folder picker",
		ServerTS:    extraWorkspacesServerTS,
		WebTS:       extraWorkspacesWebTS,
	},
	{
		ID:          "export-md",
		PackageName: "@piggy/export-md",
		Description: "Piggy Durable conversation Markdown export palette action",
		ServerTS:    extraExportMDServerTS,
		WebTS:       extraExportMDWebTS,
	},
}

// ExtrasPlugins returns the 3 additive Piggy UX Chord plugin specifications in stable order.
func ExtrasPlugins() []CoreP4PluginSpec {
	out := make([]CoreP4PluginSpec, len(extrasPlugins))
	copy(out, extrasPlugins)
	return out
}

// ExtrasPluginNames returns the canonical package names of the 3 additive plugins in stable order.
func ExtrasPluginNames() []string {
	names := make([]string, len(extrasPlugins))
	for i, spec := range extrasPlugins {
		names[i] = spec.PackageName
	}
	return names
}

// SeedExtrasPlugins writes the 3 additive Piggy Chord plugins under root/<id>/.
// Built-in plugin source files are updated in place via writeFileIfChanged while
// preserving any extra files in the directory.
func SeedExtrasPlugins(root string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create builtin plugins root %s: %w", root, err)
	}
	for _, spec := range extrasPlugins {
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
// 1. @piggy/git-workbench
// ---------------------------------------------------------------------------

const extraGitWorkbenchServerTS = `import { bool, constant, defineFacet, local, str } from "@piggy/app/v1";

export const GitWorkbench = local("piggy.git-workbench.status", {
	version: 1,
	params: {},
	members: {
		apiPrefix: str(),
		stageSupported: bool(),
		commitSupported: bool(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(GitWorkbench, () => ({
		apiPrefix: constant("/api/workspace/git"),
		stageSupported: constant(true),
		commitSupported: constant(true),
		status: constant("ready"),
	}));
});
`

const extraGitWorkbenchWebTS = `import { defineFacet, getShell } from "@piggy/app/v1/web";

export default defineFacet(() => {
	const shell = getShell();
	const unregAction = shell.registerPaletteAction({
		id: "open-git-diff",
		label: "Open Git Diff & Commit",
		category: "Workspace",
		shortcut: "Cmd+G",
		keywords: "git commit stage diff status workbench",
		run: () => {
			window.dispatchEvent(
				new CustomEvent("piggy:navigate", {
					detail: { route: "coding", tab: "diff" },
				})
			);
		},
	});
	const unregShortcut = shell.registerShortcutHelp(
		"Workspace",
		"Cmd+G",
		"Open Git Diff & Commit"
	);
	return () => {
		unregAction();
		unregShortcut();
	};
});
`

// ---------------------------------------------------------------------------
// 2. @piggy/workspaces
// ---------------------------------------------------------------------------

const extraWorkspacesServerTS = `import { bool, constant, defineFacet, local, str } from "@piggy/app/v1";

export const WorkspacesStatus = local("piggy.workspaces.status", {
	version: 1,
	params: {},
	members: {
		apiPrefix: str(),
		recentEnabled: bool(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(WorkspacesStatus, () => ({
		apiPrefix: constant("/api/workspace"),
		recentEnabled: constant(true),
		status: constant("ready"),
	}));
});
`

const extraWorkspacesWebTS = `import { defineFacet, getShell } from "@piggy/app/v1/web";

async function switchWorkspacePath(targetPath: string): Promise<void> {
	const trimmed = String(targetPath || "").trim();
	if (!trimmed) return;
	const shell = getShell();
	try {
		const res = await shell.apiFetch<any>("/api/workspace/select", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ path: trimmed }),
		});
		const nextCwd = typeof res?.cwd === "string" && res.cwd ? res.cwd : trimmed;
		window.dispatchEvent(
			new CustomEvent("piggy:workspace-changed", {
				detail: {
					cwd: nextCwd,
					recent: Array.isArray(res?.recent) ? res.recent : undefined,
				},
			})
		);
	} catch (err) {
		console.error("[piggy] workspace select failed:", err);
	}
}

async function openSwitchWorkspacePrompt(): Promise<void> {
	const shell = getShell();
	let recentList: Array<{ path?: string; name?: string }> = [];
	try {
		const res = await shell.apiFetch<any>("/api/workspace/recent");
		if (Array.isArray(res?.recent)) recentList = res.recent;
	} catch (_) {}
	const recentHint =
		recentList.length > 0
			? "\n\nRecent workspaces:\n" +
			  recentList
					.slice(0, 8)
					.map((r, i) => String(i + 1) + ". " + (r.path || r.name || ""))
					.join("\n") +
			  "\n\nEnter a folder path or recent number:"
			: "\n\nEnter a workspace folder path:";
	const raw = window.prompt("Switch Workspace" + recentHint, shell.getState().cwd || "");
	if (raw === null) return;
	const trimmed = raw.trim();
	if (!trimmed) return;
	const idx = Number(trimmed);
	if (
		Number.isInteger(idx) &&
		idx >= 1 &&
		idx <= recentList.length &&
		recentList[idx - 1]?.path
	) {
		await switchWorkspacePath(String(recentList[idx - 1].path));
		return;
	}
	await switchWorkspacePath(trimmed);
}

export default defineFacet(() => {
	const shell = getShell();
	const unregAction = shell.registerPaletteAction({
		id: "switch-workspace",
		label: "Switch Workspace...",
		category: "Workspace",
		shortcut: "Cmd+O",
		keywords: "folder directory cwd project recent open",
		run: () => {
			void openSwitchWorkspacePrompt();
		},
	});
	const unregShortcut = shell.registerShortcutHelp(
		"Workspace",
		"Cmd+O",
		"Switch Workspace"
	);
	return () => {
		unregAction();
		unregShortcut();
	};
});
`

// ---------------------------------------------------------------------------
// 3. @piggy/export-md
// ---------------------------------------------------------------------------

const extraExportMDServerTS = `import { bool, constant, defineFacet, local, str } from "@piggy/app/v1";

export const ExportMDStatus = local("piggy.export-md.status", {
	version: 1,
	params: {},
	members: {
		format: str(),
		durableSupported: bool(),
		status: str(),
	},
});

export default defineFacet((host) => {
	host.serve(ExportMDStatus, () => ({
		format: constant("md"),
		durableSupported: constant(true),
		status: constant("ready"),
	}));
});
`

const extraExportMDWebTS = `import { defineFacet, getShell } from "@piggy/app/v1/web";

function exportCurrentDurableMarkdown(): void {
	const shell = getShell();
	const convId = shell.getState().activeDurableId;
	if (!convId) {
		shell.setState({ lastApplyMessage: "No active durable conversation to export." });
		return;
	}
	const url =
		"/api/durable/conversations/" +
		encodeURIComponent(convId) +
		"/export?format=md";
	const a = document.createElement("a");
	a.href = url;
	a.download = "conversation-" + convId + ".md";
	a.style.display = "none";
	document.body.appendChild(a);
	a.click();
	a.remove();
}

export default defineFacet(() => {
	const shell = getShell();
	const unregAction = shell.registerPaletteAction({
		id: "export-durable-md",
		label: "Export Current Durable (.md)",
		category: "Session",
		keywords: "markdown download conversation save durable export",
		run: () => {
			exportCurrentDurableMarkdown();
		},
	});
	return () => {
		unregAction();
	};
});
`
