// The mail sidebar's "Filter labels" field (uimail.labelFilter), drawn at
// the top of the Labels list for an account with many labels. What is typed
// filters the label rows below it by ./labelfilter_rules: only the labels
// that match show, in their folders, with the folders on the way to a match
// opened and More's labels searched too, its toggle hidden. Rows the filter
// leaves out carry data-filtered-out, and the list says what it shows in
// data-label-filter: "off" with nothing typed, "on" while some label
// matches, "empty", which shows "No labels match", while none does.
//
// The filter never touches the sidebar's saved open state: a folder it
// opens is opened in place and marked data-filter-opened, which opens it at
// once rather than with the folder's motion, so Down reaches a match the
// moment it shows (app/ui/mail/nav.templ folderMotionClass), and the sidebar
// script (app/ui/browser/mail_sidebar.ts) saves only what a click on a
// header does. Clearing the filter closes the marked folders again, so
// every folder and More are back as the user left them. A folder the user
// toggles while filtering is theirs: its mark goes, clearing leaves it, and
// until the text changes the filter leaves it as the user left it, however
// often a swap or the label menu has it drawn again (data-filter-kept).
//
// What is typed lives in this module, so it lasts as long as the page: a
// navigation morphs the sidebar in place (layouts.SidebarContentOOB). The
// morph keeps the field and its text, since the server draws it with no
// value, but puts the rows and folders back as the server drew them,
// dropping the marks and closing the folders the filter opened, and the
// filter applies the text again as the swap settles. Going to another
// account's mail clears it, and a reload or a new tab starts it empty. It
// is never written to a cookie or to storage.

import * as Arr from "effect/Array";
import * as Option from "effect/Option";

import { setAttributeIfChanged, setBooleanAttributeIfChanged } from "./dom";
import { on } from "./keys";
import { filtering, filterLabels, labelMatches, type LabelTreeNode } from "./labelfilter_rules";
import { registerComponent } from "./lifecycle";

const ROOT = '[data-slot="label-filter"]';
const FIELD = '[data-slot="label-filter-input"]';
const CLEAR = '[data-slot="label-filter-clear"]';
const LIST = "ul[data-label-filter]";
const ROW = "li[data-label-path]";
const MORE = 'details[data-nav-section="labels-more"]';
const LINK = 'a[data-slot="nav-item"]';
const OPENED = "data-filter-opened";
const KEPT = "data-filter-kept";
const FILTERED_OUT = "data-filtered-out";

const SIDEBAR_ACCOUNT = "#mail-sidebar-content [data-count-account]";

// query is what is typed, and queryAccount the mailbox whose labels it
// filters.
let query = "";
let queryAccount: string | undefined;

function listOf(el: Element): Option.Option<HTMLElement> {
  return Option.fromNullishOr(el.closest<HTMLElement>(LIST));
}

function accountOf(el: Element): string | undefined {
  return el.closest<HTMLElement>("[data-count-account]")?.dataset.countAccount;
}

function fieldOf(list: Element): Option.Option<HTMLInputElement> {
  return Option.fromNullishOr(list.querySelector<HTMLInputElement>(FIELD));
}

function moreOf(list: Element): Option.Option<HTMLDetailsElement> {
  return Option.fromNullishOr(list.querySelector<HTMLDetailsElement>(`:scope > li > ${MORE}`));
}

function folderOf(row: Element): Option.Option<HTMLDetailsElement> {
  return Option.fromNullishOr(row.querySelector<HTMLDetailsElement>(":scope > details[data-nav-section]"));
}

// rowsIn is the label rows directly in list, less those the label menu has
// hidden for a removed label.
function rowsIn(list: Element | null): HTMLLIElement[] {
  if (!list) return [];
  return Arr.filter(Array.from(list.querySelectorAll<HTMLLIElement>(`:scope > ${ROW}`)), (li) => li.hidden === false);
}

function nodeOf(row: HTMLLIElement): LabelTreeNode<HTMLLIElement> {
  const sublabels = Option.match(folderOf(row), {
    onNone: () => [],
    onSome: (folder) => rowsIn(folder.querySelector(":scope > ul")),
  });
  return { children: Arr.map(sublabels, nodeOf), path: row.dataset.labelPath ?? "", row };
}

// openForFilter opens details for the filter, marking it, or closes it again
// if the filter opened it. A folder the user toggled while filtering is left
// as it is.
function openForFilter(details: HTMLDetailsElement, open: boolean): void {
  if (details.hasAttribute(KEPT)) return;
  if (open) {
    if (details.open) return;
    details.setAttribute(OPENED, "");
    details.open = true;
    return;
  }
  if (!details.hasAttribute(OPENED)) return;
  details.removeAttribute(OPENED);
  details.open = false;
}

// apply draws the filter over list, the Labels list, and puts what is typed
// back in its field.
function apply(list: HTMLElement): void {
  Option.map(fieldOf(list), (field) => {
    if (field.value !== query) field.value = query;
  });
  const more = moreOf(list);
  const moreRoots = Option.match(more, { onNone: () => [], onSome: (d) => rowsIn(d.querySelector(":scope > ul")) });
  const filtered = filterLabels(query, Arr.map([...rowsIn(list), ...moreRoots], nodeOf));
  const active = filtered.active;
  list.querySelectorAll<HTMLLIElement>(ROW).forEach((row) => {
    setBooleanAttributeIfChanged(row, FILTERED_OUT, active && !filtered.shown.has(row));
    Option.map(folderOf(row), (folder) => openForFilter(folder, filtered.opened.has(row)));
  });
  Option.map(more, (details) => {
    const shown = active && Arr.some(moreRoots, (row) => filtered.shown.has(row));
    if (details.parentElement) setBooleanAttributeIfChanged(details.parentElement, FILTERED_OUT, active && !shown);
    openForFilter(details, shown);
  });
  setAttributeIfChanged(list, "data-label-filter", !active ? "off" : filtered.matches.length > 0 ? "on" : "empty");
}

// reapply draws the filter over list again after something else drew it --
// a swap, the label menu -- while text is typed. With nothing typed the list
// is as the server and the label menu drew it, with nothing to put back.
function reapply(list: HTMLElement): void {
  if (filtering(query)) apply(list);
}

// setQuery filters list by new text, which hands back to the filter every
// folder the user toggled under the old.
function setQuery(list: HTMLElement, text: string): void {
  query = text;
  queryAccount = accountOf(list);
  list.querySelectorAll(`[${KEPT}]`).forEach((details) => details.removeAttribute(KEPT));
  apply(list);
}

// forgetOtherAccount drops what is typed when account, the mailbox a
// sidebar shows, is not the one it was typed for, and says whether it did.
function forgetOtherAccount(account: string | undefined): boolean {
  if (query === "" || account === undefined || account === queryAccount) return false;
  query = "";
  return true;
}

// reachable is whether a label row's link shows: no row it sits in is
// filtered out or hidden, and every folder it sits in is open.
function reachable(link: Element, list: Element): boolean {
  for (let at = link.parentElement; at && at !== list; at = at.parentElement) {
    if (at instanceof HTMLLIElement && (at.hidden !== false || at.hasAttribute(FILTERED_OUT))) return false;
    if (at instanceof HTMLDetailsElement && !at.open) return false;
  }
  return true;
}

// links is the label rows' links that show, in order, parents kept for
// context included.
function links(list: Element): HTMLElement[] {
  return Arr.filter(
    Array.from(list.querySelectorAll<HTMLElement>(`${ROW} ${LINK}`)),
    (link) => reachable(link, list),
  );
}

// matching is whether a label row's link is a match's own, not a parent's
// kept for context.
function matching(link: Element): boolean {
  return labelMatches(query, link.closest<HTMLElement>(ROW)?.dataset.labelPath ?? "");
}

function firstMatch(field: Element): Option.Option<HTMLElement> {
  return Option.flatMap(listOf(field), (list) => {
    if (list.getAttribute("data-label-filter") !== "on") return Option.none();
    return Arr.findFirst(links(list), matching);
  });
}

registerComponent(ROOT, (root, signal) => {
  Option.map(listOf(root), (list) => {
    Option.map(fieldOf(list), (field) => {
      field.addEventListener("input", () => setQuery(list, field.value), { signal });
    });
    root.querySelector(CLEAR)?.addEventListener("click", () => {
      setQuery(list, "");
      Option.map(fieldOf(list), (field) => field.focus());
    }, { signal });
    // A folder header the user clicks while filtering is theirs until the
    // text changes.
    list.addEventListener("click", (event) => {
      if (!(event.target instanceof Element) || !filtering(query)) return;
      const details = event.target.closest("details[data-nav-section] > summary")?.parentElement;
      if (!details || !list.contains(details)) return;
      details.removeAttribute(OPENED);
      details.setAttribute(KEPT, "");
    }, { capture: true, signal });
    // The label menu moves, renames, hides and adds rows in place.
    const observer = new MutationObserver(() => reapply(list));
    observer.observe(list, { attributeFilter: ["data-label-path", "hidden"], childList: true, subtree: true });
    signal.addEventListener("abort", () => observer.disconnect(), { once: true });
    // A navigation's morph of the sidebar puts the server's copy back.
    list.closest("#mail-sidebar-content")?.addEventListener("htmx:before:settle", () => reapply(list), { signal });
    forgetOtherAccount(accountOf(list));
    apply(list);
  });
});

// Switching accounts clears what is typed. This runs as every swap
// settles, before the Labels list's own listener applies the text again,
// and clears it once the sidebar shows another mailbox: the field the morph
// kept, the marks and the folders the filter opened. A Labels list drawn
// new for another mailbox starts empty the same way as it mounts. A page
// with no mail sidebar, such as settings, leaves it.
document.addEventListener("htmx:before:settle", () => {
  const shown = document.querySelector<HTMLElement>(SIDEBAR_ACCOUNT)?.dataset.countAccount;
  if (!forgetOtherAccount(shown)) return;
  document.querySelectorAll<HTMLElement>(LIST).forEach((list) => setQuery(list, ""));
}, { capture: true });

// act runs on the element target holds and claims the key, or declines the
// key when target holds none.
function act(target: Option.Option<HTMLElement>, run: (el: HTMLElement) => void): boolean {
  return Option.match(target, {
    onNone: () => false,
    onSome: (el) => {
      run(el);
      return true;
    },
  });
}

on(FIELD, {
  ArrowDown: (_event, field) => act(firstMatch(field), (link) => link.focus()),
  Enter: (_event, field) => act(firstMatch(field), (link) => link.click()),
  Escape: (_event, field) => {
    if (!(field instanceof HTMLInputElement)) return false;
    if (field.value !== "") {
      Option.map(listOf(field), (list) => setQuery(list, ""));
      return true;
    }
    field.blur();
    return false;
  },
}, { id: "label-filter", typing: "always" });

// step moves focus from a shown label row's link to the next or the one
// before while filtering. Up from the first goes back to the field, and
// Down from the last stays on it rather than leaving for the thread list.
function step(by: 1 | -1) {
  return (_event: KeyboardEvent, link: Element): boolean =>
    Option.match(listOf(link), {
      onNone: () => false,
      onSome: (list) => {
        const all = links(list);
        const at = Arr.findFirstIndex(all, (candidate) => candidate === link);
        if (Option.isNone(at)) return false;
        const next = at.value + by;
        if (next >= all.length) return true;
        return act(next < 0 ? fieldOf(list) : Arr.get(all, next), (to) => to.focus());
      },
    });
}

on(`${LIST}:not([data-label-filter=off]) ${ROW} ${LINK}`, { ArrowDown: step(1), ArrowUp: step(-1) }, {
  id: "label-filter-rows",
  typing: "never",
});
