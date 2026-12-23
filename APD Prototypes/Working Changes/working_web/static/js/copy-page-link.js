/**
 * Copies publication-node links from heading buttons and reports the result
 * through the button tooltip and its screen-reader status region.
 */
(() => {
  "use strict";

  const buttons = document.querySelectorAll("[data-copy-page-link]");

  // Track each button's reset independently so repeated clicks extend the
  // feedback period instead of allowing an older timer to clear it early.
  const resetTimers = new WeakMap();

  // Support browsers or non-secure contexts where the Clipboard API is not
  // available. The temporary textarea remains outside the visible interface.
  const fallbackCopy = (text) => {
    const textarea = document.createElement("textarea");
    textarea.value = text;
    textarea.setAttribute("readonly", "");
    textarea.style.position = "fixed";
    textarea.style.opacity = "0";
    document.body.append(textarea);
    textarea.select();
    const copied = document.execCommand("copy");
    textarea.remove();

    if (!copied) {
      throw new Error("Clipboard copy failed");
    }
  };

  // Prefer the asynchronous Clipboard API when the browser exposes it.
  const copy = async (text) => {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text);
      return;
    }

    fallbackCopy(text);
  };

  buttons.forEach((button) => {
    // Preserve the initial text so temporary success or failure feedback can
    // be restored after each copy attempt.
    const defaultTooltip = button.dataset.tooltip;
    const defaultLabel = button.getAttribute("aria-label");
    const status = button.querySelector("[data-copy-status]");

    button.addEventListener("click", async () => {
      // Part paths are rendered as relative URLs; copy an absolute URL so the
      // result can be pasted outside this site and still work as a deep link.
      const url = new URL(button.dataset.copyUrl, window.location.origin).href;
      const previousTimer = resetTimers.get(button);
      if (previousTimer) {
        window.clearTimeout(previousTimer);
      }

      // Keep visual tooltip feedback and assistive-technology feedback in
      // sync while leaving the link icon unchanged.
      try {
        await copy(url);
        button.dataset.tooltip = "Link copied";
        button.setAttribute("aria-label", "Link copied");
        status.textContent = "Link copied to clipboard";
      } catch {
        button.dataset.tooltip = "Unable to copy link";
        button.setAttribute("aria-label", "Unable to copy link");
        status.textContent = "Unable to copy link to clipboard";
      }

      // Return the control to its normal instruction after brief feedback.
      resetTimers.set(
        button,
        window.setTimeout(() => {
          button.dataset.tooltip = defaultTooltip;
          button.setAttribute("aria-label", defaultLabel);
        }, 2000),
      );
    });
  });
})();
