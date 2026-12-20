// Port of apps/p4/plugins/transcript/written-in.tsx
// Tracks progressive streaming text reveals without re-rendering parent containers.

export interface RevealsTracker {
	writing(id: string, active: boolean): void;
	isWriting(id?: string): boolean;
	subscribe(fn: () => void): () => void;
}

export function createRevealsTracker(): RevealsTracker {
	const active = new Set<string>();
	const listeners = new Set<() => void>();
	const notify = () => {
		for (const fn of [...listeners]) fn();
	};
	return {
		writing(id, isActive) {
			const had = active.has(id);
			if (isActive) active.add(id);
			else active.delete(id);
			if (had !== active.has(id)) notify();
		},
		isWriting(id) {
			return id ? active.has(id) : active.size > 0;
		},
		subscribe(fn) {
			listeners.add(fn);
			return () => listeners.delete(fn);
		},
	};
}

export interface WrittenInHandle {
	readonly el: HTMLElement;
	readonly complete: () => void;
	readonly dispose: () => void;
}

export function mountWrittenIn(opts: {
	readonly id: string;
	readonly content: Node;
	readonly complete: boolean;
	readonly reveals: RevealsTracker;
}): WrittenInHandle {
	const el = document.createElement("div");
	el.className = "pg-tr-reveal";
	el.dataset.revealId = opts.id;
	el.dataset.revealing = opts.complete ? "false" : "true";
	el.appendChild(opts.content);
	opts.reveals.writing(opts.id, !opts.complete);
	return {
		el,
		complete() {
			el.dataset.revealing = "false";
			opts.reveals.writing(opts.id, false);
		},
		dispose() {
			opts.reveals.writing(opts.id, false);
		},
	};
}
