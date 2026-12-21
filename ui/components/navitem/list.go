package navitem

// ListClass spaces a sidebar's outer list, the nav itself: its rows start
// a little below what is above them, and its trailing 12px is the room
// below the sidebar's last row. Preflight zeroes a list's other margins and
// padding.
const ListClass = "mt-1 list-none pb-3"

// SectionListClass is a section's rows inside the nav: spaced from their
// header as ListClass spaces the nav, with nothing after the last row, so
// the next section's header sits as far below them as the first header
// sits below the rows above it, and only the nav's own end pads the bottom.
const SectionListClass = "mt-1 list-none"
