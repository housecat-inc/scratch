// The client actions (GLOSSARY.md): the behaviors a page declares on an
// element for the browser to carry out, by name, in data-client-action. The
// names are defined once in Go (ui/clientaction) and generated as
// Wire.ClientAction; actions below has an entry for every one, so a name
// without a behavior, or a behavior without a name, fails the type check.
//
// One listener on the document per event type hears every action: it walks
// from the event's target out through each element that declares actions and
// runs each one's handler for the event, as an hx-on handler on each of them
// would hear its own and its children's events. Keys go through the key
// router instead, one binding per action that takes keys, so they keep the
// router's order. An element naming an action this page does not know logs
// it, once.
import * as Effect from "effect/Effect";
import * as Schema from "effect/Schema";
import * as Str from "effect/String";

import { EDITOR } from "../components/chatcomposer/link";
import * as Wire from "../schemas/schemas.gen";
import { composing } from "./keyinfo";
import { on as onKeys } from "./keys";
import { runSync } from "./runtime";

// LABEL_ROWS_CHANGED is what a label change's answer raises (HX-Trigger)
// when it shows on mail rows (uimail.LabelRowsChangedEvent).
const LABEL_ROWS_CHANGED = "mail:label-rows-changed";

declare global {
  interface DocumentEventMap {
    [LABEL_ROWS_CHANGED]: CustomEvent;
  }
}

type EventName =
  | "click"
  | "focusin"
  | "htmx:after:request"
  | "htmx:before:request"
  | "htmx:before:swap"
  | "htmx:finally:request"
  | "htmx:response:error"
  | typeof LABEL_ROWS_CHANGED
  | "submit";

// An action's handler for each event it acts on, given the element that
// declares it and the event, and its keys, given the router's arguments.
type Action =
  & {
    [E in EventName]?: (element: HTMLElement, event: DocumentEventMap[E]) => void;
  }
  & {
    keys?: Record<string, (event: KeyboardEvent, element: Element) => boolean>;
  };

const ATTRIBUTE = "data-client-action";

const copiedFor = new WeakMap<HTMLElement, number>();

const actions: Record<Wire.ClientAction, Action> = {
  "caret-end": {
    focusin: (element, event) => {
      if (element instanceof HTMLTextAreaElement && event.target === element) {
        element.setSelectionRange(element.value.length, element.value.length);
      }
    },
  },
  "chat-delete-cancel": {
    click: (element) => {
      const box = element.closest<HTMLElement>("[data-chat-delete-confirm]");
      if (!box) return;
      box.hidden = true;
      const error = box.querySelector("[data-chat-delete-error]");
      if (error) error.textContent = "";
      box.closest("[data-chat]")?.querySelector<HTMLElement>("[data-chat-delete]")?.focus();
    },
  },
  "chat-delete-open": {
    click: (element) => {
      const id = element.getAttribute("aria-controls");
      const confirm = id ? document.getElementById(id) : null;
      if (!confirm) return;
      const error = confirm.querySelector("[data-chat-delete-error]");
      if (error) error.textContent = "";
      confirm.hidden = false;
      confirm.querySelector<HTMLElement>("[data-chat-delete-cancel]")?.focus();
    },
  },
  "chat-delete-submit": {
    "htmx:finally:request": (element) => {
      window.setTimeout(() => {
        if (element.isConnected && !element.closest("[hidden]")) element.focus();
      }, 0);
    },
  },
  "chat-stop": {
    click: (element) => {
      element.closest("[data-chat-composer]")
        ?.querySelector<HTMLElement>(`${EDITOR}, [data-prompt-field]`)
        ?.focus({ preventScroll: true });
    },
    "htmx:before:request": (element, event) => {
      if (!element.getAttribute("hx-post")) event.preventDefault();
    },
    "htmx:response:error": (element) => {
      const error = element.closest("[data-chat-composer]")?.querySelector("[data-chat-send-error]");
      if (error) error.textContent = "Unable to stop. Please try again.";
    },
  },
  "close-dialog": {
    "htmx:after:request": (element, event) => {
      const status = event.detail?.ctx?.response?.status ?? 0;
      if (status > 0 && status < 400) element.closest("dialog")?.close();
    },
  },
  copy: {
    click: (element) => {
      const from = element.dataset.copyFrom;
      const text = from === undefined ? element.dataset.copyValue ?? "" : document.getElementById(from)?.textContent;
      if (text === undefined) return;
      void navigator.clipboard.writeText(text).then(() => {
        element.dataset.copied = "true";
        clearTimeout(copiedFor.get(element));
        copiedFor.set(element, window.setTimeout(() => delete element.dataset.copied, 1500));
      });
    },
  },
  "hide-support-debug": {
    click: () => document.body.removeAttribute("data-support-debug"),
  },
  "history-back": {
    click: () => {
      if (history.length > 1) history.back();
      else location.href = "/home";
    },
  },
  "open-collapsible": {
    "htmx:before:request": (element) => {
      const root = element.closest("[data-tui-collapsible=root]");
      if (!root) return;
      root.setAttribute("data-tui-collapsible-state", "open");
      root.querySelector("[data-tui-collapsible=trigger]")?.setAttribute("aria-expanded", "true");
    },
  },
  "preserve-selection": {
    "htmx:before:swap": (element, event) => {
      const selection = window.getSelection();
      if (selection && !selection.isCollapsed && element.contains(selection.anchorNode)) event.preventDefault();
    },
  },
  "prevent-native-submit": {
    submit: (_element, event) => event.preventDefault(),
  },
  reload: {
    click: () => location.reload(),
  },
  "reload-on-label-change": {
    [LABEL_ROWS_CHANGED]: () => window.HousecatContent.reload(),
  },
  "submit-on-enter": {
    keys: {
      Enter: (event, form) => {
        const field = form.querySelector<HTMLTextAreaElement>("[data-prompt-field]");
        if (!(form instanceof HTMLFormElement) || !field || event.target !== field || composing(event)) return false;
        const submit = form.querySelector<HTMLButtonElement>("[data-prompt-submit]");
        if (submit && !submit.disabled && !field.disabled && !field.readOnly && Str.trim(field.value)) {
          form.requestSubmit(submit);
        }
        return true;
      },
    },
  },
  "workflow-answer": {
    // The thread reader's island defines it, for the forms it shows.
    "htmx:before:request": (_element, event) => {
      const submit: unknown = Reflect.get(window, "gmSubmitWorkflowAnswer");
      if (typeof submit === "function") Reflect.apply(submit, window, [event]);
    },
  },
};

const isAction = Schema.is(Wire.ClientAction);
const reported = new WeakMap<Element, Set<string>>();

// namesOf is the actions element declares that this page knows, logging each
// it does not, once per element: at Error level, so the runtime reports it
// as well as writing it to the console.
function namesOf(element: Element): Wire.ClientAction[] {
  const names: Wire.ClientAction[] = [];
  for (const name of Str.split(element.getAttribute(ATTRIBUTE) ?? "", /\s+/u)) {
    if (name === "") continue;
    if (isAction(name)) {
      names.push(name);
      continue;
    }
    const seen = reported.get(element) ?? new Set<string>();
    if (!seen.has(name)) {
      seen.add(name);
      reported.set(element, seen);
      runSync(Effect.logError(`Unknown client action ${JSON.stringify(name)}`, Str.slice(0, 200)(element.outerHTML)));
    }
  }
  return names;
}

function declaring(from: EventTarget | null): HTMLElement | null {
  return from instanceof Element ? from.closest<HTMLElement>(`[${ATTRIBUTE}]`) : null;
}

// run runs act for each action declared on the element event targets and on
// each element around it that declares any, innermost first.
function run(event: Event, act: (action: Action, element: HTMLElement) => void): void {
  for (let element = declaring(event.target); element; element = declaring(element.parentElement)) {
    for (const name of namesOf(element)) act(actions[name], element);
  }
}

document.addEventListener("click", (e) => run(e, (action, el) => action.click?.(el, e)));
document.addEventListener("focusin", (e) => run(e, (action, el) => action.focusin?.(el, e)));
document.addEventListener("submit", (e) => run(e, (action, el) => action.submit?.(el, e)));
document.addEventListener("htmx:after:request", (e) => run(e, (action, el) => action["htmx:after:request"]?.(el, e)));
document.addEventListener("htmx:before:request", (e) => run(e, (action, el) => action["htmx:before:request"]?.(el, e)));
document.addEventListener("htmx:before:swap", (e) => run(e, (action, el) => action["htmx:before:swap"]?.(el, e)));
document.addEventListener(
  "htmx:finally:request",
  (e) => run(e, (action, el) => action["htmx:finally:request"]?.(el, e)),
);
document.addEventListener("htmx:response:error", (e) => run(e, (action, el) => action["htmx:response:error"]?.(el, e)));
document.addEventListener(LABEL_ROWS_CHANGED, (e) => run(e, (action, el) => action[LABEL_ROWS_CHANGED]?.(el, e)));

for (const name of Wire.ClientAction.literals) {
  const keys = actions[name].keys;
  if (!keys) continue;
  onKeys(`[${ATTRIBUTE}~="${name}"]`, keys, { id: `client-action-${name}`, typing: "always" });
}
