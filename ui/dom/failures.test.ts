import * as Effect from "effect/Effect";
import { constVoid } from "effect/Function";
import * as Layer from "effect/Layer";
import * as Ref from "effect/Ref";
import { afterEach, describe, expect, it } from "vite-plus/test";

import type { ClientErrorReport } from "./clienterror";
import {
  allowed,
  attached,
  attempt,
  HTTPFailure,
  isAborted,
  isGone,
  isHTTPFailure,
  readJSON,
  readStorage,
  readURL,
  reportingUnless,
  storageItem,
  writeStorage,
} from "./failures";
import { ClientErrorReporter, ClientErrorReports } from "./reporter";

// reporting runs program with the in-memory reporter, and gives what it
// returned and what was reported.
function reporting<A>(program: Effect.Effect<A, never, ClientErrorReporter>) {
  return Effect.runPromise(
    Effect.gen(function*() {
      const out = yield* program;
      const reports: ReadonlyArray<ClientErrorReport> = yield* Ref.get(yield* ClientErrorReports);
      return { out, reported: reports.map((r) => ({ name: r.name, operation: r.operation, severity: r.severity })) };
    }).pipe(Effect.provide(Layer.fresh(ClientErrorReporter.layerTest))),
  );
}

function domException(name: string): DOMException {
  return new DOMException("test", name);
}

// withStorage puts a localStorage on window for a test, made by make.
function withStorage(make: () => Storage) {
  Object.defineProperty(globalThis, "window", {
    configurable: true,
    value: {
      get localStorage() {
        return make();
      },
    },
  });
}

function memoryStorage(overrides: Partial<Storage> = {}): Storage {
  const items = new Map<string, string>();
  return {
    clear: () => items.clear(),
    getItem: (key) => items.get(key) ?? null,
    key: () => null,
    get length() {
      return items.size;
    },
    removeItem: (key) => void items.delete(key),
    setItem: (key, value) => void items.set(key, value),
    ...overrides,
  };
}

afterEach(() => {
  Reflect.deleteProperty(globalThis, "window");
});

describe("storage", () => {
  it("reads and writes what storage keeps", () => {
    const storage = memoryStorage();
    withStorage(() => storage);
    expect(writeStorage("local", "k", "v")).toBe(true);
    expect(readStorage("local", "k")).toBe("v");
  });

  it.each<[string, () => Storage]>([
    ["blocked", () => {
      throw domException("SecurityError");
    }],
    ["full", () =>
      memoryStorage({
        setItem: () => {
          throw domException("QuotaExceededError");
        },
      })],
  ])("falls back when it is %s", (_, make) => {
    withStorage(make);
    expect(writeStorage("local", "k", "v")).toBe(false);
    expect(readStorage("local", "missing")).toBe(null);
  });

  it("fails with StorageUnavailable when it is blocked", async () => {
    withStorage(() => {
      throw domException("SecurityError");
    });
    const failure = await Effect.runPromise(Effect.flip(storageItem("local", "k")));
    expect(failure._tag).toBe("StorageUnavailable");
  });
});

describe("readJSON and readURL", () => {
  it.each<[string | null | undefined, unknown]>([
    ['{"message":"no"}', { message: "no" }],
    ["<html>Bad gateway</html>", undefined],
    [null, undefined],
    ["", undefined],
  ])("reads %j as %j", (text, out) => {
    expect(readJSON(text)).toEqual(out);
  });

  it("reads a URL, and not a malformed one", () => {
    expect(readURL("/mail", "https://box.test")?.href).toBe("https://box.test/mail");
    expect(readURL("http://[")).toBe(undefined);
  });
});

describe("attached", () => {
  it.each<[string, () => void, boolean, { name: string; operation: string; severity: string }[]]>([
    ["an operation that runs", constVoid, true, []],
    [
      "an element that has gone",
      () => {
        throw domException("InvalidStateError");
      },
      false,
      [],
    ],
    [
      "a pointer the browser let go of",
      () => {
        throw domException("NotFoundError");
      },
      false,
      [],
    ],
    [
      "any other failure, reported",
      () => {
        throw new TypeError("positioner is null");
      },
      false,
      [{ name: "TypeError", operation: "popover.hide", severity: "error" }],
    ],
  ])("on %s", async (_, f, out, reported) => {
    expect(await reporting(attached("popover.hide", f))).toEqual({ out, reported });
  });
});

describe("attempt", () => {
  it("gives the result when nothing throws, and reports nothing", async () => {
    expect(await reporting(attempt({ operation: "mailframe.fit" }, () => 3, 0))).toEqual({ out: 3, reported: [] });
  });

  it("gives the fallback when something throws, and reports it with its severity", async () => {
    const out = await reporting(attempt({ operation: "editor.destroy", severity: "warning" }, () => {
      throw new RangeError("gone");
    }, "fallback"));
    expect(out).toEqual({
      out: "fallback",
      reported: [{ name: "RangeError", operation: "editor.destroy", severity: "warning" }],
    });
  });
});

describe("reportingUnless", () => {
  it.each<[string, unknown, number]>([
    ["an aborted request", domException("AbortError"), 0],
    ["a fetch the network cut off", new TypeError("Failed to fetch"), 0],
    ["Safari's word for it", new TypeError("Load failed"), 0],
    ["a TypeError of our own", new TypeError("Cannot read properties of undefined (reading 'json')"), 1],
    ["a server error", new Error("HTTP 500"), 1],
  ])("on %s reports %i", async (_, cause, count) => {
    const { reported } = await reporting(reportingUnless({ operation: "tour.save" }, isAborted)(cause));
    expect(reported.length).toBe(count);
  });

  it("leaves htmx's target that has gone", async () => {
    const { reported } = await reporting(
      reportingUnless({ operation: "chat.panel-load" }, isAborted, isGone)(new Error("Target not found")),
    );
    expect(reported).toEqual([]);
  });
});

describe("allowed", () => {
  it.each<[string, () => void, boolean, number]>([
    ["a picker that opens", constVoid, true, 0],
    [
      "a picker refused without a user gesture",
      () => {
        throw domException("NotAllowedError");
      },
      false,
      0,
    ],
    [
      "a picker the browser lacks",
      () => {
        throw domException("NotSupportedError");
      },
      false,
      0,
    ],
    [
      "any other failure, reported",
      () => {
        throw new TypeError("input is null");
      },
      false,
      1,
    ],
  ])("on %s", async (_, f, out, count) => {
    const { out: ran, reported } = await reporting(allowed("reader.date-picker", f));
    expect({ ran, reported: reported.length }).toEqual({ ran: out, reported: count });
  });
});

describe("isHTTPFailure", () => {
  it.each<[string, unknown, boolean]>([
    ["an HTTPFailure", new HTTPFailure({ status: 502 }), true],
    ["the islands' Error for a status", new Error("HTTP 500"), true],
    ["another Error", new Error("HTTP request failed"), false],
    ["a TypeError", new TypeError("Failed to fetch"), false],
  ])("on %s is %s", (_, cause, out) => {
    expect(isHTTPFailure(cause)).toBe(out);
  });
});
