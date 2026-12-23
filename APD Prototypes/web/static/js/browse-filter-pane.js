(() => {
  const desktop = window.matchMedia("(min-width: 64rem)");
  let userChanged = false;
  let userOpen = desktop.matches;
  let applyingDefault = false;
  const savedPillGroups = new Map();

  const syncPane = (restorePillGroups = false) => {
    const pane = document.querySelector("[data-browse-filter-pane]");
    if (!(pane instanceof HTMLDetailsElement)) return;

    pane.dataset.filterPaneEnhanced = "true";
    applyingDefault = true;
    pane.open = userChanged ? userOpen : desktop.matches;
    queueMicrotask(() => {
      applyingDefault = false;
    });

    if (restorePillGroups && savedPillGroups.size > 0) {
      pane.querySelectorAll("[data-pill-group]").forEach((group) => {
        if (!(group instanceof HTMLDetailsElement)) return;
        const key = group.dataset.pillGroup;
        if (key && savedPillGroups.has(key)) {
          const hasSelected = group.querySelector('[aria-current="true"]') !== null;
          group.open = hasSelected || savedPillGroups.get(key) === true;
        }
      });
    }
  };

  document.addEventListener(
    "toggle",
    (event) => {
      const target = event.target;
      if (!(target instanceof HTMLDetailsElement)) return;
      if (target.matches("[data-browse-filter-pane]") && !applyingDefault) {
        userChanged = true;
        userOpen = target.open;
      } else if (target.matches("[data-pill-group]") && target.dataset.pillGroup) {
        savedPillGroups.set(target.dataset.pillGroup, target.open);
      }
    },
    true,
  );

  desktop.addEventListener("change", () => {
    userChanged = false;
    userOpen = desktop.matches;
    syncPane(false);
  });

  document.addEventListener("htmx:beforeSwap", (event) => {
    const target = event.detail?.target;
    if (!(target instanceof HTMLElement) || target.id !== "browse-workspace") return;
    target.querySelectorAll("[data-pill-group]").forEach((group) => {
      if (group instanceof HTMLDetailsElement && group.dataset.pillGroup) {
        savedPillGroups.set(group.dataset.pillGroup, group.open);
      }
    });
  });

  document.addEventListener("htmx:afterSwap", (event) => {
    const target = event.detail?.target;
    if (target instanceof HTMLElement && target.id === "browse-workspace") {
      syncPane(true);
    }
  });

  // Close open multiselect dropdowns on outside click.
  document.addEventListener("click", (event) => {
    const target = event.target;
    document.querySelectorAll("details[data-browse-multiselect][open]").forEach((details) => {
      if (target instanceof Node && !details.contains(target)) {
        details.open = false;
      }
    });
  });

  // Dismiss multiselect dropdowns and pill tooltips with Escape (WCAG 1.4.13).
  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape") return;

    const active = document.activeElement;
    if (active instanceof HTMLElement) {
      const multiselect = active.closest("details[data-browse-multiselect][open]");
      if (multiselect instanceof HTMLDetailsElement) {
        event.preventDefault();
        multiselect.open = false;
        multiselect.querySelector(":scope > summary")?.focus();
        return;
      }
      if (active.hasAttribute("data-tooltip")) {
        active.dataset.tooltipDismissed = "true";
      }
    }

    document.querySelectorAll("[data-tooltip]:hover").forEach((element) => {
      if (element instanceof HTMLElement) {
        element.dataset.tooltipDismissed = "true";
      }
    });
  });

  document.addEventListener("pointerleave", (event) => {
    const target = event.target;
    if (target instanceof HTMLElement && target.dataset.tooltipDismissed) {
      delete target.dataset.tooltipDismissed;
    }
  }, true);

  document.addEventListener("blur", (event) => {
    const target = event.target;
    if (target instanceof HTMLElement && target.dataset.tooltipDismissed) {
      delete target.dataset.tooltipDismissed;
    }
  }, true);

  // Filter long multiselect lists by option label, not by the displayed count.
  document.addEventListener("input", (event) => {
    const input = event.target;
    if (!(input instanceof HTMLInputElement) || !input.matches("[data-multiselect-search]")) return;
    const container = input.closest("[data-browse-multiselect]");
    if (!container) return;
    const term = input.value.trim().toLowerCase();
    container.querySelectorAll("[data-multiselect-option]").forEach((option) => {
      if (!(option instanceof HTMLElement)) return;
      const label = option.querySelector("[data-multiselect-search-label]");
      const text = label?.textContent?.toLowerCase() ?? "";
      option.hidden = term !== "" && !text.includes(term);
    });
  });

  syncPane(false);
})();
