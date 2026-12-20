import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { adoptNonces, cspNonce } from "./htmx_nonce";

const page = (nonce: string) => vi.stubGlobal("document", { querySelector: () => (nonce ? { nonce } : null) });

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("cspNonce", () => {
  it("reads the script-src nonce", () => {
    expect(cspNonce("default-src 'self'; script-src 'self' 'nonce-a+b/c='; style-src 'nonce-x'")).toBe("a+b/c=");
  });
  it("is empty without a header", () => {
    expect(cspNonce(null)).toBe("");
  });
});

describe("adoptNonces", () => {
  it("rewrites the response's nonce to the page's", () => {
    page("PAGE");
    expect(adoptNonces(`<a hx-get="/x" hx-nonce="RESP"></a><script nonce='RESP'></script>`, "RESP"))
      .toBe(`<a hx-get="/x" hx-nonce="PAGE"></a><script nonce='PAGE'></script>`);
  });
  it("drops a nonce equal to the page's before rewriting, as hx-csp does", () => {
    page("PAGE");
    expect(adoptNonces(`<a hx-nonce="PAGE"></a><b hx-nonce="RESP"></b><i hx-nonce="OTHER"></i>`, "RESP"))
      .toBe(`<a hx-></a><b hx-nonce="PAGE"></b><i hx-nonce="OTHER"></i>`);
  });
  it("matches a nonce exactly, not as a pattern", () => {
    page("P");
    expect(adoptNonces(`<a hx-nonce="R+R"></a><b hx-nonce="RRR"></b>`, "R+R")).toBe(
      `<a hx-nonce="P"></a><b hx-nonce="RRR"></b>`,
    );
  });
  it("leaves HTML alone on a page without a nonce", () => {
    page("");
    expect(adoptNonces(`<a hx-nonce="RESP"></a>`, "RESP")).toBe(`<a hx-nonce="RESP"></a>`);
  });
});
