import { describe, expect, it } from "vite-plus/test";
import { createCountState } from "./counts";

const account = "me@example.com";
const counts = (count: number, revision: number) => ({
  INBOX: { text: count ? String(count) : "", version: [1, 1, revision] },
});
const contribution = (current: number) => ({ INBOX: { current, unread: 1 } });

function pending() {
  const state = createCountState();
  state.merge(account, counts(0, 1));
  for (const [i, thread] of ["A", "B", "C"].entries()) {
    state.seed(account, thread, contribution(0));
    state.wish(account, thread, true);
    state.sent(account, thread, i + 1, true);
  }
  return state;
}

describe("count projections", () => {
  it("shows 3, 4, 4, 4 while pending changes rebase over another writer", () => {
    const state = pending();
    expect(state.values(account).INBOX).toBe("3");
    const contributions: Record<string, ReturnType<typeof contribution>> = {};
    for (const [i, thread] of ["A", "B", "C"].entries()) {
      contributions[thread] = contribution(1);
      state.receive(account, i + 1, {
        counts: counts(i + 2, i + 3),
        intent: { additional: [], contributions, through: i + 1 },
      });
      expect(state.values(account).INBOX).toBe("4");
    }
  });

  it("does not double count or regress when the last response arrives first", () => {
    const state = pending();
    state.receive(account, 3, {
      counts: counts(4, 5),
      intent: {
        additional: [],
        contributions: { A: contribution(1), B: contribution(1), C: contribution(1) },
        through: 3,
      },
    });
    state.receive(account, 1, {
      counts: counts(2, 3),
      intent: { additional: [], contributions: { A: contribution(1) }, through: 1 },
    });
    state.receive(account, 2, {
      counts: counts(3, 4),
      intent: { additional: [], contributions: { A: contribution(1), B: contribution(1) }, through: 2 },
    });
    expect(state.values(account).INBOX).toBe("4");
  });

  it("replays just the missing mutations when the server processes C, A, B", () => {
    const state = pending();
    state.receive(account, 3, {
      counts: counts(2, 3),
      intent: { additional: [3], contributions: { C: contribution(1) }, through: 0 },
    });
    expect(state.values(account).INBOX).toBe("4");
    state.receive(account, 1, {
      counts: counts(3, 4),
      intent: { additional: [3], contributions: { A: contribution(1), C: contribution(1) }, through: 1 },
    });
    expect(state.values(account).INBOX).toBe("4");
    state.receive(account, 2, {
      counts: counts(4, 5),
      intent: {
        additional: [],
        contributions: { A: contribution(1), B: contribution(1), C: contribution(1) },
        through: 3,
      },
    });
    expect(state.values(account).INBOX).toBe("4");
  });

  it("replays a newer wish for the same thread and removes failed changes", () => {
    const state = createCountState();
    state.merge(account, counts(0, 1));
    state.seed(account, "A", contribution(0));
    state.wish(account, "A", true);
    state.sent(account, "A", 1, true);
    state.wish(account, "A", false);
    state.receive(account, 1, {
      counts: counts(2, 3),
      intent: { additional: [], contributions: { A: contribution(1) }, through: 1 },
    });
    expect(state.values(account).INBOX).toBe("1");
    state.sent(account, "A", 2, false);
    state.failed(account, 2);
    state.rollback(account, "A", true);
    expect(state.values(account).INBOX).toBe("2");
  });

  it("ignores unacknowledged snapshots while writes are pending", () => {
    const state = pending();
    state.merge(account, counts(3, 10));
    expect(state.values(account).INBOX).toBe("3");
    state.failed(account, 1);
    expect(state.values(account).INBOX).toBe("2");
  });

  it("does not reseed an older contribution over a newer response", () => {
    const state = createCountState();
    state.merge(account, counts(0, 1));
    state.seed(account, "A", contribution(0));
    state.wish(account, "A", true);
    state.sent(account, "A", 1, true);
    state.receive(account, 1, {
      counts: counts(1, 2),
      intent: { through: 1, additional: [], contributions: { A: contribution(1) } },
    });
    state.seed(account, "A", contribution(0), counts(0, 1));
    state.wish(account, "A", false);
    expect(state.values(account).INBOX).toBe("");
  });
});
