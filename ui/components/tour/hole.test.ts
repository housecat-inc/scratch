import { describe, expect, it } from "vite-plus/test";
import { type Box, type ComputedRadii, holeOutline, outlinePath, UNCLIPPED } from "./hole";

// These run the hole's geometry in Node on plain numbers. The anchor is 128 by
// 32 with its top left at (100, 200), so its edges are top 200, right 228,
// bottom 232 and left 100. Radii are computed border radii as the browser
// reports them, from the top left clockwise, and the corners that come back
// are [x, y] pairs in the same order. One browser test, TestTourHoleMatchesAnchor,
// checks that the tour measures a real anchor and draws what this returns.

const ANCHOR = { height: 32, left: 100, top: 200, width: 128 };
const SQUARE: ComputedRadii = ["0px", "0px", "0px", "0px"];
const PAD = 4;

type Pair = [number, number];
type Shape = { bottom: number; corners: Pair[]; left: number; right: number; top: number };

// all is one computed radius on every corner.
function all(radius: string): ComputedRadii {
  return [radius, radius, radius, radius];
}

// clipped is the visible box an ancestor leaves when it cuts at edges, and
// nowhere else.
function clipped(edges: Partial<Box>): Box {
  return { ...UNCLIPPED, ...edges };
}

// hole is the outline for the anchor, its corners as pairs, or null where
// there is no hole.
function hole(radii: ComputedRadii, pad: number, visible: Box, anchor = ANCHOR): Shape | null {
  const outline = holeOutline(anchor, radii, pad, visible);
  if (!outline) return null;
  return { ...outline, corners: outline.corners.map((r): Pair => [r.x, r.y]) };
}

describe("an anchor no ancestor cuts", () => {
  it.each<{ corners: Pair[]; name: string; radii: ComputedRadii }>([
    {
      corners: [[2, 2], [6, 6], [10, 10], [0, 0]],
      name: "each corner of a rounded anchor keeps its own radius",
      radii: ["2px", "6px", "10px", "0px"],
    },
    {
      corners: [[16, 16], [16, 16], [16, 16], [16, 16]],
      name: "a pill's full radius is half its height, as the browser draws it",
      radii: all("9999px"),
    },
    {
      corners: [[16, 16], [16, 16], [16, 16], [16, 16]],
      name: "an infinite radius, as rounded-full and squircle-full compute to, is half the pill's height too",
      radii: all("3.35544e+07px"),
    },
    {
      corners: [[64, 16], [64, 16], [64, 16], [64, 16]],
      name: "a percentage is of the anchor's width across and its height down",
      radii: all("50%"),
    },
    {
      corners: [[0, 0], [0, 0], [0, 0], [0, 0]],
      name: "a square anchor has a square hole",
      radii: SQUARE,
    },
    {
      corners: [[20, 10], [0, 0], [12, 4], [0, 0]],
      name: "an elliptical corner keeps its radius across and its radius down",
      radii: ["20px 10px", "0px", "12px 4px", "0px"],
    },
    {
      corners: [[0, 0], [8, 8], [0, 0], [0, 0]],
      name: "a radius that is no plain length or percentage counts as square",
      radii: ["calc(10% + 4px)", "8px", "", "0px"],
    },
  ])("$name", ({ corners, radii }) => {
    expect(hole(radii, 0, UNCLIPPED)).toEqual({ bottom: 232, corners, left: 100, right: 228, top: 200 });
  });
});

describe("corner radii larger than the box", () => {
  it.each<{ corners: Pair[]; name: string; radii: ComputedRadii }>([
    {
      corners: [[32, 32], [32, 32], [0, 0], [0, 0]],
      name: "two corners too tall for the side between them and the square ones shrink until they fit it",
      radii: ["64px", "64px", "0px", "0px"],
    },
    {
      corners: [[24, 24], [8, 8], [8, 8], [8, 8]],
      name: "one oversized corner scales every corner down by the same factor",
      radii: ["48px", "16px", "16px", "16px"],
    },
    {
      corners: [[64, 16], [64, 16], [64, 16], [64, 16]],
      name: "radii that exactly fill each side are left alone",
      radii: all("64px 16px"),
    },
  ])("$name", ({ corners, radii }) => {
    expect(hole(radii, 0, UNCLIPPED)?.corners).toEqual(corners);
  });
});

describe("a padded step", () => {
  it.each<{ corners: Pair[]; name: string; radii: ComputedRadii }>([
    {
      corners: [[4, 4], [4, 4], [4, 4], [4, 4]],
      name: "a padded hole around a square anchor is rounded by the pad",
      radii: SQUARE,
    },
    {
      corners: [[6, 6], [10, 10], [14, 14], [4, 4]],
      name: "a padded hole around a rounded anchor grows each corner by the pad",
      radii: ["2px", "6px", "10px", "0px"],
    },
    {
      corners: [[20, 20], [20, 20], [20, 20], [20, 20]],
      name: "a padded hole around a pill is a pill, its radius fitted to the anchor before the pad goes on",
      radii: all("9999px"),
    },
  ])("$name", ({ corners, radii }) => {
    expect(hole(radii, PAD, UNCLIPPED)).toEqual({ bottom: 236, corners, left: 96, right: 232, top: 196 });
  });

  it("grows by whatever pad the step has, none included", () => {
    expect(hole(all("6px"), 0, UNCLIPPED)).toEqual({
      bottom: 232,
      corners: [[6, 6], [6, 6], [6, 6], [6, 6]],
      left: 100,
      right: 228,
      top: 200,
    });
    expect(hole(all("6px"), 10, UNCLIPPED)).toEqual({
      bottom: 242,
      corners: [[16, 16], [16, 16], [16, 16], [16, 16]],
      left: 90,
      right: 238,
      top: 190,
    });
  });
});

describe("an anchor an ancestor cuts", () => {
  // The anchor's corners are 6px and the step is padded, so an uncut corner
  // is 10px and the padded hole runs from (96, 196) to (232, 236).
  const round: Pair = [10, 10];
  const square: Pair = [0, 0];

  it.each<{ name: string; out: Shape; visible: Box }>([
    {
      name: "a padded hole stops at the edge of a wrapper that clips it flush along the top, squared along that edge",
      out: { bottom: 236, corners: [square, square, round, round], left: 96, right: 232, top: 200 },
      visible: clipped({ top: 200 }),
    },
    {
      name: "one cut along the right is squared along the right",
      out: { bottom: 236, corners: [round, square, square, round], left: 96, right: 228, top: 196 },
      visible: clipped({ right: 228 }),
    },
    {
      name: "one cut along the bottom is squared along the bottom",
      out: { bottom: 232, corners: [round, round, square, square], left: 96, right: 232, top: 196 },
      visible: clipped({ bottom: 232 }),
    },
    {
      name: "one cut along the left is squared along the left",
      out: { bottom: 236, corners: [square, round, round, square], left: 100, right: 232, top: 196 },
      visible: clipped({ left: 100 }),
    },
    {
      name: "one scrolled part way under the top of its scrolling ancestor shows only what is below that edge",
      out: { bottom: 236, corners: [square, square, round, round], left: 96, right: 232, top: 220 },
      visible: clipped({ bottom: 900, left: 0, right: 900, top: 220 }),
    },
    {
      name: "one scrolled part way past the bottom of its scrolling ancestor shows only what is above that edge",
      out: { bottom: 210, corners: [round, round, square, square], left: 96, right: 232, top: 196 },
      visible: clipped({ bottom: 210, left: 0, right: 900, top: 0 }),
    },
    {
      name: "one scrolled part way past the right of its scrolling ancestor shows only what is left of that edge",
      out: { bottom: 236, corners: [round, square, square, round], left: 96, right: 150, top: 196 },
      visible: clipped({ bottom: 900, left: 0, right: 150, top: 0 }),
    },
    {
      name: "one scrolled part way past the left of its scrolling ancestor shows only what is right of that edge",
      out: { bottom: 236, corners: [square, round, round, square], left: 150, right: 232, top: 196 },
      visible: clipped({ bottom: 900, left: 150, right: 900, top: 0 }),
    },
    {
      name: "one cut on two edges keeps only the corner opposite both",
      out: { bottom: 236, corners: [square, square, round, square], left: 150, right: 232, top: 220 },
      visible: clipped({ left: 150, top: 220 }),
    },
    {
      name: "one cut on every edge is a square hole the size of what shows",
      out: { bottom: 220, corners: [square, square, square, square], left: 120, right: 200, top: 210 },
      visible: clipped({ bottom: 220, left: 120, right: 200, top: 210 }),
    },
    {
      name: "a visible box that only touches the padded hole's edges cuts nothing",
      out: { bottom: 236, corners: [round, round, round, round], left: 96, right: 232, top: 196 },
      visible: { bottom: 236, left: 96, right: 232, top: 196 },
    },
  ])("$name", ({ out, visible }) => {
    expect(hole(all("6px"), PAD, visible)).toEqual(out);
  });

  it("fits the corners that are left to the part that shows", () => {
    // The pill's bottom 8px show, which is too short for its 16px bottom corners.
    expect(hole(all("9999px"), 0, clipped({ top: 224 }))).toEqual({
      bottom: 232,
      corners: [[0, 0], [0, 0], [8, 8], [8, 8]],
      left: 100,
      right: 228,
      top: 224,
    });
  });

  it.each<{ name: string; visible: Box }>([
    { name: "scrolled out above its ancestor", visible: clipped({ bottom: 190, top: 100 }) },
    { name: "scrolled out below its ancestor", visible: clipped({ bottom: 400, top: 240 }) },
    { name: "scrolled out to the left of its ancestor", visible: clipped({ left: 0, right: 90 }) },
    { name: "scrolled out to the right of its ancestor", visible: clipped({ left: 240, right: 400 }) },
    { name: "whose ancestor leaves an edge and no area", visible: clipped({ bottom: 196 }) },
  ])("an anchor $name has no hole", ({ visible }) => {
    expect(hole(all("6px"), PAD, visible)).toBeNull();
  });

  it("an anchor with no size has no hole unless the step pads it", () => {
    const empty = { height: 0, left: 100, top: 200, width: 128 };
    expect(hole(SQUARE, 0, UNCLIPPED, empty)).toBeNull();
    expect(hole(SQUARE, PAD, UNCLIPPED, empty)).toEqual({
      bottom: 204,
      corners: [[4, 4], [4, 4], [4, 4], [4, 4]],
      left: 96,
      right: 232,
      top: 196,
    });
  });
});

describe("the path the overlay draws", () => {
  it.each<{ name: string; pad: number; path: string; radii: ComputedRadii; visible: Box }>([
    {
      name: "runs from the top edge clockwise, its arcs top right, bottom right, bottom left, top left",
      pad: 0,
      path: "M102 200H222A6 6 0 0 1 228 206V222A10 10 0 0 1 218 232H100A0 0 0 0 1 100 232V202A2 2 0 0 1 102 200Z",
      radii: ["2px", "6px", "10px", "0px"],
      visible: UNCLIPPED,
    },
    {
      name: "draws an elliptical corner with its radius across and then its radius down",
      pad: 0,
      path: "M164 200H164A64 16 0 0 1 228 216V216A64 16 0 0 1 164 232H164A64 16 0 0 1 100 216V216A64 16 0 0 1 164 200Z",
      radii: all("50%"),
      visible: UNCLIPPED,
    },
    {
      name: "draws a padded, cut hole around the part that shows",
      pad: PAD,
      path: "M96 200H232A0 0 0 0 1 232 200V226A10 10 0 0 1 222 236H106A10 10 0 0 1 96 226V200A0 0 0 0 1 96 200Z",
      radii: all("6px"),
      visible: clipped({ top: 200 }),
    },
  ])("$name", ({ pad, path, radii, visible }) => {
    const outline = holeOutline(ANCHOR, radii, pad, visible);
    expect(outline && outlinePath(outline)).toBe(path);
  });
});
