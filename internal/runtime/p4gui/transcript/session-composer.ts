// Port of apps/p4/plugins/transcript/session-composer.tsx
// Full interactive session composer with attachments, upload notices, quote preview,
// send mode menu (Steer / Queue), Stop button, extension buttons, model picker button, and figures bar.

import { createComposerButtons } from "./composer-buttons.ts";
import { createConversationFigures, type FiguresSnapshot } from "./figures.ts";
import { createSendMenu } from "./send-menu.ts";
import {
	ATTACH_MAX,
	type AttachmentItem,
	type ComposerPartButton,
	formatFileSize,
	msg,
	type QuotePayload,
	type UploadFailure,
	type WhenBusy,
} from "./types.ts";
import { createUploadNotices } from "./upload-notices.ts";

export interface SessionComposerOptions {
	readonly where?: string;
	readonly placeholder?: string;
	readonly streaming?: boolean;
	readonly modelLabel?: string;
	readonly archivedSubagent?: boolean;
	readonly narrow?: boolean;
	readonly figures?: FiguresSnapshot;
	readonly partButtons?: readonly ComposerPartButton[];
	readonly onSend: (payload: {
		text: string;
		mode: WhenBusy;
		attachments: readonly AttachmentItem[];
		quote?: QuotePayload;
	}) => void | Promise<void>;
	readonly onStop?: () => void | Promise<void>;
	readonly onUpload?: (file: File) => Promise<AttachmentItem>;
	readonly onPickModel?: () => void;
}

export interface SessionComposerHandle {
	readonly el: HTMLElement;
	readonly textarea: HTMLTextAreaElement;
	readonly attachFiles: (files: File[]) => Promise<void>;
	readonly setQuote: (quote: QuotePayload | undefined) => void;
	readonly setStreaming: (streaming: boolean) => void;
	readonly setModelLabel: (label: string) => void;
	readonly setModelRefused: (name: string, reason: string | null) => void;
	readonly updateFigures: (snap: FiguresSnapshot) => void;
	readonly focus: () => void;
	readonly getValue: () => string;
}

export function createSessionComposer(opts: SessionComposerOptions): SessionComposerHandle {
	const root = document.createElement("div");
	root.className = "pg-tr-composer";
	root.dataset.sessionComposer = "";

	let streaming = Boolean(opts.streaming);
	let quote: QuotePayload | undefined;
	let attachments: AttachmentItem[] = [];
	let failedUploads: Array<{ file: File; failure: UploadFailure }> = [];
	let leftOutNames: string[] = [];

	// Status notices (archived subagent restore / model refusal)
	const statusNotices = document.createElement("div");
	if (opts.archivedSubagent) {
		const n = document.createElement("div");
		n.className = "pg-tr-notice";
		n.dataset.notice = "info";
		n.textContent = msg.restoresSubagent;
		statusNotices.appendChild(n);
	}

	const modelRefusal = document.createElement("div");
	modelRefusal.className = "pg-tr-notice";
	modelRefusal.dataset.semantic = "warning";
	modelRefusal.setAttribute("role", "alert");
	modelRefusal.hidden = true;

	const textarea = document.createElement("textarea");
	textarea.className = "pg-tr-textarea";
	textarea.setAttribute("aria-label", msg.message);
	textarea.setAttribute("placeholder", opts.placeholder ?? msg.placeholder);

	const focusComposer = () => textarea.focus();

	const uploadNotices = createUploadNotices({
		onRetry: () => {
			const retryFiles = failedUploads.map((f) => f.file);
			failedUploads = [];
			syncUploadNotices();
			if (retryFiles.length > 0) void attachFiles(retryFiles);
		},
		onDismissFailed: () => {
			failedUploads = [];
			syncUploadNotices();
		},
		onDismissLeftOut: () => {
			leftOutNames = [];
			syncUploadNotices();
		},
		onFocusComposer: focusComposer,
	});

	const syncUploadNotices = () => {
		uploadNotices.update({
			failed: failedUploads.map((f) => f.failure),
			leftOut: leftOutNames,
		});
	};

	const quoteWrap = document.createElement("div");
	quoteWrap.className = "pg-tr-quote-preview";
	quoteWrap.dataset.composerQuote = "";
	quoteWrap.hidden = true;
	const quoteTextEl = document.createElement("span");
	const quoteClearBtn = document.createElement("button");
	quoteClearBtn.type = "button";
	quoteClearBtn.className = "pg-tr-btn";
	quoteClearBtn.setAttribute("aria-label", msg.close);
	quoteClearBtn.textContent = "×";
	quoteClearBtn.addEventListener("click", () => setQuote(undefined));
	quoteWrap.append(quoteTextEl, quoteClearBtn);

	const fileChipsWrap = document.createElement("div");
	fileChipsWrap.className = "pg-tr-file-chips";
	fileChipsWrap.dataset.composerFiles = "";

	const renderFileChips = () => {
		fileChipsWrap.replaceChildren(
			...attachments.map((att) => {
				const chip = document.createElement("span");
				chip.className = "pg-tr-file-chip";
				chip.dataset.attachmentId = att.id;
				chip.dataset.status = att.status;
				const label = document.createElement("span");
				label.textContent =
					att.status === "uploading"
						? msg.uploading(att.name)
						: `${att.name} (${formatFileSize(att.size)})`;
				if (att.status === "failed" && att.error) {
					chip.setAttribute("title", msg.uploadFailedTip(att.error));
				}
				const rm = document.createElement("button");
				rm.type = "button";
				rm.className = "pg-tr-btn";
				rm.setAttribute("aria-label", `Remove ${att.name}`);
				rm.textContent = "×";
				rm.addEventListener("click", () => {
					attachments = attachments.filter((a) => a.id !== att.id);
					renderFileChips();
					syncSendDisabled();
				});
				chip.append(label, rm);
				return chip;
			}),
		);
	};

	const setQuote = (next: QuotePayload | undefined) => {
		quote = next;
		if (!next) {
			quoteWrap.hidden = true;
			quoteTextEl.textContent = "";
		} else {
			quoteWrap.hidden = false;
			quoteTextEl.textContent = `${msg.quotedShort} ${next.text}`;
		}
	};

	const attachFiles = async (files: File[]) => {
		const valid: File[] = [];
		const tooLarge: string[] = [];
		for (const file of files) {
			if (file.size > ATTACH_MAX) tooLarge.push(file.name);
			else valid.push(file);
		}
		if (tooLarge.length > 0) {
			leftOutNames = [...leftOutNames, ...tooLarge];
			syncUploadNotices();
		}
		for (const file of valid) {
			const tempId = `att-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
			if (!opts.onUpload) {
				attachments = [
					...attachments,
					{ id: tempId, name: file.name, size: file.size, mime: file.type, status: "ready" },
				];
				renderFileChips();
				syncSendDisabled();
				continue;
			}
			attachments = [
				...attachments,
				{ id: tempId, name: file.name, size: file.size, mime: file.type, status: "uploading" },
			];
			renderFileChips();
			try {
				const uploaded = await opts.onUpload(file);
				attachments = attachments.map((a) => (a.id === tempId ? { ...uploaded, status: "ready" } : a));
			} catch (err) {
				const why = err instanceof Error ? err.message : String(err);
				attachments = attachments.map((a) =>
					a.id === tempId ? { ...a, status: "failed", error: why } : a,
				);
				failedUploads.push({ file, failure: { id: tempId, name: file.name, why } });
				syncUploadNotices();
			}
			renderFileChips();
			syncSendDisabled();
		}
	};

	const sendMenu = createSendMenu({
		disabled: true,
		onSendAs: (mode) => {
			void submit(mode);
		},
		onFocusComposer: focusComposer,
	});

	const stopBtn = document.createElement("button");
	stopBtn.type = "button";
	stopBtn.className = "pg-tr-btn";
	stopBtn.dataset.composerStop = "";
	stopBtn.textContent = msg.stop;
	stopBtn.hidden = !streaming;
	stopBtn.addEventListener("click", () => {
		void opts.onStop?.();
	});

	const syncSendDisabled = () => {
		const hasContent = textarea.value.trim().length > 0 || attachments.some((a) => a.status === "ready");
		sendMenu.setDisabled(!hasContent);
	};

	const submit = async (mode: WhenBusy) => {
		const text = textarea.value.trim();
		const ready = attachments.filter((a) => a.status === "ready");
		if (!text && ready.length === 0) return;
		const sentQuote = quote;
		textarea.value = "";
		attachments = [];
		setQuote(undefined);
		renderFileChips();
		syncSendDisabled();
		await opts.onSend({ text, mode, attachments: ready, quote: sentQuote });
	};

	textarea.addEventListener("input", syncSendDisabled);
	textarea.addEventListener("keydown", (ev) => {
		if (ev.key === "Enter" && !ev.shiftKey) {
			ev.preventDefault();
			const mode: WhenBusy = ev.altKey ? "followUp" : sendMenu.getMode();
			void submit(mode);
		}
	});

	// Hidden file input triggered by Attach button
	const fileInput = document.createElement("input");
	fileInput.type = "file";
	fileInput.hidden = true;
	fileInput.setAttribute("multiple", "multiple");
	fileInput.addEventListener("change", () => {
		const files = fileInput.files ? Array.from(fileInput.files) : [];
		if (files.length > 0) void attachFiles(files);
		fileInput.value = "";
	});

	const attachBtn = document.createElement("button");
	attachBtn.type = "button";
	attachBtn.className = "pg-tr-btn";
	attachBtn.dataset.composerAttach = "";
	attachBtn.setAttribute("aria-label", msg.attach);
	attachBtn.textContent = "📎";
	attachBtn.addEventListener("click", () => fileInput.click());

	const insertText = (val: string) => {
		const prev = textarea.value;
		textarea.value = prev ? `${prev} ${val}` : val;
		syncSendDisabled();
	};

	const controlsExt = createComposerButtons({
		slot: "controls",
		buttons: opts.partButtons ?? [],
		where: opts.where ?? "session",
		narrow: opts.narrow,
		insert: insertText,
		focus: focusComposer,
	});

	const inputRow = document.createElement("div");
	inputRow.className = "pg-tr-composer-input-row";
	inputRow.append(textarea, controlsExt, stopBtn, sendMenu.el);

	const box = document.createElement("div");
	box.className = "pg-tr-composer-box";
	box.append(quoteWrap, fileChipsWrap, inputRow);

	// Footer: attach, model picker, footer extensions, and conversation figures
	const footerLeft = document.createElement("div");
	footerLeft.className = "pg-tr-composer-controls";
	const modelBtn = document.createElement("button");
	modelBtn.type = "button";
	modelBtn.className = "pg-tr-btn";
	modelBtn.dataset.composerModelPicker = "";
	modelBtn.textContent = opts.modelLabel ?? msg.pickModel;
	modelBtn.addEventListener("click", () => opts.onPickModel?.());

	const footerExt = createComposerButtons({
		slot: "footer",
		buttons: opts.partButtons ?? [],
		where: opts.where ?? "session",
		narrow: opts.narrow,
		insert: insertText,
		focus: focusComposer,
	});

	footerLeft.append(attachBtn, fileInput, modelBtn, footerExt);

	const figures = createConversationFigures(
		opts.figures ?? { context: 0, contextWindow: 128000 },
	);

	const footer = document.createElement("div");
	footer.className = "pg-tr-composer-footer";
	footer.append(footerLeft, figures.el);

	root.append(statusNotices, modelRefusal, uploadNotices.el, box, footer);

	return {
		el: root,
		textarea,
		attachFiles,
		setQuote,
		setStreaming(next) {
			streaming = next;
			stopBtn.hidden = !streaming;
		},
		setModelLabel(label) {
			modelBtn.textContent = label;
		},
		setModelRefused(name, reason) {
			if (!reason) {
				modelRefusal.hidden = true;
				modelRefusal.textContent = "";
			} else {
				modelRefusal.textContent = msg.modelRefused(name, reason);
				modelRefusal.hidden = false;
			}
		},
		updateFigures(snap) {
			figures.update(snap);
		},
		focus: focusComposer,
		getValue: () => textarea.value,
	};
}
