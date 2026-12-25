// Full screen for the game page, e.g. on a TV next to the board: the button in the header
// (#fullscreen-toggle) shows on the game page, in browsers that allow full screen, and puts
// the whole page in full screen or back. In full screen the page has no scroll bar
// (tailwind.css, html:fullscreen); it still scrolls to the history below.
(() => {
  "use strict";

  function updateToggle() {
    const toggle = document.getElementById("fullscreen-toggle");
    if (!toggle) return;
    toggle.hidden = !document.fullscreenEnabled || !document.getElementById("board");
    // The texts in the page's language come from the layout (data-on, data-off).
    const on = document.fullscreenElement !== null;
    toggle.textContent = on ? toggle.dataset.off : toggle.dataset.on;
    toggle.setAttribute("aria-pressed", on ? "true" : "false");
  }

  document.addEventListener("click", (e) => {
    if (!e.target.closest("#fullscreen-toggle")) return;
    if (document.fullscreenElement) {
      document.exitFullscreen();
    } else {
      document.documentElement.requestFullscreen().catch(() => {});
    }
  });

  // Also when full screen ends with Esc or the TV's back button.
  document.addEventListener("fullscreenchange", updateToggle);
  // htmx:load fires for the page and for everything htmx swaps in.
  document.addEventListener("htmx:load", updateToggle);
})();
