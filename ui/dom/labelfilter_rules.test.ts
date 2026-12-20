import { describe, expect, it } from "vite-plus/test";

import { filterLabels, foldLabel, type LabelTreeNode } from "./labelfilter_rules";

// tree builds nodes from full paths, nesting each under the longest path
// before it that is a "/"-prefix of its own, as the sidebar nests labels;
// each node's row is its path.
function tree(...paths: string[]): LabelTreeNode<string>[] {
  type Node = { children: Node[]; path: string; row: string };
  const roots: Node[] = [];
  const all: Node[] = [];
  for (const path of paths) {
    const node: Node = { children: [], path, row: path };
    let parent: Node | undefined;
    for (const n of all) {
      if (path.startsWith(n.path + "/") && n.path.length > (parent?.path.length ?? -1)) parent = n;
    }
    (parent === undefined ? roots : parent.children).push(node);
    all.push(node);
  }
  return roots;
}

describe("foldLabel", () => {
  const cases: { in: string; want: string }[] = [
    { in: "Work", want: "work" },
    { in: "Résumé", want: "resume" },
    { in: "Résumé", want: "resume" },
    { in: "İstanbul", want: "istanbul" },
    { in: "ΟΔΟΣ", want: "οδοσ" },
    { in: "οδός", want: "οδοσ" },
    { in: "Straße", want: "straße" },
    { in: "東京/会議", want: "東京/会議" },
  ];
  for (const c of cases) {
    it(`folds ${c.in}`, () => {
      expect(foldLabel(c.in)).toBe(c.want);
    });
  }
});

describe("filterLabels", () => {
  const labels = tree(
    "Inbox zero",
    "Work",
    "Work/Clients",
    "Work/Clients/Acme",
    "Work/Hiring",
    "Personal",
    "Personal/Café",
  );

  it("shows every row and opens nothing with no query", () => {
    for (const query of ["", "   "]) {
      const got = filterLabels(query, labels);
      expect(new Set(got.shown)).toEqual(
        new Set(labels.flatMap(function rows(n): string[] {
          return [n.row, ...n.children.flatMap(rows)];
        })),
      );
      expect([...got.opened]).toEqual([]);
      expect(got.matches).toEqual([]);
    }
  });

  it("matches a parent and everything under it", () => {
    const got = filterLabels("work", labels);
    expect(got.matches).toEqual(["Work", "Work/Clients", "Work/Clients/Acme", "Work/Hiring"]);
    expect(new Set(got.shown)).toEqual(new Set(["Work", "Work/Clients", "Work/Clients/Acme", "Work/Hiring"]));
    expect(new Set(got.opened)).toEqual(new Set(["Work", "Work/Clients"]));
  });

  it("keeps a nested match's parents and opens their folders", () => {
    const got = filterLabels("acme", labels);
    expect(got.matches).toEqual(["Work/Clients/Acme"]);
    expect(new Set(got.shown)).toEqual(new Set(["Work", "Work/Clients", "Work/Clients/Acme"]));
    expect(new Set(got.opened)).toEqual(new Set(["Work", "Work/Clients"]));
  });

  it("matches anywhere in the full path, ignoring case and accents", () => {
    expect(filterLabels("ork/cli", labels).matches).toEqual(["Work/Clients", "Work/Clients/Acme"]);
    expect(filterLabels("CAFE", labels).matches).toEqual(["Personal/Café"]);
    expect(filterLabels("  café ", labels).matches).toEqual(["Personal/Café"]);
  });

  it("shows and opens nothing when nothing matches", () => {
    const got = filterLabels("zzz", labels);
    expect(got.matches).toEqual([]);
    expect([...got.shown]).toEqual([]);
    expect([...got.opened]).toEqual([]);
  });
});
