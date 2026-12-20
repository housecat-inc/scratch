import * as Effect from "effect/Effect";
import * as Fiber from "effect/Fiber";
import { constVoid } from "effect/Function";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { type Answer, createPullRefresh, FAILED, LIST_MORPH, moved, type PullRefreshHost } from "./pullrefresh";

const runtime = { Effect, Fiber };
const LIST = { id: "" } as unknown as Element;
const READER = { id: "readerBody" } as unknown as Element;
const LIST_URL = "/mail?_partial=1";

type Pending<A> = { reject: (error: unknown) => void; resolve: (value: A) => void };

// fakeHost logs what the lane asks of the page, in order. Each fetch and
// each reader refresh waits until the test settles it, and a fetch rejects
// as fetch does once its signal aborts; state sets what the page reports,
// and onReload runs inside the content lane's reload.
function fakeHost() {
  const log: string[] = [];
  const departs = new Set<() => void>();
  const fetches: Pending<Answer>[] = [];
  const readers: Pending<unknown>[] = [];
  const state = { applyFails: false, navigating: false, onReload: constVoid };
  const host: PullRefreshHost = {
    apply(_pane, html) {
      log.push("apply " + html);
      return state.applyFails ? Promise.reject(new Error("swap failed")) : Promise.resolve();
    },
    fetch(url, signal) {
      log.push("fetch " + url);
      return new Promise<Answer>((resolve, reject) => {
        fetches.push({ reject, resolve });
        signal.addEventListener("abort", () => {
          log.push("abort " + url);
          reject(new DOMException("aborted", "AbortError"));
        }, { once: true });
      });
    },
    isReader: (pane) => pane === READER,
    listURL: () => LIST_URL,
    loading(on) {
      log.push("loading " + String(on));
    },
    navigating: () => state.navigating,
    onDepart(fn) {
      departs.add(fn);
      return () => {
        departs.delete(fn);
      };
    },
    refreshReader() {
      log.push("refresh reader");
      return new Promise<unknown>((resolve, reject) => {
        readers.push({ reject, resolve });
      });
    },
    reload() {
      log.push("reload");
      state.onReload();
    },
    toast(message) {
      log.push("toast " + message);
    },
  };
  return {
    depart() {
      [...departs].forEach((fn) => fn());
    },
    fetches,
    host,
    log,
    readers,
    state,
  };
}

// tick lets the Effect scheduler run what is queued on it.
async function tick(): Promise<void> {
  for (let i = 0; i < 5; i++) await vi.advanceTimersByTimeAsync(0);
}

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe("createPullRefresh", () => {
  it("fetches the list, morphs it in, and ends done with the loading bar cleared", async () => {
    const f = fakeHost();
    const lane = createPullRefresh(runtime, f.host);
    const outcome = lane.refresh(LIST);
    await tick();
    expect(f.log).toEqual(["loading true", "fetch " + LIST_URL]);
    expect(lane.idle()).toBe(false);
    f.fetches[0].resolve({ html: "<list>" });
    await tick();
    expect(await outcome).toBe("done");
    expect(f.log).toEqual(["loading true", "fetch " + LIST_URL, "apply <list>", "loading false"]);
    expect(lane.idle()).toBe(true);
  });

  it("refuses a second refresh while one runs, with no request of its own", async () => {
    const f = fakeHost();
    const lane = createPullRefresh(runtime, f.host);
    const first = lane.refresh(LIST);
    await tick();
    expect(await lane.refresh(LIST)).toBe("busy");
    expect(f.log).toEqual(["loading true", "fetch " + LIST_URL]);
    f.fetches[0].resolve({ html: "<list>" });
    await tick();
    expect(await first).toBe("done");
  });

  it("refuses a refresh while a content navigation is in flight", async () => {
    const f = fakeHost();
    f.state.navigating = true;
    const lane = createPullRefresh(runtime, f.host);
    expect(lane.idle()).toBe(false);
    expect(await lane.refresh(LIST)).toBe("busy");
    expect(f.log).toEqual([]);
  });

  it("is ended by a departing navigation, which aborts its request, with no toast", async () => {
    const f = fakeHost();
    const lane = createPullRefresh(runtime, f.host);
    const outcome = lane.refresh(LIST);
    await tick();
    f.depart();
    expect(await outcome).toBe("interrupted");
    expect(f.log).toEqual(["loading true", "fetch " + LIST_URL, "abort " + LIST_URL, "loading false"]);
    expect(lane.idle()).toBe(true);
  });

  it("does nothing on a departing navigation with no refresh under way", async () => {
    const f = fakeHost();
    createPullRefresh(runtime, f.host);
    f.depart();
    await tick();
    expect(f.log).toEqual([]);
  });

  it("ends failed through the toast when the list does not answer", async () => {
    const f = fakeHost();
    const lane = createPullRefresh(runtime, f.host);
    const outcome = lane.refresh(LIST);
    await tick();
    f.fetches[0].reject(new Error("HTTP 500"));
    await tick();
    expect(await outcome).toBe("failed");
    expect(f.log).toEqual(["loading true", "fetch " + LIST_URL, "toast " + FAILED, "loading false"]);
    expect(lane.idle()).toBe(true);
  });

  it("ends failed through the toast when the morph fails", async () => {
    const f = fakeHost();
    f.state.applyFails = true;
    const lane = createPullRefresh(runtime, f.host);
    const outcome = lane.refresh(LIST);
    await tick();
    f.fetches[0].resolve({ html: "<list>" });
    await tick();
    expect(await outcome).toBe("failed");
    expect(f.log).toEqual(["loading true", "fetch " + LIST_URL, "apply <list>", "toast " + FAILED, "loading false"]);
  });

  it("refreshes an open thread's reader through its own refresh, with no request", async () => {
    const f = fakeHost();
    const lane = createPullRefresh(runtime, f.host);
    const outcome = lane.refresh(READER);
    await tick();
    expect(f.log).toEqual(["loading true", "refresh reader"]);
    f.readers[0].resolve("<feed>");
    await tick();
    expect(await outcome).toBe("done");
    expect(f.log).toEqual(["loading true", "refresh reader", "loading false"]);
  });

  it("hands a list the server redirected to another page to the content lane's reload once the lane has ended", async () => {
    const f = fakeHost();
    const lane = createPullRefresh(runtime, f.host);
    f.state.onReload = () => f.log.push("idle " + String(lane.idle()));
    const outcome = lane.refresh(LIST);
    await tick();
    f.fetches[0].resolve({ moved: true });
    await tick();
    expect(await outcome).toBe("redirected");
    expect(f.log).toEqual(["loading true", "fetch " + LIST_URL, "loading false", "reload", "idle true"]);
  });

  it("takes the next refresh once one has ended", async () => {
    const f = fakeHost();
    const lane = createPullRefresh(runtime, f.host);
    const first = lane.refresh(LIST);
    await tick();
    f.fetches[0].resolve({ html: "<one>" });
    await tick();
    await first;
    const second = lane.refresh(LIST);
    await tick();
    f.fetches[1].resolve({ html: "<two>" });
    await tick();
    expect(await second).toBe("done");
    expect(f.log.filter((line) => line.startsWith("apply"))).toEqual(["apply <one>", "apply <two>"]);
  });
});

describe("moved", () => {
  const asked = "/mail?view=SENT&_partial=1";
  const cases: { _name: string; out: boolean; redirected: boolean; url: string }[] = [
    {
      _name: "an answer from the page asked is the list",
      out: false,
      redirected: false,
      url: "https://h.test" + asked,
    },
    {
      _name: "a redirect back to the page asked, marker kept, is the list",
      out: false,
      redirected: true,
      url: "https://h.test" + asked,
    },
    {
      _name: "a redirect to another page, marker kept, is that page's",
      out: true,
      redirected: true,
      url: "https://h.test/settings/mail?_partial=1",
    },
    {
      _name: "a redirect that dropped the marker is a whole document",
      out: true,
      redirected: true,
      url: "https://h.test/mail?view=SENT",
    },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(moved({ redirected: c.redirected, url: c.url }, asked)).toBe(c.out);
    });
  }
});

// drawn is a stand-in for an element of a row, as the page or the server drew it.
type Drawn = {
  attrs?: Record<string, string>;
  classes?: string[];
  html?: string;
  part?: boolean;
  row?: boolean;
  star?: boolean;
  swipe?: boolean;
};

// drawn is an element as the morph reads it. Its children are the markup in
// innerHTML: a clone's one child is that markup, and replaceChildren writes
// its children's markup back.
function drawn(d: Drawn) {
  const attrs: Record<string, string | undefined> = { ...d.attrs };
  const classes = new Set(d.classes);
  const element = {
    attrs,
    classList: { add: (token: string) => void classes.add(token), contains: (token: string) => classes.has(token) },
    classes,
    cloneNode: () => ({ childNodes: [element.innerHTML] }),
    getAttribute: (name: string) => attrs[name] ?? null,
    innerHTML: d.html ?? "",
    replaceChildren: (...children: string[]) => {
      element.innerHTML = children.join("");
    },
    matches: (selector: string) =>
      (selector === "[data-slot=mail-row]" && d.row === true)
      || (selector === "[data-optimistic-star]" && d.star === true)
      || (selector === "[data-swipe]" && d.swipe === true)
      || (selector === "[data-swipe-part]" && d.part === true),
    setAttribute: (name: string, value: string) => {
      attrs[name] = value;
    },
  };
  return element;
}

describe("LIST_MORPH", () => {
  const cases: {
    _name: string;
    from: Drawn;
    out: { classes: string[]; html: string; star: string | null; title: string | null };
    to: Drawn;
  }[] = [
    {
      _name: "the row the user is on keeps its outline",
      from: { classes: ["focused", "unread"], row: true },
      out: { classes: ["focused"], html: "", star: null, title: null },
      to: { row: true },
    },
    {
      _name: "another row takes the server's classes alone",
      from: { classes: ["unread"], row: true },
      out: { classes: [], html: "", star: null, title: null },
      to: { row: true },
    },
    {
      _name: "a focused element that is not a row carries nothing",
      from: { classes: ["focused"] },
      out: { classes: [], html: "", star: null, title: null },
      to: {},
    },
    {
      _name: "a date in the same instant keeps the page's local text and title",
      from: { attrs: { "data-local-time-ms": "1700000000000", title: "Tue, Nov 14, 2023" }, html: "Nov 14" },
      out: { classes: [], html: "Nov 14", star: null, title: "Tue, Nov 14, 2023" },
      to: { attrs: { "data-local-time-ms": "1700000000000" }, html: "Nov 14, 2023" },
    },
    {
      _name: "a date the refresh moved takes the server's",
      from: { attrs: { "data-local-time-ms": "1700000000000", title: "Tue, Nov 14, 2023" }, html: "Nov 14" },
      out: { classes: [], html: "Nov 15, 2023", star: null, title: null },
      to: { attrs: { "data-local-time-ms": "1700086400000" }, html: "Nov 15, 2023" },
    },
    {
      _name: "a star whose save is out keeps what it shows and the flip its next tap sends",
      from: {
        attrs: { "aria-pressed": "true", "data-optimistic-busy": "true", "hx-post": "/mail/t1/star?starred=0" },
        star: true,
      },
      out: { classes: [], html: "", star: "true /mail/t1/star?starred=0", title: null },
      to: { attrs: { "aria-pressed": "false", "hx-post": "/mail/t1/star?starred=1" }, star: true },
    },
    {
      _name: "a star whose save has settled takes the server's",
      from: {
        attrs: { "aria-pressed": "true", "data-optimistic-busy": "false", "hx-post": "/mail/t1/star?starred=0" },
        star: true,
      },
      out: { classes: [], html: "", star: "false /mail/t1/star?starred=1", title: null },
      to: { attrs: { "aria-pressed": "false", "hx-post": "/mail/t1/star?starred=1" }, star: true },
    },
  ];
  for (const c of cases) {
    it(c._name, () => {
      const from = drawn(c.from);
      const to = drawn(c.to);
      LIST_MORPH.carry!(from as unknown as Element, to as unknown as Element);
      const pressed = to.attrs["aria-pressed"];
      expect({
        classes: [...to.classes].sort(),
        html: to.innerHTML,
        star: pressed === undefined ? null : pressed + " " + to.attrs["hx-post"],
        title: to.attrs.title ?? null,
      }).toEqual(c.out);
    });
  }
});

describe("LIST_MORPH swipe", () => {
  const cases: { _name: string; from: Drawn; out: string | null; to: Drawn }[] = [
    {
      _name: "an open row keeps how far it slid",
      from: { attrs: { style: "--swipe-x:-176px" }, row: true, swipe: true },
      out: "--swipe-x:-176px",
      to: { row: true, swipe: true },
    },
    {
      _name: "a style the server draws keeps it and gains the slide",
      from: { attrs: { style: "--swipe-x: -88px;" }, row: true, swipe: true },
      out: "--x:1;--swipe-x: -88px",
      to: { attrs: { style: "--x:1" }, row: true, swipe: true },
    },
    {
      _name: "a closed row takes the server's style",
      from: { row: true, swipe: true },
      out: null,
      to: { row: true, swipe: true },
    },
    {
      _name: "an open row keeps every swipe declaration and drops the rest",
      from: { attrs: { style: "--swipe-x:-176px; color: red" }, row: true, swipe: true },
      out: "--swipe-x:-176px",
      to: { row: true, swipe: true },
    },
    {
      _name: "an action of an open row keeps how far it has grown in",
      from: { attrs: { style: "--swipe-scale: 1; --swipe-opacity: 1; --swipe-slot-width: 80px;" }, part: true },
      out: "--swipe-scale: 1;--swipe-opacity: 1;--swipe-slot-width: 80px",
      to: { part: true },
    },
    {
      _name: "an element that is no swipe row carries no slide",
      from: { attrs: { style: "--swipe-x:-176px" } },
      out: null,
      to: {},
    },
  ];
  for (const c of cases) {
    it(c._name, () => {
      const to = drawn(c.to);
      LIST_MORPH.carry!(drawn(c.from) as unknown as Element, to as unknown as Element);
      expect(to.attrs.style ?? null).toBe(c.out);
    });
  }
});

// The swipe tray's star names its next action, which its caption reads, so
// a refresh during its save keeps the label beside what it shows.
it("LIST_MORPH keeps a pending swipe star's label with what it shows", () => {
  const to = drawn({ attrs: { "aria-label": "Star", "aria-pressed": "false" }, star: true });
  LIST_MORPH.carry!(
    drawn({
      attrs: { "aria-label": "Unstar", "aria-pressed": "true", "data-optimistic-busy": "true" },
      star: true,
    }) as unknown as Element,
    to as unknown as Element,
  );
  expect([to.attrs["aria-label"], to.attrs["aria-pressed"]]).toEqual(["Unstar", "true"]);
});
