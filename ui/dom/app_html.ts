// The housecat Trusted Types policy (housecat-inc/issues#723): HTML the app
// answers for, written into the page by a script. That is HTML its own
// server rendered, which a script fetched, as htmx would; HTML that was in
// the page already, such as an undo snapshot; or HTML parsed into an inert
// <template> or <textarea>, where nothing in it runs or loads. The policy
// passes it through: its trust is the server's, as the htmx policy's is,
// and htmx elements in it still pass hx-csp's nonce gate (htmx_nonce.ts).
//
// HTML from anywhere else -- mail, a signature, what the user pastes -- is
// DOMPurify's to sanitize, never this module's. Every write here is one of
// the sinks app/srv/csp_templates_test.go counts, so a new caller is the
// only way to write app HTML, and these four are the writes to review.

// lib.dom does not type Trusted Types. A policy's TrustedHTML goes where a
// sink's type says string, so createHTML is declared to return one.
interface Policy {
  readonly createHTML: (input: string) => string;
}

declare global {
  interface Window {
    trustedTypes?: { readonly createPolicy: (name: string, rules: Policy) => Policy };
  }
}

const passThrough: Policy = { createHTML: (input) => input };

// policy is the housecat policy, or a pass-through where the browser has no
// Trusted Types and every sink takes a string. A page whose CSP refuses the
// policy gets the pass-through too, so each write is refused rather than
// every script after this one failing to load; the browser reports the
// refusal (ui/dom/uncaught.ts).
const policy: Policy = (() => {
  try {
    return window.trustedTypes?.createPolicy("housecat", passThrough) ?? passThrough;
  } catch {
    return passThrough;
  }
})();

// setAppHTML replaces element's children with html.
export function setAppHTML(element: Element, html: string): void {
  element.innerHTML = policy.createHTML(html);
}

// replaceWithAppHTML replaces element with html.
export function replaceWithAppHTML(element: Element, html: string): void {
  element.outerHTML = policy.createHTML(html);
}

// insertAppHTML inserts html at position around element.
export function insertAppHTML(element: Element, position: InsertPosition, html: string): void {
  element.insertAdjacentHTML(position, policy.createHTML(html));
}

// parseAppHTML parses html, a whole page, into a document of its own.
export function parseAppHTML(html: string): Document {
  return new DOMParser().parseFromString(policy.createHTML(html), "text/html");
}
