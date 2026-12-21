// Hover intent: when a popup that opens on hover opens and closes. It is a
// pure schedule over an injected clock, so it runs in Node with a fake one;
// ./presence is its DOM adapter, which hands it the window's clock and is
// what the popover and the tooltip import.
//
// The pointer resting on the trigger opens the popup after the open delay,
// and at once inside a group's window: shortly after another popup of the
// group closed, so a sweep along a row of tooltips reads as one hover.
// Keyboard focus opens it at once. The pointer leaving the trigger and the
// popup closes a popup it opened after the close delay, and coming back to
// either in that time keeps it open. A delay of 0 acts at once.

// Clock is the time and timers the schedule runs on.
export type Clock = {
  clearTimeout: (timer: number) => void;
  now: () => number;
  setTimeout: (run: () => void, ms: number) => number;
};

// Group is the popups that open at once shortly after one of them closed: a
// page-wide record of when the last of them closed.
export type Group = {
  closedAt: number;
  readonly window: number;
};

export function hoverGroup(window: number): Group {
  return { closedAt: -Infinity, window };
}

export type HoverIntentOptions = {
  clock: Clock;
  // close closes the popup, when the pointer has been away for the close delay.
  close: () => void;
  group?: Group | undefined;
  // open opens the popup, from the pointer or from keyboard focus.
  open: (from: "focus" | "pointer") => void;
};

export type HoverIntent = {
  // cancel drops a pending opening or closing, and forgets that the pointer
  // or focus opened the popup.
  cancel: () => void;
  // closed records that the popup closed, by whatever means: what cancel
  // does, and the group's last closing.
  closed: () => void;
  // enter is the pointer arriving at the trigger. A popup already open,
  // or opening, stays as it is, and one closing stays open.
  enter: (delay: number, open: boolean) => void;
  // focus is keyboard focus arriving at the trigger, which opens it at once.
  focus: (open: boolean) => void;
  // hold is the pointer arriving in the popup, which keeps it open.
  hold: () => void;
  // leave is the pointer leaving both the trigger and the popup. It closes
  // the popup after delay when the pointer or focus opened it, and drops an
  // opening still waiting out its delay.
  leave: (delay: number) => void;
};

// Phase is where the schedule is: nothing pending, waiting to open, opened
// by the pointer or focus, or waiting to close what it opened.
type Phase = "closing" | "idle" | "open" | "opening";

export function hoverIntent({ clock, close, group, open }: HoverIntentOptions): HoverIntent {
  let phase: Phase = "idle";
  let timer = 0;

  function clear(): void {
    if (timer) clock.clearTimeout(timer);
    timer = 0;
  }

  function after(delay: number, run: () => void): void {
    clear();
    if (delay <= 0) {
      run();
      return;
    }
    timer = clock.setTimeout(() => {
      timer = 0;
      run();
    }, delay);
  }

  function opens(from: "focus" | "pointer"): void {
    phase = "open";
    open(from);
  }

  function cancel(): void {
    clear();
    phase = "idle";
  }

  return {
    cancel,
    closed() {
      cancel();
      if (group) group.closedAt = clock.now();
    },
    enter(delay, isOpen) {
      if (phase === "closing") {
        clear();
        phase = "open";
        return;
      }
      if (isOpen || phase !== "idle") return;
      const grouped = group !== undefined && clock.now() - group.closedAt < group.window;
      phase = "opening";
      after(grouped ? 0 : delay, () => opens("pointer"));
    },
    focus(isOpen) {
      if (isOpen) return;
      clear();
      opens("focus");
    },
    hold() {
      if (phase !== "closing") return;
      clear();
      phase = "open";
    },
    leave(delay) {
      if (phase === "opening") {
        cancel();
        return;
      }
      if (phase === "idle") return;
      phase = "closing";
      after(delay, () => {
        phase = "idle";
        close();
      });
    },
  };
}
