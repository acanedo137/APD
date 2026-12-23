(() => {
  document.addEventListener("DOMContentLoaded", () => {
    const topbar = document.querySelector(".apd-site-header");
    const searchModule = document.querySelector("[data-home-search], #apd-search-module");
    const mainSearchSlot = document.querySelector("[data-search-slot], #main-search-slot");
    const compactSearchSlot = document.querySelector("#compact-search-slot");
    const feedbackDock = document.querySelector("#fb-dock");
    const feedbackToggle = document.querySelector("#fb-toggle-btn");
    const feedbackClose = document.querySelector("#fb-close-btn");
    const feedbackForm = document.querySelector("#fb-form");
    const feedbackMessage = document.querySelector("#fb-message");
    const feedbackSubmit = document.querySelector("#fb-submit-btn");
    const feedbackMeta = document.querySelector("#fb-include-meta");
    const feedbackCategories = [...document.querySelectorAll("[data-fb-category]")];
    const toast = document.querySelector("#toast");

    const alwaysDocked = compactSearchSlot?.dataset.alwaysDocked === "true";

    let selectedFeedbackCategory = null;
    let searchDocked = alwaysDocked;
    let lastScrollY = window.scrollY;
    let toastTimer = null;

    const notify = (message) => {
      if (!toast) return;
      toast.textContent = message;
      toast.classList.add("show");
      clearTimeout(toastTimer);
      toastTimer = setTimeout(() => toast.classList.remove("show"), 2600);
    };

    const dockSearch = (dock) => {
      if (alwaysDocked || !searchModule || !mainSearchSlot || !compactSearchSlot || dock === searchDocked) return;

      const activeEl = document.activeElement;
      const preserveFocus = searchModule.contains(activeEl);
      const selStart = preserveFocus && "selectionStart" in activeEl ? activeEl.selectionStart : null;
      const selEnd = preserveFocus && "selectionEnd" in activeEl ? activeEl.selectionEnd : null;

      searchDocked = dock;
      document.dispatchEvent(new Event("apd:close-search-menu"));

      if (dock) {
        compactSearchSlot.appendChild(searchModule);
        compactSearchSlot.classList.add("visible");
        compactSearchSlot.setAttribute("aria-hidden", "false");
      } else {
        mainSearchSlot.appendChild(searchModule);
        compactSearchSlot.classList.remove("visible");
        compactSearchSlot.setAttribute("aria-hidden", "true");
      }

      if (preserveFocus && activeEl) {
        activeEl.focus({ preventScroll: true });
        if (selStart !== null && selEnd !== null && typeof activeEl.setSelectionRange === "function") {
          activeEl.setSelectionRange(selStart, selEnd);
        }
      }
    };

    const setFeedbackOpen = (open) => {
      const isOpen = Boolean(open);
      feedbackDock?.classList.toggle("open", isOpen);
      feedbackToggle?.setAttribute("aria-expanded", String(isOpen));
      if (isOpen) {
        document.dispatchEvent(new Event("apd:close-nav-menus"));
        document.dispatchEvent(new Event("apd:close-search-menu"));
        feedbackMessage?.focus({ preventScroll: true });
      }
    };

    const syncSubmitState = () => {
      if (feedbackSubmit && feedbackMessage) {
        feedbackSubmit.disabled = feedbackMessage.value.trim().length === 0;
      }
    };

    feedbackToggle?.addEventListener("click", (event) => {
      event.stopPropagation();
      setFeedbackOpen(!feedbackDock?.classList.contains("open"));
    });

    feedbackClose?.addEventListener("click", (event) => {
      event.stopPropagation();
      setFeedbackOpen(false);
      feedbackToggle?.focus({ preventScroll: true });
    });

    feedbackCategories.forEach((button) => {
      button.addEventListener("click", () => {
        const category = button.dataset.fbCategory || null;
        selectedFeedbackCategory = selectedFeedbackCategory === category ? null : category;
        feedbackCategories.forEach((candidate) => {
          candidate.setAttribute(
            "aria-pressed",
            String(candidate.dataset.fbCategory === selectedFeedbackCategory),
          );
        });
      });
    });

    feedbackMessage?.addEventListener("input", syncSubmitState);

    feedbackForm?.addEventListener("submit", (event) => {
      event.preventDefault();
      if (!feedbackMessage?.value.trim()) {
        syncSubmitState();
        feedbackMessage?.focus();
        return;
      }

      const categoryLabel = selectedFeedbackCategory ? `[${selectedFeedbackCategory}] ` : "";
      const metaLabel = feedbackMeta?.checked ? ` (URL: ${window.location.href})` : "";
      notify(`Feedback submitted ${categoryLabel}${metaLabel}`.trim());

      feedbackMessage.value = "";
      selectedFeedbackCategory = null;
      feedbackCategories.forEach((button) => button.setAttribute("aria-pressed", "false"));
      if (feedbackMeta) feedbackMeta.checked = false;
      syncSubmitState();
      setFeedbackOpen(false);
    });

    document.addEventListener("click", (event) => {
      if (feedbackDock?.classList.contains("open") && !feedbackDock.contains(event.target)) {
        setFeedbackOpen(false);
      }
    });

    document.addEventListener("keydown", (event) => {
      if (event.key === "Escape" && feedbackDock?.classList.contains("open")) {
        setFeedbackOpen(false);
        feedbackToggle?.focus({ preventScroll: true });
      }
    });

    const updateScrollBehavior = () => {
      const y = window.scrollY;
      if (!alwaysDocked) {
        if (window.innerWidth <= 860) {
          dockSearch(false);
        } else if (!searchDocked && y > 100) {
          dockSearch(true);
        } else if (searchDocked && y < 60) {
          dockSearch(false);
        }
      }

      const menuOpen =
        Boolean(document.querySelector(".nav-submenu.open")) ||
        Boolean(document.querySelector("#mobile-navigation[open]")) ||
        Boolean(feedbackDock?.classList.contains("open")) ||
        Boolean(searchDocked && compactSearchSlot?.querySelector(".apd-category-menu.open"));

      if (y <= 100 || menuOpen) {
        topbar?.classList.remove("nav-hidden");
      } else if (y > lastScrollY + 4) {
        topbar?.classList.add("nav-hidden");
      } else if (y < lastScrollY) {
        topbar?.classList.remove("nav-hidden");
      }
      lastScrollY = Math.max(0, y);
    };

    syncSubmitState();
    window.addEventListener("scroll", updateScrollBehavior, { passive: true });
    window.addEventListener("resize", updateScrollBehavior, { passive: true });
    updateScrollBehavior();
  });
})();
