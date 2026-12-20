import { constVoid } from "effect/Function";
import { describe, expect, it } from "vite-plus/test";

import {
  decide,
  type Decision,
  hooks,
  type Issued,
  type Nav,
  on,
  pageOf,
  partial,
  pushFor,
  redirected,
  shown,
  swappableURL,
} from "./content";

// A Nav as the lane records it, with the fields decide() never reads filled
// in once. The ctx is shaped like htmx's, since the type asks for it, but
// nothing here dereferences it.
function nav(issued: Issued): Nav {
  return {
    ctx: {
      request: { abort: constVoid, action: "/mail/t1?_partial=1", method: "GET", signal: new AbortController().signal },
      sourceElement: null,
      target: null,
    },
    issued,
    method: "GET",
    returning: false,
    url: new URL("http://housecat.test/mail/t1"),
  };
}

describe("decide", () => {
  const cases: { entry: string; issued: Issued; name: string; out: Decision }[] = [
    {
      entry: "/mail?view=SENT",
      issued: { chat: "one", compact: false, railSource: false },
      name: "docked carries, whatever the source",
      out: "carry-chat",
    },
    {
      entry: "/mail/t1",
      issued: { chat: "one", compact: false, railSource: true },
      name: "docked carries from inside the rail too",
      out: "carry-chat",
    },
    {
      entry: "/mail/t1",
      issued: { chat: null, compact: true, railSource: false },
      name: "a request issued before chat opened carries",
      out: "carry-chat",
    },
    {
      entry: "/mail?view=SENT",
      issued: { chat: "one", compact: true, railSource: false },
      name: "a view picked outside the rail while chat showed drops",
      out: "drop-chat",
    },
    {
      entry: "/mail",
      issued: { chat: "one", compact: true, railSource: true },
      name: "a rail link to the inbox closes",
      out: "close-chat",
    },
    {
      entry: "/mail/t1?account=a%40example.com#message",
      issued: { chat: "one", compact: true, railSource: true },
      name: "a rail link to a thread closes, whatever its query and hash",
      out: "close-chat",
    },
    {
      entry: "/files/",
      issued: { chat: "one", compact: true, railSource: true },
      name: "a rail link to a card page is left as it is",
      out: "as-is",
    },
    {
      entry: "/codex?chat=one",
      issued: { chat: "one", compact: true, railSource: true },
      name: "the chat path itself is not a mail page",
      out: "as-is",
    },
    {
      entry: "/mail/t1/attachments/a1",
      issued: { chat: "one", compact: true, railSource: true },
      name: "a path under a thread is not a thread",
      out: "as-is",
    },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(decide(nav(c.issued), c.entry)).toBe(c.out);
    });
  }

  it("a history update the lane did not record changes nothing", () => {
    expect(decide(null, "/mail")).toBe("as-is");
  });
});

describe("on", () => {
  it("registers a hook once and the unsubscribe removes it", () => {
    const seen: string[] = [];
    const fn = (n: Nav) => {
      seen.push(n.url.pathname);
    };
    const off = on("arrive", fn);
    on("arrive", fn);
    const n = nav({ chat: null, compact: false, railSource: false });
    for (const hook of hooks.arrive) hook(n);
    expect(seen).toEqual(["/mail/t1"]);
    off();
    for (const hook of hooks.arrive) hook(n);
    expect(seen).toEqual(["/mail/t1"]);
  });
});

describe("pageOf", () => {
  const cases: { href: string; name: string; out: string }[] = [
    { href: "/mail?chat=one", name: "drops the chat param", out: "/mail" },
    { href: "/mail?view=SENT&chat=one", name: "keeps the rest of the query", out: "/mail?view=SENT" },
    { href: "/mail/t1#message", name: "leaves the hash out", out: "/mail/t1" },
    { href: "/settings/profile", name: "a card page is itself", out: "/settings/profile" },
    { href: "/settings/profile?_partial=1", name: "drops the response marker", out: "/settings/profile" },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(pageOf(c.href, "http://housecat.test/mail")).toBe(c.out);
    });
  }
});

describe("on restore", () => {
  it("registers a restore hook apart from the navigation hooks and the unsubscribe removes it", () => {
    const seen: string[] = [];
    const off = on("restore", (r) => {
      seen.push(r.url.pathname);
    });
    for (const hook of hooks.restore) hook({ url: new URL("http://housecat.test/mail") });
    expect(seen).toEqual(["/mail"]);
    off();
    expect(hooks.restore.size).toBe(0);
  });
});

describe("swappableURL", () => {
  const base = "http://housecat.test/mail";
  const cards = ["/settings", "/tasks"];
  const cases: { name: string; out: string | null; path: string }[] = [
    { name: "the mail home", out: "/mail", path: "/mail" },
    { name: "a thread keeps its query and hash", out: "/mail/t1?account=a#m", path: "/mail/t1?account=a#m" },
    { name: "a relative path resolves against the base", out: "/mail?q=ada", path: "?q=ada" },
    { name: "the empty path is the base", out: "/mail", path: "" },
    { name: "a card page", out: "/settings/profile", path: "/settings/profile" },
    { name: "a card root", out: "/tasks", path: "/tasks" },
    { name: "a sibling of the mail path is not a mail page", out: null, path: "/mailbox" },
    { name: "a sibling of a card path is not a card page", out: null, path: "/settingsx" },
    { name: "a page off the card's list", out: null, path: "/files/" },
    { name: "another origin", out: null, path: "https://evil.test/mail" },
    { name: "a protocol-relative host is another origin", out: null, path: "//evil.test/mail" },
    { name: "a download", out: null, path: "/mail/t1/attachments/a1?download=1" },
  ];
  for (const c of cases) {
    it(c.name, () => {
      const url = swappableURL(c.path, base, cards);
      expect(url ? url.pathname + url.search + url.hash : null).toBe(c.out);
    });
  }
});

describe("partial and shown", () => {
  it("partial asks for the content alone and drops the hash", () => {
    expect(partial(new URL("http://housecat.test/mail/t1?account=a#m"))).toBe("/mail/t1?account=a&_partial=1");
  });
  it("partial sets the marker once", () => {
    expect(partial(new URL("http://housecat.test/mail?_partial=1&view=SENT"))).toBe("/mail?_partial=1&view=SENT");
  });
  it("shown drops the marker and keeps the hash", () => {
    expect(shown(new URL("http://housecat.test/mail?_partial=1&view=SENT#x"))).toBe("/mail?view=SENT#x");
  });
});

describe("redirected", () => {
  it("is nothing for a response that was not redirected", () => {
    expect(redirected({ redirected: false, url: "http://housecat.test/mail?_partial=1" })).toBeNull();
  });
  it("names the page and that the partial marker survived", () => {
    expect(redirected({ redirected: true, url: "http://housecat.test/mail/t2?_partial=1&account=a&chat=new" })).toEqual(
      { page: "/mail/t2?account=a&chat=new", partial: true },
    );
  });
  it("names the page and that the marker was dropped", () => {
    expect(redirected({ redirected: true, url: "http://housecat.test/settings/mail" })).toEqual({
      page: "/settings/mail",
      partial: false,
    });
  });
});

describe("pushFor", () => {
  it("pushes another page", () => {
    expect(pushFor("/mail/t2?chat=new", "/mail/t1?chat=new")).toBe("/mail/t2?chat=new");
  });
  it("pushes nothing for the page already shown", () => {
    expect(pushFor("/mail?view=SENT", "/mail?view=SENT")).toBe(false);
  });
});
