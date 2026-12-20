// Port of apps/p4/plugins/transcript/rows/marker-row.tsx
// Renders context/run boundary markers: compaction/compacted, handoff, reset, branch, retry, error, stopped, and custom.

import { type MarkerKind, type MarkerOptions, msg } from "../types.ts";

const MARKER_GLYPHS: Record<MarkerKind, string> = {
	compacted: "⇄",
	compaction: "⇄",
	handoff: "↗",
	reset: "↺",
	branch: "⑂",
	retry: "↻",
	error: "⚠",
	stopped: "■",
	custom: "•",
};

const START_PLACEMENTS = new Set<MarkerKind>(["stopped", "retry", "error"]);

function defaultMarkerText(marks: MarkerKind, active: boolean, opts?: MarkerOptions): string {
	if (opts?.label) return opts.label;
	switch (marks) {
		case "compacted":
		case "compaction":
			return active ? msg.compacting : msg.compacted;
		case "handoff":
			return msg.handoff;
		case "reset":
			return msg.reset;
		case "branch":
			return msg.branch;
		case "retry":
			if (opts?.attempt !== undefined) {
				return opts.maxAttempts !== undefined
					? `Retrying (attempt ${opts.attempt}/${opts.maxAttempts})…`
					: `Retrying (attempt ${opts.attempt})…`;
			}
			return msg.retry;
		case "error":
			return msg.markerError;
		case "stopped":
			return msg.stopped;
		case "custom":
			return msg.customMarker;
	}
}

function markerSemantic(marks: MarkerKind, opts?: MarkerOptions): "info" | "warning" | "negative" | undefined {
	if (opts?.semantic) return opts.semantic;
	if (marks === "retry") return "warning";
	if (marks === "error") return "negative";
	return undefined;
}

export function renderMarkerRow(marks: MarkerKind, active = false, opts?: MarkerOptions): HTMLElement {
	const root = document.createElement("div");
	root.className = "pg-tr-marker";
	root.dataset.transcriptMarker = marks;
	root.dataset.placement = START_PLACEMENTS.has(marks) ? "start" : "center";
	root.dataset.active = active ? "true" : "false";

	const semantic = markerSemantic(marks, opts);
	if (semantic) root.dataset.semantic = semantic;

	const role = marks === "error" ? "alert" : active || marks === "retry" ? "status" : "separator";
	root.setAttribute("role", role);

	const label = document.createElement("span");
	label.className = "pg-tr-marker-label";
	const icon = document.createElement("span");
	icon.setAttribute("aria-hidden", "true");
	icon.textContent = MARKER_GLYPHS[marks] ?? "•";
	const text = document.createElement("span");
	text.dataset.markerText = "";
	text.textContent = defaultMarkerText(marks, active, opts);
	label.append(icon, text);

	if (opts?.detail) {
		const detail = document.createElement("span");
		detail.className = "pg-tr-marker-detail";
		detail.dataset.markerDetail = "";
		detail.textContent = opts.detail;
		label.appendChild(detail);
	}

	root.appendChild(label);
	return root;
}
