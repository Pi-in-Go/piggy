// Port of apps/p4/plugins/transcript/session-view.tsx
// Full session screen wrapping transcript rows, live ShellState synchronization,
// subagent header/bar, read-mark tracking, error notice banner, attach drop zone, and interactive session composer.

import { createAttachDropZone } from "./attach-drop.ts";
import { createRowCache } from "./rows/row-view.ts";
import { createSessionComposer, type SessionComposerHandle } from "./session-composer.ts";
import {
	type AnyRow,
	type AttachmentItem,
	type DetailLevel,
	msg,
	type QuotePayload,
	type StepItem,
	type TranscriptChatMessage,
	type TranscriptContextValue,
	type TranscriptShellLike,
	type TranscriptShellStateLike,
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

function mapToolStatus(raw?: string): "pending" | "running" | "done" | "error" {
	switch ((raw ?? "").toLowerCase()) {
		case "running":
			return "running";
		case "pending":
			return "pending";
		case "error":
		case "err":
		case "failed":
			return "error";
		default:
			return "done";
	}
}

export function chatMessagesToRows(
	messages: readonly TranscriptChatMessage[],
	opts?: {
		readonly compactionState?: "queued" | "running" | "idle";
		readonly streaming?: boolean;
	},
): AnyRow[] {
	const rows: AnyRow[] = [];
	for (let i = 0; i < messages.length; i++) {
		const m = messages[i];
		const ts = m.timestamp ? Date.parse(m.timestamp) : undefined;
		const validTs = ts !== undefined && Number.isFinite(ts) ? ts : undefined;

		if (m.kind === "compaction") {
			rows.push({
				kind: "marker",
				key: `m-${m.id}`,
				marks: "compaction",
				active: Boolean(m.streaming),
				detail: m.content || undefined,
			});
			continue;
		}
		if (m.kind === "retry") {
			rows.push({
				kind: "marker",
				key: `m-${m.id}`,
				marks: "retry",
				active: true,
				attempt: m.retry?.attempt,
				detail: m.retry?.message || m.content || undefined,
			});
			continue;
		}
		if (m.kind === "error") {
			rows.push({
				kind: "marker",
				key: `m-${m.id}`,
				marks: "error",
				active: false,
				detail: m.content || undefined,
			});
			continue;
		}
		if (m.role === "user") {
			rows.push({
				kind: "user",
				key: `u-${m.id}`,
				entry: {
					id: m.id,
					role: "user",
					text: m.content,
					timestamp: validTs,
				},
			});
			continue;
		}
		if (m.role === "assistant") {
			if (m.thinking) {
				rows.push({
					kind: "thought",
					key: `t-${m.id}`,
					entry: {
						id: `${m.id}-thought`,
						role: "assistant",
						text: "",
						thinking: m.thinking,
						timestamp: validTs,
					},
					open: false,
					streaming: Boolean(m.streaming),
				});
			}
			if (m.toolCalls && m.toolCalls.length > 0) {
				const steps: StepItem[] = m.toolCalls.map((tc, idx) => {
					const status = mapToolStatus(tc.status);
					return {
						kind: "call",
						id: tc.id ?? `${m.id}-tc-${idx}`,
						call: {
							toolCall: tc.id ?? `${m.id}-tc-${idx}`,
							name: tc.name,
							args: tc.input,
							output: status === "error" ? undefined : tc.output,
							error: status === "error" ? tc.output : undefined,
							status,
						},
					};
				});
				const hasError = steps.some((s) => s.kind === "call" && s.call.status === "error");
				const hasRunning = steps.some((s) => s.kind === "call" && s.call.status === "running");
				rows.push({
					kind: "activity",
					key: `act-${m.id}`,
					steps,
					state: hasRunning ? "running" : hasError ? "error" : "done",
					answeredAt: validTs,
				});
			}
			if (m.streaming) {
				rows.push({
					kind: "streaming",
					key: `s-${m.id}`,
					text: m.content,
					alone: false,
				});
			} else if (m.content || (!m.thinking && (!m.toolCalls || m.toolCalls.length === 0))) {
				rows.push({
					kind: "answer",
					key: `a-${m.id}`,
					entry: {
						id: m.id,
						role: "assistant",
						text: m.content,
						timestamp: validTs,
						answeredAt: validTs,
					},
					final: true,
					alone: false,
				});
			}
			continue;
		}
		rows.push({
			kind: "marker",
			key: `sys-${m.id}`,
			marks: "custom",
			label: m.content || msg.customMarker,
		});
	}

	if (opts?.compactionState === "running" || opts?.compactionState === "queued") {
		rows.push({
			kind: "marker",
			key: "live-compaction",
			marks: "compaction",
			active: true,
			detail: opts.compactionState === "queued" ? "Queued" : undefined,
		});
	}

	const last = messages[messages.length - 1];
	const alreadyStreaming = last?.role === "assistant" && Boolean(last.streaming);
	if (opts?.streaming && !alreadyStreaming) {
		rows.push({ kind: "working", key: "live-working", state: "running" });
	}
	return rows;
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
	readonly shell?: TranscriptShellLike;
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
	readonly setBusy: (busy: boolean) => void;
	readonly setError: (error: string | null) => void;
	readonly setDetail: (detail: DetailLevel) => void;
	readonly getLastMarkedRead: () => number | undefined;
	readonly getActiveSessionId: () => string;
	readonly getActiveRunId: () => string | null;
	readonly dispose: () => void;
}

export function createSessionView(opts: SessionViewOptions): SessionViewHandle {
	const initialState = opts.shell?.getState();
	let activeSessionId = initialState?.activeSessionId ?? initialState?.activeDurableId ?? opts.session;
	let activeRunId: string | null = initialState?.activeRunId ?? null;
	let busy = opts.busy ?? Boolean(initialState?.streaming);
	let detail: DetailLevel = opts.detail ?? 2;
	let useLiveMessages = opts.rows === undefined && opts.shell !== undefined;
	let currentRows: readonly AnyRow[] =
		opts.rows ??
		(initialState?.messages
			? chatMessagesToRows(initialState.messages, {
					compactionState: initialState.compactionState,
					streaming: Boolean(initialState.streaming),
				})
			: []);
	let lastMarkedRead: number | undefined;
	let disposed = false;
	const rowCache = createRowCache();

	const shellEl = document.createElement("div");
	shellEl.className = "pg-tr-session";
	shellEl.dataset.transcriptSession = activeSessionId;
	shellEl.dataset.streaming = busy ? "true" : "false";
	if (activeRunId) shellEl.dataset.activeRunId = activeRunId;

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

	const canSend = opts.canSend ?? initialState?.canSend !== false;
	const composer = canSend
		? createSessionComposer({
				where: activeSessionId,
				streaming: busy,
				modelLabel: opts.modelLabel ?? (initialState?.activeModel || msg.pickModel),
				shell: opts.shell,
				onSend: opts.onSend,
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
		if (disposed) return;
		if (currentRows.length === 0) {
			const empty = document.createElement("div");
			empty.className = "pg-tr-empty";
			empty.dataset.transcriptEmpty = "";
			empty.textContent = opts.emptyText ?? msg.start;
			listEl.replaceChildren(empty);
			return;
		}
		const ctx: TranscriptContextValue = {
			session: activeSessionId,
			conversation: opts.subagentTitle ? opts.conversation : activeSessionId,
			detail,
			busy,
			toolCards: opts.toolCards,
			entryRenderers: opts.entryRenderers,
			onOpenSteps: opts.onOpenSteps,
			onShown: markShown,
			onQuote: composer ? (q) => composer.setQuote(q) : undefined,
		};
		const nodes = currentRows.map((row) => rowCache.render(row, ctx));
		listEl.replaceChildren(...nodes);
	};

	const syncFromState = (state: TranscriptShellStateLike) => {
		if (disposed) return;
		const nextSession = state.activeSessionId ?? state.activeDurableId ?? opts.session;
		if (nextSession !== activeSessionId) {
			activeSessionId = nextSession;
			lastMarkedRead = undefined;
			shellEl.dataset.transcriptSession = activeSessionId;
		}
		activeRunId = state.activeRunId ?? null;
		if (activeRunId) shellEl.dataset.activeRunId = activeRunId;
		else delete shellEl.dataset.activeRunId;
		busy = Boolean(state.streaming);
		shellEl.dataset.streaming = busy ? "true" : "false";
		if (composer) {
			composer.setStreaming(busy);
			composer.setActiveRunId(activeRunId);
		}
		if (useLiveMessages && state.messages !== undefined) {
			currentRows = chatMessagesToRows(state.messages, {
				compactionState: state.compactionState,
				streaming: busy,
			});
			renderRows();
		}
	};

	renderRows();

	shellEl.append(errorBanner, subagentBar, listEl);
	if (composer) shellEl.appendChild(composer.el);

	const dropZone = createAttachDropZone({
		content: shellEl,
		getAttach: () => (composer ? (files) => { void composer.attachFiles(files); } : undefined),
	});

	const unsub = opts.shell?.subscribe ? opts.shell.subscribe(syncFromState) : undefined;

	return {
		el: dropZone.el,
		listEl,
		composer,
		setRows(next) {
			useLiveMessages = false;
			currentRows = next;
			renderRows();
		},
		setBusy(next) {
			busy = next;
			shellEl.dataset.streaming = busy ? "true" : "false";
			composer?.setStreaming(busy);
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
		getActiveSessionId: () => activeSessionId,
		getActiveRunId: () => activeRunId,
		dispose() {
			if (disposed) return;
			disposed = true;
			unsub?.();
			composer?.dispose();
		},
	};
}
