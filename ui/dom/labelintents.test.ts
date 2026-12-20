import * as Effect from "effect/Effect";
import * as Fiber from "effect/Fiber";
import * as Semaphore from "effect/Semaphore";
import { describe, expect, it } from "vite-plus/test";

import {
  chipShown,
  createLabelIntents,
  editValue,
  type LabelFacts,
  type LabelHost,
  type LabelProjection,
  type LabelResponse,
  LIST_HIDE,
  LIST_SHOW,
  LIST_SHOW_IF_UNREAD,
  MESSAGE_HIDE,
  MESSAGE_SHOW,
  projectLabels,
  REMOVED,
} from "./labelintents";

const A = "me@example.com";

function label(id: string, name: string, extra: Partial<LabelFacts> = {}): LabelFacts {
  return { housecat: false, id, list: LIST_SHOW, message: MESSAGE_SHOW, name, parent: "", ...extra };
}

type Post = {
  // answer is the server drawing the sidebar as facts, which htmx swaps in
  // before the post resolves, and, when Gmail stopped partway, the toast
  // the answer brings.
  answer: (facts: LabelFacts[], stopped?: string) => void;
  body: URLSearchParams;
  keepalive: boolean;
  resolve: (r: LabelResponse) => void;
  reject: (e: Error) => void;
  url: string;
};

// harness is the intents over a page whose sidebar is facts: the server's
// sidebar is the facts it draws. Posts wait for the test to answer them.
function harness(facts: LabelFacts[]) {
  const page = { facts, drawn: undefined as LabelProjection | undefined };
  const posts: Post[] = [];
  const served: string[] = [];
  const toasts: string[] = [];
  let reloads = 0;
  const host: LabelHost = {
    facts: () => page.facts,
    draw: (_account, projection) => page.drawn = projection,
    post: (url, body, keepalive) =>
      new Promise<LabelResponse>((resolve, reject) =>
        posts.push({
          answer(drawn, stopped = "") {
            page.facts = drawn;
            if (stopped) served.push(stopped);
            resolve({ ok: true, stopped: stopped !== "", text: "" });
          },
          body,
          keepalive,
          reject,
          resolve,
          url,
        })
      ),
    reloadRows: () => reloads++,
    toast: (message) => toasts.push(message),
  };
  const intents = createLabelIntents(host, { Effect, Fiber, Semaphore });
  intents.seed(A);
  return { intents, page, posts, reloads: () => reloads, served, toasts };
}

async function settle(): Promise<void> {
  for (let i = 0; i < 3; i++) await new Promise<void>((resolve) => setTimeout(resolve, 0));
}

describe("list visibility", () => {
  it("moves a top-level label and its sublabels under More before the server answers", () => {
    const { intents, page, posts } = harness([
      label("L1", "Clients"),
      label("L2", "Clients/Deals", { parent: "L1" }),
      label("L3", "Archive"),
    ]);
    intents.set(A, "list", "L1", LIST_HIDE);
    expect(posts).toHaveLength(0);
    expect(page.drawn!.shown).toEqual(["L3"]);
    expect(page.drawn!.more).toEqual(["L1"]);
    expect(page.drawn!.children.get("L1")).toEqual(["L2"]);
  });

  it("puts a label shown again back in Gmail's order: 🐈 labels first, then by name ignoring case", () => {
    const { intents, page } = harness([
      label("L9", "🐈 Waiting", { housecat: true }),
      label("L1", "beta"),
      label("L2", "Alpha", { list: LIST_HIDE }),
      label("L3", "gamma"),
    ]);
    expect(page.drawn!.more).toEqual(["L2"]);
    intents.set(A, "list", "L2", LIST_SHOW);
    expect(page.drawn!.shown).toEqual(["L9", "L2", "L1", "L3"]);
    expect(page.drawn!.more).toEqual([]);
  });

  it("hides a show-if-unread label only when nothing in it is unread", () => {
    const { intents, page } = harness([
      label("L1", "Read", { unread: 0 }),
      label("L2", "Busy", { unread: 3 }),
      label("L3", "Unknown"),
    ]);
    for (const id of ["L1", "L2", "L3"]) intents.set(A, "list", id, LIST_SHOW_IF_UNREAD);
    expect(page.drawn!.more).toEqual(["L1"]);
    expect(page.drawn!.shown).toEqual(["L2", "L3"]);
  });

  it("does not move a sublabel, but keeps its choice", () => {
    const { intents, page } = harness([label("L1", "Clients"), label("L2", "Clients/Deals", { parent: "L1" })]);
    intents.set(A, "list", "L2", LIST_HIDE);
    expect(page.drawn!.more).toEqual([]);
    expect(page.drawn!.children.get("L1")).toEqual(["L2"]);
    expect(page.drawn!.labels.get("L2")!.list).toBe(LIST_HIDE);
  });
});

describe("message visibility", () => {
  it("hides the label's chips at once and shows them again", () => {
    const { intents, page } = harness([label("L1", "Clients")]);
    intents.set(A, "message", "L1", MESSAGE_HIDE);
    expect(chipShown(page.drawn!.labels.get("L1")!)).toBe(false);
    intents.set(A, "message", "L1", MESSAGE_SHOW);
    expect(chipShown(page.drawn!.labels.get("L1")!)).toBe(true);
  });
});

describe("saving", () => {
  it("folds quick changes into one request", async () => {
    const { intents, posts } = harness([label("L1", "Clients"), label("L3", "Archive")]);
    intents.set(A, "list", "L1", LIST_HIDE);
    intents.set(A, "message", "L3", MESSAGE_HIDE);
    await settle();
    expect(posts).toHaveLength(1);
    expect(posts[0].url).toBe("/mail/labels/visibility?account=me%40example.com");
    expect(JSON.parse(posts[0].body.get("changes")!)).toEqual([
      { field: "list", label: "L1", value: LIST_HIDE },
      { field: "message", label: "L3", value: MESSAGE_HIDE },
    ]);
  });

  it("puts the label back and says why when the server refuses", async () => {
    const { intents, page, posts, toasts } = harness([label("L1", "Clients"), label("L3", "Archive")]);
    intents.set(A, "list", "L1", LIST_HIDE);
    await settle();
    posts[0].resolve({
      ok: false,
      stopped: false,
      text: JSON.stringify({ message: "Gmail didn't change Clients. Try again." }),
    });
    await settle();
    expect(page.drawn!.shown).toEqual(["L3", "L1"]);
    expect(page.drawn!.more).toEqual([]);
    expect(toasts).toEqual(["Gmail didn't change Clients. Try again."]);
    expect(intents.store.get(A, "list:L1")).toBe(LIST_SHOW);
  });

  it("puts the label back when the request never arrives", async () => {
    const { intents, page, posts, toasts } = harness([label("L1", "Clients")]);
    intents.set(A, "message", "L1", MESSAGE_HIDE);
    await settle();
    posts[0].reject(new Error("offline"));
    await settle();
    expect(chipShown(page.drawn!.labels.get("L1")!)).toBe(true);
    expect(toasts).toHaveLength(1);
  });

  it("swaps in the server's sidebar and keeps the confirmed value", async () => {
    const { intents, page, posts, reloads } = harness([label("L1", "Clients")]);
    intents.set(A, "list", "L1", LIST_HIDE);
    await settle();
    posts[0].answer([label("L1", "Clients", { list: LIST_HIDE })]);
    await settle();
    expect(page.drawn!.more).toEqual(["L1"]);
    expect(intents.store.get(A, "list:L1")).toBe(LIST_HIDE);
    expect(reloads()).toBe(0);
  });

  it("sends a change made while an earlier one is in flight after it", async () => {
    const { intents, posts } = harness([label("L1", "Clients")]);
    intents.set(A, "edit", "L1", editValue("Customers", ""));
    await settle();
    intents.set(A, "remove", "L1", REMOVED);
    await settle();
    expect(posts).toHaveLength(1);
    posts[0].answer([label("L1", "Customers")]);
    await settle();
    expect(posts).toHaveLength(2);
    expect(posts[1].url).toBe("/mail/labels/remove?account=me%40example.com");
  });
});

describe("rows", () => {
  it("reloads the mail rows once a message-list change is saved", async () => {
    const { intents, posts, reloads } = harness([label("L1", "Clients")]);
    intents.set(A, "message", "L1", MESSAGE_HIDE);
    await settle();
    posts[0].answer([label("L1", "Clients", { message: MESSAGE_HIDE })]);
    await settle();
    expect(reloads()).toBe(1);
  });
});

describe("edit", () => {
  const tree = () => [
    label("L1", "Clients"),
    label("L2", "Clients/Deals", { parent: "L1" }),
    label("L3", "Archive"),
    label("L4", "Zoo"),
  ];

  it("renames the label and its sublabels and sorts it again", async () => {
    const { intents, page, posts } = harness(tree());
    intents.set(A, "edit", "L1", editValue("Customers", ""));
    expect(page.drawn!.labels.get("L1")!.name).toBe("Customers");
    expect(page.drawn!.labels.get("L2")!.name).toBe("Customers/Deals");
    expect(page.drawn!.labels.get("L2")!.own).toBe("Deals");
    expect(page.drawn!.shown).toEqual(["L3", "L1", "L4"]);
    await settle();
    expect(posts[0].url).toBe("/mail/labels/edit?account=me%40example.com");
    expect(Object.fromEntries(posts[0].body)).toEqual({ label: "L1", name: "Customers" });
  });

  it("moves the label with its folder under a new parent", async () => {
    const { intents, page, posts } = harness(tree());
    intents.set(A, "edit", "L1", editValue("Clients", "L4"));
    expect(page.drawn!.shown).toEqual(["L3", "L4"]);
    expect(page.drawn!.children.get("L4")).toEqual(["L1"]);
    expect(page.drawn!.labels.get("L2")!.name).toBe("Zoo/Clients/Deals");
    expect(page.drawn!.labels.get("L2")!.depth).toBe(2);
    await settle();
    expect(Object.fromEntries(posts[0].body)).toEqual({ label: "L1", name: "Clients", nest: "on", parent: "L4" });
  });

  it("rolls the rename back when Gmail refuses it", async () => {
    const { intents, page, posts, toasts } = harness(tree());
    intents.set(A, "edit", "L1", editValue("Archive", ""));
    await settle();
    posts[0].resolve({
      ok: false,
      stopped: false,
      text: JSON.stringify({ message: "Label name exists or conflicts." }),
    });
    await settle();
    expect(page.drawn!.labels.get("L1")!.name).toBe("Clients");
    expect(page.drawn!.labels.get("L2")!.name).toBe("Clients/Deals");
    expect(toasts).toEqual(["Label name exists or conflicts."]);
  });

  it("keeps what Gmail made of a rename it stopped partway, whose answer says so", async () => {
    const { intents, page, posts, served, toasts } = harness(tree());
    intents.set(A, "edit", "L1", editValue("Customers", ""));
    await settle();
    const partway = [
      label("L1", "Customers"),
      label("L2", "Clients/Deals"),
      label("L3", "Archive"),
      label("L4", "Zoo"),
    ];
    posts[0].answer(partway, "Renamed Clients. Gmail refused Clients/Deals; try again.");
    await settle();
    expect(served).toEqual(["Renamed Clients. Gmail refused Clients/Deals; try again."]);
    expect(toasts).toEqual([]);
    expect(page.drawn!.labels.get("L2")!.name).toBe("Clients/Deals");
    expect(page.drawn!.shown).toEqual(["L3", "L2", "L1", "L4"]);
    expect(posts).toHaveLength(1);
  });
});

describe("a turn of several requests", () => {
  it("keeps what was saved when a later request is refused, and says why", async () => {
    const { intents, page, posts, toasts } = harness([label("L1", "Clients"), label("L3", "Archive")]);
    intents.set(A, "edit", "L1", editValue("Customers", ""));
    intents.set(A, "remove", "L3", REMOVED);
    await settle();
    posts[0].answer([label("L1", "Customers"), label("L3", "Archive")]);
    await settle();
    expect(posts[1].url).toBe("/mail/labels/remove?account=me%40example.com");
    posts[1].resolve({
      ok: false,
      stopped: false,
      text: JSON.stringify({ message: "Gmail didn't remove Archive. Try again." }),
    });
    await settle();
    expect(toasts).toEqual(["Gmail didn't remove Archive. Try again."]);
    expect(page.drawn!.labels.get("L1")!.name).toBe("Customers");
    expect(page.drawn!.labels.get("L3")!.removed).toBe(false);
  });
});

describe("remove", () => {
  it("takes the label and its sublabels out at once and their chips", async () => {
    const { intents, page, posts, reloads } = harness([
      label("L1", "Clients"),
      label("L2", "Clients/Deals", { parent: "L1" }),
    ]);
    intents.set(A, "remove", "L1", REMOVED);
    expect(page.drawn!.labels.get("L1")!.removed).toBe(true);
    expect(page.drawn!.labels.get("L2")!.removed).toBe(true);
    expect(chipShown(page.drawn!.labels.get("L2")!)).toBe(false);
    await settle();
    expect(Object.fromEntries(posts[0].body)).toEqual({ label: "L1" });
    posts[0].answer([]);
    await settle();
    expect(reloads()).toBe(1);
  });
});

describe("projectLabels", () => {
  it("puts a label whose parent would be under itself at the top", () => {
    const facts = [label("L1", "Clients"), label("L2", "Clients/Deals", { parent: "L1" })];
    const got = projectLabels(facts, (key) => key === "edit:L1" ? editValue("Clients", "L2") : undefined);
    expect(got.shown).toEqual(["L1", "L2"]);
  });
});
