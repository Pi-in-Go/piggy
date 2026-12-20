// Port of apps/p4/plugins/transcript/rows/marker-row.tsx
// Renders context/run boundary markers: compacted, handoff, reset, stopped, and active compacting state.

import { type MarkerKind, msg } from "../types.ts";

const MARKER_GLYPHS: Record<MarkerKind, string> = {
	compacted: "⇄",
	handoff: "↗",
	reset: "↺",
	stopped: "■",
};

export function renderMarkerRow(marks: MarkerKind, active = false): HTMLElement {
	const root = document.createElement("div");
	root.className = "pg-tr-marker";
	root.dataset.transcriptMarker = marks;
	root.dataset.placement = marks === "stopped" ? "start" : "center";
	root.dataset.active = active ? "true" : "false";
	root.setAttribute("role", active ? "status" : "separator");

	const label = document.createElement("span");
	label.className = "pg-tr-marker-label";
	const icon = document.createElement("span");
	icon.setAttribute("aria-hidden", "true");
	icon.textContent = MARKER_GLYPHS[marks];
	const text = document.createElement("span");
	text.textContent = active ? msg.compacting : msg[marks];
	label.append(icon, text);
	root.appendChild(label);
	return root;
}
