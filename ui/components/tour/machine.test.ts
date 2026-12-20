import { describe, expect, it } from "vite-plus/test";
import {
  begin,
  type Result,
  type Save,
  type Show,
  type State,
  type StepInfo,
  type TourEvent,
  transition,
} from "./machine";

// These run the first-run tour's step machine in Node. An anchor is whatever
// the DOM adapter pins a step to, so a string stands in for one here. Each
// case walks the machine through events and reads back where it ended, what
// it showed and what it saved, in order. The browser tests in
// tour_component_browser_test.go check that the adapter performs them.

const STEPS: readonly StepInfo[] = [
  { name: "important", waits: false },
  { name: "new-chat", waits: false },
  { name: "answer", waits: true },
];

const SURVEY = { goal: "Inbox zero", heard_from: "" };

type Walk = { saves: Save[]; shows: Show<string>[]; state: State };

function walk(from: Result<string>, events: readonly TourEvent<string>[]): Walk {
  const saves = [...from.saves];
  const shows = from.show ? [from.show] : [];
  let machine = from.machine;
  for (const event of events) {
    const result = transition(machine, event);
    machine = result.machine;
    saves.push(...result.saves);
    if (result.show) shows.push(result.show);
  }
  return { saves, shows, state: machine.state };
}

// fresh is a tour not yet started, and saved one resumed at a step.
function fresh(docked = true): Result<string> {
  return begin(STEPS, "welcome", docked);
}

function saved(step: string, docked = true): Result<string> {
  return begin(STEPS, step, docked);
}

const settled = (anchor: string): TourEvent<string> => ({ anchor, type: "anchor-settled" });
const start = (answers: Record<string, string> = {}): TourEvent<string> => ({ answers, type: "start" });
const progress = (fields: Record<string, string>): Save => ({ fields, to: "progress" });

describe("the first-run tour's step machine", () => {
  it.each<{ name: string; from: Result<string>; events: TourEvent<string>[]; out: Walk }>([
    {
      name: "a tour not yet started opens on the welcome dialog",
      from: fresh(),
      events: [],
      out: { saves: [], shows: [{ show: "welcome" }], state: { at: "welcome" } },
    },
    {
      name:
        "starting from the welcome dialog sends the onboarding survey's answers and waits for the first step's anchor",
      from: fresh(),
      events: [start(SURVEY)],
      out: {
        saves: [{ fields: SURVEY, to: "survey" }],
        shows: [{ show: "welcome" }, { index: 0, show: "anchor" }],
        state: { at: "waiting", index: 0 },
      },
    },
    {
      name: "starting with an onboarding survey left blank, or with none, sends no answers",
      from: fresh(),
      events: [start({ goal: "  ", heard_from: "" })],
      out: {
        saves: [],
        shows: [{ show: "welcome" }, { index: 0, show: "anchor" }],
        state: { at: "waiting", index: 0 },
      },
    },
    {
      name: "skipping from the welcome dialog saves the outcome and sends no answers",
      from: fresh(),
      events: [{ type: "skip" }],
      out: {
        saves: [progress({ outcome: "skipped" })],
        shows: [{ show: "welcome" }, { show: "end" }],
        state: { at: "finished", outcome: "skipped" },
      },
    },
    {
      name: "a settled anchor opens its step and saves the step's name",
      from: fresh(),
      events: [start(), settled("inbox")],
      out: {
        saves: [progress({ step: "important" })],
        shows: [{ show: "welcome" }, { index: 0, show: "anchor" }, {
          anchor: "inbox",
          index: 0,
          show: "step",
          watch: false,
        }],
        state: { at: "showing", index: 0, text: "own" },
      },
    },
    {
      name: "Next waits for the next step's anchor",
      from: saved("important"),
      events: [settled("inbox"), { type: "next" }],
      out: {
        saves: [progress({ step: "important" })],
        shows: [{ index: 0, show: "anchor" }, { anchor: "inbox", index: 0, show: "step", watch: false }, {
          index: 1,
          show: "anchor",
        }],
        state: { at: "waiting", index: 1 },
      },
    },
    {
      name: "a step whose anchor is missing is skipped, unsaved",
      from: saved("important"),
      events: [{ type: "anchor-missing" }, settled("compose")],
      out: {
        saves: [progress({ step: "new-chat" })],
        shows: [{ index: 0, show: "anchor" }, { index: 1, show: "anchor" }, {
          anchor: "compose",
          index: 1,
          show: "step",
          watch: false,
        }],
        state: { at: "showing", index: 1, text: "own" },
      },
    },
    {
      name: "a missing anchor on the last step completes the tour",
      from: saved("answer"),
      events: [{ type: "anchor-missing" }],
      out: {
        saves: [progress({ outcome: "completed" })],
        shows: [{ index: 2, show: "anchor" }, { show: "end" }],
        state: { at: "finished", outcome: "completed" },
      },
    },
    {
      name: "a tour with no steps completes as it starts",
      from: begin([], "welcome", true),
      events: [start()],
      out: {
        saves: [progress({ outcome: "completed" })],
        shows: [{ show: "welcome" }, { show: "end" }],
        state: { at: "finished", outcome: "completed" },
      },
    },
    {
      name: "undocking mid-step pauses, and docking resumes at the same step, saving it again",
      from: saved("new-chat"),
      events: [settled("compose"), { type: "undocked" }, { type: "docked" }, settled("compose")],
      out: {
        saves: [progress({ step: "new-chat" }), progress({ step: "new-chat" })],
        shows: [
          { index: 1, show: "anchor" },
          { anchor: "compose", index: 1, show: "step", watch: false },
          { show: "nothing" },
          { index: 1, show: "anchor" },
          { anchor: "compose", index: 1, show: "step", watch: false },
        ],
        state: { at: "showing", index: 1, text: "own" },
      },
    },
    {
      name: "undocking while a step's anchor is awaited remembers that step",
      from: saved("important"),
      events: [settled("inbox"), { type: "next" }, { type: "undocked" }],
      out: {
        saves: [progress({ step: "important" })],
        shows: [
          { index: 0, show: "anchor" },
          { anchor: "inbox", index: 0, show: "step", watch: false },
          { index: 1, show: "anchor" },
          { show: "nothing" },
        ],
        state: { at: "paused", resume: { at: "waiting", index: 1 } },
      },
    },
    {
      name: "a tour that arrives undocked waits, and opens the welcome dialog once docked",
      from: fresh(false),
      events: [{ type: "undocked" }, { type: "docked" }],
      out: { saves: [], shows: [{ show: "welcome" }], state: { at: "welcome" } },
    },
    {
      name: "undocking on the welcome dialog pauses, and docking opens it again",
      from: fresh(),
      events: [{ type: "undocked" }, { type: "docked" }],
      out: {
        saves: [],
        shows: [{ show: "welcome" }, { show: "nothing" }, { show: "welcome" }],
        state: { at: "welcome" },
      },
    },
    {
      name: "an anchor that settles while paused opens nothing",
      from: saved("important"),
      events: [{ type: "undocked" }, settled("inbox")],
      out: {
        saves: [],
        shows: [{ index: 0, show: "anchor" }, { show: "nothing" }],
        state: { at: "paused", resume: { at: "waiting", index: 0 } },
      },
    },
    {
      name: "Done on the last step finishes the tour as completed",
      from: saved("answer"),
      events: [settled("rail"), { type: "next" }],
      out: {
        saves: [progress({ step: "answer" }), progress({ outcome: "completed" })],
        shows: [{ index: 2, show: "anchor" }, { anchor: "rail", index: 2, show: "step", watch: true }, {
          show: "end",
        }],
        state: { at: "finished", outcome: "completed" },
      },
    },
    {
      name: "skipping mid-step finishes the tour as skipped",
      from: saved("important"),
      events: [settled("inbox"), { type: "skip" }],
      out: {
        saves: [progress({ step: "important" }), progress({ outcome: "skipped" })],
        shows: [{ index: 0, show: "anchor" }, { anchor: "inbox", index: 0, show: "step", watch: false }, {
          show: "end",
        }],
        state: { at: "finished", outcome: "skipped" },
      },
    },
    {
      name: "skipping while paused, or between steps, finishes the tour as skipped",
      from: saved("important", false),
      events: [{ type: "skip" }],
      out: {
        saves: [progress({ outcome: "skipped" })],
        shows: [{ show: "end" }],
        state: { at: "finished", outcome: "skipped" },
      },
    },
    {
      name: "a finished tour ignores everything after",
      from: fresh(),
      events: [{ type: "skip" }, start(SURVEY), settled("inbox"), { type: "next" }, { type: "docked" }],
      out: {
        saves: [progress({ outcome: "skipped" })],
        shows: [{ show: "welcome" }, { show: "end" }],
        state: { at: "finished", outcome: "skipped" },
      },
    },
    {
      name: "a saved step resumes without the welcome dialog",
      from: saved("new-chat"),
      events: [],
      out: { saves: [], shows: [{ index: 1, show: "anchor" }], state: { at: "waiting", index: 1 } },
    },
    {
      name: "a saved step the tour no longer has opens the welcome dialog",
      from: saved("retired"),
      events: [],
      out: { saves: [], shows: [{ show: "welcome" }], state: { at: "welcome" } },
    },
    {
      name: "Next, a settled anchor and a replaced one mean nothing on the welcome dialog",
      from: fresh(),
      events: [{ type: "next" }, settled("inbox"), { anchor: "inbox", type: "anchor-replaced" }, { type: "ready" }],
      out: { saves: [], shows: [{ show: "welcome" }], state: { at: "welcome" } },
    },
    {
      name:
        "the page's state is saved with the open step and every step after, an empty value leaving the saved one alone",
      from: saved("important"),
      events: [
        settled("inbox"),
        { state: { chat: "c1" }, type: "page-state" },
        { state: { chat: "" }, type: "page-state" },
        { state: null, type: "page-state" },
        { type: "next" },
        settled("compose"),
      ],
      out: {
        saves: [
          progress({ step: "important" }),
          progress({ chat: "c1", step: "important" }),
          progress({ chat: "c1", step: "important" }),
          progress({ chat: "c1", step: "important" }),
          progress({ chat: "c1", step: "new-chat" }),
        ],
        shows: [
          { index: 0, show: "anchor" },
          { anchor: "inbox", index: 0, show: "step", watch: false },
          { index: 1, show: "anchor" },
          { anchor: "compose", index: 1, show: "step", watch: false },
        ],
        state: { at: "showing", index: 1, text: "own" },
      },
    },
    {
      name: "the page's state handed over between steps is kept for the next step's save",
      from: saved("important"),
      events: [{ state: { chat: "c1" }, type: "page-state" }, settled("inbox")],
      out: {
        saves: [progress({ chat: "c1", step: "important" })],
        shows: [{ index: 0, show: "anchor" }, { anchor: "inbox", index: 0, show: "step", watch: false }],
        state: { at: "showing", index: 0, text: "own" },
      },
    },
    {
      name:
        "a waiting step opens on its waiting text, and a replaced anchor is watched for its ready text until that shows",
      from: saved("answer"),
      events: [
        settled("rail"),
        { anchor: "rail-2", type: "anchor-replaced" },
        { type: "ready" },
        { type: "ready" },
        { anchor: "rail-3", type: "anchor-replaced" },
      ],
      out: {
        saves: [progress({ step: "answer" })],
        shows: [
          { index: 2, show: "anchor" },
          { anchor: "rail", index: 2, show: "step", watch: true },
          { anchor: "rail-2", index: 2, show: "replacement", watch: true },
          { index: 2, show: "ready" },
          { anchor: "rail-3", index: 2, show: "replacement", watch: false },
        ],
        state: { at: "showing", index: 2, text: "own" },
      },
    },
    {
      name: "a step whose ready text has shown opens on it when the tour resumes",
      from: saved("answer"),
      events: [settled("rail"), { type: "ready" }, { type: "undocked" }, { type: "docked" }, settled("rail")],
      out: {
        saves: [progress({ step: "answer" }), progress({ step: "answer" })],
        shows: [
          { index: 2, show: "anchor" },
          { anchor: "rail", index: 2, show: "step", watch: true },
          { index: 2, show: "ready" },
          { show: "nothing" },
          { index: 2, show: "anchor" },
          { anchor: "rail", index: 2, show: "step", watch: false },
        ],
        state: { at: "showing", index: 2, text: "own" },
      },
    },
  ])("$name", ({ events, from, out }) => {
    expect(walk(from, events)).toEqual(out);
  });
});
