/** Disables duplicate submissions and shows progress while the agent answers. */
(() => {
  "use strict";

  const form = document.querySelector("[data-agent-form]");
  if (!form) {
    return;
  }

  const submit = form.querySelector("[data-agent-submit]");
  const status = form.querySelector("[data-agent-status]");
  const defaultLabel = submit ? submit.textContent : "";

  form.addEventListener("submit", () => {
    if (submit) {
      submit.disabled = true;
      submit.textContent = "Asking…";
    }
    if (status) {
      status.hidden = false;
    }
  });

  window.addEventListener("pageshow", () => {
    if (submit) {
      submit.disabled = false;
      submit.textContent = defaultLabel;
    }
    if (status) {
      status.hidden = true;
    }
  });
})();
