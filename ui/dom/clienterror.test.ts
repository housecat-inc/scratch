import { describe, expect, it } from "vite-plus/test";

import { describeFailure, hasOwnFrame, type PageIn, reportKey, scrubPath } from "./clienterror";

const origin = "https://box.housecat.test";
const page: PageIn = { origin, path: "/mail", requestId: "0123456789abcdef0123456789abcdef", time: 1700000000000 };

// thrown is an Error whose stack is stack, as V8 writes one.
function thrown(message: string, ...frames: string[]): Error {
  const error = new TypeError(message);
  error.stack = [`TypeError: ${message}`, ...frames.map((frame) => `    at ${frame}`)].join("\n");
  return error;
}

describe("describeFailure", () => {
  it("keeps an error's name, message and frames, each of our URLs cut to its path", () => {
    const error = thrown(
      "Cannot read properties of null (reading 'focus')",
      `focusBody (${origin}/assets/bundles/composer-B7x9QzAb.js:1:2345)`,
      `${origin}/assets/bundles/labelintents-Cq1w2e3r.js:4:56`,
    );
    expect(describeFailure(error, { operation: "composer.focus" }, page)).toEqual({
      fields: {},
      message: "Cannot read properties of null (reading 'focus')",
      name: "TypeError",
      operation: "composer.focus",
      path: "/mail",
      requestId: page.requestId,
      severity: "error",
      site: "",
      source: "reported",
      stack:
        "at focusBody (/assets/bundles/composer-B7x9QzAb.js:1:2345)\nat /assets/bundles/labelintents-Cq1w2e3r.js:4:56",
      time: page.time,
    });
  });

  it.each<[string, string, string]>([
    ["an address", "Couldn't send to ada@example.com", "Couldn't send to [email]"],
    [
      "a page URL's query",
      `Failed to load ${origin}/mail/19a2b3c4d5e6f7a8?account=ada%40example.com#m1`,
      "Failed to load /mail/:id",
    ],
    [
      "another site's URL",
      "Refused https://lh3.googleusercontent.com/a/ACg8ocK?sz=96",
      "Refused https://lh3.googleusercontent.com",
    ],
    ["a token", "Bad token ya29.a0AfH6SMBx7Q2vZ1kLm9pQ", "Bad token ya29.[id]"],
    ["a hex identifier", "Thread 19a2b3c4d5e6f7a8 not found", "Thread [id] not found"],
  ])("scrubs %s from a message", (_, message, out) => {
    expect(describeFailure(new Error(message), {}, page).message).toBe(out);
  });

  it("cuts another site's frames to its origin, and drops a stack's message line", () => {
    const error = new Error("boom");
    error.stack =
      `Error: boom from ada@example.com\n    at x (chrome-extension://abcdefghijklmnop/content.js:1:2)\n    at https://cdn.example.com/lib.js?v=1:3:4`;
    expect(describeFailure(error, {}, page).stack).toBe(
      "at x (chrome-extension://abcdefghijklmnop)\nat https://cdn.example.com",
    );
  });

  it("reads Firefox's and Safari's frames", () => {
    const error = new Error("boom");
    error.stack =
      `send@${origin}/assets/bundles/ui-Ab12Cd34.js:1:9\n@${origin}/assets/bundles/ui-Ab12Cd34.js:2:3\nforEach@[native code]`;
    expect(describeFailure(error, {}, page).stack).toBe(
      "send@/assets/bundles/ui-Ab12Cd34.js:1:9\n@/assets/bundles/ui-Ab12Cd34.js:2:3\nforEach@[native code]",
    );
  });

  it.each<[string, unknown, { message: string; name: string }]>([
    ["a string", "draft gone", { message: "draft gone", name: "String" }],
    ["undefined", undefined, { message: "", name: "Undefined" }],
    ["null", null, { message: "", name: "Null" }],
    ["a number", 42, { message: "42", name: "Primitive" }],
    ["an object, which it never stringifies", { body: "Dear Ada", to: "ada@example.com" }, {
      message: "",
      name: "Object",
    }],
    ["a tagged error", { _tag: "DraftSaveError", message: "saving failed" }, {
      message: "saving failed",
      name: "DraftSaveError",
    }],
  ])("describes %s", (_, failure, out) => {
    const report = describeFailure(failure, {}, page);
    expect({ message: report.message, name: report.name }).toEqual(out);
  });

  it("keeps the call site only for a failure whose stack names none of our bundles", () => {
    const site =
      `    at reportError (${origin}/assets/bundles/ui-Ab12Cd34.js:1:2)\n    at save (${origin}/assets/bundles/composer-B7x9QzAb.js:3:4)`;
    expect(describeFailure(new TypeError("Failed to fetch"), { site }, page).site).toBe(
      "at reportError (/assets/bundles/ui-Ab12Cd34.js:1:2)\nat save (/assets/bundles/composer-B7x9QzAb.js:3:4)",
    );
    const own = thrown("boom", `f (${origin}/assets/bundles/ui-Ab12Cd34.js:1:2)`);
    expect(describeFailure(own, { site }, page).site).toBe("");
  });

  it("keeps fields that say nothing personal, scrubbed and capped", () => {
    const fields = { attempts: 3, Bad: "x", "has-dash": "x", open: true, recipient: "ada@example.com" };
    expect(describeFailure(new Error("x"), { fields }, page).fields).toEqual({
      attempts: "3",
      open: "true",
      recipient: "[email]",
    });
  });

  it("drops a request ID that isn't one, and the page path's identifiers", () => {
    const report = describeFailure(new Error("x"), {}, {
      ...page,
      path: "/mail/19a2b3c4d5e6f7a8",
      requestId: "<script>",
    });
    expect({ path: report.path, requestId: report.requestId }).toEqual({ path: "/mail/:id", requestId: "" });
  });

  it("caps a message and a stack", () => {
    const error = thrown(
      "x".repeat(2000),
      ...Array.from({ length: 100 }, (_, i) => `f${i} (${origin}/assets/bundles/ui-Ab12Cd34.js:1:${i})`),
    );
    const report = describeFailure(error, {}, page);
    expect(report.message.length).toBe(500);
    expect(report.stack.split("\n").length).toBe(40);
  });
});

describe("hasOwnFrame", () => {
  it.each<[string, string, boolean]>([
    ["one of our bundles", `at f (${origin}/assets/bundles/ui-Ab12Cd34.js:1:2)`, true],
    ["an extension", "at f (chrome-extension://abc/content.js:1:2)", false],
    ["another site's bundles path", "at f (https://elsewhere.test/assets/bundles/ui-Ab12Cd34.js:1:2)", false],
    ["no stack", "", false],
    ["a message that names a bundle", `Error: see ${origin}/assets/bundles/ui-Ab12Cd34.js`, false],
  ])("on %s is %s", (_, stack, out) => {
    expect(hasOwnFrame(stack, origin)).toBe(out);
  });
});

describe("reportKey", () => {
  it("is the same for a failure thrown twice from one place, and differs by operation", () => {
    const at = `f (${origin}/assets/bundles/ui-Ab12Cd34.js:1:2)`;
    const first = describeFailure(thrown("boom", at), { operation: "a" }, page);
    const again = describeFailure(thrown("boom", at), { operation: "a" }, { ...page, time: page.time + 1 });
    const other = describeFailure(thrown("boom", at), { operation: "b" }, page);
    expect(reportKey(first)).toBe(reportKey(again));
    expect(reportKey(first)).not.toBe(reportKey(other));
  });
});

describe("scrubPath", () => {
  it.each<[string, string]>([
    ["/mail", "/mail"],
    ["/mail/19a2b3c4d5e6f7a8", "/mail/:id"],
    ["/tasks/42?x=1", "/tasks/:id"],
    ["/settings/classifiers/needs-reply", "/settings/classifiers/needs-reply"],
    ["/mail/attachments/ANGjdJ8w4f7Zq0x1yQ2z", "/mail/attachments/:id"],
  ])("%s is %s", (path, out) => {
    expect(scrubPath(path)).toBe(out);
  });
});
