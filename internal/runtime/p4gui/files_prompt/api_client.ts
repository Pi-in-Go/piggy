// Server API adapter bridging PiggyShell.apiFetch/fetchResponse to FilesClient, Mentions, and Prompt APIs.
// Wired endpoints:
// - /api/workspace/files, /api/workspace/file, /api/workspace/file/download
// - /api/files/index, /api/files/complete, /api/files/viewer-pick
// - /api/mentions/complete, /api/mentions/expand
// - /api/p4/prompt/context, /api/p4/prompt/template-fill

import type {
  FileEntry,
  FilesClient,
  FilesCursor,
  FilesPage,
  MentionItem,
  PromptContextData,
  ShellLike,
} from "./types.ts";
import { baseNameOf, workspaceDownloadUrl } from "./types.ts";

export function createShellFilesClient(shell: ShellLike, cwdOverride?: string): FilesClient {
  const cwd = () => cwdOverride || shell.getState?.()?.cwd || "";

  const api = async <T = any>(path: string, opts?: RequestInit): Promise<T> => {
    if (shell.apiFetch) return shell.apiFetch<T>(path, opts);
    throw new Error("API client unavailable");
  };

  const toEntry = (raw: any): FileEntry => {
    const p = String(raw?.path ?? raw?.name ?? "");
    const name = raw?.name ? String(raw.name) : baseNameOf(p);
    const kind =
      raw?.isDir || raw?.kind === "directory" || raw?.kind === "dir"
        ? "directory"
        : raw?.kind === "symlink"
          ? "symlink"
          : "file";
    return { name, path: p, kind, size: Number(raw?.size ?? 0) };
  };

  const listDir = async (dir: string, _after?: FilesCursor, signal?: AbortSignal): Promise<FilesPage> => {
    const params = new URLSearchParams();
    if (cwd()) params.set("cwd", cwd());
    if (dir && dir !== ".") params.set("dir", dir);
    try {
      const res = await api<any>(`/api/files/index?${params.toString()}`, { signal });
      const entries = Array.isArray(res?.files) ? res.files.map(toEntry) : [];
      return { entries };
    } catch {
      const fallback = await api<any>(`/api/workspace/files${cwd() ? `?cwd=${encodeURIComponent(cwd())}` : ""}`, { signal });
      const rawFiles: any[] = Array.isArray(fallback?.files) ? fallback.files : [];
      const entries = rawFiles.map((f) =>
        typeof f === "string" ? { name: baseNameOf(f), path: f, kind: "file" as const, size: 0 } : toEntry(f),
      );
      return { entries };
    }
  };

  return {
    async home() {
      return cwd() || ".";
    },
    async info(path, signal) {
      const params = new URLSearchParams({ path });
      if (cwd()) params.set("cwd", cwd());
      const picked = await api<any>(`/api/files/viewer-pick?${params.toString()}`, { signal });
      return {
        name: baseNameOf(picked?.path || path),
        path: String(picked?.path || path),
        kind: picked?.classification?.kind === "directory" ? "directory" : "file",
        size: Number(picked?.size ?? 0),
      };
    },
    entries: listDir,
    async read(path, signal) {
      const params = new URLSearchParams({ path });
      if (cwd()) params.set("cwd", cwd());
      const preview = await api<any>(`/api/workspace/file?${params.toString()}`, { signal });
      if (preview?.binary) return { kind: "binary" };
      return { kind: "text", text: String(preview?.content ?? "") };
    },
    async downloadUrl(path) {
      return workspaceDownloadUrl(path, cwd() || undefined);
    },
    async pageUrl(path) {
      return workspaceDownloadUrl(path, cwd() || undefined);
    },
    async search(query, dir, signal) {
      const params = new URLSearchParams();
      if (cwd()) params.set("cwd", cwd());
      if (dir) params.set("dir", dir);
      if (query) params.set("q", query);
      const res = await api<any>(`/api/files/index?${params.toString()}`, { signal });
      return Array.isArray(res?.files) ? res.files.map(toEntry) : [];
    },
    async complete(prefix, dir, signal) {
      const params = new URLSearchParams();
      if (cwd()) params.set("cwd", cwd());
      if (dir) params.set("dir", dir);
      if (prefix) params.set("prefix", prefix);
      const res = await api<any>(`/api/files/complete?${params.toString()}`, { signal });
      return Array.isArray(res?.entries) ? res.entries.map(toEntry) : [];
    },
    async upload(file, _folder, onProgress) {
      if (!shell.uploadAttachment) throw new Error("Upload unavailable");
      const res = await shell.uploadAttachment(file, {
        onProgress: (pct) => onProgress(Math.round(((file.size || 100) * pct) / 100), file.size || 100),
      });
      return { path: res.path };
    },
    async attach(file, onProgress) {
      if (!shell.uploadAttachment) throw new Error("Attach unavailable");
      const res = await shell.uploadAttachment(file, {
        onProgress: (pct) => onProgress(Math.round(((file.size || 100) * pct) / 100), file.size || 100),
      });
      return { path: res.path, name: res.name };
    },
  };
}

export async function fetchMentionCompletions(
  shell: ShellLike,
  query: string,
  cwdOverride?: string,
): Promise<readonly MentionItem[]> {
  if (!shell.apiFetch) return [];
  const cwd = cwdOverride || shell.getState?.()?.cwd || "";
  const params = new URLSearchParams();
  if (cwd) params.set("cwd", cwd);
  if (query) params.set("q", query);
  const res = await shell.apiFetch<any>(`/api/mentions/complete?${params.toString()}`);
  const items: any[] = Array.isArray(res?.items) ? res.items : [];
  return items.map((it, idx) => ({
    key: String(it?.key ?? `item:${idx}`),
    type: String(it?.hint ?? "file"),
    label: String(it?.label ?? it?.typed ?? ""),
    typed: it?.typed ? String(it.typed) : undefined,
    hint: it?.hint ? String(it.hint) : undefined,
    subject: it?.subject ?? {},
    iconKind:
      it?.hint === "party"
        ? "person"
        : String(it?.label ?? "").endsWith("/")
          ? "folder"
          : "file",
    score: Number(it?.score ?? 1),
  }));
}

export async function expandMentionsText(
  shell: ShellLike,
  text: string,
  cwdOverride?: string,
): Promise<{ readonly text: string; readonly tokens?: readonly any[] }> {
  if (!shell.apiFetch) return { text };
  const cwd = cwdOverride || shell.getState?.()?.cwd || "";
  const res = await shell.apiFetch<any>("/api/mentions/expand", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ text, mentions: [], cwd: cwd || undefined }),
  });
  return {
    text: String(res?.text ?? text),
    tokens: Array.isArray(res?.tokens) ? res.tokens : [],
  };
}

export async function fetchPromptContext(shell: ShellLike, cwdOverride?: string): Promise<PromptContextData> {
  if (!shell.apiFetch) return { agentsFiles: [], skills: [], templates: [] };
  const cwd = cwdOverride || shell.getState?.()?.cwd || "";
  const params = new URLSearchParams();
  if (cwd) params.set("cwd", cwd);
  const res = await shell.apiFetch<any>(`/api/p4/prompt/context?${params.toString()}`);
  return {
    dir: res?.dir ? String(res.dir) : undefined,
    agentsFiles: Array.isArray(res?.agentsFiles) ? res.agentsFiles : [],
    skills: Array.isArray(res?.skills) ? res.skills : [],
    skippedSkillCount: Number(res?.skippedSkills ?? 0),
    templates: Array.isArray(res?.templates) ? res.templates : [],
  };
}

export async function fillPromptTemplate(
  shell: ShellLike,
  templatePath: string,
  args = "",
  cwdOverride?: string,
): Promise<{ readonly text: string }> {
  if (!shell.apiFetch) return { text: "" };
  const cwd = cwdOverride || shell.getState?.()?.cwd || "";
  const res = await shell.apiFetch<any>("/api/p4/prompt/template-fill", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ cwd: cwd || undefined, template: templatePath, args }),
  });
  return { text: String(res?.text ?? "") };
}
