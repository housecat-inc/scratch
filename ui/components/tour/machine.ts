// The first-run tour's step machine: the second part of the tour core, beside
// the hole's geometry (./hole). It holds where the tour is and decides, for
// each thing that happens, where the tour goes next, what to show and what to
// save. It reaches no DOM and keeps no time: ./tour, the DOM adapter, tells it
// what happened and performs what it answers. An anchor is whatever the
// adapter pins a step to; the machine only hands it back.

export type Outcome = "completed" | "skipped";

// Fields are a form's fields as they are posted.
export type Fields = Readonly<Record<string, string>>;

// StepInfo is what the machine knows of a step: the name it is saved under,
// and whether it opens on waiting text until its ready text can show.
export type StepInfo = { readonly name: string; readonly waits: boolean };

type Welcome = { readonly at: "welcome" };
type Waiting = { readonly at: "waiting"; readonly index: number };

// State is where the tour is: on the welcome dialog; waiting for a step's
// anchor; showing a step, on its own text or on its waiting text; paused,
// remembering where to resume; or finished.
export type State =
  | Welcome
  | Waiting
  | { readonly at: "showing"; readonly index: number; readonly text: "own" | "waiting" }
  | { readonly at: "paused"; readonly resume: Waiting | Welcome }
  | { readonly at: "finished"; readonly outcome: Outcome };

// Machine is the tour's whole state. arrived is the steps whose ready text has
// shown, which open on it from then on. page is what the page has handed the
// tour to save with each step, such as the chat a step is about.
export type Machine = {
  readonly arrived: readonly number[];
  readonly page: Fields;
  readonly state: State;
  readonly steps: readonly StepInfo[];
};

// TourEvent is one thing that happened. start carries the onboarding survey's
// answers. next is Next or Done. page-state is the page's state for the tour,
// where an empty value leaves the saved one alone. ready is a waiting step's ready text
// becoming due.
export type TourEvent<A> =
  | { readonly type: "anchor-missing" }
  | { readonly anchor: A; readonly type: "anchor-replaced" }
  | { readonly anchor: A; readonly type: "anchor-settled" }
  | { readonly type: "docked" }
  | { readonly type: "next" }
  | { readonly state: Fields | null; readonly type: "page-state" }
  | { readonly type: "ready" }
  | { readonly type: "skip" }
  | { readonly answers: Fields; readonly type: "start" }
  | { readonly type: "undocked" };

// Show is what the tour shows next. anchor closes the open step, leaves the
// page dimmed and asks for the step's anchor. step opens the step on its
// settled anchor, and replacement moves the open step to the anchor that
// replaced its own; watch is whether to watch that anchor for the step's
// ready text. ready changes the open step to its own text. nothing takes the
// tour off the page until it resumes, and end takes it off for good.
export type Show<A> =
  | { readonly index: number; readonly show: "anchor" }
  | { readonly show: "end" }
  | { readonly show: "nothing" }
  | { readonly index: number; readonly show: "ready" }
  | { readonly anchor: A; readonly index: number; readonly show: "replacement"; readonly watch: boolean }
  | { readonly anchor: A; readonly index: number; readonly show: "step"; readonly watch: boolean }
  | { readonly show: "welcome" };

// Save is one post: the tour's progress, or the onboarding survey's answers.
export type Save = { readonly fields: Fields; readonly to: "progress" | "survey" };

export type Result<A> = { readonly machine: Machine; readonly saves: readonly Save[]; readonly show: Show<A> | null };

function stay<A>(machine: Machine): Result<A> {
  return { machine, saves: [], show: null };
}

// seek waits for the anchor of the step at index, or completes the tour when
// there is no such step.
function seek<A>(machine: Machine, index: number, saves: readonly Save[] = []): Result<A> {
  if (index >= machine.steps.length) return end(machine, "completed", saves);
  return { machine: { ...machine, state: { at: "waiting", index } }, saves, show: { index, show: "anchor" } };
}

function end<A>(machine: Machine, outcome: Outcome, saves: readonly Save[] = []): Result<A> {
  return {
    machine: { ...machine, state: { at: "finished", outcome } },
    saves: [...saves, { fields: { outcome }, to: "progress" }],
    show: { show: "end" },
  };
}

// resume shows what a paused or newly begun tour is at.
function resume<A>(machine: Machine, to: Waiting | Welcome): Result<A> {
  if (to.at === "waiting") return seek(machine, to.index);
  return { machine: { ...machine, state: to }, saves: [], show: { show: "welcome" } };
}

// stepSave saves the step at index, with the page's state beside it. A step
// with no name has nothing to resume at, so it saves nothing.
function stepSave(machine: Machine, index: number): Save[] {
  const name = machine.steps.at(index)?.name ?? "";
  return name ? [{ fields: { ...machine.page, step: name }, to: "progress" }] : [];
}

// watches is whether the step at index is still on its waiting text.
function watches(machine: Machine, index: number): boolean {
  return machine.steps.at(index)?.waits === true && !machine.arrived.includes(index);
}

// begin is the tour as its root arrives: at the saved step when saved names
// one, else at the welcome dialog; and paused there unless the page is docked,
// since below docked the sidebar the first steps point into is off-canvas.
export function begin<A>(steps: readonly StepInfo[], saved: string, docked: boolean): Result<A> {
  const index = steps.findIndex((step) => step.name === saved);
  const at: Waiting | Welcome = index >= 0 ? { at: "waiting", index } : { at: "welcome" };
  const machine: Machine = { arrived: [], page: {}, state: { at: "paused", resume: at }, steps };
  return docked ? resume(machine, at) : stay(machine);
}

// transition is the tour after event, with what to show and what to save. An
// event that means nothing where the tour is changes nothing: Next with no
// step showing, an anchor settling after the tour moved on, anything at all
// once the tour has finished.
export function transition<A>(machine: Machine, event: TourEvent<A>): Result<A> {
  const state = machine.state;
  if (state.at === "finished") return stay(machine);
  switch (event.type) {
    case "start": {
      if (state.at !== "welcome") return stay(machine);
      // What the user typed goes when they chose to go on, and only when they
      // typed something.
      const answered = Object.values(event.answers).some((value) => value.trim() !== "");
      return seek(machine, 0, answered ? [{ fields: event.answers, to: "survey" }] : []);
    }
    case "next":
      return state.at === "showing" ? seek(machine, state.index + 1) : stay(machine);
    case "skip":
      return end(machine, "skipped");
    case "anchor-settled": {
      if (state.at !== "waiting") return stay(machine);
      const index = state.index;
      const watch = watches(machine, index);
      return {
        machine: { ...machine, state: { at: "showing", index, text: watch ? "waiting" : "own" } },
        saves: stepSave(machine, index),
        show: { anchor: event.anchor, index, show: "step", watch },
      };
    }
    case "anchor-missing":
      // A step with no visible anchor is skipped, so the tour never points at
      // nothing.
      return state.at === "waiting" ? seek(machine, state.index + 1) : stay(machine);
    case "anchor-replaced": {
      if (state.at !== "showing") return stay(machine);
      const show: Show<A> = {
        anchor: event.anchor,
        index: state.index,
        show: "replacement",
        watch: state.text === "waiting",
      };
      return { machine, saves: [], show };
    }
    case "ready": {
      if (state.at !== "showing" || state.text !== "waiting") return stay(machine);
      const index = state.index;
      return {
        machine: { ...machine, arrived: [...machine.arrived, index], state: { at: "showing", index, text: "own" } },
        saves: [],
        show: { index, show: "ready" },
      };
    }
    case "docked":
      return state.at === "paused" ? resume(machine, state.resume) : stay(machine);
    case "undocked": {
      if (state.at === "paused") return stay(machine);
      const to: Waiting | Welcome = state.at === "welcome" ? state : { at: "waiting", index: state.index };
      return { machine: { ...machine, state: { at: "paused", resume: to } }, saves: [], show: { show: "nothing" } };
    }
    case "page-state":
      break;
  }
  const page = { ...machine.page };
  for (const [key, value] of Object.entries(event.state ?? {})) if (value) page[key] = value;
  const next = { ...machine, page };
  // A step already open is saved again, so the chat it is about is kept as
  // soon as the page knows it.
  return { machine: next, saves: state.at === "showing" ? stepSave(next, state.index) : [], show: null };
}
