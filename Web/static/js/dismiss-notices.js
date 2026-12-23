(() => {
  const storagePrefix = "apd-dismissed-notice:";

  document.querySelectorAll("[data-dismissible-notice]").forEach((notice) => {
    const storageKey = storagePrefix + notice.dataset.dismissibleNotice;
    let dismissed = false;

    try {
      dismissed = localStorage.getItem(storageKey) === "true";
    } catch {
      // Dismissal still works for this page when storage is unavailable.
    }

    if (dismissed) {
      notice.remove();
      return;
    }

    const button = notice.querySelector("[data-dismiss-notice]");
    if (!button) {
      return;
    }

    button.classList.remove("hidden");
    button.classList.add("flex");
    button.addEventListener("click", () => {
      try {
        localStorage.setItem(storageKey, "true");
      } catch {
        // Dismissal still works for this page when storage is unavailable.
      }
      notice.remove();
    });
  });
})();
