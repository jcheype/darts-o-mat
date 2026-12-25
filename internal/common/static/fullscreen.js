// Full screen for the game page, e.g. on a TV next to the board: the button in the header
// (#fullscreen-toggle) shows on the game page, in browsers that allow full screen, and puts
// the whole page in full screen or back. In full screen the page has no scroll bar
// (tailwind.css, html:fullscreen); it still scrolls to the history below.
//
// In full screen the board is as large as its column allows, but always whole on the screen:
// --board-fit is the window's height below the board's top, less a margin (the board's
// max-width, see dartboardView). It is worked out again whenever something above the board
// changes (a banner swapped in, the window resized).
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

  const boardMargin = 16; // px left free below the board

  function fitBoard() {
    const root = document.documentElement;
    const board = document.querySelector("[data-board-fit]");
    if (!document.fullscreenElement || !board) {
      root.style.removeProperty("--board-fit");
      return;
    }
    const top = board.getBoundingClientRect().top + window.scrollY;
    const fit = Math.max(200, window.innerHeight - top - boardMargin);
    root.style.setProperty("--board-fit", `${Math.floor(fit)}px`);
  }

  function update() {
    updateToggle();
    fitBoard();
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
  document.addEventListener("fullscreenchange", () => {
    if (document.fullscreenElement) window.scrollTo(0, 0);
    update();
  });
  // htmx:load fires for the page and for everything htmx swaps in.
  document.addEventListener("htmx:load", update);
  window.addEventListener("resize", fitBoard);
})();
