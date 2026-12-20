import { describe, expect, it } from "vite-plus/test";

import { classify, messageOf, type RequestContext } from "./request_outcome";

// answered is a ctx for a request that got an answer: status, whether a
// redirect was followed to it, and what htmx then did with it.
function answered(status: number, rest: Partial<RequestContext> & { redirected?: boolean } = {}): RequestContext {
  const { redirected = false, ...ctx } = rest;
  return { response: { raw: { redirected }, status }, ...ctx };
}

describe("classify", () => {
  it.each<[string, RequestContext, ReturnType<typeof classify>]>([
    [
      "a save that redirected back and was swapped in",
      answered(200, { redirected: true, status: "swapped", swap: "outerMorph" }),
      { kind: "redirected", status: 200 },
    ],
    [
      "a redirect whose swap didn't finish is only swapped",
      answered(200, { redirected: true, status: "error: boom", text: "<form></form>" }),
      { kind: "swapped", status: 200 },
    ],
    [
      "an answer whose body was cut off is the network",
      answered(200, { redirected: true, status: "error: TypeError: network error" }),
      { kind: "network" },
    ],
    [
      "a 200 drawn without a redirect, such as a warning",
      answered(200, { status: "swapped", swap: "outerMorph" }),
      { kind: "swapped", status: 200 },
    ],
    [
      "a 204 that swaps nothing",
      answered(204, { status: "swapped", swap: "none" }),
      { kind: "swapped", status: 204 },
    ],
    [
      "a 422 drawn back with its field errors",
      answered(422, { status: "swapped", swap: "outerMorph", text: "<form></form>" }),
      { kind: "rejected", status: 422 },
    ],
    [
      "a JSON 400 not drawn keeps its message",
      answered(400, { status: "swapped", swap: "none", text: `{"message":"name is required"}` }),
      { kind: "failed", message: "name is required", status: 400 },
    ],
    [
      "a JSON 500 not drawn keeps its message",
      answered(500, { swap: "none", text: `{"message":"Couldn't save. Try again."}` }),
      { kind: "failed", message: "Couldn't save. Try again.", status: 500 },
    ],
    [
      "a 502 proxy page not drawn has no message",
      answered(502, { swap: "none", text: "<html>Bad gateway</html>" }),
      { kind: "failed", status: 502 },
    ],
    [
      "a 4xx followed through a redirect is still judged by its status",
      answered(404, { redirected: true, status: "swapped", swap: "none", text: `{"message":"gone"}` }),
      { kind: "failed", message: "gone", status: 404 },
    ],
    ["no answer and an error is the network", { status: "error: TypeError: Failed to fetch" }, { kind: "network" }],
    ["no answer and no error was aborted", { status: "queued" }, { kind: "aborted" }],
    ["a ctx with nothing on it was aborted", {}, { kind: "aborted" }],
  ])("%s", (_name, ctx, want) => {
    expect(classify(ctx)).toEqual(want);
  });
});

describe("messageOf", () => {
  it.each<[string, string | undefined, string]>([
    ["echo's JSON error", `{"message":"boom"}`, "boom"],
    ["a JSON body without a message", `{"error":"boom"}`, ""],
    ["an empty message", `{"message":""}`, ""],
    ["a JSON array", `["boom"]`, ""],
    ["an HTML page", "<html></html>", ""],
    ["no body", undefined, ""],
  ])("%s", (_name, text, want) => {
    expect(messageOf(text)).toBe(want);
  });
});
