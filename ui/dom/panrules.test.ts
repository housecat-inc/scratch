import { describe, expect, it } from "vite-plus/test";

import {
  armAt,
  type Candidate,
  decide,
  type Decision,
  flingMs,
  holdsDown,
  lift,
  parseSwipeOverride,
  readSwipeOverride,
  type Rest,
  rest,
  type RowRelease,
  shut,
  type Slide,
  slideX,
  slop,
  type SwipeOverride,
} from "./panrules";

const sheet: Candidate = { kind: "sheet" };
const grabber: Candidate = { grabber: true, kind: "sheet" };
const closedRow: Candidate = { kind: "row" };
const openRow: Candidate = { kind: "row", open: true };
const pull: Candidate = { kind: "pull" };

const pending: Decision = { kind: "pending" };
const browser: Decision = { kind: "browser" };
const x = (index: number): Decision => ({ axis: "x", index, kind: "owner" });
const y = (index: number): Decision => ({ axis: "y", index, kind: "owner" });

describe("decide", () => {
  const cases: { _name: string; candidates: Candidate[]; dx: number; dy: number; out: Decision; slopPx?: number }[] = [
    { _name: "short of the slop is still a tap", candidates: [closedRow, pull], dx: -9, dy: 6, out: pending },
    {
      _name: "the slop is per axis, not along the diagonal",
      candidates: [closedRow],
      dx: -9.9,
      dy: -9.9,
      out: pending,
    },
    { _name: "leftward on a row swipes it", candidates: [closedRow, pull], dx: -12, dy: 4, out: x(0) },
    { _name: "rightward on a closed row is the browser's", candidates: [closedRow], dx: 12, dy: 0, out: browser },
    {
      _name: "rightward on a row with a right tray swipes it",
      candidates: [{ kind: "row", right: true }, pull],
      dx: 12,
      dy: 0,
      out: x(0),
    },
    { _name: "rightward on an open row is the row's", candidates: [openRow], dx: 12, dy: 0, out: x(0) },
    { _name: "down at the top of the list pulls", candidates: [closedRow, pull], dx: 1, dy: 12, out: y(1) },
    { _name: "a diagonal more down than sideways pulls", candidates: [closedRow, pull], dx: 8, dy: 10, out: y(1) },
    { _name: "a diagonal more sideways than down swipes", candidates: [closedRow, pull], dx: -12, dy: 10, out: x(0) },
    { _name: "an exact diagonal counts as vertical", candidates: [closedRow, pull], dx: -10, dy: 10, out: y(1) },
    { _name: "up the list is the browser's scroll", candidates: [closedRow, pull], dx: 0, dy: -12, out: browser },
    { _name: "down on the sheet drags it", candidates: [sheet], dx: 0, dy: 12, out: y(0) },
    { _name: "up on the sheet's content is the browser's", candidates: [sheet], dx: 0, dy: -12, out: browser },
    { _name: "up on the grabber drags the sheet", candidates: [grabber], dx: 0, dy: -12, out: y(0) },
    { _name: "sideways on the grabber is the browser's", candidates: [grabber], dx: 12, dy: 3, out: browser },
    { _name: "with no candidate every pan is the browser's", candidates: [], dx: 0, dy: 12, out: browser },
    { _name: "a hold takes no pan", candidates: [{ kind: "hold" }], dx: -12, dy: 0, out: browser },
    {
      _name: "a hold before the sheet leaves it the drag",
      candidates: [{ kind: "hold" }, sheet],
      dx: 0,
      dy: 12,
      out: y(1),
    },
    { _name: "a smaller slop decides sooner", candidates: [closedRow], dx: -7, dy: 0, out: x(0), slopPx: 6 },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(decide(c.dx, c.dy, c.slopPx ?? 10, c.candidates)).toEqual(c.out);
    });
  }
});

describe("slop", () => {
  const cases: { _name: string; asks: number[]; out: number }[] = [
    { _name: "nothing asked is the default", asks: [], out: 10 },
    { _name: "a lone row has its own", asks: [6], out: 6 },
    { _name: "a row's larger slop holds beside a pull", asks: [20, 10], out: 20 },
    { _name: "a row's smaller slop waits for a pull's", asks: [6, 10], out: 10 },
    { _name: "a zero slop is the default, not none", asks: [0], out: 10 },
    { _name: "a negative slop beside a smaller one is the default", asks: [-3, 6], out: 10 },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(slop(c.asks)).toBe(c.out);
    });
  }

  it("a row with a larger slop beside a pull is still a tap inside it", () => {
    expect(decide(-12, 0, slop([20, 10]), [closedRow, pull])).toEqual(pending);
    expect(decide(-21, 0, slop([20, 10]), [closedRow, pull])).toEqual(x(0));
  });
});

describe("holdsDown", () => {
  const cases: { _name: string; dx: number; dy: number; out: boolean }[] = [
    { _name: "the first move down", dx: 0, dy: 1, out: true },
    { _name: "down and a little sideways", dx: -2, dy: 2, out: true },
    { _name: "no move at all", dx: 0, dy: 0, out: false },
    { _name: "more sideways than down", dx: 3, dy: 2, out: false },
    { _name: "up", dx: 0, dy: -1, out: false },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(holdsDown(c.dx, c.dy)).toBe(c.out);
    });
  }
});

describe("lift", () => {
  const cases: { _name: string; dy: number; out: number }[] = [
    { _name: "down is one to one", dy: 30, out: 30 },
    { _name: "no move is none", dy: 0, out: 0 },
    { _name: "up gives grudgingly", dy: -24, out: -24 * (1 - Math.exp(-1 / 3)) },
    { _name: "up never passes the lift", dy: -1000, out: -24 },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(lift(c.dy, 24)).toBeCloseTo(c.out, 3);
    });
  }
});

describe("shut", () => {
  const cases: { _name: string; height: number; out: boolean; v: number; y: number }[] = [
    { _name: "past a third closes", height: 600, out: true, v: 0, y: 201 },
    { _name: "short of a third springs back", height: 600, out: false, v: 0, y: 199 },
    { _name: "a fling closes from anywhere", height: 600, out: true, v: 0.6, y: 10 },
    { _name: "no faster than a fling springs back", height: 600, out: false, v: 0.5, y: 10 },
    { _name: "a fling up past a third keeps it open", height: 600, out: false, v: -0.6, y: 400 },
    { _name: "no faster than a fling up past a third closes", height: 600, out: true, v: -0.5, y: 400 },
    { _name: "a slow drag up past a third closes", height: 600, out: true, v: -0.1, y: 400 },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(shut({ height: c.height, v: c.v, y: c.y }, 1 / 3, 0.5)).toBe(c.out);
    });
  }
});

describe("flingMs", () => {
  const timing = { maxMs: 280, minMs: 120, refPxPerMs: 1, slideMs: 350 };
  const cases: { _name: string; out: number; v: number; y: number }[] = [
    { _name: "a slow fling of the whole sheet is held to the longest", out: 280, v: 1, y: 0 },
    { _name: "a faster fling is quicker", out: 175, v: 2, y: 0 },
    { _name: "a fast fling of half the sheet is held to the shortest", out: 120, v: 3, y: 300 },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(flingMs({ height: 600, v: c.v, y: c.y }, timing)).toBeCloseTo(c.out, 6);
    });
  }
});

describe("slideX", () => {
  const row: Omit<Slide, "base" | "commit" | "dx"> = { resistance: 0.3, trayWidth: 176, width: 390 };
  const cases: { _name: string; in: Slide; out: number }[] = [
    { _name: "follows the finger left", in: { ...row, base: 0, commit: true, dx: -100 }, out: -100 },
    { _name: "never right of closed", in: { ...row, base: 0, commit: true, dx: 40 }, out: 0 },
    { _name: "never past the row", in: { ...row, base: 0, commit: true, dx: -500 }, out: -390 },
    {
      _name: "with nothing to commit, resists past the tray",
      in: { ...row, base: 0, commit: false, dx: -276 },
      out: -206,
    },
    { _name: "an open row follows the finger back", in: { ...row, base: -176, commit: true, dx: 50 }, out: -126 },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(slideX(c.in)).toBeCloseTo(c.out, 6);
    });
  }
});

describe("armAt", () => {
  const cases: { _name: string; out: number; trayWidth: number; width: number }[] = [
    { _name: "a narrow row arms a button past the open tray", out: 264, trayWidth: 220, width: 390 },
    { _name: "a wide row arms at CommitAt of its width", out: 600, trayWidth: 220, width: 1000 },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(armAt(0.6, c.width, c.trayWidth, 44)).toBeCloseTo(c.out, 6);
    });
  }
});

describe("rest", () => {
  const base: Omit<RowRelease, "armed" | "base" | "x"> = { openAt: 0.4, trayWidth: 176 };
  const cases: { _name: string; in: RowRelease; out: Rest }[] = [
    { _name: "a short fast flick opens", in: { ...base, armed: false, base: 0, x: -25, v: -0.8 }, out: "open" },
    { _name: "a short slow drag closes", in: { ...base, armed: false, base: 0, x: -25, v: -0.1 }, out: "closed" },
    {
      _name: "a fast tiny movement stays a tap",
      in: { ...base, armed: false, base: 0, x: -9, v: -0.8 },
      out: "closed",
    },
    {
      _name: "a quick short drag let go still moving opens",
      in: { ...base, armed: false, base: 0, elapsedMs: 200, x: -25, v: -0.1 },
      out: "open",
    },
    {
      _name: "a quick short drag that paused before lifting closes",
      in: { ...base, armed: false, base: 0, elapsedMs: 200, x: -25, v: 0 },
      out: "closed",
    },
    {
      _name: "a slow short drag past the flick's time closes",
      in: { ...base, armed: false, base: 0, elapsedMs: 300, x: -26, v: -0.1 },
      out: "closed",
    },
    {
      _name: "a short drag flung back toward closed is no flick",
      in: { ...base, armed: false, base: 0, elapsedMs: 150, x: -25, v: 0.8 },
      out: "closed",
    },
    { _name: "armed commits", in: { ...base, armed: true, base: 0, x: -300 }, out: "commit" },
    {
      _name: "a fast release past CommitAt opens rather than commits",
      in: { ...base, armed: true, base: 0, x: -300, v: -0.8 },
      out: "open",
    },
    {
      _name: "any swipe right on an open row shuts it",
      in: { ...base, armed: false, base: -176, x: -170 },
      out: "closed",
    },
    {
      _name: "an open row dragged further left stays open",
      in: { ...base, armed: false, base: -176, x: -200 },
      out: "open",
    },
    { _name: "past OpenAt of the tray opens", in: { ...base, armed: false, base: 0, x: -80 }, out: "open" },
    { _name: "short of OpenAt shuts", in: { ...base, armed: false, base: 0, x: -60 }, out: "closed" },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(rest(c.in)).toBe(c.out);
    });
  }
});

describe("parseSwipeOverride", () => {
  const cases: { _name: string; in: string; out: SwipeOverride | null }[] = [
    { _name: "open and commit in whole percents", in: "30,70", out: { commitAt: 70, openAt: 30 } },
    { _name: "and a slop in px", in: "30,70,12", out: { commitAt: 70, openAt: 30, slopPx: 12 } },
    { _name: "fractions are not percents", in: "0.4,0.6", out: null },
    { _name: "one value is not enough", in: "30", out: null },
    { _name: "four values are too many", in: "30,70,12,1", out: null },
    { _name: "zero is no threshold", in: "0,70", out: null },
    { _name: "a hundred percent is past the row", in: "30,100", out: null },
    { _name: "a zero slop is none", in: "30,70,0", out: null },
    { _name: "words are not numbers", in: "a,b", out: null },
    { _name: "an empty part is not zero", in: "30,", out: null },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(parseSwipeOverride(c.in)).toEqual(c.out);
    });
  }
});

describe("readSwipeOverride", () => {
  const cases: { _name: string; in: string | null; out: SwipeOverride | null }[] = [
    { _name: "nothing stored", in: null, out: null },
    { _name: "an empty slot", in: "", out: null },
    { _name: "as swipe.ts stores it", in: '{"commitAt":70,"openAt":30}', out: { commitAt: 70, openAt: 30 } },
    {
      _name: "with a slop",
      in: '{"commitAt":70,"openAt":30,"slopPx":12}',
      out: { commitAt: 70, openAt: 30, slopPx: 12 },
    },
    { _name: "thresholds that are not whole percents are ignored", in: '{"commitAt":0.6,"openAt":0.4}', out: null },
    { _name: "not JSON", in: "swipe", out: null },
  ];
  for (const c of cases) {
    it(c._name, () => {
      expect(readSwipeOverride(c.in)).toEqual(c.out);
    });
  }
});
