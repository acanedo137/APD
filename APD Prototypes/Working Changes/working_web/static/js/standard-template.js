(() => {
  document.addEventListener("DOMContentLoaded", () => {
    const topbar = document.querySelector(".apd-site-header");
    const searchModule = document.querySelector("#apd-search-module");
    const mainSearchSlot = document.querySelector("#main-search-slot");
    const compactSearchSlot = document.querySelector("#compact-search-slot");
    const feedbackDock = document.querySelector("#fb-dock");
    const feedbackToggle = document.querySelector("#fb-toggle-btn");
    const feedbackClose = document.querySelector("#fb-close-btn");
    const feedbackForm = document.querySelector("#fb-form");
    const feedbackMessage = document.querySelector("#fb-message");
    const feedbackSubmit = document.querySelector("#fb-submit-btn");
    const feedbackMeta = document.querySelector("#fb-include-meta");
    const feedbackCategories = [...document.querySelectorAll("[data-fb-category]")];
    let selectedFeedbackCategory = null;
    let searchDocked = false;
    let lastScrollY = window.scrollY;

    const dockSearch = (dock) => {
      if (!searchModule || !mainSearchSlot || !compactSearchSlot || dock === searchDocked) return;
      const focused = searchModule.contains(document.activeElement) ? document.activeElement : null;
      searchDocked = dock;
      if (dock) {
        compactSearchSlot.appendChild(searchModule);
        compactSearchSlot.classList.add("visible");
        compactSearchSlot.setAttribute("aria-hidden", "false");
      } else {
        mainSearchSlot.appendChild(searchModule);
        compactSearchSlot.classList.remove("visible");
        compactSearchSlot.setAttribute("aria-hidden", "true");
      }
      focused?.focus({ preventScroll: true });
    };

    const setFeedbackOpen = (open) => {
      feedbackDock?.classList.toggle("open", open);
      feedbackToggle?.setAttribute("aria-expanded", String(open));
      if (open) {
        feedbackMessage?.focus({ preventScroll: true });
      }
    };

    const syncSubmitState = () => {
      if (feedbackSubmit && feedbackMessage) {
        feedbackSubmit.disabled = feedbackMessage.value.trim().length === 0;
      }
    };

    feedbackToggle?.addEventListener("click", () => {
      setFeedbackOpen(!feedbackDock?.classList.contains("open"));
    });

    feedbackClose?.addEventListener("click", () => {
      setFeedbackOpen(false);
      feedbackToggle?.focus({ preventScroll: true });
    });

    feedbackCategories.forEach((button) => {
      button.addEventListener("click", () => {
        const category = button.dataset.fbCategory || null;
        selectedFeedbackCategory = selectedFeedbackCategory === category ? null : category;
        feedbackCategories.forEach((candidate) => {
          candidate.setAttribute("aria-pressed", String(candidate.dataset.fbCategory === selectedFeedbackCategory));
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
      if (window.innerWidth <= 860) {
        dockSearch(false);
      } else if (!searchDocked && y > 100) {
        dockSearch(true);
      } else if (searchDocked && y < 60) {
        dockSearch(false);
      }

      const menuOpen = document.querySelector("[data-primary-navigation-menu][open]") || document.querySelector("#mobile-navigation[open]") || feedbackDock?.classList.contains("open");

      if (y <= 100 || menuOpen) {
        topbar?.classList.remove("nav-hidden");
      } else if (y > lastScrollY + 4) {
        topbar?.classList.add("nav-hidden");
      } else if (y < lastScrollY) {
        topbar?.classList.remove("nav-hidden");
      }

      lastScrollY = Math.max(0, y);
    };

    window.addEventListener("scroll", updateScrollBehavior, { passive: true });
    window.addEventListener("resize", updateScrollBehavior);
    updateScrollBehavior();
  });
})();
