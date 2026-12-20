import { describe, expect, it } from "vite-plus/test";

import { covered, type Marks, nearest, place, reconcile, type Tree } from "./keycover";

// A node in a plain tree: its id, its children, the attributes it carries,
// and whether it is quiet (a script or a template).
type N = { attrs: Set<string>; children: N[]; id: string; parent: N | null; quiet?: boolean };

function node(id: string, children: N[] = [], quiet = false): N {
  const n: N = { attrs: new Set(), children, id, parent: null, quiet };
  for (const child of children) child.parent = n;
  return n;
}

const tree: Tree<N> = {
  children: (n) => n.children,
  parent: (n) => n.parent,
};
const quiet = (n: N): boolean => n.quiet === true;
const ids = (nodes: N[]): string[] => nodes.map((n) => n.id);

// body holds a top bar, a main with a list of rows, a live region, a script,
// a sidebar aside beside its backdrop, and a bottom bar.
function page() {
  const rows = [node("r1"), node("r2"), node("r3")];
  const list = node("list", rows);
  const main = node("main", [list, node("toast")]);
  const live = node("live");
  const script = node("script", [], true);
  const backdrop = node("backdrop");
  const aside = node("aside", [node("a1"), node("a2")]);
  const topbar = node("topbar");
  const bottombar = node("bottombar");
  const body = node("body", [topbar, main, live, script, backdrop, aside, bottombar]);
  return { aside, backdrop, body, bottombar, list, live, main, rows, script, topbar };
}

describe("covered", () => {
  it("lists every sibling of a shown node or of its ancestors, never descending into one", () => {
    const p = page();
    expect(ids(covered(p.body, [p.aside, p.backdrop], tree, quiet))).toEqual(["topbar", "main", "live", "bottombar"]);
  });

  it("walks into an ancestor of a shown node and lists its other children", () => {
    const p = page();
    expect(ids(covered(p.body, [p.rows[1], p.live], tree, quiet))).toEqual([
      "topbar",
      "r1",
      "r3",
      "toast",
      "backdrop",
      "aside",
      "bottombar",
    ]);
  });

  it("skips a quiet node and a shown one, and lists nothing for no shown node", () => {
    const p = page();
    expect(ids(covered(p.body, [p.aside, p.backdrop, p.live], tree, quiet))).toEqual(["topbar", "main", "bottombar"]);
    expect(ids(covered(p.body, [], tree, quiet))).toEqual([]);
  });
});

describe("reconcile", () => {
  const marks: Marks<N> = {
    has: (n, name) => n.attrs.has(name),
    remove: (n, name) => n.attrs.delete(name),
    set: (n, name) => n.attrs.add(name),
  };
  const state = (nodes: N[]): string[] => nodes.map((n) => n.id + ":" + Array.from(n.attrs).sort().join("+"));

  it("marks what is wanted and releases only what it marked", () => {
    const p = page();
    reconcile("inert", "mark", [], [p.main, p.topbar], marks);
    expect(state([p.main, p.topbar, p.bottombar])).toEqual(["main:inert+mark", "topbar:inert+mark", "bottombar:"]);
    reconcile("inert", "mark", [p.main, p.topbar], [p.topbar], marks);
    expect(state([p.main, p.topbar])).toEqual(["main:", "topbar:inert+mark"]);
    reconcile("inert", "mark", [p.topbar], [], marks);
    expect(state([p.main, p.topbar])).toEqual(["main:", "topbar:"]);
  });

  it("leaves an author-owned attribute alone, wanted or not", () => {
    const p = page();
    p.main.attrs.add("inert");
    reconcile("inert", "mark", [], [p.main, p.topbar], marks);
    expect(state([p.main, p.topbar])).toEqual(["main:inert", "topbar:inert+mark"]);
    reconcile("inert", "mark", [p.topbar], [], marks);
    expect(state([p.main, p.topbar])).toEqual(["main:inert", "topbar:"]);
  });

  it("puts the attribute back on a marked node that lost it", () => {
    const p = page();
    reconcile("inert", "mark", [], [p.main], marks);
    p.main.attrs.delete("inert");
    reconcile("inert", "mark", [p.main], [p.main], marks);
    expect(state([p.main])).toEqual(["main:inert+mark"]);
  });

  it("writes nothing that is already there", () => {
    const p = page();
    const writes: string[] = [];
    const counted: Marks<N> = {
      ...marks,
      set: (n, name) => {
        writes.push(n.id + ":" + name);
        marks.set(n, name);
      },
    };
    reconcile("inert", "mark", [], [p.main, p.topbar], counted);
    expect(writes).toEqual(["main:mark", "main:inert", "topbar:mark", "topbar:inert"]);
    reconcile("inert", "mark", [p.main, p.topbar], [p.main, p.topbar], counted);
    expect(writes).toHaveLength(4);
  });
});

describe("nearest", () => {
  // remove takes n out of the tree the way the DOM does: its parent forgets
  // it and it forgets its parent, keeping its own subtree.
  function remove(n: N): void {
    const parent = n.parent;
    if (!parent) return;
    parent.children.splice(parent.children.indexOf(n), 1);
    n.parent = null;
  }
  // replace puts fresh in place of parent's children.
  function replace(parent: N, fresh: N[]): void {
    for (const child of parent.children) child.parent = null;
    parent.children = fresh;
    for (const child of fresh) child.parent = parent;
  }
  function fixture() {
    const a = node("a", [node("a1"), node("a2")]);
    const rows = [node("r1"), node("r2"), node("r3")];
    const list = node("list", rows);
    const b = node("b", [node("b1")]);
    const body = node("body", [a, list, b]);
    return { a, b, body, list, rows };
  }
  const flat = (n: N): N[] => [n, ...n.children.flatMap(flat)];
  // stops are the candidates: every leaf in document order, which stands in
  // for tabbable's list.
  const stops = (body: N): N[] => flat(body).filter((n) => n.children.length === 0 && n !== body);

  it("takes the next control under the same parent once the focused one is removed", () => {
    const f = fixture();
    const lost = place(f.rows[1], tree);
    remove(f.rows[1]);
    expect(nearest(lost, stops(f.body), tree)?.id).toBe("r3");
  });

  it("takes the last control before it when none follows under the same parent", () => {
    const f = fixture();
    const lost = place(f.rows[2], tree);
    remove(f.rows[2]);
    expect(nearest(lost, stops(f.body), tree)?.id).toBe("r2");
  });

  it("lands at the same index when the parent's children were replaced", () => {
    const f = fixture();
    const lost = place(f.rows[1], tree);
    replace(f.list, [node("s1"), node("s2"), node("s3")]);
    expect(nearest(lost, stops(f.body), tree)?.id).toBe("s2");
  });

  it("climbs to the first control after the removed branch when the whole branch was replaced", () => {
    const f = fixture();
    const lost = place(f.rows[1], tree);
    const fresh = node("list2", [node("s1"), node("s2")]);
    f.body.children.splice(1, 1, fresh);
    fresh.parent = f.body;
    f.list.parent = null;
    expect(nearest(lost, stops(f.body), tree)?.id).toBe("s1");
  });

  it("prefers depth over document order", () => {
    const f = fixture();
    const lost = place(f.rows[2], tree);
    replace(f.list, [node("s1")]);
    expect(nearest(lost, stops(f.body), tree)?.id).toBe("s1");
  });

  it("never picks a control inside the lost node and answers null with no candidate", () => {
    const f = fixture();
    const lost = place(f.list, tree);
    expect(nearest(lost, stops(f.body), tree)?.id).toBe("b1");
    expect(nearest(lost, [], tree)).toBeNull();
  });

  it("records a place as the chain from the root and each node's index", () => {
    const f = fixture();
    const at = place(f.rows[1], tree);
    expect(at.chain.map((n) => n.id)).toEqual(["body", "list", "r2"]);
    expect(at.at).toEqual([0, 1, 1]);
  });
});
