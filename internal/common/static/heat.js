// The heatmap of the player who is up on the game page's board (toggleHeat, [data-heat],
// hidden at first): the key C (carte) shows or hides it, and so does a click or touch on a
// board that takes no darts ([data-heat-click]; where a click enters a dart, only the key).
// Not space: after a click on a button (full screen, sound) space presses that button again. The choice
// stays while the page is open, also across the board's live updates.
(() => {
  "use strict";

  let shown = false;

  function apply() {
    for (const heat of document.querySelectorAll("[data-heat]")) {
      heat.classList.toggle("hidden", !shown);
    }
  }

  function toggle() {
    if (!document.querySelector("[data-heat]")) return;
    shown = !shown;
    apply();
  }

  document.addEventListener("keydown", (e) => {
    if (e.key.toLowerCase() !== "c" || e.repeat || e.ctrlKey || e.altKey || e.metaKey) return;
    // Typing a C in a field stays typing.
    if (e.target.closest("input, textarea, select, [contenteditable]")) return;
    if (!document.getElementById("board")) return;
    e.preventDefault();
    toggle();
  });

  document.addEventListener("click", (e) => {
    if (e.target.closest("[data-heat-click]")) toggle();
  });

  // htmx:load fires for the page and for everything htmx swaps in (the board on every dart).
  document.addEventListener("htmx:load", apply);
})();
