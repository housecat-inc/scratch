import { describe, expect, it } from "vite-plus/test";

import {
  type Arrival,
  arrival,
  type Memory,
  parseMemory,
  returnsOnLoad,
  SCROLLER,
  scrollerOf,
  storageKey,
} from "./scrollmemoryrules";

describe("storageKey", () => {
  it("files a page's memory under the mail:list: names", () => {
    expect(storageKey("/mail?account=a%40example.com")).toBe("mail:list:/mail?account=a%40example.com");
  });
});

describe("parseMemory", () => {
  const cases: { name: string; out: Memory | null; raw: string | null }[] = [
    { name: "nothing saved", out: null, raw: null },
    { name: "an empty slot", out: null, raw: "" },
    { name: "not JSON", out: null, raw: "{" },
    { name: "JSON that is not an object", out: null, raw: "600" },
    { name: "no offset", out: null, raw: '{"rowID":"t1"}' },
    { name: "an offset that is not a number", out: null, raw: '{"scrollTop":"600"}' },
    { name: "a row that is not an id", out: null, raw: '{"rowID":7,"scrollTop":600}' },
    { name: "an offset and a row", out: { rowID: "t1", scrollTop: 600 }, raw: '{"rowID":"t1","scrollTop":600}' },
    { name: "an offset alone", out: { rowID: "", scrollTop: 600 }, raw: '{"scrollTop":600}' },
    { name: "a negative offset is the top", out: { rowID: "", scrollTop: 0 }, raw: '{"rowID":"","scrollTop":-4}' },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(parseMemory(c.raw)).toEqual(c.out);
    });
  }
});

describe("arrival", () => {
  const cases: { name: string; nav: { returning: boolean } | null; out: Arrival }[] = [
    { name: "a swap the lane did not make keeps the memory", nav: null, out: "keep" },
    { name: "a returning navigation restores it", nav: { returning: true }, out: "restore" },
    { name: "any other navigation forgets it", nav: { returning: false }, out: "forget" },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(arrival(c.nav)).toBe(c.out);
    });
  }
});

describe("scrollerOf", () => {
  it("asks the page for its list or its reader, once", () => {
    const asked: string[] = [];
    const scroller = {} as HTMLElement;
    const view = {
      querySelector(selector: string) {
        asked.push(selector);
        return scroller;
      },
    } as unknown as ParentNode;
    expect(scrollerOf(view)).toBe(scroller);
    expect(asked).toEqual([SCROLLER]);
    expect(SCROLLER).toBe("[data-slot=mail-list], #readerBody");
  });
});

describe("returnsOnLoad", () => {
  const cases: { name: string; type: string | undefined; out: boolean }[] = [
    { name: "a reload returns", type: "reload", out: true },
    { name: "a back or forward traversal returns", type: "back_forward", out: true },
    { name: "a link or a typed URL arrives", type: "navigate", out: false },
    { name: "a prerender arrives", type: "prerender", out: false },
    { name: "no navigation entry arrives", type: undefined, out: false },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(returnsOnLoad(c.type)).toBe(c.out);
    });
  }
});
