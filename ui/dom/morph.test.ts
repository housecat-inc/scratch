import { constVoid } from "effect/Function";
import { describe, expect, it } from "vite-plus/test";

import { extension, install, morph, type MorphHtmx, type MorphRule } from "./morph";

// element is a stand-in for a DOM element that holds itself and the
// elements in inside. One the page drew carries every attribute asked
// about; one the morph has just built carries none.
function element(name: string, inside: Element[] = [], built = false): Element {
  const self = {
    contains: (other: unknown) => other === self || inside.includes(other as Element),
    hasAttribute: () => !built,
    name,
    nodeType: 1,
  };
  return self as unknown as Element;
}

function nameOf(el: unknown): string {
  return (el as { name: string }).name;
}

type Swap = { fail: (error: unknown) => void; finish: () => void; options: Parameters<MorphHtmx["swap"]>[0] };

// heldSwap is htmx as morph uses it, each swap held until the test ends it.
function heldSwap() {
  const swaps: Swap[] = [];
  const htmx: MorphHtmx = {
    registerExtension: constVoid,
    swap(options) {
      return new Promise<void>((resolve, reject) => {
        swaps.push({ fail: reject, finish: resolve, options });
      });
    },
  };
  return { htmx, swaps };
}

const row = element("row");
const built = element("built", [], true);
const list = element("list", [row, built]);
const sidebar = element("sidebar");
const rule: MorphRule = { ignore: ["data-current", "data-swipe", "tabindex"] };

describe("install", () => {
  it("registers the morph extension with htmx", () => {
    const names: string[] = [];
    install({ registerExtension: (name) => void names.push(name) });
    expect(names).toEqual(["housecat-morph"]);
  });
});

describe("morph", () => {
  it("morphs html into the target's children, with the target as the source", async () => {
    const h = heldSwap();
    const done = morph(h.htmx, list, "<p></p>", rule);
    expect(
      h.swaps.map((s) => [s.options.swap, s.options.text, nameOf(s.options.target), nameOf(s.options.sourceElement)]),
    )
      .toEqual([["innerMorph", "<p></p>", "list", "list"]]);
    h.swaps[0].finish();
    await done;
  });

  const attrCases: { _name: string; attr: string; el: Element; out: boolean; when: "after" | "during" | "failed" }[] = [
    {
      _name: "an ignored attribute inside the morph is left alone",
      attr: "data-current",
      el: row,
      out: false,
      when: "during",
    },
    {
      _name: "an ignored attribute is kept by its whole name",
      attr: "data-swipe",
      el: row,
      out: false,
      when: "during",
    },
    {
      _name: "an attribute whose name extends an ignored one is morphed",
      attr: "data-swipe-commit",
      el: row,
      out: true,
      when: "during",
    },
    { _name: "an attribute the rule does not name is morphed", attr: "class", el: row, out: true, when: "during" },
    {
      _name: "an element the morph builds afresh takes the server's ignored attribute",
      attr: "tabindex",
      el: built,
      out: true,
      when: "during",
    },
    {
      _name: "an ignored attribute outside the morph's target is morphed",
      attr: "data-current",
      el: sidebar,
      out: true,
      when: "during",
    },
    { _name: "the rule ends with its swap", attr: "data-current", el: row, out: true, when: "after" },
    { _name: "the rule ends with a swap that fails", attr: "data-current", el: row, out: true, when: "failed" },
  ];
  for (const c of attrCases) {
    it(c._name, async () => {
      const h = heldSwap();
      const done = morph(h.htmx, list, "", rule);
      if (c.when === "after") {
        h.swaps[0].finish();
        await done;
      }
      if (c.when === "failed") {
        h.swaps[0].fail(new Error("swap"));
        await expect(done).rejects.toThrow("swap");
      }
      expect(extension.htmx_before_morph_attr(c.el, { attrName: c.attr, newValue: null })).toBe(c.out);
      if (c.when === "during") {
        h.swaps[0].finish();
        await done;
      }
    });
  }

  it("carries what the page drew onto the server's copy of an element inside the morph", async () => {
    const carried: string[] = [];
    const h = heldSwap();
    const fresh = element("fresh row");
    const done = morph(h.htmx, list, "", {
      carry: (from, to) => void carried.push(nameOf(from) + " -> " + nameOf(to)),
      ignore: [],
    });
    expect(extension.htmx_before_morph_node(row, { newNode: fresh, oldNode: row })).toBe(true);
    extension.htmx_before_morph_node(sidebar, { newNode: fresh, oldNode: sidebar });
    extension.htmx_before_morph_node(row, { newNode: { nodeType: 3 } as unknown as Node, oldNode: row });
    h.swaps[0].finish();
    await done;
    expect(carried).toEqual(["row -> fresh row"]);
  });
});
