import { computePosition, type Platform } from "@floating-ui/dom";
import { constVoid } from "effect/Function";
import { describe, expect, it } from "vite-plus/test";
import { config, type Side } from "./floating";

// These run the placement config() asks for through Floating UI in Node, on a
// platform that reports fixed boxes in a 1000 by 1000 viewport, so each case
// reads as numbers. The browser tests in app/srv/floating_browser_test.go
// check the same behaviour against real layout.

type Box = { height: number; left: number; top: number; width: number };
type Size = { height: number; width: number };

// The arrow is a 10px square. Floating UI finds no offset parent for it here,
// so it measures the arrow's track along the popup's own size.
const ARROW = {};
const ARROW_SIZE = { height: 10, width: 10 };

function positioner(attrs: Record<string, string>, arrow: boolean) {
  return {
    getAttribute: (key: string) => attrs[key] ?? null,
    querySelector: () => (arrow ? ARROW : null),
    style: { setProperty: constVoid },
  };
}

async function placed(anchor: Box, box: ReturnType<typeof positioner>, size: Size) {
  const platform: Platform = {
    convertOffsetParentRelativeRectToViewportRelativeRect: ({ rect }) => rect,
    getClientRects: () => [],
    getClippingRect: () => ({ height: 1000, width: 1000, x: 0, y: 0 }),
    getDimensions: (el) => ((el as unknown) === ARROW ? ARROW_SIZE : size),
    getDocumentElement: (el) => el as HTMLElement,
    getElementRects: () => ({
      floating: { ...size, x: 0, y: 0 },
      reference: { height: anchor.height, width: anchor.width, x: anchor.left, y: anchor.top },
    }),
    getOffsetParent: (el) => el,
    getScale: () => ({ x: 1, y: 1 }),
    isElement: () => false,
    isRTL: () => false,
  };
  const el = box as unknown as HTMLElement;
  const rect = {
    ...anchor,
    bottom: anchor.top + anchor.height,
    right: anchor.left + anchor.width,
    x: anchor.left,
    y: anchor.top,
  };
  const at = await computePosition({ getBoundingClientRect: () => rect }, el, { ...config(el), platform });
  const [side] = at.placement.split("-") as [Side];
  return { arrow: at.middlewareData.arrow, side, x: at.x, y: at.y };
}

async function positionArrow(side: Side, align: string, size = 200, padding?: string, origin = 400) {
  const attrs: Record<string, string> = { "data-align": align, "data-side": side };
  if (padding !== undefined) attrs["data-arrow-padding"] = padding;
  const at = await placed({ height: 24, left: origin, top: origin, width: 24 }, positioner(attrs, true), {
    height: size,
    width: size,
  });
  const vertical = side === "top" || side === "bottom";
  const offset = (vertical ? at.arrow?.x : at.arrow?.y) ?? NaN;
  const boxStart = vertical ? at.x : at.y;
  expect(boxStart).toBeGreaterThanOrEqual(5);
  expect(boxStart + size).toBeLessThanOrEqual(995);
  if (origin === 400) expect(boxStart + offset + 5).toBe(origin + 12);
  return offset;
}

describe("popover arrow clearance", () => {
  for (const side of ["top", "bottom", "left", "right"] as const) {
    it(`${side} keeps both corners clear even when a smaller inset is requested`, async () => {
      expect(await positionArrow(side, "start")).toBe(18);
      expect(await positionArrow(side, "center")).toBe(95);
      expect(await positionArrow(side, "end")).toBe(172);
      expect(await positionArrow(side, "start", 200, "5")).toBe(18);
      expect(await positionArrow(side, "end", 200, "-5")).toBe(172);
    });
    it(`${side} preserves viewport bounds when an edge prevents exact aiming`, async () => {
      expect(await positionArrow(side, "start", 200, undefined, 0)).toBe(18);
      expect(await positionArrow(side, "end", 200, undefined, 976)).toBe(172);
    });
    // Floating UI holds an arrow at least a pixel short of the half-way mark
    // from the edge it is pulled toward, so on a popup too small for the
    // insets an aligned popup's arrow sits a pixel off its centre, 10.
    it(`${side} honors larger insets and centers arrows in small popups`, async () => {
      expect(await positionArrow(side, "start", 200, "30")).toBe(30);
      expect(await positionArrow(side, "end", 200, "30")).toBe(160);
      expect(await positionArrow(side, "center", 30)).toBe(10);
      expect(await positionArrow(side, "start", 30)).toBe(9);
      expect(await positionArrow(side, "end", 30)).toBe(11);
    });
  }
});

describe("placement when both preferred sides are blocked", () => {
  const tooltip = { height: 40, width: 200 };
  const row = (left: number, top: number, width: number) => ({ height: 34, left, top, width });

  it("places a full-width navigation row's tooltip above, then restores the preference when space returns", async () => {
    const attrs: Record<string, string> = { "data-side": "right" };
    const box = positioner(attrs, false);
    const above = await placed(row(5, 300, 990), box, tooltip);
    expect(above.side).toBe("top");
    expect(above.y + tooltip.height).toBeLessThan(300);
    expect(above.x).toBeGreaterThanOrEqual(5);
    expect(above.x + tooltip.width).toBeLessThanOrEqual(995);

    attrs["data-side"] = above.side;
    expect((await placed(row(5, 300, 240), box, tooltip)).side).toBe("right");
  });

  it("uses below when a full-width row has no room above", async () => {
    const below = await placed(row(5, 5, 990), positioner({ "data-side": "right" }, false), tooltip);
    expect(below.side).toBe("bottom");
    expect(below.y).toBeGreaterThan(39);
  });

  it("keeps the opposite side ahead of perpendicular fallbacks", async () => {
    expect((await placed(row(900, 300, 95), positioner({ "data-side": "right" }, false), tooltip)).side).toBe("left");
  });

  it("tries right before left when neither vertical side has room", async () => {
    const column = { height: 990, left: 400, top: 5, width: 40 };
    expect((await placed(column, positioner({ "data-side": "bottom" }, false), tooltip)).side).toBe("right");
  });

  it("stays on its own side, inside the viewport, when no side has room", async () => {
    const cover = { height: 990, left: 5, top: 5, width: 990 };
    const stays = await placed(cover, positioner({ "data-side": "right" }, false), tooltip);
    expect(stays.side).toBe("right");
    expect(stays.x).toBe(1000 - 5 - tooltip.width);
  });
});
