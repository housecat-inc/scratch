import { describe, expect, it } from "vite-plus/test";

import { type Change, createChatPageContext, NO_PAGE } from "./page_context_core";
import { memoryHost } from "./page_context_host";

const ORIGIN = "https://box.example.test";
const THREAD = "/mail/t1?account=a%40example.com&chat=one";
const OTHER = "/mail/t2?chat=one";

// at is a chat page context on a host at address, with the changes its
// subscriber was told.
function at(address: string) {
  const host = memoryHost(ORIGIN + address);
  const context = createChatPageContext(host);
  const changes: Change[] = [];
  context.subscribe((change) => changes.push(change));
  return { changes, context, host };
}

describe("the page", () => {
  it.each([
    {
      address: THREAD,
      name: "a thread, with its account",
      want: {
        detail: "a@example.com",
        href: ORIGIN + "/mail/t1?account=a%40example.com",
        kind: "thread",
        label: "Email thread",
        page: "/mail/t1?account=a%40example.com",
      },
    },
    {
      address: "/mail?view=IMPORTANT&chat=one&_partial=1&account=a%40example.com#top",
      name: "the mailbox, without the chat and partial parameters and with its query sorted",
      want: {
        detail: "a@example.com",
        href: ORIGIN + "/mail?account=a%40example.com&view=IMPORTANT#top",
        kind: "mailbox",
        label: "Mail",
        page: "/mail?account=a%40example.com&view=IMPORTANT#top",
      },
    },
    {
      address: "/mail/?q=budget&chat=one",
      name: "a search of the mailbox",
      want: { detail: "", href: ORIGIN + "/mail/?q=budget", kind: "search", label: "Mail", page: "/mail/?q=budget" },
    },
    {
      address: "/mail/t1",
      name: "a thread while the chat is closed: the line shows where a message would be sent from",
      want: { detail: "", href: ORIGIN + "/mail/t1", kind: "thread", label: "Email thread", page: "/mail/t1" },
    },
    {
      address: "/contacts?chat=one&account=a%40example.com",
      name: "no page on a page that isn't mail",
      want: NO_PAGE,
    },
    {
      address: "/mailroom?chat=one",
      name: "no page on a path that only starts like mail",
      want: NO_PAGE,
    },
    {
      address: "/codex?chat=one",
      name: "no page on the full-page chat",
      want: NO_PAGE,
    },
  ])("is $name", ({ address, want }) => {
    expect(at(address).context.current()).toEqual(want);
  });

  it("without one is called No page and has no address", () => {
    expect(NO_PAGE).toEqual({ detail: "", href: "", kind: "none", label: "No page", page: "" });
  });
});

describe("navigating", () => {
  it("tells the line, which then shows the page the host is on", () => {
    const { changes, context, host } = at(THREAD);
    expect(context.current().page).toBe("/mail/t1?account=a%40example.com");
    host.navigate(OTHER);
    expect(changes).toEqual(["state"]);
    expect(context.current()).toMatchObject({ kind: "thread", page: "/mail/t2" });
    host.navigate("/mail?chat=one");
    expect(context.current()).toMatchObject({ kind: "mailbox", label: "Mail", page: "/mail" });
    host.navigate("/contacts?chat=one");
    expect(context.current()).toEqual(NO_PAGE);
    host.navigate(THREAD);
    expect(context.current()).toMatchObject({ kind: "thread", page: "/mail/t1?account=a%40example.com" });
  });

  it("asks for the label again when the window regains focus", () => {
    const { changes, host } = at(THREAD);
    host.focus();
    expect(changes).toEqual(["refresh"]);
  });

  it("stops telling a subscriber that left", () => {
    const { context, host } = at(THREAD);
    const told: Change[] = [];
    const leave = context.subscribe((change) => told.push(change));
    host.navigate(OTHER);
    leave();
    host.navigate(THREAD);
    expect(told).toEqual(["state"]);
  });
});

describe("redrawing", () => {
  it("tells every subscriber, to draw again or to ask for the label again", () => {
    const { changes, context } = at(THREAD);
    context.redraw();
    context.redraw("refresh");
    expect(changes).toEqual(["state", "refresh"]);
  });
});
