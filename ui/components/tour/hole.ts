// The geometry of the first-run tour's hole: the cut-out in the overlay's dim
// around a step's anchor. Nothing here reads the DOM. tour.ts measures the
// anchor, its computed corner radii and the box its clipping ancestors leave,
// and draws the outline this returns.

// A corner's radii, across and down, in px.
export type Radius = { x: number; y: number };

// Corners runs from the top left clockwise.
export type Corners = [Radius, Radius, Radius, Radius];

// ComputedRadii is the anchor's four computed border radii, from the top left
// clockwise, as getComputedStyle reports them: one length or percentage, or
// two when the corner is elliptical, across and then down.
export type ComputedRadii = readonly [string, string, string, string];

// A box's edges in viewport px.
export type Box = { bottom: number; left: number; right: number; top: number };

// A rectangle in viewport px, as an element's bounding rect measures it.
export type Rect = { height: number; left: number; top: number; width: number };

// An Outline is a hole's box and the corners it is drawn with, fitted to it.
export type Outline = Box & { corners: Corners };

// UNCLIPPED is the visible box of an anchor no ancestor clips, and where the
// walk up an anchor's clipping ancestors starts.
export const UNCLIPPED: Box = { bottom: Infinity, left: -Infinity, right: Infinity, top: -Infinity };

// cornerLength is one of a computed border radius's lengths in px: a
// percentage is of the side it runs along, and anything else unreadable, such
// as a calc() mixing the two, counts as square.
function cornerLength(value: string, side: number): number {
  const n = parseFloat(value) || 0;
  return value.endsWith("%") ? (n * side) / 100 : n;
}

// fit scales every corner down by one factor until adjacent corners fit
// along each side of a width by height box, as the browser does with radii
// too large for their box (css-backgrounds, "Overlapping Curves").
function fit([tl, tr, br, bl]: Corners, width: number, height: number): Corners {
  const room = (side: number, sum: number): number => (sum > side ? side / sum : 1);
  const scale = Math.min(
    room(width, tl.x + tr.x),
    room(height, tr.y + br.y),
    room(width, br.x + bl.x),
    room(height, bl.y + tl.y),
  );
  const scaled = (r: Radius): Radius => ({ x: r.x * scale, y: r.y * scale });
  return [scaled(tl), scaled(tr), scaled(br), scaled(bl)];
}

// drawnRadii is the radii the browser draws a width by height element's
// corners with, fitted to that box, since a computed radius can be larger
// than the box, as a pill's is.
function drawnRadii([tl, tr, br, bl]: ComputedRadii, width: number, height: number): Corners {
  const radius = (value: string): Radius => {
    const [x = "0", y = x] = value.split(" ");
    return { x: cornerLength(x, width), y: cornerLength(y, height) };
  };
  return fit([radius(tl), radius(tr), radius(br), radius(bl)], width, height);
}

// grow adds by to both radii of every corner. An outline grown by that much
// on every side then stays that far from the one inside it all the way round,
// a square corner included.
function grow([tl, tr, br, bl]: Corners, by: number): Corners {
  const grown = (r: Radius): Radius => ({ x: r.x + by, y: r.y + by });
  return [grown(tl), grown(tr), grown(br), grown(bl)];
}

// squareCut squares every corner on an edge of r that box has cut, where the
// anchor runs on out of sight.
function squareCut([tl, tr, br, bl]: Corners, r: Box, box: Box): Corners {
  const top = box.top > r.top;
  const right = box.right < r.right;
  const bottom = box.bottom < r.bottom;
  const left = box.left > r.left;
  const square = { x: 0, y: 0 };
  return [
    top || left ? square : tl,
    top || right ? square : tr,
    bottom || right ? square : br,
    bottom || left ? square : bl,
  ];
}

// holeOutline is the hole over an anchor: the anchor's own outline, corners
// included, grown by pad on every side and cut to visible, the box the
// anchor's clipping ancestors leave. It is squared along every edge visible
// cuts, where the anchor runs on out of sight, and its corners are fitted to
// what is left. An anchor with nothing showing has no hole.
export function holeOutline(anchor: Rect, radii: ComputedRadii, pad: number, visible: Box) {
  const left = anchor.left - pad;
  const top = anchor.top - pad;
  const padded = { bottom: top + (anchor.height + 2 * pad), left, right: left + (anchor.width + 2 * pad), top };
  const box = {
    bottom: Math.min(padded.bottom, visible.bottom),
    left: Math.max(padded.left, visible.left),
    right: Math.min(padded.right, visible.right),
    top: Math.max(padded.top, visible.top),
  };
  const width = box.right - box.left;
  const height = box.bottom - box.top;
  if (!(width > 0 && height > 0)) return null;
  const corners = fit(
    squareCut(grow(drawnRadii(radii, anchor.width, anchor.height), pad), padded, box),
    width,
    height,
  );
  return { ...box, corners };
}

// outlinePath is the SVG path around an outline from its top edge clockwise,
// its arcs running top right, bottom right, bottom left, top left.
export function outlinePath({ bottom, corners: [tl, tr, br, bl], left, right, top }: Outline) {
  const arc = (r: Radius, toX: number, toY: number): string => "A" + r.x + " " + r.y + " 0 0 1 " + toX + " " + toY;
  const width = right - left;
  const height = bottom - top;
  return "M" + (left + tl.x) + " " + top + "H" + (left + width - tr.x) + arc(tr, left + width, top + tr.y)
    + "V" + (top + height - br.y) + arc(br, left + width - br.x, top + height)
    + "H" + (left + bl.x) + arc(bl, left, top + height - bl.y)
    + "V" + (top + tl.y) + arc(tl, left + tl.x, top) + "Z";
}
