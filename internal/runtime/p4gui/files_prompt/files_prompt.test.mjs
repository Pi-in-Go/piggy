import { describe, expect, test, beforeEach } from "bun:test";
import { createTestDOM } from "../dom_test_helper.mjs";
import { createAnswerRunner, renderAnswered, renderHeldPart } from "./answer.ts";
import { AttachSendError, createComposerAttacher, whyAttachFailed } from "./attach.ts";
import { renderCrumbs, shortened, stepsOf } from "./crumbs.ts";
import { renderFilePane, renderFilePreview, renderFileView } from "./file_view.ts";
import { createFoldersManager, renderFilesPane, renderFilesRows, renderFilesTree, renderPicker } from "./files_browser.ts";
import {
  extractAtTrigger,
  matchFileMentions,
  matchPartyMentions,
  renderMentionChip,
  renderMentionsPanel,
} from "./mentions.ts";
import {
  completeSkillMentions,
  completeSlashTemplates,
  extractSlashTemplateTrigger,
  renderAgentsFilesMake,
  renderAgentsFilesSettings,
  renderInstructionsSettings,
  renderSkillsSettings,
  renderTemplatesSettings,
} from "./prompt_forms.ts";
import { formatSize, isSafeMediaOrLinkUrl, matchingSkills, matchingTemplates, offered } from "./types.ts";
import { createUploadsManager, renderUploadCard } from "./upload_card.ts";
import { createViewerRegistry, PDF_VIEWER } from "./viewers.ts";

function makeMockFilesClient(overrides = {}) {
  const tree = {
    "/home/user": [
      { name: "src", path: "/home/user/src", kind: "directory", size: 0 },
      { name: "README.md", path: "/home/user/README.md", kind: "file", size: 120 },
      { name: "index.html", path: "/home/user/index.html", kind: "file", size: 512 },
      { name: "song.mp3", path: "/home/user/song.mp3", kind: "file", size: 2048 },
      { name: "clip.mp4", path: "/home/user/clip.mp4", kind: "file", size: 4096 },
      { name: "doc.pdf", path: "/home/user/doc.pdf", kind: "file", size: 8192 },
    ],
    "/home/user/src": [
      { name: "app.ts", path: "/home/user/src/app.ts", kind: "file", size: 300 },
    ],
  };
  return {
    async home() {
      return "/home/user";
    },
    async info(path) {
      if (tree[path]) return { name: path.split("/").pop() || "/", path, kind: "directory", size: 0 };
      const all = Object.values(tree).flat();
      const found = all.find((e) => e.path === path);
      if (!found) throw new Error("Not found");
      return found;
    },
    async entries(path) {
      return { entries: tree[path] || [] };
    },
    async read(path) {
      return { kind: "text", text: `content of ${path}` };
    },
    async downloadUrl(path) {
      return `/api/workspace/file/download?path=${encodeURIComponent(path)}`;
    },
    async pageUrl(path) {
      return `/api/workspace/file/download?path=${encodeURIComponent(path)}`;
    },
    async attach(file, onProgress) {
      onProgress(file.size, file.size);
      return { path: `/home/user/.pi/uploads/${file.name}`, name: file.name };
    },
    ...overrides,
  };
}

const flush = () => new Promise((r) => setTimeout(r, 10));

describe("files_prompt GUI components", () => {
  beforeEach(() => {
    createTestDOM();
  });

  test("formatSize and URL safety guards", () => {
    expect(formatSize(21)).toBe("21 B");
    expect(formatSize(1500)).toBe("1.5 KB");
    expect(isSafeMediaOrLinkUrl("/api/workspace/file/download?path=a.png")).toBe(true);
    expect(isSafeMediaOrLinkUrl("blob:https://local/123", true)).toBe(true);
    expect(isSafeMediaOrLinkUrl("javascript:alert(1)", true)).toBe(false);
    expect(isSafeMediaOrLinkUrl("//evil.example/x", true)).toBe(false);
    expect(isSafeMediaOrLinkUrl("data:text/html,<script>", true)).toBe(false);
  });

  test("answer runner cancels stale responses and renders loading/failed/done", async () => {
    const runner = createAnswerRunner();
    const seen = [];
    let resolveFirst;
    runner.start(
      () => new Promise((res) => { resolveFirst = res; }),
      (a) => seen.push(a),
    );
    runner.start(async () => "second", (a) => seen.push(a));
    resolveFirst("first");
    await flush();
    expect(seen[seen.length - 1]).toEqual({ kind: "done", value: "second" });

    const host = document.createElement("div");
    renderAnswered(host, { kind: "failed", error: new Error("boom") }, () => {});
    expect(host.querySelector("[role=alert]")?.textContent).toBe("boom");

    renderHeldPart(host, { kind: "refused", error: new Error("denied") }, () => {});
    expect(host.querySelector("[data-files-refused]")?.textContent).toBe("denied");
  });

  test("crumbs shorten home path and navigate on click", () => {
    expect(shortened("/home/user/src", "/home/user")).toBe("~/src");
    expect(stepsOf("/home/user/src/lib", "/home/user").map((s) => s.name)).toEqual(["~", "src", "lib"]);

    const visited = [];
    const nav = renderCrumbs("/home/user/src/lib", "/home/user", (p) => visited.push(p));
    expect(nav.querySelector("[aria-current=location]")?.textContent).toBe("lib");
    const srcBtn = nav.querySelector('[data-files-crumb="/home/user/src"]');
    srcBtn.click();
    expect(visited).toEqual(["/home/user/src"]);
  });

  test("files tree expands folders, navigates crumbs, and opens files", async () => {
    const files = makeMockFilesClient();
    const opened = [];
    const navigated = [];
    const host = document.createElement("div");
    renderFilesPane(host, {
      held: { kind: "ready", files },
      path: "/home/user",
      home: "/home/user",
      onOpenFile: (p) => opened.push(p),
      onNavigate: (f) => navigated.push(f),
    });
    await flush();

    const toggle = host.querySelector('[data-files-toggle="/home/user/src"]');
    expect(toggle).not.toBeNull();
    toggle.click();
    await flush();

    const appFile = host.querySelector('[data-files-entry="app.ts"]');
    expect(appFile).not.toBeNull();
    appFile.click();
    expect(opened).toEqual(["/home/user/src/app.ts"]);

    const filesRowsHost = document.createElement("div");
    const folders = createFoldersManager(files);
    const uploads = createUploadsManager(files);
    renderFilesRows(filesRowsHost, {
      folder: "/home/user",
      folders,
      uploads,
      onOpen: (e) => opened.push(e.path),
      onUpload: () => {},
    });
    await flush();
    expect(filesRowsHost.querySelector('[data-files-upload-here="/home/user"]')).not.toBeNull();
    expect(filesRowsHost.querySelector('[data-files-entry="README.md"]')).not.toBeNull();
  });

  test("files picker filters entries and picks folder or file", async () => {
    const files = makeMockFilesClient();
    let picked = null;
    const host = document.createElement("div");
    renderPicker(host, {
      held: { kind: "ready", files },
      pick: "folder",
      start: "/home/user",
      onPick: (p) => { picked = p; },
    });
    await flush();
    host.querySelector("[data-files-use]").click();
    expect(picked).toBe("/home/user");

    let pickedFile = null;
    const fileHost = document.createElement("div");
    renderPicker(fileHost, {
      held: { kind: "ready", files },
      pick: "file",
      start: "/home/user",
      onPick: (p) => { pickedFile = p; },
    });
    await flush();
    const filter = fileHost.querySelector("[data-files-filter]");
    filter.value = "readme";
    filter.dispatchEvent(new Event("input"));
    const readmeRow = fileHost.querySelector('[data-files-entry="README.md"]');
    expect(readmeRow).not.toBeNull();
    readmeRow.click();
    expect(pickedFile).toBe("/home/user/README.md");
  });

  test("file viewer switches between page and text viewers, supports media & pdf", async () => {
    const files = makeMockFilesClient();
    const registry = createViewerRegistry();

    const htmlHost = document.createElement("div");
    renderFileView(htmlHost, {
      files,
      entry: { name: "index.html", path: "/home/user/index.html", kind: "file", size: 512 },
      place: "pane",
      registry,
    });
    await flush();
    expect(htmlHost.querySelector("[data-files-page]")?.getAttribute("sandbox")).toBe("");
    const textTab = htmlHost.querySelector('[data-files-viewer="pi.files.text"]');
    expect(textTab).not.toBeNull();
    textTab.click();
    await flush();
    expect(htmlHost.querySelector("[data-files-text]")?.textContent).toContain("content of /home/user/index.html");

    const audioHost = document.createElement("div");
    renderFileView(audioHost, {
      files,
      entry: { name: "song.mp3", path: "/home/user/song.mp3", kind: "file", size: 2048 },
      place: "inline",
      registry,
    });
    await flush();
    expect(audioHost.querySelector("[data-files-audio]")?.getAttribute("src")).toContain("song.mp3");

    const videoHost = document.createElement("div");
    renderFileView(videoHost, {
      files,
      entry: { name: "clip.mp4", path: "/home/user/clip.mp4", kind: "file", size: 4096 },
      place: "pane",
      registry,
    });
    await flush();
    expect(videoHost.querySelector("[data-files-video]")?.getAttribute("src")).toContain("clip.mp4");

    const previewHost = document.createElement("div");
    renderFilePreview(previewHost, { files, path: "/home/user/README.md", registry });
    expect(previewHost.children.length).toBe(0);

    const pdfHost = document.createElement("div");
    const prevNav = globalThis.navigator;
    globalThis.navigator = { pdfViewerEnabled: false };
    let pdfStatus = null;
    PDF_VIEWER.render(
      pdfHost,
      { name: "doc.pdf", path: "/home/user/doc.pdf", size: 8192, text: async () => undefined, url: async () => "/x", page: async () => "/x" },
      "pane",
      (s) => { pdfStatus = s; },
    );
    expect(pdfStatus?.kind).toBe("failed");
    globalThis.navigator = prevNav;

    const folderPaneHost = document.createElement("div");
    let openedFolder = null;
    renderFilePane(folderPaneHost, {
      held: { kind: "ready", files },
      path: "/home/user/src",
      onOpenFolder: (f) => { openedFolder = f; },
    });
    await flush();
    folderPaneHost.querySelector("[data-files-show-folder]")?.click();
    expect(openedFolder).toBe("/home/user/src");
  });

  test("upload card renders sending progress, asking replace, and failed retry states", () => {
    const actions = { replaced: 0, retried: 0, cancelled: 0 };
    const handlers = {
      onReplace: () => actions.replaced++,
      onRetry: () => actions.retried++,
      onCancel: () => actions.cancelled++,
    };

    const sending = renderUploadCard(
      { id: 1, name: "a.bin", folder: "/", size: 1000, state: { kind: "sending", sent: 400 } },
      handlers,
    );
    expect(sending.querySelector("progress")?.getAttribute("value")).toBe("400");

    const asking = renderUploadCard(
      { id: 2, name: "b.txt", folder: "/", size: 100, state: { kind: "asking" } },
      handlers,
    );
    asking.querySelector("[data-files-replace]").click();
    expect(actions.replaced).toBe(1);

    const failed = renderUploadCard(
      { id: 3, name: "c.txt", folder: "/", size: 100, state: { kind: "failed", error: "Network error" } },
      handlers,
    );
    expect(failed.querySelector("[role=alert]")?.textContent).toBe("Network error");
    failed.querySelector("[data-files-retry]").click();
    failed.querySelector("[data-files-cancel]").click();
    expect(actions.retried).toBe(1);
    expect(actions.cancelled).toBe(1);
  });

  test("composer attacher maps upload failures and landed file mention", async () => {
    expect(whyAttachFailed(new AttachSendError(0))).toBe("connection lost");
    expect(whyAttachFailed(new AttachSendError(403))).toBe("you may not upload to this machine");
    expect(whyAttachFailed(new AttachSendError(502))).toBe("the machine answered 502");

    const attacher = createComposerAttacher(makeMockFilesClient(), "local");
    const res = await attacher.upload({ name: "note.md", size: 42 }, () => {});
    expect(res.kind).toBe("landed");
    expect(res.mention.type).toBe("file");
    expect(res.mention.label).toBe("note.md");
  });

  test("mentions trigger, file/party/skill completion, chip rendering, and expand panel", async () => {
    expect(extractAtTrigger("hello @Anna Smith", 17)).toEqual({ query: "Anna Smith", start: 6, end: 17 });
    expect(extractAtTrigger("a @one two three four", 21)).toBeNull();

    const fileItems = matchFileMentions("src/a", ["src/app.ts", ".env", "docs/readme.md"]);
    expect(fileItems[0].label).toBe("src/app.ts");

    const partyItems = matchPartyMentions(
      "p",
      [
        { party: { kind: "agent", session: "s1" }, name: "" },
        { party: { kind: "person", person: "p1" }, name: "Paula" },
      ],
      { workspace: "w1", session: "s1" },
    );
    expect(partyItems[0].label).toBe("pi");
    expect(partyItems[1].label).toBe("Paula");

    const chip = renderMentionChip("party", "pi", { kind: "agent", session: "s1" });
    expect(chip.getAttribute("data-mention-type")).toBe("party");
    expect(chip.getAttribute("title")).toBe("pi · agent");

    const inserted = [];
    const panelHost = document.createElement("div");
    renderMentionsPanel(panelHost, {
      items: fileItems,
      onInsert: (item) => inserted.push(item.label),
      onExpand: async (txt) => ({ text: `expanded:${txt}` }),
    });
    panelHost.querySelector('[data-mention-item="file:local:src/app.ts"]').click();
    expect(inserted).toEqual(["src/app.ts"]);
    expect(panelHost.querySelectorAll("[data-chip-kind=mention]").length).toBe(1);

    const qInput = panelHost.querySelector("[data-mentions-query]");
    qInput.value = "@src/app.ts";
    panelHost.querySelector("[data-mentions-expand-btn]").click();
    await flush();
    expect(panelHost.querySelector("[data-mentions-expanded]")?.textContent).toBe("expanded:@src/app.ts");
  });

  test("prompt forms toggle switches, filter offered skills/templates, and autosave instructions", async () => {
    const promptCtx = {
      agentsFiles: [
        { path: "AGENTS.md", source: "workingFolder" },
        { path: "~/.pi/AGENTS.md", source: "machineGlobal" },
      ],
      skills: [
        { name: "review", description: "Code review helper", path: ".pi/skills/review/SKILL.md", source: "project" },
        { name: "review", description: "User review helper", path: "~/.pi/skills/review/SKILL.md", source: "user" },
      ],
      skippedSkills: [{ path: ".pi/skills/nodata/SKILL.md", source: "project" }],
      templates: [
        { name: "fix", description: "Fix bug", argumentHint: "<issue>", path: ".pi/prompts/fix.md", source: "project" },
        { name: "fix", description: "User fix", path: "~/.pi/prompts/fix.md", source: "user" },
      ],
    };

    expect(offered(promptCtx.skills, { user: true, project: true }).offered.length).toBe(1);
    expect(offered(promptCtx.skills, { user: true, project: false }).offered[0].source).toBe("user");
    expect(completeSkillMentions("rev", promptCtx)[0].label).toBe("review");
    expect(extractSlashTemplateTrigger("/fi", 3)).toEqual({ query: "fi", start: 0, end: 3 });
    expect(completeSlashTemplates("fi", promptCtx)[0].insert).toBe("/fix ");
    expect(matchingSkills(promptCtx.skills, { user: true, project: true }, "helper").length).toBe(1);
    expect(matchingTemplates(promptCtx.templates, { user: true, project: true }, "bug").length).toBe(1);

    let agentsSaved = null;
    const agentsHost = document.createElement("div");
    renderAgentsFilesSettings(agentsHost, {
      context: promptCtx,
      onSave: (s) => { agentsSaved = s; },
    });
    expect(agentsHost.querySelector("[data-agents-files-files]")?.textContent).toContain("AGENTS.md");
    const globalRow = agentsHost.querySelector('[data-agents-files-switch="machineGlobal"]');
    const globalCb = globalRow.querySelector("input");
    globalCb.checked = false;
    globalCb.dispatchEvent(new Event("change"));
    expect(agentsSaved.machineGlobal).toBe(false);
    expect(agentsHost.querySelector("[data-agents-files-files]")?.textContent).not.toContain("~/.pi/AGENTS.md");

    let makeVal = null;
    const makeHost = document.createElement("div");
    renderAgentsFilesMake(makeHost, { onChange: (v) => { makeVal = v; } });
    expect(makeVal.workingFolder).toBe(true);

    const skillsHost = document.createElement("div");
    renderSkillsSettings(skillsHost, { context: promptCtx });
    expect(skillsHost.querySelectorAll("[data-skills-skill]").length).toBe(1);
    expect(skillsHost.querySelectorAll("[data-skills-skipped]").length).toBe(2);

    const tmplHost = document.createElement("div");
    renderTemplatesSettings(tmplHost, {
      context: promptCtx,
      onFillTemplate: async () => ({ text: "Filled template!" }),
    });
    expect(tmplHost.querySelectorAll("[data-templates-template]").length).toBe(1);
    expect(tmplHost.querySelectorAll("[data-templates-skipped]").length).toBe(1);
    tmplHost.querySelector('[data-template-preview="fix"]').click();
    await flush();
    expect(tmplHost.querySelector("[data-template-preview-text]")?.textContent).toBe("Filled template!");

    let savedInstructions = "";
    const instHost = document.createElement("div");
    renderInstructionsSettings(instHost, {
      text: "Initial",
      debounceMs: 15,
      onSave: async (t) => { savedInstructions = t; },
    });
    instHost.querySelector("[data-instructions-text]").click();
    const area = instHost.querySelector("[data-instructions-editor]");
    area.value = "Updated instructions";
    area.dispatchEvent(new Event("input"));
    await new Promise((r) => setTimeout(r, 40));
    expect(savedInstructions).toBe("Updated instructions");
    expect(instHost.querySelector("[data-instructions-saving]")?.textContent).toBe("Saved");
  });

  test("files tree drag and drop dispatches dropped files", async () => {
    const files = makeMockFilesClient();
    const folders = createFoldersManager(files);
    const uploads = createUploadsManager(files);
    let dropped = null;
    const host = document.createElement("div");
    renderFilesTree(host, {
      root: "/home/user",
      folders,
      uploads,
      expanded: new Set(),
      onExpandedChange: () => {},
      onOpen: () => {},
      onUpload: () => {},
      onFilesDropped: (fl, folder) => { dropped = { count: fl.length, folder }; },
    });
    await flush();
    const section = host.querySelector("[data-files-drop]");
    const dropEv = new Event("drop");
    dropEv.dataTransfer = { files: [{ name: "x.txt", size: 5 }] };
    section.dispatchEvent(dropEv);
    expect(dropped).toEqual({ count: 1, folder: "/home/user" });
  });
});
