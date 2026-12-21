// The anchored popup's decisions, apart from the DOM: popup.ts reads the page,
// asks here, and acts on the answer.

// Where focus is, or is going, as an anchored popup sees it: on nothing (the
// body, or out of the document), inside its positioner, on one of its
// triggers, or anywhere else on the page.
export type FocusPlace = "elsewhere" | "inside" | "nowhere" | "trigger";

// dismissesOnFocusOut answers whether focus leaving the positioner for next
// closes the popup. Focus going nowhere is a press on something that takes no
// focus, which the browser's light dismiss answers. A trigger is left out
// because pressing it moves focus there first, and its own click then closes
// the popup. dismissible is the family's say: a modal popover's is false.
// lost is the say of a family whose popup also closes when focus goes nowhere
// -- to another window, or a frame -- as a select's list does.
export function dismissesOnFocusOut(next: FocusPlace, dismissible: boolean, lost = false): boolean {
  return dismissible && (next === "elsewhere" || (lost && next === "nowhere"));
}

// returnsFocus answers whether a closing popup whose family gives focus back
// does so. Focus still inside it, or left on nothing, goes back. Focus
// anywhere else stays: a press outside that landed on something focusable, or
// an item whose click moved focus on.
export function returnsFocus(active: FocusPlace): boolean {
  return active === "inside" || active === "nowhere";
}

// anchorFor is what a popup is placed against and gives focus back to: the
// opener it was opened from, else the anchor its family names, else its
// trigger.
export function anchorFor<T>(opener: T | null, named: T | null, trigger: T | null): T | null {
  return opener ?? named ?? trigger;
}
