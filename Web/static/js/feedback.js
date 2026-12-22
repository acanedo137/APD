/**
 * Wires the right-edge Feedback sidebar drawer and accessible toast notifications.
 */
(() => {
  "use strict";

  const dock = document.getElementById("fb-dock");
  const toggleBtn = document.getElementById("fb-toggle-btn");
  const closeBtn = document.getElementById("fb-close-btn");
  const form = document.getElementById("fb-form");
  const messageInput = document.getElementById("fb-message");
  const submitBtn = document.getElementById("fb-submit-btn");
  const includeMeta = document.getElementById("fb-include-meta");
  const categoryBtns = Array.from(document.querySelectorAll("[data-fb-category]"));
  const toast = document.getElementById("toast");

  if (!dock || !toggleBtn || !form || !messageInput || !submitBtn) {
    return;
  }

  let selectedCategory = null;
  let toastTimer = null;

  const notify = (msg) => {
    if (!toast) {
      return;
    }
    toast.textContent = msg;
    toast.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toast.classList.remove("show"), 2600);
  };

  const syncSubmitState = () => {
    submitBtn.disabled = messageInput.value.trim().length === 0;
  };

  const setOpen = (open) => {
    const isOpen = Boolean(open);
    dock.classList.toggle("open", isOpen);
    toggleBtn.setAttribute("aria-expanded", String(isOpen));
    if (isOpen) {
      document.getElementById("apd-category-menu")?.classList.remove("open");
      messageInput.focus({ preventScroll: true });
    }
  };

  toggleBtn.addEventListener("click", (event) => {
    event.stopPropagation();
    setOpen(!dock.classList.contains("open"));
  });

  closeBtn?.addEventListener("click", (event) => {
    event.stopPropagation();
    setOpen(false);
    toggleBtn.focus({ preventScroll: true });
  });

  for (const btn of categoryBtns) {
    btn.addEventListener("click", () => {
      const cat = btn.dataset.fbCategory || null;
      selectedCategory = selectedCategory === cat ? null : cat;
      for (const candidate of categoryBtns) {
        candidate.setAttribute(
          "aria-pressed",
          String(candidate.dataset.fbCategory === selectedCategory),
        );
      }
    });
  }

  messageInput.addEventListener("input", syncSubmitState);

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const text = messageInput.value.trim();
    if (!text) {
      syncSubmitState();
      messageInput.focus();
      return;
    }

    const catLabel = selectedCategory ? `[${selectedCategory}] ` : "";
    const metaLabel = includeMeta?.checked ? ` (URL: ${window.location.href})` : "";
    notify(`Feedback submitted ${catLabel}${metaLabel}`.trim());

    messageInput.value = "";
    selectedCategory = null;
    for (const btn of categoryBtns) {
      btn.setAttribute("aria-pressed", "false");
    }
    if (includeMeta instanceof HTMLInputElement) {
      includeMeta.checked = false;
    }
    syncSubmitState();
    setOpen(false);
  });

  document.addEventListener("click", (event) => {
    if (dock.classList.contains("open") && !dock.contains(event.target)) {
      setOpen(false);
    }
  });

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && dock.classList.contains("open")) {
      setOpen(false);
      toggleBtn.focus({ preventScroll: true });
    }
  });

  syncSubmitState();
})();