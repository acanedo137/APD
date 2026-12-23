/** Opens the browser print dialog for record-detail pages. */
(() => {
  "use strict";

  const button = document.querySelector("[data-print-record]");
  if (button) {
    button.addEventListener("click", () => window.print());
  }
})();