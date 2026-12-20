// Port of apps/p4/plugins/sessions/location-words.tsx.
// Formats a location (machine + folder) in plain words, shortening paths beneath the machine's home to `~/…`.

import { el, type FolderPath, type Location, type MachineId, type MachineRow, MSG } from "./types.ts";

/** How a home folder reads. */
export const HOME = "~";

/** `folder` as `~` or `~/…` when it is `home` or below it, else as it is. */
export function shortened(folder: string, home: FolderPath | null | undefined): string {
  if (!home) return folder;
  if (folder === home) return HOME;
  const prefix = home.endsWith("/") ? home : `${home}/`;
  return folder.startsWith(prefix) ? `${HOME}/${folder.slice(prefix.length)}` : folder;
}

export type LocationLook = "pill" | "row" | "line";

export interface FormatLocationOptions {
  readonly value: Location | null;
  readonly empty?: string;
  readonly look: LocationLook;
  readonly machines?: readonly MachineRow[];
  readonly thisDeviceId?: MachineId;
  readonly home?: FolderPath | null;
}

/**
 * Pure formatting helper matching upstream `LocationWords`:
 * - `null` with `empty` -> `empty`
 * - `row` -> `<folder> · <machine>`
 * - `line` on This device -> `<folder>` alone
 * - `pill` (or remote `line`) -> `<machine> · <folder>`
 */
export function formatLocationWords(opts: FormatLocationOptions): string {
  const { value, empty, look, machines, thisDeviceId, home } = opts;
  if (value === null && empty !== undefined) return empty;
  const machineLabel =
    value === null
      ? MSG.thisDevice
      : (machines?.find((row) => row.machine === value.machine)?.name ??
        (machines === undefined ? "" : MSG.machineGone));
  const folder = value === null ? HOME : shortened(value.folder, home ?? null);
  if (look === "row") return MSG.machineFolder(folder, machineLabel);
  const here = value === null || (thisDeviceId !== undefined && value.machine === thisDeviceId);
  return look === "line" && here ? folder : MSG.machineFolder(machineLabel, folder);
}

/** DOM element helper rendering `LocationWords`. */
export function LocationWords(opts: FormatLocationOptions): HTMLSpanElement {
  return el("span", "snt-loc-words", formatLocationWords(opts), {
    "data-sessions-location-words": "",
  });
}

/**
 * Shared home-directory promise cache per machine key (matches upstream `homes` WeakMap).
 * Failed lookups are evicted so the next caller retries.
 */
export class HomeCache {
  private readonly cache = new Map<string, Promise<FolderPath>>();

  get(machine: MachineId, loader: () => Promise<FolderPath>): Promise<FolderPath> {
    const existing = this.cache.get(machine);
    if (existing !== undefined) return existing;
    const promise = loader().catch((err) => {
      this.cache.delete(machine);
      throw err;
    });
    this.cache.set(machine, promise);
    return promise;
  }

  clear(machine?: MachineId): void {
    if (machine === undefined) this.cache.clear();
    else this.cache.delete(machine);
  }
}
