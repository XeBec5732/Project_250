// Light / dark theme. Loaded in <head> on every page so the page never flashes white.
// The choice is saved in the browser; the first time it follows the computer's setting.
(function () {
  const KEY = "sjhs-theme";
  const root = document.documentElement;
  let saved = null;
  try { saved = localStorage.getItem(KEY); } catch { /* private mode */ }
  const prefersDark = window.matchMedia && matchMedia("(prefers-color-scheme: dark)").matches;
  root.dataset.theme = saved || (prefersDark ? "dark" : "light");

  const MOON = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/></svg>`;
  const SUN = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>`;

  function paint(btn) {
    const dark = root.dataset.theme === "dark";
    btn.innerHTML = (dark ? SUN : MOON) + `<span>${dark ? "Light" : "Dark"}</span>`;
    btn.setAttribute("aria-label", dark ? "Switch to light theme" : "Switch to dark theme");
    btn.setAttribute("aria-pressed", String(dark));
  }

  function toggle() {
    root.dataset.theme = root.dataset.theme === "dark" ? "light" : "dark";
    try { localStorage.setItem(KEY, root.dataset.theme); } catch { /* ignore */ }
    document.querySelectorAll(".theme-toggle").forEach(paint);
  }

  // A page can place the button itself with <button class="theme-toggle"></button>,
  // otherwise a small round button is added in the bottom left corner.
  document.addEventListener("DOMContentLoaded", () => {
    let buttons = document.querySelectorAll(".theme-toggle");
    if (!buttons.length) {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "theme-toggle floating";
      document.body.appendChild(b);
      buttons = [b];
    }
    buttons.forEach((b) => { paint(b); b.addEventListener("click", toggle); });
  });
})();
