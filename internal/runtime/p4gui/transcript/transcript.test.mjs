import { beforeEach, describe, expect, test } from "bun:test";
import { createTestDOM } from "../dom_test_helper.mjs";
import { createAnswerMarkdown } from "./answer-markdown.ts";
import { createAttachDropZone } from "./attach-drop.ts";
import { createAttacherRegistry } from "./attachers.ts";
import { createComposerButtons } from "./composer-buttons.ts";
import { createDetailPicker } from "./detail-picker.ts";
import { createConversationFigures, sumUsageLedger } from "./figures.ts";
import { renderMarkerRow } from "./rows/marker-row.ts";
import { renderNestedRow } from "./rows/nested-row.ts";
import { renderResultsRow } from "./rows/results-row.ts";
import { renderRow } from "./rows/row-view.ts";
import { renderStepRow } from "./rows/step-row.ts";
import { renderThoughtRow } from "./rows/thought-row.ts";
import { renderScriptDetail } from "./script-detail.ts";
import { createSendMenu } from "./send-menu.ts";
import { createSessionComposer } from "./session-composer.ts";
import { createSessionView, formatSessionRoute, parseSessionRoute } from "./session-view.ts";
import { createTimelineRoot } from "./stand-ins/timeline.ts";
import { createStepsView } from "./steps-view.ts";
import { ATTACH_MAX, safeUrl } from "./types.ts";
import { createUploadNotices } from "./upload-notices.ts";
import { createRevealsTracker, mountWrittenIn } from "./written-in.ts";

beforeEach(() => {
	createTestDOM();
});

describe("answer-markdown & answer-chips", () => {
	test("renders markdown blocks, safe links, code copy, and interactive mention chips", () => {
		const opened = [];
		const copied = [];
		let pathSub = null;
		let resolvedPath = undefined;
		const mentions = {
			where: "session-1",
			labels: new Map([
				["alice", { id: "u1", label: "alice", type: "person", subject: "person:alice" }],
			]),
			paths: {
				follow(p, changed) {
					pathSub = changed;
					return () => {
						pathSub = null;
					};
				},
				found() {
					return resolvedPath;
				},
			},
			onOpenMention(target) {
				opened.push(target);
			},
		};

		const md = createAnswerMarkdown({
			text: "# Heading\n\nHi @alice check src/app.ts and [bad](javascript:alert(1))\n\n```ts\nconst x = 1;\n```",
			writing: true,
			mentions,
			onCopy: (t) => copied.push(t),
		});

		const chip = md.el.querySelector("[data-mention-subject]");
		expect(chip).not.toBeNull();
		expect(chip.textContent).toBe("@alice");
		chip.click();
		expect(opened.length).toBe(1);
		expect(opened[0].subject).toBe("person:alice");

		// Unsafe javascript: URL must not render as an anchor
		expect(md.el.querySelector("a")).toBeNull();

		// Code copy button copies exact code
		const copyBtn = md.el.querySelector("[data-copy-code]");
		expect(copyBtn).not.toBeNull();
		copyBtn.click();
		expect(copied).toEqual(["const x = 1;"]);
		expect(copyBtn.textContent).toBe("Copied");

		// Path chip upgrades live when resolved
		resolvedPath = { id: "f1", label: "app.ts", type: "file", subject: "file:src/app.ts" };
		pathSub?.();
		const upgraded = md.el.querySelector('[data-mention-subject="file:src/app.ts"]');
		expect(upgraded).not.toBeNull();

		// Streaming last block attribute
		expect(md.el.dataset.writing).toBe("true");
		expect(md.el.querySelector("[data-streaming-block]")).not.toBeNull();
		md.update("Done.", false);
		expect(md.el.dataset.writing).toBe("false");
		md.dispose();
	});
});

describe("transcript rows", () => {
	test("thought row expands/collapses and reports shown timestamp", () => {
		const shown = [];
		const el = renderThoughtRow({
			entry: { id: "e1", role: "assistant", text: "", thinking: "Checking files first" },
			open: false,
			answeredAt: 1234,
			onShown: (ts) => shown.push(ts),
		});
		expect(shown).toEqual([1234]);
		const trigger = el.querySelector("[data-transcript-thought-row]");
		const panel = el.querySelector(".pg-tr-thought-panel");
		expect(trigger.getAttribute("aria-expanded")).toBe("false");
		expect(panel.hidden).toBe(true);
		trigger.click();
		expect(trigger.getAttribute("aria-expanded")).toBe("true");
		expect(panel.hidden).toBe(false);
		expect(panel.textContent).toBe("Checking files first");
	});

	test("step row toggles detail, displays failure extra, and fires onOpenSteps", () => {
		const opened = [];
		const el = renderStepRow(
			{
				toolCall: "tc-1",
				name: "bash",
				kind: "call",
				args: { command: "go test ./..." },
				error: "exit status 1",
				status: "error",
			},
			{
				session: "s1",
				conversation: "c1",
				detail: 2,
				busy: false,
				onOpenSteps: (spot) => opened.push(spot),
			},
		);
		const btn = el.querySelector("[data-transcript-step-row]");
		expect(btn.dataset.status).toBe("error");
		expect(btn.textContent).toContain("Failed");
		btn.click();
		expect(opened).toEqual([{ conversation: "c1", run: "tc-1", step: "tc-1" }]);
		expect(btn.getAttribute("aria-expanded")).toBe("true");
		expect(el.querySelector("[data-step-detail]").textContent).toContain("exit status 1");
	});

	test("marker, nested, results, and generic row-view render expected states", () => {
		const markerActive = renderMarkerRow("compacted", true);
		expect(markerActive.textContent).toContain("Compacting context");
		expect(markerActive.dataset.active).toBe("true");

		const markerStopped = renderMarkerRow("stopped", false);
		expect(markerStopped.dataset.placement).toBe("start");
		expect(markerStopped.textContent).toContain("Stopped");

		const nested = renderNestedRow(
			{
				toolCall: "sc-1",
				name: "codemode",
				kind: "call",
				calls: [{ toolCall: "n1", name: "read", args: { path: "README.md" }, status: "done" }],
			},
			"n1",
		);
		expect(nested.dataset.transcriptShown).toBe("read");
		expect(nested.textContent).toContain("README.md");

		const results = renderResultsRow({
			calls: [{ toolCall: "r1", name: "write", kind: "call", output: "Wrote 42 bytes", status: "done" }],
			inline: true,
		});
		expect(results.dataset.placed).toBe("inline");
		expect(results.textContent).toContain("Wrote 42 bytes");

		const failedRow = renderRow(
			{ kind: "failed", key: "f1", entry: { id: "e9", role: "assistant", text: "", error: "boom" } },
			{ session: "s1", conversation: "c1", detail: 2, busy: false },
		);
		expect(failedRow.getAttribute("role")).toBe("alert");
		expect(failedRow.textContent).toContain("boom");
	});

	test("script-detail summarizes nested calls and failures", () => {
		const el = renderScriptDetail({
			call: {
				toolCall: "sc-9",
				name: "codemode",
				status: "error",
				output: "partial result",
				calls: [
					{ toolCall: "n1", name: "read", args: { path: "a.ts" }, status: "done" },
					{ toolCall: "n2", name: "bash", args: { command: "false" }, status: "error" },
				],
			},
		});
		expect(el.querySelector("[data-transcript-script-calls]").textContent).toBe("2 calls, 1 failed");
		expect(el.querySelectorAll("[data-transcript-nested]").length).toBe(2);
	});
});

describe("timeline & steps-view", () => {
	test("steps-view renders empty state and switches to multi-open accordion timeline", () => {
		const sv = createStepsView();
		expect(sv.el.textContent).toContain("Press a run");

		sv.setRun(
			{ conversation: "c1", run: "r1", step: "s2" },
			[
				{ kind: "thought", id: "s1", text: "Plan step" },
				{
					kind: "call",
					id: "s2",
					call: { toolCall: "s2", name: "bash", args: { command: "ls" }, output: "ok", status: "done" },
				},
			],
		);
		const items = sv.el.querySelectorAll("[data-timeline-item]");
		expect(items.length).toBe(2);
		const triggers = sv.el.querySelectorAll(".pg-tr-tl-trigger");
		expect(triggers[0].getAttribute("aria-expanded")).toBe("false");
		expect(triggers[1].getAttribute("aria-expanded")).toBe("true");
		triggers[0].click();
		expect(triggers[0].getAttribute("aria-expanded")).toBe("true");
		expect(triggers[1].getAttribute("aria-expanded")).toBe("true");

		const tl = createTimelineRoot();
		const item = tl.addItem({
			id: "t1",
			status: "running",
			icon: document.createTextNode("*"),
			title: document.createTextNode("Running"),
			panelContent: document.createTextNode("details"),
		});
		expect(item.isOpen()).toBe(false);
		item.trigger.click();
		expect(item.isOpen()).toBe(true);
		expect(tl.getOpenIds()).toEqual(["t1"]);
	});
});

describe("detail-picker & figures", () => {
	test("detail-picker switches level and rolls back on rejected save", async () => {
		let shouldFail = false;
		const seen = [];
		const picker = createDetailPicker({
			value: 2,
			async onChange(next) {
				if (shouldFail) throw new Error("network down");
				seen.push(next);
			},
		});
		const trigger = picker.el.querySelector("[data-preference-choice]");
		trigger.click();
		const opt4 = picker.el.querySelector('[data-preference-option="4"]');
		opt4.click();
		await Promise.resolve();
		await Promise.resolve();
		expect(picker.getValue()).toBe(4);
		expect(seen).toEqual([4]);

		shouldFail = true;
		trigger.click();
		const opt1 = picker.el.querySelector('[data-preference-option="1"]');
		opt1.click();
		await Promise.resolve();
		await Promise.resolve();
		expect(picker.getValue()).toBe(4);
		expect(picker.el.querySelector(".pg-tr-error-line").textContent).toContain("network down");
	});

	test("figures computes context/cache/cost and toggles detail popovers", () => {
		const spent = sumUsageLedger({
			models: {
				primary: {
					input: 2000,
					output: 500,
					cacheRead: 8000,
					cacheWrite: 0,
					cost: { input: 0.1, output: 0.2, cacheRead: 0.05, cacheWrite: 0, total: 0.35 },
				},
			},
			tools: {},
		});
		const figs = createConversationFigures({
			context: 10000,
			contextWindow: 128000,
			last: spent,
			spent,
		});
		expect(figs.el.textContent).toContain("10K/128K");
		expect(figs.el.textContent).toContain("CH 80%");
		expect(figs.el.textContent).toContain("<$1");

		const ctxBtn = figs.el.querySelector('[data-figure="context"]');
		const ctxPop = figs.el.querySelector('[data-figure-detail="context"]');
		expect(ctxPop.hidden).toBe(true);
		ctxBtn.click();
		expect(ctxPop.hidden).toBe(false);
		expect(ctxPop.querySelector("[data-figure-headline]").textContent).toBe("8% used");
		ctxBtn.click();
		expect(ctxPop.hidden).toBe(true);
	});
});

describe("composer, send-menu, attachments, upload-notices, attach-drop", () => {
	test("send-menu switches between steer and followUp modes", () => {
		const sent = [];
		const menu = createSendMenu({
			disabled: false,
			onSendAs: (m) => sent.push(m),
		});
		menu.el.querySelector("[data-composer-send-menu-toggle]").click();
		const queueItem = menu.el.querySelector('[data-composer-send-as="followUp"]');
		queueItem.click();
		expect(menu.getMode()).toBe("followUp");
		expect(sent).toEqual(["followUp"]);
		menu.sendBtn.click();
		expect(sent).toEqual(["followUp", "followUp"]);
	});

	test("attach-drop toggles scrim on file drag and hands files on drop", () => {
		const dropped = [];
		const zone = createAttachDropZone({
			content: document.createElement("div"),
			getAttach: () => (files) => dropped.push(...files),
		});
		const scrim = zone.el.querySelector("[data-attach-drop-scrim]");
		const dragEv = new Event("dragover", { cancelable: true });
		dragEv.dataTransfer = { types: ["Files"], dropEffect: "none" };
		zone.el.dispatchEvent(dragEv);
		expect(dragEv.defaultPrevented).toBe(true);
		expect(scrim.dataset.shown).toBe("true");

		const fakeFile = { name: "note.txt", size: 12, type: "text/plain" };
		const dropEv = new Event("drop", { cancelable: true });
		dropEv.dataTransfer = { types: ["Files"], files: [fakeFile] };
		zone.el.dispatchEvent(dropEv);
		expect(scrim.dataset.shown).toBeUndefined();
		expect(dropped).toEqual([fakeFile]);
	});

	test("upload-notices handles retry and dismiss callbacks", () => {
		let retried = 0;
		let dismissedFailed = 0;
		let dismissedLeft = 0;
		const notices = createUploadNotices({
			initial: {
				leftOut: ["huge.zip"],
				failed: [{ name: "crash.log", why: "connection lost" }],
			},
			onRetry: () => retried++,
			onDismissFailed: () => dismissedFailed++,
			onDismissLeftOut: () => dismissedLeft++,
		});
		expect(notices.el.textContent).toContain("huge.zip");
		expect(notices.el.textContent).toContain("crash.log didn't upload");
		notices.el.querySelector("[data-upload-retry]").click();
		notices.el.querySelector("[data-upload-dismiss-failed]").click();
		notices.el.querySelector("[data-upload-dismiss-left-out]").click();
		expect(retried).toBe(1);
		expect(dismissedFailed).toBe(1);
		expect(dismissedLeft).toBe(1);
	});

	test("attachers registry returns first registered active handler", () => {
		const reg = createAttacherRegistry();
		const h1 = { attach: () => {} };
		const h2 = { attach: () => {} };
		const off1 = reg.register("a", h1);
		reg.register("b", h2);
		expect(reg.current()).toBe(h1);
		off1();
		expect(reg.current()).toBe(h2);
	});

	test("composer-buttons collapses extra buttons into More menu on narrow viewports", () => {
		const makeBtn = (part) => ({
			part,
			slot: "controls",
			label: part,
			render(el) {
				const b = document.createElement("button");
				b.textContent = part;
				el.appendChild(b);
			},
		});
		const bar = createComposerButtons({
			slot: "controls",
			narrow: true,
			where: "s1",
			buttons: [makeBtn("one"), makeBtn("two"), makeBtn("three")],
			insert: () => {},
			focus: () => {},
		});
		expect(bar.querySelectorAll("[data-composer-part]").length).toBe(2);
		const moreBtn = bar.querySelector("[data-composer-more]");
		const popup = bar.querySelector("[data-composer-more-popup]");
		expect(moreBtn).not.toBeNull();
		expect(popup.hidden).toBe(true);
		moreBtn.click();
		expect(popup.hidden).toBe(false);
		expect(popup.textContent).toContain("three");
	});

	test("session-composer flags oversized files, handles quote, and submits", async () => {
		const sent = [];
		const comp = createSessionComposer({
			onSend: (p) => sent.push(p),
		});
		comp.setQuote({ messageId: "m1", text: "prior answer" });
		expect(comp.el.querySelector("[data-composer-quote]").hidden).toBe(false);

		await comp.attachFiles([{ name: "big.bin", size: ATTACH_MAX + 1, type: "application/octet-stream" }]);
		expect(comp.el.querySelector("[data-upload-left-out]").textContent).toContain("big.bin");

		comp.textarea.value = "hello world";
		comp.textarea.dispatchEvent(new Event("input"));
		comp.el.querySelector("[data-composer-send]").click();
		await Promise.resolve();
		expect(sent.length).toBe(1);
		expect(sent[0].text).toBe("hello world");
		expect(sent[0].quote.text).toBe("prior answer");
		expect(comp.getValue()).toBe("");
	});
});

describe("session-view & written-in", () => {
	test("session-view parses routes, renders empty/populated rows, quotes into composer, and marks read", () => {
		expect(parseSessionRoute(["~c", "sub-1", "extra"])).toEqual({ conversation: "sub-1", inner: ["extra"] });
		expect(formatSessionRoute("sub-1")).toEqual(["~c", "sub-1"]);

		const marked = [];
		const sv = createSessionView({
			session: "sess-1",
			conversation: "conv-1",
			rows: [],
			onShown: (ts) => marked.push(ts),
		});
		expect(sv.el.querySelector("[data-transcript-empty]")).not.toBeNull();

		sv.setRows([
			{ kind: "user", key: "u1", entry: { id: "u1", role: "user", text: "hi" } },
			{ kind: "answer", key: "a1", entry: { id: "a1", role: "assistant", text: "hello", answeredAt: 999 }, final: true, alone: false },
		]);
		expect(marked).toEqual([999]);
		sv.el.querySelector("[data-answer-quote]").click();
		expect(sv.composer.el.querySelector("[data-composer-quote]").textContent).toContain("hello");
	});

	test("written-in tracks active streaming reveals", () => {
		const reveals = createRevealsTracker();
		const w = mountWrittenIn({
			id: "msg-1",
			content: document.createTextNode("streaming"),
			complete: false,
			reveals,
		});
		expect(reveals.isWriting("msg-1")).toBe(true);
		w.complete();
		expect(reveals.isWriting("msg-1")).toBe(false);
		expect(w.el.dataset.revealing).toBe("false");
	});

	test("safeUrl and script-detail block protocol-relative and javascript URLs", () => {
		expect(safeUrl("//evil.com/x")).toBeNull();
		expect(safeUrl("javascript:alert(1)")).toBeNull();
		expect(safeUrl("/plugins/@piggy/gui-transcript/assets/ok.png")).toBe("/plugins/@piggy/gui-transcript/assets/ok.png");
		const detail = renderScriptDetail({
			call: {
				toolCall: "tc-xss",
				name: "code",
				args: "{}",
				status: "done",
				images: [
					{ src: "//evil.com/tracker.png", alt: "bad-proto-rel" },
					{ src: "javascript:alert(1)", alt: "bad-js" },
					{ src: "/assets/safe.png", alt: "ok" },
				],
			},
		});
		const imgs = detail.querySelectorAll("img");
		expect(imgs.length).toBe(1);
		expect(imgs[0].getAttribute("src")).toBe("/assets/safe.png");
	});
});
