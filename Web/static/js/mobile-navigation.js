/**
 * Enhances primary navigation with cascading multi-level desktop dropdowns,
 * sticky navbar auto-hide on scroll, and the accessible mobile side drawer.
 */
(() => {
  "use strict";

  const MOBILE_BREAKPOINT = 860;
  const header = document.querySelector("[data-site-header]");
  const primaryNavList = document.getElementById("primary-nav-list");
  const desktopMenus = Array.from(
    document.querySelectorAll("[data-primary-navigation-menu]"),
  );

  let openRootItem = null;
  let hoverIntentTimer = null;
  let lastScrollY = window.scrollY;

  const closeSubmenusInside = (container) => {
    if (!container) {
      return;
    }
    for (const sub of container.querySelectorAll(".nav-submenu.open")) {
      sub.classList.remove("open", "flip-left", "align-right");
      sub.style.top = "";
    }
    for (const item of container.querySelectorAll(".nav-menu-item.sub-open")) {
      item.classList.remove("sub-open");
      item
        .querySelector(":scope > [data-nav-submenu-trigger]")
        ?.setAttribute("aria-expanded", "false");
    }
  };

  const closeDesktopMenus = (except = null) => {
    clearTimeout(hoverIntentTimer);
    for (const menu of desktopMenus) {
      if (menu !== except) {
        menu
          .querySelector(":scope > [data-nav-dropdown-trigger]")
          ?.setAttribute("aria-expanded", "false");
        closeSubmenusInside(menu);
      }
    }
    if (!except) {
      openRootItem = null;
    }
  };

  const positionSubmenu = (submenu, depth) => {
    if (!submenu) {
      return;
    }
    submenu.classList.remove("flip-left", "align-right");
    submenu.style.top = "";
    if (window.innerWidth <= MOBILE_BREAKPOINT) {
      return;
    }

    const pad = 12;
    const rect = submenu.getBoundingClientRect();
    if (depth === 1) {
      if (rect.right > window.innerWidth - pad) {
        submenu.classList.add("align-right");
      }
    } else {
      if (rect.right > window.innerWidth - pad) {
        submenu.classList.add("flip-left");
      }
      const updatedRect = submenu.getBoundingClientRect();
      if (updatedRect.bottom > window.innerHeight - pad) {
        const overflow = updatedRect.bottom - (window.innerHeight - pad);
        const maxShift = Math.max(0, updatedRect.top - 100);
        const shift = Math.min(overflow, maxShift);
        if (shift > 0) {
          submenu.style.top = `${-7 - shift}px`;
        }
      }
    }
  };

  const openMenuItemBranch = (menuItem, depth) => {
    const parentList = menuItem.parentElement;
    if (parentList) {
      for (const sibling of parentList.children) {
        if (sibling !== menuItem && sibling.classList.contains("nav-menu-item")) {
          sibling.classList.remove("sub-open");
          sibling
            .querySelector(":scope > [data-nav-submenu-trigger]")
            ?.setAttribute("aria-expanded", "false");
          closeSubmenusInside(sibling);
        }
      }
    }

    const childSubmenu = menuItem.querySelector(":scope > .nav-submenu");
    if (!childSubmenu) {
      return;
    }
    menuItem.classList.add("sub-open");
    menuItem
      .querySelector(":scope > [data-nav-submenu-trigger]")
      ?.setAttribute("aria-expanded", "true");
    childSubmenu.classList.add("open");
    positionSubmenu(childSubmenu, depth + 1);
  };

  for (const menu of desktopMenus) {
    const trigger = menu.querySelector(":scope > [data-nav-dropdown-trigger]");
    const level1Menu = menu.querySelector(":scope > .nav-submenu");
    if (!trigger || !level1Menu) {
      continue;
    }

    trigger.addEventListener("click", (event) => {
      event.stopPropagation();
      const wasOpen = openRootItem === menu && level1Menu.classList.contains("open");
      closeDesktopMenus();
      if (!wasOpen) {
        openRootItem = menu;
        trigger.setAttribute("aria-expanded", "true");
        level1Menu.classList.add("open");
        positionSubmenu(level1Menu, 1);
      }
    });

    trigger.addEventListener("keydown", (event) => {
      if (event.key === "ArrowDown") {
        event.preventDefault();
        closeDesktopMenus();
        openRootItem = menu;
        trigger.setAttribute("aria-expanded", "true");
        level1Menu.classList.add("open");
        positionSubmenu(level1Menu, 1);
        level1Menu
          .querySelector(":scope > .nav-menu-item > .nav-menu-link")
          ?.focus();
      }
    });

    for (const submenu of menu.querySelectorAll(".nav-submenu")) {
      const depth = Number(submenu.dataset.depth || 1);
      for (const item of submenu.querySelectorAll(":scope > .nav-menu-item")) {
        const control = item.querySelector(":scope > .nav-menu-link");
        const childSubmenu = item.querySelector(":scope > .nav-submenu");
        const hasChildren = Boolean(childSubmenu);

        item.addEventListener("mouseenter", () => {
          if (window.innerWidth <= MOBILE_BREAKPOINT) {
            return;
          }
          clearTimeout(hoverIntentTimer);
          const siblingHasOpen = Array.from(submenu.children).some(
            (sib) => sib !== item && sib.classList.contains("sub-open"),
          );
          if (hasChildren) {
            if (siblingHasOpen) {
              hoverIntentTimer = setTimeout(() => openMenuItemBranch(item, depth), 95);
            } else {
              openMenuItemBranch(item, depth);
            }
          } else if (siblingHasOpen) {
            hoverIntentTimer = setTimeout(() => {
              for (const sib of submenu.children) {
                sib.classList.remove("sub-open");
                sib
                  .querySelector(":scope > [data-nav-submenu-trigger]")
                  ?.setAttribute("aria-expanded", "false");
                closeSubmenusInside(sib);
              }
            }, 95);
          }
        });

        if (hasChildren && control) {
          control.addEventListener("click", (event) => {
            event.stopPropagation();
            clearTimeout(hoverIntentTimer);
            if (window.innerWidth <= MOBILE_BREAKPOINT && item.classList.contains("sub-open")) {
              item.classList.remove("sub-open");
              control.setAttribute("aria-expanded", "false");
              closeSubmenusInside(item);
            } else {
              openMenuItemBranch(item, depth);
            }
          });
        }

        control?.addEventListener("keydown", (event) => {
          const siblings = Array.from(
            submenu.querySelectorAll(":scope > .nav-menu-item > .nav-menu-link"),
          );
          const idx = siblings.indexOf(control);
          if (event.key === "ArrowDown") {
            event.preventDefault();
            siblings[(idx + 1) % siblings.length]?.focus();
          } else if (event.key === "ArrowUp") {
            event.preventDefault();
            siblings[(idx - 1 + siblings.length) % siblings.length]?.focus();
          } else if (event.key === "ArrowRight" && hasChildren) {
            event.preventDefault();
            openMenuItemBranch(item, depth);
            childSubmenu
              ?.querySelector(":scope > .nav-menu-item > .nav-menu-link")
              ?.focus();
          } else if (event.key === "ArrowLeft") {
            event.preventDefault();
            if (depth > 1) {
              const parentItem = submenu.closest(".nav-menu-item");
              if (parentItem) {
                parentItem.classList.remove("sub-open");
                closeSubmenusInside(parentItem);
                const parentBtn = parentItem.querySelector(
                  ":scope > [data-nav-submenu-trigger]",
                );
                parentBtn?.setAttribute("aria-expanded", "false");
                parentBtn?.focus();
              }
            } else {
              const rootBtn = submenu
                .closest("[data-primary-navigation-menu]")
                ?.querySelector(":scope > [data-nav-dropdown-trigger]");
              closeDesktopMenus();
              rootBtn?.focus();
            }
          } else if (event.key === "Escape") {
            event.preventDefault();
            const rootBtn = submenu
              .closest("[data-primary-navigation-menu]")
              ?.querySelector(":scope > [data-nav-dropdown-trigger]");
            closeDesktopMenus();
            rootBtn?.focus();
          }
        });
      }
    }
  }

  for (const link of document.querySelectorAll("[data-primary-navigation-link]")) {
    link.addEventListener("click", () => closeDesktopMenus());
  }

  document.addEventListener("click", (event) => {
    if (!primaryNavList?.contains(event.target)) {
      closeDesktopMenus();
    }
  });

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && openRootItem) {
      const rootBtn = openRootItem.querySelector(
        ":scope > [data-nav-dropdown-trigger]",
      );
      closeDesktopMenus();
      rootBtn?.focus();
    }
  });

  // Sticky auto-hide header on scroll down; reveal immediately on scroll up.
  const updateHeaderScroll = () => {
    if (!header) {
      return;
    }
    const y = window.scrollY;
    const categoryOpen = Boolean(
      document.getElementById("apd-category-menu")?.classList.contains("open") &&
        document.getElementById("compact-search-slot")?.classList.contains("visible"),
    );
    const mobileDialogOpen = Boolean(
      document.getElementById("mobile-navigation")?.hasAttribute("open"),
    );

    if (y <= 100 || openRootItem || categoryOpen || mobileDialogOpen) {
      header.classList.remove("nav-hidden");
    } else if (y > lastScrollY + 4) {
      header.classList.add("nav-hidden");
    } else if (y < lastScrollY) {
      header.classList.remove("nav-hidden");
    }
    lastScrollY = Math.max(0, y);
  };

  window.addEventListener("scroll", updateHeaderScroll, { passive: true });
  window.addEventListener(
    "resize",
    () => {
      updateHeaderScroll();
      for (const sub of document.querySelectorAll(".nav-submenu.open")) {
        positionSubmenu(sub, Number(sub.dataset.depth || 1));
      }
    },
    { passive: true },
  );

  // Accessible mobile navigation drawer.
  const dialog = document.getElementById("mobile-navigation");
  const openButton = document.querySelector("[data-mobile-navigation-open]");
  const closeButton = dialog?.querySelector("[data-mobile-navigation-close]");
  if (!(dialog instanceof HTMLDialogElement) || !openButton || !closeButton) {
    return;
  }

  const close = () => {
    dialog.close();
    openButton.setAttribute("aria-expanded", "false");
    openButton.focus();
  };

  openButton.addEventListener("click", () => {
    closeDesktopMenus();
    header?.classList.remove("nav-hidden");
    dialog.showModal();
    openButton.setAttribute("aria-expanded", "true");
    closeButton.focus();
  });

  closeButton.addEventListener("click", close);

  dialog.addEventListener("close", () => {
    openButton.setAttribute("aria-expanded", "false");
  });

  dialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    close();
  });

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && dialog.open) {
      event.preventDefault();
      close();
    }
  });

  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) {
      close();
    }
  });
})();