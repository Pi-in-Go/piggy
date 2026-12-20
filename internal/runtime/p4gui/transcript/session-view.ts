// Port of apps/p4/plugins/transcript/session-view.tsx
// Full session screen wrapping transcript rows, subagent header/bar, read-mark tracking,
// error notice banner, attach drop zone, and interactive session composer.

import { createAttachDropZone } from "./attach-drop.ts";
import { createRowCache } from "./rows/row-view.ts";
import { createSessionComposer, type SessionComposerHandle } from "./session-composer.ts";
import {
	type AnyRow,
	type AttachmentItem,
	type DetailLevel,
	msg,
	type QuotePayload,
	type TranscriptContextValue,
	type WhenBusy,
} from "./types.ts";

const CONVERSATION_SEGMENT = "~c";

export function parseSessionRoute(segments: readonly string[]): { conversation?: string; inner: string[] } | undefined {
	if (segments.length === 0) return { conversation: undefined, inner: [] };
	const [first, key, ...inner] = segments;
	if (first !== CONVERSATION_SEGMENT || !key) return undefined;
	return { conversation: key, inner };
}

export function formatSessionRoute(conversation?: string): string[] {
	return conversation ? [CONVERSATION_SEGMENT, conversation] : [];
}

export interface SessionViewOptions {
	readonly session: string;
	readonly conversation: string;
	readonly subagentTitle?: string;
	readonly subagentLocation?: string;
	readonly canSend?: boolean;
	readonly detail?: DetailLevel;
	readonly busy?: boolean;
	readonly rows?: readonly AnyRow[];
	readonly modelLabel?: string;
	readonly emptyText?: string;
	readonly error?: string;
	readonly onShown?: (answeredAt: number) => void;
	readonly onOpenSteps?: TranscriptContextValue["onOpenSteps"];
	readonly onSend?: (payload: {
		text: string;
		mode: WhenBusy;
		attachments: readonly AttachmentItem[];
		quote?: QuotePayload;
	}) => void | Promise<void>;
	readonly onStop?: () => void | Promise<void>;
	readonly onUpload?: (file: File) => Promise<AttachmentItem>;
	readonly onPickModel?: () => void;
	readonly onBackToMain?: () => void;
	readonly toolCards?: TranscriptContextValue["toolCards"];
	readonly entryRenderers?: TranscriptContextValue["entryRenderers"];
}

export interface SessionViewHandle {
	readonly el: HTMLElement;
	readonly listEl: HTMLElement;
	readonly composer: SessionComposerHandle | null;
	readonly setRows: (rows: readonly AnyRow[]) => void;
	readonly setError: (error: string | null) => void;
	readonly setDetail: (detail: DetailLevel) => void;
	readonly getLastMarkedRead: () => number | undefined;
}

export function createSessionView(opts: SessionViewOptions): SessionViewHandle {
	const shell = document.createElement("div");
	shell.className = "pg-tr-session";
	shell.dataset.transcriptSession = opts.session;

	let detail: DetailLevel = opts.detail ?? 2;
	let currentRows: readonly AnyRow[] = opts.rows ?? [];
	let lastMarkedRead: number | undefined;
	const rowCache = createRowCache();

	// Error banner (e.g. read-mark write refusal)
	const errorBanner = document.createElement("div");
	errorBanner.className = "pg-tr-notice";
	errorBanner.dataset.notice = "warning";
	errorBanner.dataset.semantic = "warning";
	errorBanner.setAttribute("role", "alert");
	errorBanner.hidden = !opts.error;
	errorBanner.textContent = opts.error ?? "";

	// Optional subagent breadcrumb header
	const subagentBar = document.createElement("div");
	subagentBar.className = "pg-tr-subagent-bar";
	subagentBar.hidden = !opts.subagentTitle;
	if (opts.subagentTitle) {
		subagentBar.dataset.transcriptSubagent = opts.conversation;
		const left = document.createElement("strong");
		left.textContent = opts.subagentTitle;
		subagentBar.appendChild(left);
		if (opts.subagentLocation) {
			const loc = document.createElement("span");
			loc.textContent = opts.subagentLocation;
			subagentBar.appendChild(loc);
		}
		if (opts.onBackToMain) {
			const back = document.createElement("button");
			back.type = "button";
			back.className = "pg-tr-btn";
			back.textContent = "Back to main";
			back.addEventListener("click", () => opts.onBackToMain?.());
			subagentBar.appendChild(back);
		}
	}

	const listEl = document.createElement("div");
	listEl.className = "pg-tr-list";
	listEl.dataset.transcriptList = "";
	listEl.setAttribute("role", "log");
	listEl.setAttribute("aria-live", "polite");

	const canSend = opts.canSend !== false;
	const composer = canSend
		? createSessionComposer({
				where: opts.session,
				streaming: opts.busy,
				modelLabel: opts.modelLabel,
				onSend: (payload) => opts.onSend?.(payload),
				onStop: opts.onStop,
				onUpload: opts.onUpload,
				onPickModel: opts.onPickModel,
			})
		: null;

	const markShown = (answeredAt: number) => {
		if (opts.subagentTitle) return; // Never advance main read mark from subagent view.
		if (lastMarkedRead === undefined || answeredAt > lastMarkedRead) {
			lastMarkedRead = answeredAt;
			opts.onShown?.(answeredAt);
		}
	};

	const renderRows = () => {
		if (currentRows.length === 0) {
			const empty = document.createElement("div");
			empty.className = "pg-tr-empty";
			empty.dataset.transcriptEmpty = "";
			empty.textContent = opts.emptyText ?? msg.start;
			listEl.replaceChildren(empty);
			return;
		}
		const ctx: TranscriptContextValue = {
			session: opts.session,
			conversation: opts.conversation,
			detail,
			busy: Boolean(opts.busy),
			toolCards: opts.toolCards,
			entryRenderers: opts.entryRenderers,
			onOpenSteps: opts.onOpenSteps,
			onShown: markShown,
			onQuote: composer ? (q) => composer.setQuote(q) : undefined,
		};
		const nodes = currentRows.map((row) => rowCache.render(row, ctx));
		listEl.replaceChildren(...nodes);
	};

	renderRows();

	shell.append(errorBanner, subagentBar, listEl);
	if (composer) shell.appendChild(composer.el);

	const dropZone = createAttachDropZone({
		content: shell,
		getAttach: () => (composer ? (files) => { void composer.attachFiles(files); } : undefined),
	});

	return {
		el: dropZone.el,
		listEl,
		composer,
		setRows(next) {
			currentRows = next;
			renderRows();
		},
		setError(err) {
			if (!err) {
				errorBanner.hidden = true;
				errorBanner.textContent = "";
			} else {
				errorBanner.textContent = err;
				errorBanner.hidden = false;
			}
		},
		setDetail(next) {
			detail = next;
			renderRows();
		},
		getLastMarkedRead: () => lastMarkedRead,
	};
}
