// The rules ./labelfilter follows, apart from the page so a test can read
// them: how a label's path and what is typed are folded, and which rows of
// the label tree a filter shows and which folders it opens.

import * as Arr from "effect/Array";
import { pipe } from "effect/Function";
import * as Str from "effect/String";

// foldLabel folds text for a label match: lowercased, then decomposed so
// every accent is a combining mark of its own, and the marks dropped, so
// "Résumé" and "resume" fold alike. Lowercasing first matters: it turns İ
// into i and a combining dot, which then goes with the other marks. Final
// sigma folds to σ, since lowercasing writes Σ as ς or σ by its position.
// Only the browser matches labels, so nothing on the server has to fold the
// same way.
export function foldLabel(text: string): string {
  return pipe(text, Str.toLowerCase, Str.normalize("NFD"), Str.replaceAll(/\p{M}+/gu, ""), Str.replaceAll("ς", "σ"));
}

// LabelTreeNode is a label row as the filter reads the tree: its full path
// (Label.Name, such as Work/Clients/Acme), its row, and the rows of its
// sublabels.
export interface LabelTreeNode<T> {
  readonly children: readonly LabelTreeNode<T>[];
  readonly path: string;
  readonly row: T;
}

// Filtered is what a filter makes of the tree: whether it filters at all,
// the rows it shows, the rows whose folders it opens, and the rows that
// match, in the tree's order.
export interface Filtered<T> {
  readonly active: boolean;
  readonly matches: readonly T[];
  readonly opened: ReadonlySet<T>;
  readonly shown: ReadonlySet<T>;
}

// needle is query as a label's path is searched for it: folded and trimmed.
function needle(query: string): string {
  return Str.trim(foldLabel(query));
}

// filtering is whether query filters anything: a query of only spaces does
// not.
export function filtering(query: string): boolean {
  return needle(query) !== "";
}

// labelMatches is whether a label's full path (Label.Name, such as
// Work/Clients/Acme) holds query anywhere, both folded. Since a sublabel's
// path starts with its parent's, everything below a match matches too.
export function labelMatches(query: string, path: string): boolean {
  return Str.includes(needle(query))(foldLabel(path));
}

// filterLabels filters roots, in the order they are drawn, by query: a row
// shows when it or any label below it matches, so a match keeps the folders
// it sits in for context, and a folder opens when a label below it matches.
// When query filters nothing, every row shows, none opens and none matches.
// query is folded once for the whole tree, not once a row.
export function filterLabels<T>(query: string, roots: readonly LabelTreeNode<T>[]): Filtered<T> {
  const folded = needle(query);
  const holds = Str.includes(folded);
  const active = folded !== "";
  const matches: T[] = [];
  const opened = new Set<T>();
  const shown = new Set<T>();
  const visit = (node: LabelTreeNode<T>): boolean => {
    const own = !active || holds(foldLabel(node.path));
    if (own && active) matches.push(node.row);
    const below = Arr.reduce(node.children, false, (any, child) => visit(child) || any);
    if (below && active) opened.add(node.row);
    if (own || below) shown.add(node.row);
    return own || below;
  };
  Arr.forEach(roots, (root) => {
    visit(root);
  });
  return { active, matches, opened, shown };
}
