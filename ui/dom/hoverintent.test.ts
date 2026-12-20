import { describe, expect, it } from "vite-plus/test";

import { type Clock, type Group, hoverGroup, type HoverIntent, hoverIntent } from "./hoverintent";

// fakeClock is a clock whose time moves only when a test advances it, running
// each timer that falls due on the way.
function fakeClock(): Clock & { advance: (ms: number) => void; pending: () => number } {
  let now = 0;
  let next = 1;
  const timers = new Map<number, { at: number; run: () => void }>();
  return {
    advance(ms) {
      const until = now + ms;
      for (;;) {
        let due: [number, { at: number; run: () => void }] | undefined;
        for (const timer of timers) {
          if (timer[1].at <= until && (!due || timer[1].at < due[1].at)) due = timer;
        }
        if (!due) break;
        timers.delete(due[0]);
        now = due[1].at;
        due[1].run();
      }
      now = until;
    },
    clearTimeout(timer) {
      timers.delete(timer);
    },
    now: () => now,
    pending: () => timers.size,
    setTimeout(fire, ms) {
      const id = next++;
      timers.set(id, { at: now + ms, run: fire });
      return id;
    },
  };
}

type Step =
  | { advance: number }
  | { cancel: true }
  | { clicked: true }
  | { closed: true }
  | { enter: number }
  | { focus: true }
  | { hold: true }
  | { leave: number };

// run drives one popup's hover intent through steps, keeping the popup's open
// state as the schedule opens and closes it (clicked opens it some other
// way), and answers what it did, in order, with the time of each.
function run(steps: readonly Step[], clock = fakeClock(), group?: Group): string[] {
  const log: string[] = [];
  let open = false;
  const intent: HoverIntent = hoverIntent({
    clock,
    close: () => {
      open = false;
      log.push(`close@${clock.now()}`);
    },
    group,
    open: (from) => {
      open = true;
      log.push(`open:${from}@${clock.now()}`);
    },
  });
  for (const step of steps) {
    if ("advance" in step) clock.advance(step.advance);
    else if ("enter" in step) intent.enter(step.enter, open);
    else if ("leave" in step) intent.leave(step.leave);
    else if ("focus" in step) intent.focus(open);
    else if ("hold" in step) intent.hold();
    else if ("cancel" in step) intent.cancel();
    else if ("clicked" in step) open = true;
    else {
      open = false;
      intent.closed();
    }
  }
  return log;
}

describe("hover intent", () => {
  it.each<{ name: string; out: string[]; steps: Step[] }>([
    {
      name: "the pointer resting on the trigger opens it after the open delay",
      out: ["open:pointer@300"],
      steps: [{ enter: 300 }, { advance: 299 }, { advance: 1 }],
    },
    {
      name: "the pointer leaving before the open delay keeps it shut",
      out: [],
      steps: [{ enter: 300 }, { advance: 200 }, { leave: 0 }, { advance: 500 }],
    },
    {
      name: "the pointer arriving again while it waits keeps the first delay",
      out: ["open:pointer@300"],
      steps: [{ enter: 300 }, { advance: 200 }, { enter: 300 }, { advance: 100 }],
    },
    {
      name: "an open delay of 0 opens at once",
      out: ["open:pointer@0"],
      steps: [{ enter: 0 }],
    },
    {
      name: "the pointer leaving closes it after the close delay",
      out: ["open:pointer@300", "close@550"],
      steps: [{ enter: 300 }, { advance: 300 }, { leave: 250 }, { advance: 249 }, { advance: 1 }],
    },
    {
      name: "a close delay of 0 closes at once",
      out: ["open:pointer@300", "close@300"],
      steps: [{ enter: 300 }, { advance: 300 }, { leave: 0 }],
    },
    {
      name: "the pointer coming back to the trigger in the close delay keeps it open",
      out: ["open:pointer@300"],
      steps: [{ enter: 300 }, { advance: 300 }, { leave: 250 }, { advance: 100 }, { enter: 300 }, { advance: 1000 }],
    },
    {
      name: "the pointer inside the popup keeps it open",
      out: ["open:pointer@300"],
      steps: [{ enter: 300 }, { advance: 300 }, { leave: 250 }, { advance: 100 }, { hold: true }, { advance: 1000 }],
    },
    {
      name: "leaving the popup again closes it after the close delay",
      out: ["open:pointer@300", "close@750"],
      steps: [{ enter: 300 }, { advance: 300 }, { leave: 250 }, { advance: 100 }, { hold: true }, { advance: 100 }, {
        leave: 250,
      }, { advance: 250 }],
    },
    {
      name: "each leave starts the close delay again",
      out: ["open:pointer@300", "close@650"],
      steps: [{ enter: 300 }, { advance: 300 }, { leave: 250 }, { advance: 100 }, { leave: 250 }, { advance: 250 }],
    },
    {
      name: "the pointer leaving one opened some other way leaves it open",
      out: [],
      steps: [{ clicked: true }, { enter: 300 }, { advance: 1000 }, { leave: 0 }, { advance: 1000 }],
    },
    {
      name: "keyboard focus opens it at once",
      out: ["open:focus@0"],
      steps: [{ focus: true }],
    },
    {
      name: "keyboard focus opens one still waiting out its delay at once, and only once",
      out: ["open:focus@100"],
      steps: [{ enter: 300 }, { advance: 100 }, { focus: true }, { advance: 1000 }],
    },
    {
      name: "keyboard focus leaves one already open alone",
      out: ["open:pointer@300"],
      steps: [{ enter: 300 }, { advance: 300 }, { focus: true }],
    },
    {
      name: "a cancel drops an opening still waiting out its delay",
      out: [],
      steps: [{ enter: 300 }, { advance: 100 }, { cancel: true }, { advance: 1000 }],
    },
    {
      name: "a closing by other means drops the pending close",
      out: ["open:pointer@300"],
      steps: [{ enter: 300 }, { advance: 300 }, { leave: 250 }, { closed: true }, { advance: 1000 }],
    },
  ])("$name", ({ out, steps }) => {
    expect(run(steps)).toEqual(out);
  });

  it("releases its timer on cancel, so nothing fires afterwards", () => {
    const clock = fakeClock();
    const intent = hoverIntent({
      clock,
      close: () => expect.unreachable(),
      open: () => expect.unreachable(),
    });
    intent.enter(300, false);
    intent.cancel();
    expect(clock.pending()).toBe(0);
  });
});

// closeOne runs one popup of the group open and closed, closing it at 1000.
function closeOne(clock: ReturnType<typeof fakeClock>, group: Group): void {
  run([{ focus: true }, { advance: 1000 }, { closed: true }], clock, group);
}

describe("hover group", () => {
  it.each<{ after: number; name: string; out: string[] }>([
    { after: 0, name: "another opens at once just after one closed", out: ["open:pointer@1000"] },
    { after: 399, name: "another opens at once inside the window", out: ["open:pointer@1399"] },
    { after: 400, name: "another waits out its delay once the window has passed", out: ["open:pointer@2100"] },
  ])("$name", ({ after, out }) => {
    const clock = fakeClock();
    const group = hoverGroup(400);
    closeOne(clock, group);
    clock.advance(after);
    expect(run([{ enter: 700 }, { advance: 700 }], clock, group)).toEqual(out);
  });

  it("only a closing counts: a cancelled opening does not start the window", () => {
    const clock = fakeClock();
    const group = hoverGroup(400);
    run([{ enter: 700 }, { advance: 100 }, { cancel: true }], clock, group);
    expect(run([{ enter: 700 }, { advance: 700 }], clock, group)).toEqual(["open:pointer@800"]);
  });

  it("a popup outside the group always waits", () => {
    const clock = fakeClock();
    closeOne(clock, hoverGroup(400));
    expect(run([{ enter: 700 }, { advance: 700 }], clock)).toEqual(["open:pointer@1700"]);
  });
});
