import { setAttributeIfChanged, setTextIfChanged } from "../../dom/dom";
import { isAborted } from "../../dom/failures";
import { registerComponent } from "../../dom/lifecycle";
import { reportError } from "../../dom/runtime";
import { createChatPageContext, samePage } from "./page_context_core";
import { browserHost } from "./page_context_host";

// The chat's own event (codex.Outgoing's script), which bubbles from the
// chat. A context-changed says that the chat changed, after a send settled
// or otherwise.
declare global {
  interface GlobalEventHandlersEventMap {
    "codex:context-changed": CustomEvent<null>;
    // The page a chat is shown on changing without a navigation, on the
    // document, from the page's own script (the mail chat rail).
    "mail:chat-context": Event;
  }
}

// This is chat page context's DOM adapter: it draws the composer's context
// line from what the core in page_context_core.ts answers. The line is
// always there: it names the page the agent is told of with the next
// message, or says there is none.
const SELECTOR = '[data-slot="chat-page-context"]';
const LABEL = '[data-slot="chat-page-context-label"]';
const DETAIL = '[data-slot="chat-page-context-detail"]';
// HINT is the name a mail page brings in for the line when a swap shows it
// (codex.PageContextHint).
const HINT = '[data-slot="chat-page-context-hint"]';
const ON_PAGE = "The agent knows you're on this page";
const NO_PAGE = "The agent can't see the page you're on";
const OFF = "Page sharing is off: the agent isn't told which page you're on";
const host = browserHost();
const context = createChatPageContext(host);

// hintFor is the name the page swapped in gives itself, when it is page.
function hintFor(page: string): { label: string; detail: string } | undefined {
  for (const hint of document.querySelectorAll<HTMLElement>(HINT)) {
    if (hint.dataset.label && hint.dataset.url && samePage(hint.dataset.url, page, location.href)) {
      return { detail: hint.dataset.detail ?? "", label: hint.dataset.label };
    }
  }
  return undefined;
}

function threadOf(line: HTMLElement): string {
  return line.closest<HTMLElement>("[data-chat]")?.dataset.selectedThread ?? "";
}

// Discovery runs in the mutation microtask, before a newly inserted line paints.
registerComponent(SELECTOR, (line, signal) => {
  let parts: { label: HTMLElement; detail: HTMLElement } | undefined;
  // labelled is the page and thread the label is for; named, whether it is
  // the page's own name, from the page or the server, and asked, whether the
  // server was asked for it.
  let labelled: string | undefined;
  let named = false;
  let asked = false;
  // recheck is whether the server should be asked again about a page the
  // line has named, when the window regains focus or the chat changed: the
  // name stays until an answer replaces it.
  let recheck = false;
  // drawn is whether the line still holds the name the server drew it with,
  // for the page in its data-url.
  let drawn = true;
  let request: AbortController | undefined;
  // frame is the frame the line waits for a name in before it asks.
  let frame = 0;

  function title(label: string, detail: string): void {
    if (!parts) return;
    setTextIfChanged(parts.label, label);
    setTextIfChanged(parts.detail, detail ? " · " + detail : "");
  }

  function cancelPreview(): void {
    cancelAnimationFrame(frame);
    frame = 0;
    request?.abort();
    request = undefined;
  }

  // The route's label stays unless the server names the page in time.
  function enrich(page: string, thread: string): void {
    cancelPreview();
    const controller = new AbortController();
    request = controller;
    void host.preview(page, thread, controller.signal).then((preview) => {
      if (
        !preview || controller.signal.aborted || request !== controller || !line.isConnected
        || line.dataset.url !== page || threadOf(line) !== thread
      ) return;
      named = true;
      title(preview.label, preview.context);
    }).catch((failure: unknown) => {
      if (!isAborted(failure)) reportError(failure, { operation: "chat.page-context-label" });
    }).finally(() => {
      if (request === controller) request = undefined;
    });
  }

  function render(): void {
    if (!line.isConnected) return;
    const label = line.querySelector<HTMLElement>(LABEL);
    const detail = line.querySelector<HTMLElement>(DETAIL);
    if (!label || !detail) {
      cancelPreview();
      parts = undefined;
      labelled = undefined;
      return;
    }
    const replaced = parts?.label !== label || parts.detail !== detail;
    if (replaced) parts = { detail, label };
    const page = context.current();
    const thread = threadOf(line);
    const signature = JSON.stringify([page.page, thread]);
    if (labelled !== signature || replaced) {
      cancelPreview();
      labelled = signature;
      // The server names the page it draws the line on as it would answer
      // when asked, so that name stands.
      const at = line.dataset.url ?? "";
      named = drawn && !!page.page && !!at && samePage(at, page.page, location.href);
      drawn = false;
      asked = false;
    }
    setAttributeIfChanged(line, "data-kind", page.kind);
    setAttributeIfChanged(line, "title", sharingOff(line) ? OFF : page.page ? ON_PAGE : NO_PAGE);
    setAttributeIfChanged(line, "data-url", page.page);
    if (named) {
      if (recheck && page.page && !request) {
        recheck = false;
        enrich(page.page, thread);
      }
      return;
    }
    // The page names itself when a swap brought it in; the route's name
    // shows only while the server is asked for one.
    if (!page.page) {
      title(page.label, page.detail);
      return;
    }
    if (nameFromPage(page.page) || asked) return;
    // The address changes a moment before the page it names is swapped in,
    // in the same task. Until the next frame the old page is what is on
    // screen, so its name stays; by then the new page has named itself, or
    // the line shows the route's name and asks the server.
    asked = true;
    frame = requestAnimationFrame(() => {
      frame = 0;
      if (!line.isConnected || labelled !== signature || nameFromPage(page.page)) return;
      title(page.label, page.detail);
      enrich(page.page, thread);
    });
  }

  // nameFromPage shows the name page gave itself when a swap brought it in,
  // and reports whether it had one.
  function nameFromPage(page: string): boolean {
    const hint = hintFor(page);
    if (!hint) return false;
    cancelPreview();
    named = true;
    title(hint.label, hint.detail);
    return true;
  }

  // save stores whether the chat shares its page, on its thread. A new chat
  // has none yet: its first message starts the thread that way, and a switch
  // moved before the chat adopted its thread is saved then, since it may have
  // moved while that message was on its way.
  function save(): void {
    const chat = line.closest<HTMLElement>("[data-chat]");
    const thread = chat?.dataset.selectedThread ?? "";
    const url = line.dataset.sharingUrl;
    if (!thread || !url) return;
    const placeholder = chat?.dataset.threadPlaceholder ?? "";
    void fetch(url.split(placeholder).join(encodeURIComponent(thread)), {
      body: new URLSearchParams({ paused: String(sharingOff(line)) }),
      method: "POST",
    }).then((response) => {
      if (!response.ok) throw new Error(`page sharing answered ${response.status}`);
    }).catch((failure: unknown) => reportError(failure, { operation: "chat.page-sharing" }));
  }
  let adopted = threadOf(line);
  // moved is whether the switch moved while the chat had no thread.
  let moved = false;

  line.addEventListener("change", (event) => {
    const toggle = event.target;
    if (!(toggle instanceof HTMLInputElement) || toggle.dataset.action !== "toggle-page-sharing") return;
    setAttributeIfChanged(line, "data-paused", String(!toggle.checked));
    render();
    if (adopted) save();
    else moved = true;
  }, { signal });

  // reach keeps the tab from running past the middle of Send, which is wider
  // with its label than without, by giving the tab that inset.
  const box = line.closest("[data-chat-composer]")?.querySelector<HTMLElement>("[data-slot=prompt-input]");
  function reach(): void {
    const send = box?.querySelector("[data-prompt-submit]")?.closest<HTMLElement>("[data-slot=button-surface]");
    if (!box || !send || send.offsetWidth === 0) return;
    const edge = box.getBoundingClientRect();
    const button = send.getBoundingClientRect();
    line.style.setProperty("--chat-send-mid", `${edge.right - (button.left + button.width / 2)}px`);
  }
  const sizes = new ResizeObserver(reach);
  if (box) {
    sizes.observe(box);
    const send = box.querySelector("[data-prompt-submit]")?.closest("[data-slot=button-surface]");
    if (send) sizes.observe(send);
  }

  const unsubscribe = context.subscribe((change) => {
    if (change === "refresh") recheck = true;
    render();
  });
  // A new chat adopting its thread saves the switch as it stands.
  const adoption = new MutationObserver(() => {
    const next = threadOf(line);
    adopted = next;
    if (next && moved) {
      moved = false;
      save();
    }
  });
  // The line's inputs: the chat it belongs to, and its own children, which a
  // swap or a stream can replace under a line that stays.
  const observer = new MutationObserver(render);
  observer.observe(line, { childList: true, subtree: true });
  const chat = line.closest("[data-chat]");
  if (chat) {
    observer.observe(chat, { attributeFilter: ["data-selected-thread"] });
    adoption.observe(chat, { attributeFilter: ["data-selected-thread"] });
  }
  signal.addEventListener("abort", () => {
    adoption.disconnect();
    sizes.disconnect();
    unsubscribe();
    observer.disconnect();
    cancelPreview();
  }, { once: true });
  render();
});

// contextChanged draws every line again and asks for its label again, after
// a chat changed.
export function contextChanged(): void {
  context.redraw("refresh");
}

document.addEventListener("codex:context-changed", contextChanged);

// sharingOff reports whether line's chat has page sharing switched off.
function sharingOff(line: HTMLElement): boolean {
  return line.dataset.paused === "true";
}

// lineOf is the context line of form's composer, which stands just before the
// form, outside it.
function lineOf(form: HTMLFormElement): HTMLElement | null {
  return form.closest("[data-chat-composer]")?.querySelector<HTMLElement>(SELECTOR) ?? null;
}

// pageSharingPaused reports whether form's chat sends its next message with
// page sharing switched off.
export function pageSharingPaused(form: HTMLFormElement): boolean {
  const line = lineOf(form);
  return line !== null && sharingOff(line);
}

// currentPageContext is the page form's chat sends with its next message, as
// a link: the page its context line shows. Undefined on no page, and while
// page sharing is off.
export function currentPageContext(form: HTMLFormElement): { url: string; label: string; source: string } | undefined {
  const line = lineOf(form);
  if (!line || sharingOff(line)) return undefined;
  context.redraw();
  const page = context.current();
  if (!page.page) return undefined;
  const label = (line.querySelector(LABEL)?.textContent ?? "") + (line.querySelector(DETAIL)?.textContent ?? "");
  return { label: label || "Current page", source: "automatic", url: page.href };
}
