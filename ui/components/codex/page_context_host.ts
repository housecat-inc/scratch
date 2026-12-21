import { type LinkPreview, previewLink } from "../chatcomposer/link";
import type { ChatPageContextHost } from "./page_context_core";

// NAVIGATIONS are the document's events after which the page's address or
// content may have changed: a load, an htmx swap or history move, and the
// mail chat rail changing the chat's page without a navigation.
const NAVIGATIONS = [
  "DOMContentLoaded",
  "htmx:after:settle",
  "htmx:after:history:update",
  "mail:chat-context",
] as const;

// browserHost is the document as chat page context touches it.
export function browserHost(): ChatPageContextHost {
  return {
    location: () => location.href,
    onFocus(listener) {
      window.addEventListener("focus", listener);
      return () => window.removeEventListener("focus", listener);
    },
    onNavigate(listener) {
      for (const name of NAVIGATIONS) document.addEventListener(name, listener);
      window.addEventListener("popstate", listener);
      window.addEventListener("hashchange", listener);
      return () => {
        for (const name of NAVIGATIONS) document.removeEventListener(name, listener);
        window.removeEventListener("popstate", listener);
        window.removeEventListener("hashchange", listener);
      };
    },
    preview: (url, thread, signal) => previewLink(url, { operation: "chat.page-context-label", signal, thread }),
  };
}

// MemoryHost is a host with no page behind it, which a test drives: navigate
// moves it to an address and focus returns to its window, each telling the
// listeners; previews answers preview by address.
export type MemoryHost = ChatPageContextHost & {
  focus: () => void;
  navigate: (address: string) => void;
  readonly previews: Map<string, LinkPreview>;
};

// memoryHost is a MemoryHost at address, an absolute URL.
export function memoryHost(address: string): MemoryHost {
  let here = address;
  const focused = new Set<() => void>();
  const navigated = new Set<() => void>();
  const listen = (listeners: Set<() => void>) => (listener: () => void) => {
    listeners.add(listener);
    return () => {
      listeners.delete(listener);
    };
  };
  const host: MemoryHost = {
    focus: () => focused.forEach((listener) => listener()),
    location: () => here,
    navigate(next) {
      here = new URL(next, here).href;
      navigated.forEach((listener) => listener());
    },
    onFocus: listen(focused),
    onNavigate: listen(navigated),
    preview: (url, _thread, signal) => Promise.resolve(signal.aborted ? undefined : host.previews.get(url)),
    previews: new Map(),
  };
  return host;
}
