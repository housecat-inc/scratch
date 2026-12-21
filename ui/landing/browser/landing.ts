// The landing kit's behaviour (ui/landing), built into ui/dist/landing.js:
// pinned scroll steps, step visuals that play when shown, the cat chasing the
// pointer, and copy buttons. Everything waits for nothing but the DOM, and a
// visitor who asks for reduced motion gets static frames.

const reduced = matchMedia("(prefers-reduced-motion: reduce)");
const wide = matchMedia("(min-width: 64rem)");

// Steps (landing.Steps): from lg, with motion, the section pins and its scroll
// runs through the steps. --fill on each title runs 0 to 1 through its step;
// the current step's entry and visual are is-active, those before it is-done.
const steps = (root: HTMLElement) => {
  const entries = [...root.querySelectorAll<HTMLElement>("[data-slot=landing-steps-entry]")];
  const visuals = [...root.querySelectorAll<HTMLElement>("[data-slot=landing-steps-visual]")];
  const run = root.querySelector<HTMLElement>("[data-slot=landing-steps-run]");
  if (!run || entries.length === 0) return;
  const pinning = () => wide.matches && !reduced.matches;
  let frame = 0;

  const paint = () => {
    frame = 0;
    root.classList.toggle("is-pinning", pinning());
    if (!pinning()) {
      for (const el of [...entries, ...visuals]) el.classList.remove("is-active", "is-done");
      for (const e of entries) e.querySelector<HTMLElement>("[data-slot=landing-steps-fill]")?.style.removeProperty("--fill");
      return;
    }
    const nav = parseFloat(getComputedStyle(root).getPropertyValue("--landing-nav-h")) * 16 || 64;
    const top = root.getBoundingClientRect().top - nav;
    const progress = Math.min(Math.max(-top / run.offsetHeight, 0), 0.9999) * entries.length;
    const current = Math.floor(progress);
    entries.forEach((e, i) => {
      e.classList.toggle("is-active", i === current);
      e.classList.toggle("is-done", i < current);
      const fill = Math.min(Math.max(progress - i, 0), 1);
      e.querySelector<HTMLElement>("[data-slot=landing-steps-fill]")?.style.setProperty("--fill", fill.toFixed(3));
    });
    visuals.forEach((v, i) => v.classList.toggle("is-active", i === current));
  };
  const schedule = () => {
    if (!frame) frame = requestAnimationFrame(paint);
  };

  // A title scrolls to its step: when pinned, to the scroll that opens it.
  entries.forEach((e, i) => {
    e.querySelector("[data-slot=landing-steps-link]")?.addEventListener("click", () => {
      if (!pinning()) {
        document.getElementById(e.dataset.target ?? "")?.scrollIntoView({ behavior: "smooth", block: "center" });
        return;
      }
      const at = window.scrollY + root.getBoundingClientRect().top - (parseFloat(getComputedStyle(root).getPropertyValue("--landing-nav-h")) * 16 || 64);
      window.scrollTo({ behavior: "smooth", top: at + (run.offsetHeight * (i + 0.15)) / entries.length });
    });
  });

  addEventListener("scroll", schedule, { passive: true });
  addEventListener("resize", schedule);
  wide.addEventListener("change", schedule);
  reduced.addEventListener("change", schedule);
  paint();
};

// length is how long an element's choreography runs, in milliseconds: the
// latest end of any transition in it.
const ms = (t: string) => t.split(",").map((v) => parseFloat(v) * (v.trim().endsWith("ms") ? 1 : 1000));
const length = (root: HTMLElement) =>
  Math.max(
    0,
    ...[...root.querySelectorAll<HTMLElement>("*")].map((el) => {
      const s = getComputedStyle(el);
      const delays = ms(s.transitionDelay);
      return Math.max(...ms(s.transitionDuration).map((d, i) => d + (delays[i] ?? delays[0])));
    }),
  );

// A visual (landing.Visual) plays while it is on screen and its step is shown:
// data-play goes "start" (its start frame, with no transitions), then "run"
// (its parts transition to the end frame, each after its --d), then data-done
// once the last transition has ended, which shows the replay button. Inside
// pinned steps, leaving its step resets it, so coming back plays it again.
const visual = (root: HTMLElement) => {
  if (reduced.matches) return;
  const holder = root.closest<HTMLElement>("[data-slot=landing-steps-visual]");
  const section = root.closest<HTMLElement>("[data-slot=landing-steps]");
  const shown = () => !holder || !section?.classList.contains("is-pinning") || holder.classList.contains("is-active");
  let onScreen = false;
  let playing = false;
  let played = false;
  let timer = 0;

  const reset = () => {
    clearTimeout(timer);
    delete root.dataset.done;
    root.dataset.play = "start";
    playing = false;
  };
  const play = () => {
    reset();
    void root.offsetWidth;
    requestAnimationFrame(() => {
      root.dataset.play = "run";
      playing = true;
      played = true;
      timer = window.setTimeout(() => {
        root.dataset.done = "";
      }, length(root));
    });
  };
  const update = () => {
    const visible = onScreen && shown();
    if (visible && !playing) play();
    else if (!shown() && played && playing) reset();
  };

  reset();
  root.querySelector("[data-slot=landing-visual-replay]")?.addEventListener("click", play);
  new IntersectionObserver((entries) => {
    onScreen = entries.some((e) => e.isIntersecting);
    update();
  }, { threshold: 0.35 }).observe(root);
  for (const el of [holder, section]) {
    if (el) new MutationObserver(update).observe(el, { attributeFilter: ["class"], attributes: true });
  }
};

// The cat (landing.CatCursor): the cursor layer eases toward the pointer within
// a radius of where it was drawn, and the pupils follow the drawn cursor a
// little. Nothing moves on touch screens or for reduced motion.
const cats = (els: HTMLElement[]) => {
  const fine = matchMedia("(hover: hover) and (pointer: fine)");
  const centre = { x: 0.904354, y: 0.708617 };
  const arts = els.map((el) => ({
    at: { x: 0, y: 0 },
    cursor: el.querySelector<HTMLElement>("[data-slot=landing-cat-cursor]"),
    el,
    eye: { x: 0, y: 0 },
    pupils: [...el.querySelectorAll<HTMLElement>("[data-slot=landing-cat-pupil]")],
    to: { x: 0, y: 0 },
  }));
  type Point = { x: number; y: number };
  const clamp = (v: Point, r: number): Point => {
    const d = Math.hypot(v.x, v.y);
    return d > r ? { x: (v.x / d) * r, y: (v.y / d) * r } : v;
  };
  const ease = (at: Point, to: Point, dt: number, tau: number) => {
    const k = 1 - Math.exp(-dt / tau);
    at.x += (to.x - at.x) * k;
    at.y += (to.y - at.y) * k;
    if (Math.abs(to.x - at.x) < 0.05 && Math.abs(to.y - at.y) < 0.05) {
      at.x = to.x;
      at.y = to.y;
      return false;
    }
    return true;
  };
  let pointer: Point | null = null;
  let frame = 0;
  let last = 0;
  const tick = (now: number) => {
    frame = 0;
    const dt = Math.min(0.1, (now - last) / 1000) || 0;
    last = now;
    let moving = false;
    for (const a of arts) {
      const r = a.el.getBoundingClientRect();
      a.to = pointer && r.width > 0 ? clamp({ x: pointer.x - (r.left + r.width * centre.x), y: pointer.y - (r.top + r.height * centre.y) }, 0.07 * r.width) : { x: 0, y: 0 };
      moving = ease(a.at, a.to, dt, 0.32) || moving;
      const eyeTo = clamp({ x: a.at.x * 0.14, y: a.at.y * 0.14 }, 0.011 * r.width);
      eyeTo.y *= 0.5;
      moving = ease(a.eye, eyeTo, dt, 0.45) || moving;
      if (a.cursor) a.cursor.style.transform = `translate3d(${a.at.x}px, ${a.at.y}px, 0)`;
      for (const p of a.pupils) p.style.transform = `translate3d(${a.eye.x}px, ${a.eye.y}px, 0)`;
    }
    if (moving) frame = requestAnimationFrame(tick);
  };
  const run = () => {
    if (frame) return;
    last = performance.now();
    frame = requestAnimationFrame(tick);
  };
  document.addEventListener(
    "pointermove",
    (e) => {
      if (!fine.matches || reduced.matches) return;
      pointer = { x: e.clientX, y: e.clientY };
      run();
    },
    { passive: true },
  );
  document.addEventListener("pointerout", (e) => {
    if (e.relatedTarget) return;
    pointer = null;
    run();
  });
};

// A command (landing.Command) copies its text, and says so for a moment.
const command = (root: HTMLElement) => {
  const button = root.querySelector<HTMLButtonElement>("[data-slot=landing-command-copy]");
  const text = root.querySelector("[data-slot=landing-command-text]")?.textContent ?? "";
  button?.addEventListener("click", () => {
    void navigator.clipboard?.writeText(text).then(() => {
      button.textContent = "Copied";
      setTimeout(() => {
        button.textContent = "Copy";
      }, 1600);
    });
  });
};

const all = (slot: string) => [...document.querySelectorAll<HTMLElement>(`[data-slot=${slot}]`)];
all("landing-steps").forEach(steps);
all("landing-visual").forEach(visual);
cats(all("landing-cat"));
all("landing-command").forEach(command);
