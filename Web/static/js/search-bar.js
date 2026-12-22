/**
 * Wires the APD standard template search module: synced Standard / A.S.K.
 * inputs, odometer flip transition, category dropdown, and header scroll docking.
 */
(() => {
  "use strict";

  const MOBILE_BREAKPOINT = 860;

  const searchModule = document.getElementById("apd-search-module");
  const mainSlot = document.getElementById("main-search-slot");
  const compactSlot = document.getElementById("compact-search-slot");
  const barRoller = document.getElementById("apd-bar-roller");
  const barStrip = document.getElementById("apd-bar-strip");
  const slotStandard = document.getElementById("slot-standard");
  const slotAsk = document.getElementById("slot-ask");

  const formStandard = document.getElementById("apd-search-form-standard");
  const formAsk = document.getElementById("apd-search-form-ask");
  const inputStandard = document.getElementById("apd-search-input-standard");
  const inputAsk = document.getElementById("apd-search-input-ask");
  const categoryInput = document.getElementById("apd-search-category-input");

  const searchBtn = document.getElementById("apd-btn-search");
  const askBtn = document.getElementById("apd-btn-ask");
  const triggers = Array.from(document.querySelectorAll(".apd-category-trigger"));
  const categoryLabels = Array.from(document.querySelectorAll(".apd-category-label"));
  const categoryMenu = document.getElementById("apd-category-menu");
  const categoryOptions = Array.from(document.querySelectorAll(".apd-category-option"));

  if (!searchModule || !mainSlot || !barRoller || !barStrip || !slotStandard || !slotAsk) {
    return;
  }

  let selectedCategory = "All Categories";
  let askActive = false;
  let isDocked = false;
  let activeTrigger = null;

  const positionDropdownForTrigger = (trigger) => {
    if (!categoryMenu || !trigger) {
      return;
    }
    const searchBox = trigger.closest(".apd-search-box");
    const moduleRect = searchModule.getBoundingClientRect();
    const trigRect = trigger.getBoundingClientRect();
    const boxRect = searchBox ? searchBox.getBoundingClientRect() : moduleRect;
    const boxStyle = searchBox ? getComputedStyle(searchBox) : null;
    const padRight = boxStyle ? parseFloat(boxStyle.paddingRight) || 0 : 0;
    const gap = boxStyle ? parseFloat(boxStyle.columnGap || boxStyle.gap) || 0 : 0;

    const rightOffset = Math.max(0, moduleRect.right - boxRect.right);
    const menuWidth = Math.max(trigRect.width + gap + padRight * 2, 160);

    categoryMenu.style.right = `${rightOffset}px`;
    categoryMenu.style.left = "auto";
    categoryMenu.style.width = `${menuWidth}px`;
  };

  const closeDropdown = () => {
    categoryMenu?.classList.remove("open");
    for (const trigger of triggers) {
      trigger.setAttribute("aria-expanded", "false");
    }
    activeTrigger = null;
  };

  const setCategory = (category) => {
    selectedCategory = category;
    if (categoryInput instanceof HTMLInputElement) {
      categoryInput.value = category;
    }
    for (const label of categoryLabels) {
      label.textContent = category;
    }
    for (const opt of categoryOptions) {
      const isSelected = opt.dataset.category === category;
      opt.setAttribute("aria-selected", String(isSelected));
      const checkEl = opt.querySelector(".apd-check");
      if (checkEl) {
        checkEl.innerHTML = isSelected ? "&#10003;" : "";
      }
    }
    if (activeTrigger && categoryMenu?.classList.contains("open")) {
      positionDropdownForTrigger(activeTrigger);
    }
  };

  const syncInputs = (fromInput, toInput) => {
    if (
      fromInput instanceof HTMLInputElement &&
      toInput instanceof HTMLInputElement &&
      toInput.value !== fromInput.value
    ) {
      toInput.value = fromInput.value;
    }
  };

  inputStandard?.addEventListener("input", () => syncInputs(inputStandard, inputAsk));
  inputAsk?.addEventListener("input", () => syncInputs(inputAsk, inputStandard));

  const setAskMode = (active) => {
    const nextAsk = Boolean(active);
    if (nextAsk === askActive) {
      return;
    }
    askActive = nextAsk;

    closeDropdown();
    askBtn?.classList.toggle("ask-active", askActive);
    askBtn?.setAttribute("aria-pressed", String(askActive));

    if (askActive) {
      barStrip.classList.add("no-anim");
      if (barStrip.firstElementChild !== slotStandard) {
        barStrip.appendChild(slotStandard);
        barStrip.prepend(slotAsk);
        barRoller.classList.add("flip-up");
      } else {
        barRoller.classList.remove("flip-up");
      }
      void barStrip.offsetHeight;
      barStrip.classList.remove("no-anim");
      requestAnimationFrame(() => barRoller.classList.add("flip-up"));
    } else {
      barStrip.classList.add("no-anim");
      barStrip.prepend(slotStandard);
      barStrip.appendChild(slotAsk);
      barRoller.classList.add("flip-up");
      void barStrip.offsetHeight;
      barStrip.classList.remove("no-anim");
      requestAnimationFrame(() => barRoller.classList.remove("flip-up"));
    }
  };

  const dockSearchToNav = (dock) => {
    if (!compactSlot || dock === isDocked) {
      return;
    }

    const activeEl = document.activeElement;
    const preserveFocus = searchModule.contains(activeEl);
    const selStart =
      preserveFocus && activeEl instanceof HTMLInputElement
        ? activeEl.selectionStart
        : null;
    const selEnd =
      preserveFocus && activeEl instanceof HTMLInputElement
        ? activeEl.selectionEnd
        : null;

    isDocked = dock;
    closeDropdown();

    if (dock) {
      compactSlot.appendChild(searchModule);
      compactSlot.classList.add("visible");
      compactSlot.setAttribute("aria-hidden", "false");
    } else {
      mainSlot.appendChild(searchModule);
      compactSlot.classList.remove("visible");
      compactSlot.setAttribute("aria-hidden", "true");
    }

    if (preserveFocus && activeEl instanceof HTMLElement) {
      activeEl.focus({ preventScroll: true });
      if (
        activeEl instanceof HTMLInputElement &&
        selStart !== null &&
        selEnd !== null
      ) {
        activeEl.setSelectionRange(selStart, selEnd);
      }
    }
  };

  const updateDocking = () => {
    const y = window.scrollY;
    if (window.innerWidth <= MOBILE_BREAKPOINT) {
      dockSearchToNav(false);
    } else if (!isDocked && y > 100) {
      dockSearchToNav(true);
    } else if (isDocked && y < 60) {
      dockSearchToNav(false);
    }
  };

  const navigateStandardSearch = () => {
    const query =
      inputStandard instanceof HTMLInputElement ? inputStandard.value.trim() : "";

    if (selectedCategory === "Forms") {
      const params = new URLSearchParams({ availability: "all", kind: "form" });
      if (query) {
        params.set("q", query);
      }
      window.location.href = `/browse?${params.toString()}`;
      return;
    }
    if (selectedCategory === "Strategic Documents") {
      const params = new URLSearchParams({ availability: "all", type: "sd" });
      if (query) {
        params.set("q", query);
      }
      window.location.href = `/browse?${params.toString()}`;
      return;
    }
    if (selectedCategory === "Resources") {
      window.location.href = "/resources/guidance";
      return;
    }
    if (selectedCategory === "Publications" && !query) {
      window.location.href = "/browse?availability=all&kind=publication";
      return;
    }
    if (!query) {
      window.location.href = "/browse";
      return;
    }
    const params = new URLSearchParams({ q: query });
    window.location.href = `/search?${params.toString()}`;
  };

  const submitAskSearch = () => {
    const query =
      inputAsk instanceof HTMLInputElement ? inputAsk.value.trim() : "";
    if (!query) {
      window.location.href = "/agent";
      return;
    }
    if (formAsk instanceof HTMLFormElement) {
      formAsk.submit();
    }
  };

  for (const trigger of triggers) {
    trigger.addEventListener("click", (event) => {
      event.stopPropagation();
      const alreadyOpen =
        activeTrigger === trigger && categoryMenu?.classList.contains("open");
      closeDropdown();
      if (!alreadyOpen && categoryMenu) {
        positionDropdownForTrigger(trigger);
        categoryMenu.classList.add("open");
        trigger.setAttribute("aria-expanded", "true");
        activeTrigger = trigger;
      }
    });
  }

  for (const opt of categoryOptions) {
    opt.addEventListener("click", () => {
      const cat = opt.dataset.category || "All Categories";
      setCategory(cat);
      closeDropdown();
    });
  }

  formStandard?.addEventListener("submit", (event) => {
    event.preventDefault();
    navigateStandardSearch();
  });

  formAsk?.addEventListener("submit", (event) => {
    event.preventDefault();
    submitAskSearch();
  });

  searchBtn?.addEventListener("click", () => {
    setAskMode(false);
    navigateStandardSearch();
  });

  askBtn?.addEventListener("click", () => {
    const nextState = !askActive;
    setAskMode(nextState);
    const activeInput = nextState ? inputAsk : inputStandard;
    const query =
      activeInput instanceof HTMLInputElement ? activeInput.value.trim() : "";
    if (query) {
      if (nextState) {
        submitAskSearch();
      } else {
        navigateStandardSearch();
      }
    } else if (activeInput instanceof HTMLInputElement) {
      activeInput.focus({ preventScroll: true });
    }
  });

  document.addEventListener("click", (event) => {
    if (
      !categoryMenu?.contains(event.target) &&
      !triggers.some((trigger) => trigger.contains(event.target))
    ) {
      closeDropdown();
    }
  });

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      closeDropdown();
    }
  });

  window.addEventListener("scroll", updateDocking, { passive: true });
  window.addEventListener(
    "resize",
    () => {
      updateDocking();
      if (activeTrigger && categoryMenu?.classList.contains("open")) {
        positionDropdownForTrigger(activeTrigger);
      }
    },
    { passive: true },
  );

  updateDocking();
})();