import type { LinkPreview } from "../chatcomposer/link";

// Chat page context: the page a chat tells the agent the user is on, sent
// with every message and shown by the composer's context line. This is its
// pure core, which reaches the page only through a host port; page_context.ts
// is the DOM adapter that draws the line.

// ChatPageContextHost is the page as chat page context touches it:
// browserHost() is the document's, and memoryHost() a test's.
export type ChatPageContextHost = {
  // The page's address now, in full.
  location: () => string;
  // Calls listener when the window regains focus, and returns its removal.
  onFocus: (listener: () => void) => () => void;
  // Calls listener when the page's address or content may have changed, and
  // returns its removal.
  onNavigate: (listener: () => void) => () => void;
  // Asks the server what to call url in thread, giving up after two seconds
  // or when signal aborts. Undefined is no answer.
  preview: (url: string, thread: string, signal: AbortSignal) => Promise<LinkPreview | undefined>;
};

// PageKind is the kind of page a chat can tell the agent of, which picks the
// context line's icon. "none" is a page it tells nothing of.
export type PageKind = "mailbox" | "none" | "search" | "thread";

// PageContext is what a chat's context line shows, and what a message sent
// now carries.
export type PageContext = {
  // What the line shows after the label: the account a mail page is of.
  readonly detail: string;
  // The page's address in full, "" without a page.
  readonly href: string;
  readonly kind: PageKind;
  // What the line calls the page until a preview names it; "No page"
  // without one.
  readonly label: string;
  // The page the user is on, as a path with its query and hash; "" on a
  // page no provider knows.
  readonly page: string;
};

// A PageProvider answers for the pages of one part of the app: what the
// line shows at location, or undefined for a page that isn't its own. Mail
// has the only one so far; another part of the app adds its own to PROVIDERS.
type PageProvider = (location: URL) => Omit<PageContext, "href"> | undefined;

// Change is what a subscriber is told: "state" to draw again, "refresh" to
// also ask for the page's label again.
export type Change = "refresh" | "state";

export type ChatPageContext = {
  // Answers what a context line shows on the page the host is on.
  current: () => PageContext;
  // Tells every subscriber to draw again.
  redraw: (change?: Change) => void;
  // Calls listener after each change, and returns its removal.
  subscribe: (listener: (change: Change) => void) => () => void;
};

export const NO_PAGE: PageContext = { detail: "", href: "", kind: "none", label: "No page", page: "" };

// samePage reports whether two addresses name one page, read against base:
// the chat and partial parameters, the hash and the query's order aside.
export function samePage(a: string, b: string, base: string): boolean {
  const key = (href: string): string => {
    const url = new URL(href, base);
    url.searchParams.delete("chat");
    url.searchParams.delete("_partial");
    url.searchParams.sort();
    return url.origin + url.pathname + url.search;
  };
  return key(a) === key(b);
}

function isMailbox(pathname: string): boolean {
  return pathname === "/mail" || pathname === "/mail/";
}

// mailPage is mail's provider: a thread, the mailbox, or a search of it. The
// page is its address as the line's message carries it: without the chat
// and partial parameters, its query sorted.
const mailPage: PageProvider = (location) => {
  if (!isMailbox(location.pathname) && !location.pathname.startsWith("/mail/")) return undefined;
  const url = new URL(location.href);
  url.searchParams.delete("chat");
  url.searchParams.delete("_partial");
  url.searchParams.sort();
  const mailbox = isMailbox(url.pathname);
  return {
    detail: url.searchParams.get("account") ?? "",
    kind: !mailbox ? "thread" : url.searchParams.get("q") ? "search" : "mailbox",
    label: mailbox ? "Mail" : "Email thread",
    page: url.pathname + url.search + url.hash,
  };
};

const PROVIDERS: readonly PageProvider[] = [mailPage];

export function createChatPageContext(host: ChatPageContextHost): ChatPageContext {
  const listeners = new Set<(change: Change) => void>();

  function notify(change: Change): void {
    for (const listener of listeners) listener(change);
  }

  host.onNavigate(() => notify("state"));
  host.onFocus(() => notify("refresh"));

  return {
    current() {
      const location = new URL(host.location());
      for (const provider of PROVIDERS) {
        const page = provider(location);
        if (page) return { ...page, href: location.origin + page.page };
      }
      return NO_PAGE;
    },
    redraw(change = "state") {
      notify(change);
    },
    subscribe(listener) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
  };
}
