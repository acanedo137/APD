/**
 * Keeps the sidebar highlighted section in line with the current segment in
 * view and scrolls the sidebar itself to keep that link visible.
 *
 * The server renders the initial `aria-current` state, and fragment links keep
 * navigation functional without JavaScript. This script updates that marker
 * as section headings cross the reader's position. This is intentionally local
 * browser behavior: it does not need an HTMX request or any server-rendered
 * content swap.
 *
 * All section targets currently exist when this file runs. If publication
 * content is later lazy-loaded with HTMX, keep HTMX responsible for fetching
 * and inserting chunks, then refresh this script's observed section list from
 * an `htmx:afterSwap` listener.
 */
(() => {
  "use strict";

  const navigation = document.querySelector("[data-publication-navigation]");
  const sidebar = document.querySelector("[data-publication-sidebar]");
  const menuToggle = document.querySelector("[data-publication-menu-toggle]");

  // Retain the server-rendered state when there is no sidebar to enhance.
  if (!navigation || !sidebar || !menuToggle) {
    return;
  }

  navigation.classList.add("publication-navigation-enhanced");

  const setMenuExpanded = (expanded) => {
    menuToggle.setAttribute("aria-expanded", String(expanded));
    navigation.classList.toggle("publication-navigation-open", expanded);
  };

  menuToggle.addEventListener("click", () => {
    setMenuExpanded(menuToggle.getAttribute("aria-expanded") !== "true");
  });

  sidebar.addEventListener("click", (event) => {
    if (event.target.closest(".publication-section-link")) {
      setMenuExpanded(false);
    }
  });

  document.addEventListener("keydown", (event) => {
    if (
      event.key === "Escape" &&
      menuToggle.getAttribute("aria-expanded") === "true"
    ) {
      setMenuExpanded(false);
      menuToggle.focus();
    }
  });

  // Expansion buttons and links are separate controls: readers can inspect a
  // branch without navigating away from their current reading position.
  const toggles = Array.from(
    sidebar.querySelectorAll(".publication-section-toggle"),
  );

  sidebar.classList.add("publication-sidebar-enhanced");

  // Stack expanded rows beneath their expanded ancestors. The sidebar's top
  // spacing belongs to its heading rather than the scroll container, allowing
  // the first sticky row to cover the scrollport without a bleed-through gap.
  const updateStickyOffsets = () => {
    sidebar
      .querySelectorAll(".publication-section-item-expanded")
      .forEach((item) => {
        const row = item.querySelector(":scope > .publication-section-row");
        let ancestor = item.parentElement.closest(
          ".publication-section-item-expanded",
        );
        let stickyTop = 0;

        while (ancestor) {
          const ancestorRow = ancestor.querySelector(
            ":scope > .publication-section-row",
          );
          if (ancestorRow) {
            stickyTop += ancestorRow.offsetHeight;
          }
          ancestor = ancestor.parentElement.closest(
            ".publication-section-item-expanded",
          );
        }

        if (row) {
          row.style.setProperty(
            "--publication-sidebar-sticky-top",
            `${stickyTop}px`,
          );
        }
      });
  };

  const setBranchExpanded = (toggle, children, expanded) => {
    toggle.setAttribute("aria-expanded", String(expanded));
    children.hidden = !expanded;
    toggle
      .closest(".publication-section-item")
      ?.classList.toggle("publication-section-item-expanded", expanded);
  };

  toggles.forEach((toggle) => {
    const children = document.getElementById(
      toggle.getAttribute("aria-controls"),
    );
    if (!children) {
      return;
    }

    setBranchExpanded(
      toggle,
      children,
      toggle.getAttribute("aria-expanded") === "true",
    );

    toggle.addEventListener("click", () => {
      const expanded = toggle.getAttribute("aria-expanded") === "true";
      setBranchExpanded(toggle, children, !expanded);
      updateStickyOffsets();
    });
  });

  updateStickyOffsets();

  // Resolve links to their document sections once, preserving document order.
  const links = Array.from(
    sidebar.querySelectorAll("[data-sidebar-section-id]"),
  );
  const sections = links
    .map((link) => document.getElementById(link.dataset.sidebarSectionId))
    .filter((section) => section !== null);

  if (sections.length === 0) {
    return;
  }

  // Center the current link within the visible portion of the sidebar. Directly
  // adjusting scrollTop avoids moving the main document, which scrollIntoView
  // may do in some browsers.
  const centerSidebarLink = (link) => {
    const sidebarBounds = sidebar.getBoundingClientRect();
    const linkBounds = link.getBoundingClientRect();
    const visibleTop = Math.max(sidebarBounds.top, 0);
    const visibleBottom = Math.min(sidebarBounds.bottom, window.innerHeight);

    if (visibleBottom <= visibleTop) {
      return;
    }

    const linkCenter = (linkBounds.top + linkBounds.bottom) / 2;
    const visibleCenter = (visibleTop + visibleBottom) / 2;
    sidebar.scrollTop += linkCenter - visibleCenter;
  };

  const initialCurrentLink = links.find((link) =>
    link.hasAttribute("aria-current"),
  );
  const initialCurrentPart = document.querySelector(
    ".publication-node-current",
  );
  let currentSectionID = initialCurrentLink
    ? initialCurrentLink.dataset.sidebarSectionId
    : null;

  const setCurrentSection = (sectionID) => {
    if (sectionID === currentSectionID) {
      return;
    }

    let currentLink = null;

    links.forEach((link) => {
      if (link.dataset.sidebarSectionId === sectionID) {
        link.setAttribute("aria-current", "location");
        currentLink = link;
      } else {
        link.removeAttribute("aria-current");
      }
    });

    if (currentLink) {
      currentSectionID = sectionID;

      // Reveal a newly active section when scrolling enters a collapsed branch.
      let branch = currentLink.closest("[data-sidebar-children]");
      while (branch) {
        branch.hidden = false;
        const toggle = sidebar.querySelector(
          `[aria-controls="${CSS.escape(branch.id)}"]`,
        );
        if (toggle) {
          setBranchExpanded(toggle, branch, true);
        }
        branch = branch.parentElement.closest("[data-sidebar-children]");
      }

      updateStickyOffsets();
      centerSidebarLink(currentLink);
    }
  };

  // Consider the latest section above the first quarter of the viewport active.
  const syncCurrentSection = () => {
    const activationLine = window.innerHeight * 0.25;
    let currentSection = sections[0];

    for (const section of sections) {
      if (section.getBoundingClientRect().top > activationLine) {
        break;
      }

      currentSection = section;
    }

    setCurrentSection(currentSection.id);
  };

  // Center the server-selected section on deep links before scroll tracking
  // changes the current marker.
  if (initialCurrentLink) {
    window.requestAnimationFrame(() => centerSidebarLink(initialCurrentLink));
  }

  // Part routes do not include a URL fragment, so the browser cannot perform
  // its native anchor jump. Move the requested part into view after layout;
  // fragment URLs continue to use the browser's native behavior.
  if (initialCurrentPart && !window.location.hash) {
    window.requestAnimationFrame(() =>
      initialCurrentPart.scrollIntoView({ block: "start" }),
    );
  }

  // Coalesce rapid scroll events into one layout read per animation frame.
  let syncFrame = null;
  const scheduleCurrentSectionSync = () => {
    if (syncFrame !== null) {
      return;
    }

    syncFrame = window.requestAnimationFrame(() => {
      syncFrame = null;
      syncCurrentSection();
    });
  };

  window.addEventListener("scroll", scheduleCurrentSectionSync, {
    passive: true,
  });
  window.addEventListener("resize", scheduleCurrentSectionSync);
  window.addEventListener("resize", updateStickyOffsets);
  window.addEventListener("hashchange", scheduleCurrentSectionSync);

  // Apply the correct marker after the browser restores an initial fragment.
  if (window.location.hash) {
    scheduleCurrentSectionSync();
  }
})();
