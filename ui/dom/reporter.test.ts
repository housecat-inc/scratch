import * as Effect from "effect/Effect";
import { constVoid } from "effect/Function";
import * as Layer from "effect/Layer";
import * as ManagedRuntime from "effect/ManagedRuntime";
import * as Ref from "effect/Ref";
import * as Schema from "effect/Schema";
import * as Struct from "effect/Struct";
import { TestClock } from "effect/testing";
import { describe, expect, it } from "vite-plus/test";

import type { ClientErrorReport } from "./clienterror";
import {
  type ClientErrorBatch,
  ClientErrorReporter,
  ClientErrorReports,
  defaultLimits,
  makeReporter,
  type Page,
  typeCheckBatchesAgainst,
} from "./reporter";
import { reportingDefects, runtimeLayer } from "./runtime";

const origin = "https://box.housecat.test";

// fakePage is a page whose sends and console the test reads, and whose hide
// it fires by hand.
function fakePage(dev = false) {
  const sent: { hiding: boolean; reports: ClientErrorReport[] }[] = [];
  const logged: ClientErrorReport[] = [];
  let hide: () => void = constVoid;
  const page: Page = {
    dev,
    log: (report) => logged.push(report),
    onHide: (flush) => {
      hide = flush;
    },
    origin,
    path: () => "/mail/19a2b3c4d5e6f7a8",
    requestId: "0123456789abcdef0123456789abcdef",
    send: (body, hiding) =>
      Effect.sync(() => {
        sent.push({ hiding, reports: [...(JSON.parse(body) as ClientErrorBatch).reports] });
      }),
  };
  return { hide: () => hide(), logged, page, sent };
}

// thrown is an error thrown from one of our bundles at column column.
function thrown(message: string, column = 1): Error {
  const error = new Error(message);
  error.stack = `Error: ${message}\n    at f (${origin}/assets/bundles/ui-Ab12Cd34.js:1:${column})`;
  return error;
}

// run runs program against a live reporter for page, on a test clock.
function run<A>(page: Page, program: (reporter: ClientErrorReporter["Service"]) => Effect.Effect<A>) {
  return Effect.runPromise(
    Effect.gen(function*() {
      const reporter = yield* makeReporter(page);
      return yield* program(reporter);
    }).pipe(Effect.provide(TestClock.layer())),
  );
}

describe("the live reporter", () => {
  it("sends what was reported together, once the delay has passed", async () => {
    const { page, sent } = fakePage();
    await run(page, (reporter) =>
      Effect.gen(function*() {
        yield* reporter.report(thrown("first"), { operation: "composer.save" });
        yield* reporter.report(thrown("second"));
        yield* TestClock.adjust("1 second");
        expect(sent).toEqual([]);
        yield* TestClock.adjust("1 second");
      }));
    expect(sent.map((s) => ({ hiding: s.hiding, messages: s.reports.map((r) => r.message) }))).toEqual([
      { hiding: false, messages: ["first", "second"] },
    ]);
    expect(sent[0].reports[0]).toMatchObject({
      operation: "composer.save",
      path: "/mail/:id",
      requestId: "0123456789abcdef0123456789abcdef",
      stack: "at f (/assets/bundles/ui-Ab12Cd34.js:1:1)",
    });
  });

  it("sends a failure reported twice from one place once", async () => {
    const { page, sent } = fakePage();
    await run(page, (reporter) =>
      Effect.gen(function*() {
        yield* reporter.report(thrown("boom"));
        yield* reporter.report(thrown("boom"));
        yield* reporter.report(thrown("boom", 2));
        yield* TestClock.adjust("2 seconds");
      }));
    expect(sent.flatMap((s) => s.reports).map((r) => r.stack)).toEqual([
      "at f (/assets/bundles/ui-Ab12Cd34.js:1:1)",
      "at f (/assets/bundles/ui-Ab12Cd34.js:1:2)",
    ]);
  });

  it("sends a bounded number from a page caught in an error loop", async () => {
    const { page, sent } = fakePage();
    const reported = await run(page, (reporter) =>
      Effect.gen(function*() {
        const counts: number[] = [];
        for (let minute = 0; minute < 10; minute++) {
          for (let i = 0; i < 1000; i++) yield* reporter.report(thrown(`loop ${minute}`, i));
          yield* TestClock.adjust("1 minute");
          counts.push(sent.flatMap((s) => s.reports).length);
        }
        return counts;
      }));
    expect(reported).toEqual([10, 20, 30, 40, 50, 50, 50, 50, 50, 50]);
    expect(Math.max(...sent.map((s) => s.reports.length))).toBe(defaultLimits.batch);
  });

  it("sends what is waiting as the page hides", async () => {
    const { hide, page, sent } = fakePage();
    await run(page, (reporter) =>
      Effect.gen(function*() {
        yield* reporter.report(thrown("leaving"));
        hide();
        expect(sent.map((s) => s.hiding)).toEqual([true]);
        yield* TestClock.adjust("2 seconds");
      }));
    expect(sent.map((s) => s.reports.length)).toEqual([1]);
  });

  it("logs every report in dev, sent or not", async () => {
    const { logged, page, sent } = fakePage(true);
    await run(page, (reporter) =>
      Effect.gen(function*() {
        yield* reporter.report(thrown("boom"));
        yield* reporter.report(thrown("boom"));
        yield* TestClock.adjust("2 seconds");
      }));
    expect(logged.map((r) => r.message)).toEqual(["boom", "boom"]);
    expect(sent.flatMap((s) => s.reports).length).toBe(1);
  });
});

describe("the shared runtime's layer", () => {
  const reports = (runtime: ManagedRuntime.ManagedRuntime<ClientErrorReporter | ClientErrorReports, never>) =>
    runtime.runPromise(Effect.gen(function*() {
      return yield* Ref.get(yield* ClientErrorReports);
    }));

  it("reports a log at Error level, and nothing below it", async () => {
    const runtime = ManagedRuntime.make(runtimeLayer(ClientErrorReporter.layerTest));
    await runtime.runPromise(Effect.logWarning("draft is large"));
    await runtime.runPromise(Effect.logError("draft could not be saved"));
    expect((await reports(runtime)).map((r) => ({ message: r.message, name: r.name, source: r.source }))).toEqual([
      { message: "draft could not be saved", name: "LoggedError", source: "log" },
    ]);
  });

  it("reports a defect a fiber dies of, which still kills it", async () => {
    const runtime = ManagedRuntime.make(runtimeLayer(ClientErrorReporter.layerTest));
    const exit = await runtime.runPromiseExit(reportingDefects(Effect.die(new RangeError("index out of range"))));
    expect(exit._tag).toBe("Failure");
    expect((await reports(runtime)).map((r) => ({ name: r.name, source: r.source }))).toEqual([
      { name: "RangeError", source: "defect" },
    ]);
  });

  it("leaves a typed failure to the caller", async () => {
    const runtime = ManagedRuntime.make(runtimeLayer(ClientErrorReporter.layerTest));
    await runtime.runPromiseExit(reportingDefects(Effect.fail("expected")));
    expect(await reports(runtime)).toEqual([]);
  });
});

describe("layerTest", () => {
  it("records what was reported, as the live reporter would send it", async () => {
    const recorded = await Effect.runPromise(
      Effect.gen(function*() {
        const reporter = yield* ClientErrorReporter;
        yield* reporter.report(new Error("to ada@example.com"), { operation: "kit.test", severity: "warning" });
        return yield* Ref.get(yield* ClientErrorReports);
      }).pipe(Effect.provide(Layer.fresh(ClientErrorReporter.layerTest))),
    );
    expect(recorded.map((r) => ({ message: r.message, operation: r.operation, severity: r.severity }))).toEqual([
      { message: "to [email]", operation: "kit.test", severity: "warning" },
    ]);
  });
});

// serverReport is a report's fields as app/cmd/browserschemas generates them
// from the Go type the server decodes a batch into, wire.ClientErrorsIn.
const serverReport = {
  fields: Schema.Union([Schema.Null, Schema.Record(Schema.String, Schema.String)]),
  message: Schema.String,
  name: Schema.String,
  operation: Schema.String,
  path: Schema.String,
  requestId: Schema.String,
  severity: Schema.String,
  site: Schema.String,
  source: Schema.String,
  stack: Schema.String,
  time: Schema.Int,
};

function batchOf<Fields extends Schema.Struct.Fields>(report: Fields) {
  return Schema.Struct({ reports: Schema.Union([Schema.Null, Schema.Array(Schema.Struct(report))]) });
}

describe("typeCheckBatchesAgainst", () => {
  it("takes the Schema of the type the server decodes a batch into", () => {
    expect(() => typeCheckBatchesAgainst(batchOf(serverReport))).not.toThrow();
  });

  it("refuses, as it type-checks, a Schema the batches the reporter sends don't fit", () => {
    // @ts-expect-error -- a field the reporter doesn't send, which the server requires
    typeCheckBatchesAgainst(batchOf({ ...serverReport, url: Schema.String }));
    // @ts-expect-error -- a key the reporter sends that the server's type lacks, which contract.Decode rejects
    typeCheckBatchesAgainst(batchOf(Struct.omit(serverReport, ["site"])));
    // @ts-expect-error -- a field the server reads as another type
    typeCheckBatchesAgainst(batchOf({ ...serverReport, time: Schema.String }));
  });
});
