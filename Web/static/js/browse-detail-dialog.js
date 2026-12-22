(() => {
  const dialog = document.querySelector("#browse-detail-dialog");
  const content = dialog?.querySelector("[data-browse-detail-content]");
  const closeButton = dialog?.querySelector("[data-browse-detail-close]");

  if (!(dialog instanceof HTMLDialogElement) || !(content instanceof HTMLElement) || !(closeButton instanceof HTMLButtonElement)) {
    return;
  }

  let returnFocus = null;
  let openedFromHistory = false;
  let pendingFocusRestore = null;
  let activeFetch = null;

  const restoreFocus = () => {
    const target = pendingFocusRestore || returnFocus;
    pendingFocusRestore = null;
    if (target instanceof HTMLElement && target.isConnected) {
      target.focus();
    }
  };

  const resetDialogLabel = () => {
    dialog.removeAttribute("aria-labelledby");
    dialog.setAttribute("aria-label", "Catalog record details");
  };

  const close = ({ history = true } = {}) => {
    if (activeFetch) {
      activeFetch.abort();
      activeFetch = null;
    }
    if (!dialog.open) {
      if (!history && pendingFocusRestore) {
        restoreFocus();
      }
      return;
    }
    const shouldPopHistory = history && openedFromHistory;
    openedFromHistory = false;
    pendingFocusRestore = returnFocus;
    dialog.close();
    content.replaceChildren();
    resetDialogLabel();
    if (shouldPopHistory) {
      window.history.back();
      // Fallback in case popstate does not fire synchronously or is intercepted.
      window.setTimeout(restoreFocus, 50);
      return;
    }
    restoreFocus();
  };

  const open = async (link, { push = true } = {}) => {
    const fragmentURL = link.dataset.detailFragment;
    if (!fragmentURL) return;
    if (activeFetch) {
      activeFetch.abort();
    }
    const controller = new AbortController();
    activeFetch = controller;

    returnFocus = link;
    pendingFocusRestore = null;
    resetDialogLabel();
    content.innerHTML = '<p role="status">Loading record details...</p>';
    if (!dialog.open) dialog.showModal();
    closeButton.focus();

    try {
      const response = await fetch(fragmentURL, {
        headers: { Accept: "text/html" },
        signal: controller.signal,
      });
      if (!response.ok) throw new Error(`detail request returned ${response.status}`);
      const html = await response.text();
      if (controller.signal.aborted || !dialog.open) return;
      content.innerHTML = html;
      if (content.querySelector("#browse-detail-heading")) {
        dialog.removeAttribute("aria-label");
        dialog.setAttribute("aria-labelledby", "browse-detail-heading");
      }
      if (push) {
        window.history.pushState({ browseDetail: true }, "", link.href);
        openedFromHistory = true;
      }
    } catch (error) {
      if (error instanceof DOMException && error.name === "AbortError") {
        return;
      }
      window.location.assign(link.href);
    } finally {
      if (activeFetch === controller) {
        activeFetch = null;
      }
    }
  };

  document.addEventListener("click", (event) => {
    const target = event.target;
    if (!(target instanceof Element)) return;
    const link = target.closest("[data-browse-detail-link]");
    if (!(link instanceof HTMLAnchorElement) || event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    open(link);
  });

  closeButton.addEventListener("click", () => close());
  dialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    close();
  });
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) close();
  });
  window.addEventListener("popstate", () => {
    if (dialog.open) {
      close({ history: false });
    } else if (pendingFocusRestore) {
      restoreFocus();
    }
  });
})();
