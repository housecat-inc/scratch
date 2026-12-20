import { describe, expect, it } from "vite-plus/test";

import {
  type Fitted,
  type Hold,
  MAX_WIDEN,
  MIN_SCALE,
  place,
  refitOnWidth,
  type Seen,
  settle,
  unchanged,
} from "./rules";

// recorder wraps a layout -- a document's scrollWidth as a function of the
// width it is laid out at -- and keeps the widths it was asked about.
function recorder(layout: (width: number) => number) {
  const widths: number[] = [];
  return {
    measure: (width: number) => {
      widths.push(width);
      return layout(width);
    },
    widths,
  };
}

describe("settle", () => {
  it("leaves fluid content at the available width", () => {
    const r = recorder((w) => w);
    expect(settle(360, r.measure)).toEqual({ scale: 1, width: 360 });
    expect(r.widths).toEqual([360]);
  });

  it("tolerates a pixel of rounding", () => {
    expect(settle(360, () => 361)).toEqual({ scale: 1, width: 360 });
  });

  it("widens to fixed content and scales it to fit", () => {
    expect(settle(360, (w) => Math.max(w, 720))).toEqual({ scale: 0.5, width: 720 });
  });

  it("keeps a mobile layout when widening stays under its breakpoint", () => {
    const r = recorder((w) => (w < 600 ? Math.max(w, 420) : Math.max(w, 900)));
    expect(settle(360, r.measure)).toEqual({ scale: 360 / 420, width: 420 });
    expect(r.widths).toEqual([360, 420]);
  });

  it("follows a breakpoint that widening crosses", () => {
    const r = recorder((w) => (w < 600 ? Math.max(w, 650) : Math.max(w, 900)));
    expect(settle(360, r.measure)).toEqual({ scale: 0.4, width: 900 });
    expect(r.widths).toEqual([360, 650, 900]);
  });

  it("stops widening after MAX_WIDEN tries", () => {
    const r = recorder((w) => w + 100);
    const fit = settle(360, r.measure);
    expect(r.widths.length).toBe(1 + MAX_WIDEN);
    expect(fit.width).toBe(360 + 100 * (1 + MAX_WIDEN));
    expect(fit.scale).toBeCloseTo(360 / fit.width);
  });

  it("never scales below MIN_SCALE", () => {
    expect(settle(10, (w) => Math.max(w, 100000)).scale).toBe(MIN_SCALE);
  });
});

// A frame with insets is the content's width plus the insets at the scale it is
// shown at, so shrinking it widens the frame -- and the email's media queries,
// which see the frame -- after it was measured.
describe("place", () => {
  it("is settle when nothing is shrunk", () => {
    expect(place(320, 40, false, (w) => w)).toEqual({ scale: 1, width: 320 });
  });

  it("measures with the insets at the scale the frame is shown at", () => {
    const shown: number[] = [];
    const fit = place(320, 40, false, (w, s) => {
      shown.push(s);
      return Math.max(w, 640);
    });
    expect(fit).toEqual({ scale: 0.5, width: 640 });
    expect(shown).toEqual([1, 1, 0.5]);
  });

  it("follows a breakpoint the shrunk frame's insets cross", () => {
    // At 760px of frame and up the email switches to a 900px layout.
    const layout = (w: number, s: number) => (w + 40 / s >= 760 ? Math.max(w, 900) : Math.max(w, 700));
    const fit = place(360, 40, false, layout);
    expect(fit.width).toBe(900);
    expect(fit.scale).toBeCloseTo(360 / 900);
  });

  it("leaves full size at the insets' own size", () => {
    const shown: number[] = [];
    place(320, 40, true, (w, s) => {
      shown.push(s);
      return Math.max(w, 640);
    });
    expect(shown.every((s) => s === 1)).toBe(true);
  });
});

// A size an observed element reports is unchanged when it is the one fit last
// left it at: a root or body that is height:100% takes the height fit gave the
// frame, and a view is the width fit measured it at.
describe("unchanged", () => {
  const cases: { fitted: number | undefined; measured: number; name: string; out: boolean }[] = [
    { fitted: undefined, measured: 600, name: "nothing is unchanged before fit has run", out: false },
    { fitted: 600, measured: 600, name: "the size fit left", out: true },
    { fitted: 600, measured: 600.4, name: "a subpixel off the size fit left", out: true },
    { fitted: 600, measured: 640, name: "larger than fit left it", out: false },
    { fitted: 600, measured: 560, name: "smaller than fit left it", out: false },
    { fitted: 600, measured: 601, name: "a whole pixel off", out: false },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(unchanged(c.measured, c.fitted)).toBe(c.out);
    });
  }
});

// A fit can add or take away the reader's 15px scrollbar, which narrows or
// widens the view. Each case is the frame's last two fits, oldest first, any
// hold it is under, and what the view and the window are now.
describe("refitOnWidth", () => {
  const wide = (o: Partial<Fitted> = {}): Fitted => ({ fixed: false, gutter: 0, height: 760, width: 1000, ...o });
  const narrow = (o: Partial<Fitted> = {}): Fitted => ({ fixed: false, gutter: 15, height: 740, width: 985, ...o });
  const held: Hold = { narrow: 985, resizes: 0, wide: 1000 };
  const cases: {
    hold: Hold | undefined;
    name: string;
    out: { fit: boolean; hold?: Hold };
    recent: Fitted[];
    seen: Seen;
  }[] = [
    {
      hold: undefined,
      name: "a frame never fitted fits",
      out: { fit: true },
      recent: [],
      seen: { gutter: 0, resizes: 0, width: 1000 },
    },
    {
      hold: undefined,
      name: "a frame fitted once fits at any new width",
      out: { fit: true },
      recent: [wide()],
      seen: { gutter: 15, resizes: 0, width: 985 },
    },
    {
      hold: undefined,
      name: "a view at a width it has not had in the last two fits fits",
      out: { fit: true },
      recent: [wide(), narrow()],
      seen: { gutter: 0, resizes: 0, width: 1200 },
    },
    {
      hold: undefined,
      name: "a view back at the width before last with the scrollbar unchanged, a panel opened and closed, fits",
      out: { fit: true },
      recent: [wide({ gutter: 15 }), narrow({ width: 700 })],
      seen: { gutter: 15, resizes: 0, width: 1000 },
    },
    {
      hold: undefined,
      name: "a scrollbar loop back to a taller fluid fit fits it again and holds",
      out: { fit: true, hold: held },
      recent: [wide(), narrow()],
      seen: { gutter: 0, resizes: 0, width: 1000 },
    },
    {
      hold: undefined,
      name: "a scrollbar loop away from a taller fluid fit keeps it and holds",
      out: { fit: false, hold: held },
      recent: [narrow(), wide()],
      seen: { gutter: 15, resizes: 0, width: 985 },
    },
    {
      hold: undefined,
      name: "a scrollbar loop back to a narrower shrunk fit fits it again and holds",
      out: { fit: true, hold: held },
      recent: [narrow({ fixed: true }), wide({ fixed: true })],
      seen: { gutter: 15, resizes: 0, width: 985 },
    },
    {
      hold: undefined,
      name: "a scrollbar loop away from a narrower shrunk fit keeps it and holds",
      out: { fit: false, hold: held },
      recent: [wide({ fixed: true }), narrow({ fixed: true })],
      seen: { gutter: 0, resizes: 0, width: 1000 },
    },
    {
      hold: undefined,
      name: "a scrollbar loop between a fluid wide fit and a shrunk narrow one keeps the shrunk one",
      out: { fit: false, hold: held },
      recent: [wide(), narrow({ fixed: true })],
      seen: { gutter: 0, resizes: 0, width: 1000 },
    },
    {
      hold: held,
      name: "a held frame stays at either width of its loop",
      out: { fit: false, hold: held },
      recent: [narrow(), wide()],
      seen: { gutter: 15, resizes: 0, width: 985 },
    },
    {
      hold: held,
      name: "a held frame fits once its view leaves the loop's widths",
      out: { fit: true },
      recent: [narrow(), wide()],
      seen: { gutter: 15, resizes: 0, width: 960 },
    },
    {
      hold: held,
      name: "a held frame fits once the window has resized",
      out: { fit: true },
      recent: [wide(), wide({ height: 800 })],
      seen: { gutter: 15, resizes: 1, width: 985 },
    },
  ];
  for (const c of cases) {
    it(c.name, () => {
      expect(refitOnWidth(c.seen, c.recent, c.hold)).toEqual(c.out);
    });
  }
});
