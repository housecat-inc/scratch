// hx-csp processes an htmx element only when its hx-nonce equals the page's
// CSP nonce. The server stamps every element it renders with the nonce of the
// response that carried it, and hx-csp rewrites that to the page nonce for the
// responses htmx itself requested. HTML the app fetches or streams outside
// htmx's requests gets the same treatment here before it reaches htmx.process
// or htmx.swap, or hx-csp strips its htmx attributes.
//
// Nothing here stamps an element. Client code never gives htmx attributes to
// an element the server did not render with them: it may change their values,
// and anything that needs new ones is rendered, and stamped, by the server.

// pageNonce is the CSP nonce of the document, read as hx-csp reads it: the
// nonce property of a nonced script, which stays readable after the browser
// hides the attribute.
export function pageNonce(): string {
  return document.querySelector<HTMLScriptElement>("script[nonce]")?.nonce ?? "";
}

// responseNonce is the script nonce a response's CSP header names, the one
// the server stamped on the response's elements.
export function responseNonce(response: Response): string {
  return cspNonce(response.headers.get("Content-Security-Policy"));
}

export function cspNonce(csp: string | null): string {
  return /(?:script-src|default-src)[^;]*'nonce-([^']+)'/i.exec(csp ?? "")?.[1] ?? "";
}

const escapeRegExp = (text: string) => text.replaceAll(/[.*+?^${}()|[\]\\]/g, "\\$&");

const rewriteNonce = (html: string, from: string, to: string) =>
  html.replaceAll(
    new RegExp(`(nonce=)(["']?)${escapeRegExp(from)}\\2`, "gi"),
    (_, attribute: string, quote: string) => to ? `${attribute}${quote}${to}${quote}` : "",
  );

// adoptNonces readies server HTML for this page, in the order hx-csp applies
// to a response: first it drops any nonce attribute carrying the page nonce,
// which the server never knows and so marks injected markup, then it rewrites
// the nonce the server stamped (from the response's CSP header, or the field
// a stream event carries it in) to the page nonce.
export function adoptNonces(html: string, fromNonce: string): string {
  const page = pageNonce();
  if (!page) return html;
  const scrubbed = rewriteNonce(html, page, "");
  return fromNonce && fromNonce !== page ? rewriteNonce(scrubbed, fromNonce, page) : scrubbed;
}

// adoptResponse is adoptNonces for the text of a fetched response.
export function adoptResponse(response: Response, html: string): string {
  return adoptNonces(html, responseNonce(response));
}
