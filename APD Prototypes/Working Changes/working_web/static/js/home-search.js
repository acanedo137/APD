(() => {
  const search = document.querySelector("[data-home-search]");
  if (!search) return;

  const roller = search.querySelector("[data-search-roller]");
  const searchForm = search.querySelector("[data-search-form]");
  const askForm = search.querySelector("[data-ask-form]");
  const standardInput = search.querySelector("[data-standard-input]");
  const askInput = search.querySelector("[data-ask-input]");
  const categoryValue = search.querySelector("[data-category-value]");
  const categoryLabels = [...search.querySelectorAll("[data-category-label]")];
  const categoryTriggers = [...search.querySelectorAll("[data-category-trigger]")];
  const categoryMenu = search.querySelector("[data-category-menu]");
  const categoryOptions = [...search.querySelectorAll(".apd-category-option")];
  const searchSubmit = search.querySelector("[data-search-submit]");
  const askToggle = search.querySelector("[data-ask-toggle]");
  let activeTrigger = null;
  let askActive = false;

  const syncQuery = (source, target) => {
    if (source && target && target.value !== source.value) target.value = source.value;
  };

  const closeCategoryMenu = () => {
    categoryMenu?.classList.remove("open");
    categoryTriggers.forEach((trigger) => trigger.setAttribute("aria-expanded", "false"));
    activeTrigger = null;
  };

  const positionCategoryMenu = (trigger) => {
    if (!categoryMenu || !trigger) return;
    const box = trigger.closest(".apd-search-box");
    const moduleRect = search.getBoundingClientRect();
    const triggerRect = trigger.getBoundingClientRect();
    const boxRect = box?.getBoundingClientRect() || moduleRect;
    const style = box ? getComputedStyle(box) : null;
    const paddingRight = style ? parseFloat(style.paddingRight) || 0 : 0;
    const gap = style ? parseFloat(style.columnGap || style.gap) || 0 : 0;

    categoryMenu.style.right = `${Math.max(0, moduleRect.right - boxRect.right)}px`;
    categoryMenu.style.left = "auto";
    categoryMenu.style.width = `${triggerRect.width + gap + paddingRight * 2}px`;
  };

  const setCategory = (option) => {
    const label = option.dataset.category || "All Categories";
    categoryLabels.forEach((element) => { element.textContent = label; });
    if (categoryValue) categoryValue.value = option.dataset.categoryValue || "";
    searchForm.action = option.dataset.categoryPath || "/search";
    categoryOptions.forEach((candidate) => {
      const selected = candidate === option;
      candidate.setAttribute("aria-selected", String(selected));
      const check = candidate.querySelector(".apd-check");
      if (check) check.textContent = selected ? "✓" : "";
    });
  };

  const setAskMode = (active) => {
    askActive = Boolean(active);
    closeCategoryMenu();
    roller.dataset.askActive = String(askActive);
    askToggle.setAttribute("aria-pressed", String(askActive));
    searchSubmit.setAttribute("form", (askActive ? askForm : searchForm).id);
    searchSubmit.textContent = askActive ? "Ask" : "Search";
    (askActive ? askInput : standardInput).focus({ preventScroll: true });
  };

  standardInput.addEventListener("input", () => syncQuery(standardInput, askInput));
  askInput.addEventListener("input", () => syncQuery(askInput, standardInput));
  categoryTriggers.forEach((trigger) => {
    trigger.addEventListener("click", (event) => {
      event.stopPropagation();
      const wasOpen = activeTrigger === trigger && categoryMenu?.classList.contains("open");
      closeCategoryMenu();
      if (!wasOpen && categoryMenu) {
        activeTrigger = trigger;
        positionCategoryMenu(trigger);
        trigger.setAttribute("aria-expanded", "true");
        categoryMenu.classList.add("open");
      }
    });
  });
  categoryOptions.forEach((option) => {
    option.addEventListener("click", () => {
      setCategory(option);
      closeCategoryMenu();
    });
  });
  document.addEventListener("click", (event) => {
    if (!categoryMenu?.contains(event.target) && !categoryTriggers.some((trigger) => trigger.contains(event.target))) {
      closeCategoryMenu();
    }
  });
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") closeCategoryMenu();
  });
  window.addEventListener("resize", () => {
    if (activeTrigger) positionCategoryMenu(activeTrigger);
  });
  askToggle.addEventListener("click", () => setAskMode(!askActive));
  searchForm.addEventListener("submit", () => setAskMode(false));
})();
