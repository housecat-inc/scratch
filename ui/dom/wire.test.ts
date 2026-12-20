import * as Effect from "effect/Effect";
import * as Layer from "effect/Layer";
import * as Ref from "effect/Ref";
import * as Schema from "effect/Schema";
import { describe, expect, it } from "vite-plus/test";

import type { ClientErrorReport } from "./clienterror";
import { ClientErrorReporter, ClientErrorReports } from "./reporter";
import { decoded } from "./wire";

const Answer = Schema.Struct({
  counts: Schema.Record(Schema.String, Schema.Struct({ text: Schema.String, version: Schema.Array(Schema.Number) })),
  done: Schema.Boolean,
  note: Schema.optionalKey(Schema.String),
  rows: Schema.Union([Schema.Null, Schema.Array(Schema.Struct({ id: Schema.Number.check(Schema.isInt()) }))]),
  tags: Schema.Union([Schema.Null, Schema.Record(Schema.String, Schema.String)]),
  title: Schema.String,
});

const context = { endpoint: "/mail/:id/modify", operation: "labels.modify" };

// decoding runs decoded with the in-memory reporter, and gives what it
// returned and what was reported.
function decoding(value: unknown) {
  return Effect.runPromise(
    Effect.gen(function*() {
      const out = yield* decoded(Answer, context, value);
      const reports: ReadonlyArray<ClientErrorReport> = yield* Ref.get(yield* ClientErrorReports);
      return { out, reported: reports };
    }).pipe(Effect.provide(Layer.fresh(ClientErrorReporter.layerTest))),
  );
}

describe("decoded", () => {
  it("gives a value that matches, without the keys the Schema doesn't know, and reports nothing", async () => {
    const value = {
      counts: { inbox: { text: "2", version: [1, 2] } },
      done: true,
      extra: 1,
      rows: null,
      tags: { a: "b" },
      title: "t",
    };

    const { out, reported } = await decoding(value);

    expect(out).toEqual({
      counts: { inbox: { text: "2", version: [1, 2] } },
      done: true,
      rows: null,
      tags: { a: "b" },
      title: "t",
    });
    expect(reported).toEqual([]);
  });

  it("reports every field that doesn't match by its path, once, never a value, and gives the value as it came", async () => {
    const value = {
      counts: {
        "Label_secret@example.com": { text: 5, version: [1, "secret-version"] },
        "Label_secret@example.org": { text: 6, version: [2] },
      },
      done: "secret-done",
      rows: [{ id: 1.5 }],
      tags: "secret-tags",
    };

    const { out, reported } = await decoding(value);

    expect(out).toBe(value);
    expect(reported.map(({ fields, message, name, operation, severity }) => ({
      fields,
      message,
      name,
      operation,
      severity,
    }))).toEqual([{
      fields: { endpoint: "/mail/:id/modify" },
      message:
        "counts.*.text: InvalidType; counts.*.version[]: InvalidType; done: InvalidType; rows[].id: InvalidValue; tags: InvalidType; title: MissingKey",
      name: "SchemaMismatch",
      operation: "labels.modify",
      severity: "error",
    }]);
    expect(JSON.stringify(reported)).not.toMatch(/secret|1\.5/);
  });

  it("names a value that is wrong as a whole by the root", async () => {
    const { out, reported } = await decoding("secret");

    expect(out).toBe("secret");
    expect(reported.map((report) => report.message)).toEqual(["(root): InvalidType"]);
  });
});
