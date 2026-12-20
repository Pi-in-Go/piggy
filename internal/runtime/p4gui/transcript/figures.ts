// Port of apps/p4/plugins/transcript/figures.tsx
// Displays context meter, cache hit rate (CH), and conversation cost with accessible detail popovers.
// Uses native <meter> and CSS data-pct flex-grow buckets (zero inline style attributes).

import {
	formatExactDollars,
	formatPercent,
	formatTokens,
	formatWholeDollars,
	msg,
	pctBucket,
	type Usage,
	type UsageLedger,
} from "./types.ts";

export interface FiguresSnapshot {
	readonly context: number;
	readonly contextWindow: number | null;
	readonly last?: Usage;
	readonly spent?: Usage;
	readonly loading?: boolean;
}

export function promptOf(usage: Usage): number {
	return usage.input + usage.cacheRead + usage.cacheWrite;
}

export function cacheHitRate(usage: Usage): number | undefined {
	const prompt = promptOf(usage);
	return prompt === 0 ? undefined : usage.cacheRead / prompt;
}

export function sumUsageLedger(ledger?: UsageLedger): Usage | undefined {
	if (!ledger) return undefined;
	const buckets = [...Object.values(ledger.models), ...Object.values(ledger.tools)];
	if (buckets.length === 0) return undefined;
	let input = 0;
	let output = 0;
	let cacheRead = 0;
	let cacheWrite = 0;
	let costInput = 0;
	let costOutput = 0;
	let costRead = 0;
	let costWrite = 0;
	let costTotal = 0;
	for (const u of buckets) {
		input += u.input;
		output += u.output;
		cacheRead += u.cacheRead;
		cacheWrite += u.cacheWrite;
		costInput += u.cost.input;
		costOutput += u.cost.output;
		costRead += u.cost.cacheRead;
		costWrite += u.cost.cacheWrite;
		costTotal += u.cost.total;
	}
	return {
		input,
		output,
		cacheRead,
		cacheWrite,
		cost: {
			input: costInput,
			output: costOutput,
			cacheRead: costRead,
			cacheWrite: costWrite,
			total: costTotal,
		},
	};
}

export interface ConversationFiguresHandle {
	readonly el: HTMLElement;
	readonly update: (snap: FiguresSnapshot) => void;
	readonly closeAll: () => void;
}

interface BarPart {
	readonly key: "used" | "read" | "written" | "input" | "output";
	readonly label: string;
	readonly value: number;
	readonly shown: string;
}

export function createConversationFigures(initial: FiguresSnapshot): ConversationFiguresHandle {
	const root = document.createElement("div");
	root.className = "pg-tr-figures";
	root.dataset.composerFigures = "";
	const closers: Array<() => void> = [];

	const closeAll = (except?: () => void) => {
		for (const fn of closers) {
			if (fn !== except) fn();
		}
	};

	const render = (snap: FiguresSnapshot) => {
		closers.length = 0;
		const { context, contextWindow, last, spent, loading } = snap;
		const rate = last ? (cacheHitRate(last) ?? null) : null;
		const cost = spent?.cost.total ?? 0;
		const share =
			contextWindow !== null && contextWindow > 0 ? Math.min(context / contextWindow, 1) : undefined;

		// Context figure
		const meter = document.createElement("meter");
		meter.className = "pg-tr-meter";
		meter.setAttribute("aria-hidden", "true");
		meter.setAttribute("min", "0");
		meter.setAttribute("max", "100");
		meter.setAttribute("value", String(Math.round((share ?? 0) * 100)));
		meter.dataset.semantic = share === undefined || share < 0.8 ? "neutral" : share < 0.95 ? "warning" : "negative";

		const ctxLabel = document.createElement("span");
		ctxLabel.textContent = loading
			? "…"
			: `${formatTokens(context)}${msg.contextSize(contextWindow)}`;

		const ctxTriggerBody = document.createElement("span");
		ctxTriggerBody.append(meter, ctxLabel);

		const ctxDetail = buildSection({
			title: msg.contextName,
			headline: share === undefined ? formatTokens(context) : msg.contextShare(share),
			whole: contextWindow ?? context,
			parts: [{ key: "used", label: msg.contextUsed, value: context, shown: formatTokens(context) }],
			footLabel: msg.contextFree,
			footValue:
				contextWindow !== null
					? `${formatTokens(Math.max(contextWindow - context, 0))} ${msg.contextOf(contextWindow)}`
					: msg.noFigure,
		});

		const ctxFig = createFigureItem(
			"context",
			loading ? msg.contextName : msg.contextFigureName(context, contextWindow),
			ctxTriggerBody,
			ctxDetail,
			closers,
			closeAll,
		);

		// Cache figure
		const cacheText = document.createElement("span");
		cacheText.textContent = loading ? "…" : msg.cacheFigure(rate);
		const overallRate = spent ? cacheHitRate(spent) : undefined;
		const cacheDetail = buildSection({
			title: msg.cacheTitle,
			headline: rate === null ? msg.noFigure : formatPercent(rate),
			whole: last ? promptOf(last) : 0,
			parts: [
				{ key: "read", label: msg.cacheRead, value: last?.cacheRead ?? 0, shown: formatTokens(last?.cacheRead ?? 0) },
				{
					key: "written",
					label: msg.cacheWritten,
					value: last?.cacheWrite ?? 0,
					shown: formatTokens(last?.cacheWrite ?? 0),
				},
				{ key: "input", label: msg.cacheMissed, value: last?.input ?? 0, shown: formatTokens(last?.input ?? 0) },
			],
			footLabel: msg.cacheConversation,
			footValue: overallRate === undefined ? msg.noFigure : formatPercent(overallRate),
		});

		const cacheFig = createFigureItem(
			"cache",
			loading ? msg.cacheName : msg.cacheFigureName(rate),
			cacheText,
			cacheDetail,
			closers,
			closeAll,
		);

		// Cost figure
		const costText = document.createElement("span");
		costText.textContent = loading ? "…" : formatWholeDollars(cost);
		const costObj = spent?.cost;
		const costDetail = buildSection({
			title: msg.costTitle,
			headline: formatExactDollars(costObj?.total ?? 0),
			whole: costObj?.total ?? 0,
			parts: [
				{ key: "input", label: msg.costInput, value: costObj?.input ?? 0, shown: formatExactDollars(costObj?.input ?? 0) },
				{ key: "output", label: msg.costOutput, value: costObj?.output ?? 0, shown: formatExactDollars(costObj?.output ?? 0) },
				{
					key: "read",
					label: msg.costCacheRead,
					value: costObj?.cacheRead ?? 0,
					shown: formatExactDollars(costObj?.cacheRead ?? 0),
				},
				{
					key: "written",
					label: msg.costCacheWrite,
					value: costObj?.cacheWrite ?? 0,
					shown: formatExactDollars(costObj?.cacheWrite ?? 0),
				},
			],
			footLabel: msg.costLast,
			footValue: last ? formatExactDollars(last.cost.total) : msg.noFigure,
		});

		const costFig = createFigureItem(
			"cost",
			loading ? msg.costName : msg.costFigureName(cost),
			costText,
			costDetail,
			closers,
			closeAll,
		);

		root.replaceChildren(ctxFig, cacheFig, costFig);
	};

	render(initial);

	return {
		el: root,
		update: render,
		closeAll: () => closeAll(),
	};
}

function createFigureItem(
	kind: "context" | "cache" | "cost",
	ariaLabel: string,
	content: HTMLElement,
	detail: HTMLElement,
	closers: Array<() => void>,
	closeAll: (except?: () => void) => void,
): HTMLElement {
	const wrap = document.createElement("div");
	wrap.className = "pg-tr-figure-wrap";

	const btn = document.createElement("button");
	btn.type = "button";
	btn.className = "pg-tr-figure-btn";
	btn.dataset.figure = kind;
	btn.setAttribute("aria-label", ariaLabel);
	btn.setAttribute("aria-expanded", "false");
	btn.appendChild(content);

	const popover = document.createElement("div");
	popover.className = "pg-tr-figure-popover";
	popover.dataset.figureDetail = kind;
	popover.setAttribute("role", "dialog");
	popover.hidden = true;
	popover.appendChild(detail);

	const close = () => {
		popover.hidden = true;
		btn.setAttribute("aria-expanded", "false");
	};
	closers.push(close);

	btn.addEventListener("click", () => {
		const willOpen = popover.hidden;
		closeAll(willOpen ? close : undefined);
		popover.hidden = !willOpen;
		btn.setAttribute("aria-expanded", willOpen ? "true" : "false");
	});
	btn.addEventListener("keydown", (ev) => {
		if (ev.key === "Escape") close();
	});
	popover.addEventListener("keydown", (ev) => {
		if (ev.key === "Escape") {
			close();
			btn.focus();
		}
	});

	wrap.append(btn, popover);
	return wrap;
}

function buildSection(opts: {
	readonly title: string;
	readonly headline: string;
	readonly whole: number;
	readonly parts: readonly BarPart[];
	readonly footLabel: string;
	readonly footValue: string;
}): HTMLElement {
	const sec = document.createElement("section");
	const head = document.createElement("header");
	head.className = "pg-tr-figure-head";
	const title = document.createElement("strong");
	title.textContent = opts.title;
	const headline = document.createElement("span");
	headline.className = "pg-tr-figure-headline";
	headline.dataset.figureHeadline = "";
	headline.textContent = opts.headline;
	head.append(title, headline);

	const bar = document.createElement("div");
	bar.className = "pg-tr-bar";
	bar.setAttribute("aria-hidden", "true");
	if (opts.whole > 0) {
		for (const part of opts.parts) {
			if (part.value <= 0) continue;
			const seg = document.createElement("span");
			seg.className = "pg-tr-bar-part";
			seg.dataset.part = part.key;
			seg.dataset.pct = pctBucket(part.value / opts.whole);
			bar.appendChild(seg);
		}
	}

	const dl = document.createElement("dl");
	dl.className = "pg-tr-dl";
	for (const part of opts.parts) {
		const row = document.createElement("div");
		row.className = "pg-tr-dl-row";
		row.dataset.part = part.key;
		const dt = document.createElement("dt");
		dt.textContent = part.label;
		const dd = document.createElement("dd");
		dd.textContent = part.shown;
		row.append(dt, dd);
		dl.appendChild(row);
	}
	const foot = document.createElement("div");
	foot.className = "pg-tr-dl-row";
	const fdt = document.createElement("dt");
	fdt.textContent = opts.footLabel;
	const fdd = document.createElement("dd");
	fdd.textContent = opts.footValue;
	foot.append(fdt, fdd);
	dl.appendChild(foot);

	sec.append(head, bar, dl);
	return sec;
}
