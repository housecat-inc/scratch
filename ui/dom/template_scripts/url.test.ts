import { afterEach, beforeEach, expect, test, vi } from "vite-plus/test";
import { urlAPI } from "./url";

beforeEach(() => {
  vi.stubGlobal("location", new URL("https://housecat.example/mail?view=INBOX#current"));
});
afterEach(() => vi.unstubAllGlobals());

test.each([
  "javascript:alert(document.domain)",
  "java\tscript:alert(1)",
  "data:text/html,<script>alert(1)</script>",
  "blob:https://housecat.example/untrusted",
  "https://other.example/mail",
  "//other.example/mail",
  "https://housecat.example@other.example/mail",
  "https://[invalid",
])("rejects an unsafe navigation URL: %s", (raw) => {
  expect(urlAPI.sameOriginURL(raw)).toBeNull();
  expect(urlAPI.samePath(raw)).toBe("/mail?view=INBOX#current");
});

test.each([
  ["/template?done=archived#list", "https://housecat.example/template?done=archived#list"],
  ["?view=SENT", "https://housecat.example/mail?view=SENT"],
  ["#reply", "https://housecat.example/mail?view=INBOX#reply"],
  ["https://housecat.example//path?query=1#hash", "https://housecat.example//path?query=1#hash"],
])("keeps a same-origin URL's path, query and fragment", (raw, expected) => {
  expect(urlAPI.sameOriginURL(raw)?.href).toBe(expected);
});

test("keeps a path beginning with double slashes from becoming a host", () => {
  expect(urlAPI.samePath("https://housecat.example//other.example/path")).toBe("/other.example/path");
});
