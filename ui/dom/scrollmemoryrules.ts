// Scroll memory's rules: what a saved slot holds, which element scrolls a
// page, and what an arrival does with the page's memory. ./scrollmemory.ts
// is the DOM half, which saves on a departure and restores on an arrival.
//
// Nothing here reaches the document, so Vitest runs the rules in Node.

import * as Schema from "effect/Schema";

import { type Nav } from "./content";
import { readJSON } from "./failures";

export const PREFIX = "mail:list:";

// SCROLLER is what scrolls a mail page: the list, or the reader.
export const SCROLLER = "[data-slot=mail-list], #readerBody";

export type Memory = { rowID: string; scrollTop: number };

// An arrival restores the page's memory, forgets it, or keeps it as it is.
export type Arrival = "forget" | "keep" | "restore";

export function storageKey(listKey: string): string {
  return PREFIX + listKey;
}

// Saved is a slot as save writes it: the offset and, when it has one, the row
// the user was on.
const Saved = Schema.Struct({ rowID: Schema.optionalKey(Schema.String), scrollTop: Schema.Finite });
const isSaved = Schema.is(Saved);

// parseMemory reads a saved slot; anything save didn't write is no memory at
// all.
export function parseMemory(raw: string | null): Memory | null {
  const saved = readJSON(raw);
  if (!isSaved(saved)) return null;
  return { rowID: saved.rowID ?? "", scrollTop: Math.max(0, saved.scrollTop) };
}

// arrival is what a swap into the content does with the memory of the page
// it brings: a swap the lane did not make (pull to refresh's htmx.swap)
// keeps it, a returning navigation restores it, and any other navigation
// forgets it, which is what keeps a forward visit, Load older among them,
// at the top.
export function arrival(nav: Pick<Nav, "returning"> | null): Arrival {
  if (!nav) return "keep";
  return nav.returning ? "restore" : "forget";
}

// scrollerOf is the one place that maps a page to the element that scrolls
// it; a page-scroll rework changes it here.
export function scrollerOf(view: ParentNode): HTMLElement | null {
  return view.querySelector<HTMLElement>(SCROLLER);
}

// returnsOnLoad says whether a full load, by the browser's navigation type,
// is the user coming back to a page rather than arriving at it.
export function returnsOnLoad(type: string | undefined): boolean {
  return type === "reload" || type === "back_forward";
}
