(() => {
  "use strict";

  const rootItems = Array.from(
    document.querySelectorAll("[data-primary-navigation-menu]"),
  );
  let openRootItem = null;
  let hoverIntentTimer = null;

  const closeSubmenusInside = (container) => {
    if (!container) return;
    container.querySelectorAll(".nav-submenu.open").forEach((submenu) => {
      submenu.classList.remove("open", "flip-left", "align-right");
      submenu.style.top = "";
    });
    container.querySelectorAll(".nav-menu-item.sub-open").forEach((item) => {
      item.classList.remove("sub-open");
      item
        .querySelector(":scope > [data-nav-submenu-trigger]")
        ?.setAttribute("aria-expanded", "false");
    });
  };

  const closeAllMenus = () => {
    clearTimeout(hoverIntentTimer);
    for (const item of rootItems) {
      item
        .querySelector(":scope > [data-nav-dropdown-trigger]")
        ?.setAttribute("aria-expanded", "false");
      closeSubmenusInside(item);
    }
    openRootItem = null;
  };

  const positionSubmenu = (submenu, depth) => {
    if (!submenu) return;
    submenu.classList.remove("flip-left", "align-right");
    submenu.style.top = "";
    if (window.innerWidth <= 860) return;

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
      const updated = submenu.getBoundingClientRect();
      if (updated.bottom > window.innerHeight - pad) {
        const overflow = updated.bottom - (window.innerHeight - pad);
        const maxShift = Math.max(0, updated.top - 100);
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
    if (!childSubmenu) return;

    menuItem.classList.add("sub-open");
    menuItem
      .querySelector(":scope > [data-nav-submenu-trigger]")
      ?.setAttribute("aria-expanded", "true");
    childSubmenu.classList.add("open");
    positionSubmenu(childSubmenu, depth + 1);
  };

  for (const rootItem of rootItems) {
    const trigger = rootItem.querySelector(":scope > [data-nav-dropdown-trigger]");
    const level1Menu = rootItem.querySelector(":scope > .nav-submenu");
    if (!trigger || !level1Menu) continue;

    trigger.addEventListener("click", (event) => {
      event.stopPropagation();
      document.dispatchEvent(new Event("apd:close-search-menu"));
      const wasOpen = openRootItem === rootItem && level1Menu.classList.contains("open");
      closeAllMenus();
      if (!wasOpen) {
        openRootItem = rootItem;
        trigger.setAttribute("aria-expanded", "true");
        level1Menu.classList.add("open");
        positionSubmenu(level1Menu, 1);
      }
    });

    trigger.addEventListener("keydown", (event) => {
      if (event.key === "ArrowDown") {
        event.preventDefault();
        document.dispatchEvent(new Event("apd:close-search-menu"));
        closeAllMenus();
        openRootItem = rootItem;
        trigger.setAttribute("aria-expanded", "true");
        level1Menu.classList.add("open");
        positionSubmenu(level1Menu, 1);
        level1Menu.querySelector(":scope > .nav-menu-item > .nav-menu-link")?.focus();
      }
    });

    rootItem.querySelectorAll(".nav-submenu").forEach((submenu) => {
      const depth = Number(submenu.dataset.depth || 1);
      const items = submenu.querySelectorAll(":scope > .nav-menu-item");

      items.forEach((menuItem) => {
        const subTrigger = menuItem.querySelector(":scope > [data-nav-submenu-trigger]");
        const control = menuItem.querySelector(":scope > .nav-menu-link");
        const hasChildren = Boolean(subTrigger && menuItem.querySelector(":scope > .nav-submenu"));

        menuItem.addEventListener("mouseenter", () => {
          if (window.innerWidth <= 860) return;
          clearTimeout(hoverIntentTimer);
          const siblingHasOpen = Array.from(submenu.children).some(
            (sib) => sib !== menuItem && sib.classList.contains("sub-open"),
          );
          if (hasChildren) {
            if (siblingHasOpen) {
              hoverIntentTimer = setTimeout(() => openMenuItemBranch(menuItem, depth), 95);
            } else {
              openMenuItemBranch(menuItem, depth);
            }
          } else if (siblingHasOpen) {
            hoverIntentTimer = setTimeout(() => {
              for (const sib of submenu.children) {
                if (sib.classList.contains("nav-menu-item")) {
                  sib.classList.remove("sub-open");
                  sib
                    .querySelector(":scope > [data-nav-submenu-trigger]")
                    ?.setAttribute("aria-expanded", "false");
                  closeSubmenusInside(sib);
                }
              }
            }, 95);
          }
        });

        if (hasChildren && subTrigger) {
          subTrigger.addEventListener("click", (event) => {
            event.stopPropagation();
            clearTimeout(hoverIntentTimer);
            if (menuItem.classList.contains("sub-open")) {
              menuItem.classList.remove("sub-open");
              subTrigger.setAttribute("aria-expanded", "false");
              closeSubmenusInside(menuItem);
            } else {
              openMenuItemBranch(menuItem, depth);
            }
          });
        }

        control?.addEventListener("keydown", (event) => {
          const siblings = Array.from(
            submenu.querySelectorAll(":scope > .nav-menu-item > .nav-menu-link"),
          );
          const index = siblings.indexOf(control);

          if (event.key === "ArrowDown") {
            event.preventDefault();
            siblings[(index + 1) % siblings.length]?.focus();
          } else if (event.key === "ArrowUp") {
            event.preventDefault();
            siblings[(index - 1 + siblings.length) % siblings.length]?.focus();
          } else if (event.key === "ArrowRight" && hasChildren) {
            event.preventDefault();
            openMenuItemBranch(menuItem, depth);
            menuItem
              .querySelector(":scope > .nav-submenu > .nav-menu-item > .nav-menu-link")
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
              closeAllMenus();
              rootBtn?.focus();
            }
          } else if (event.key === "Escape") {
            event.preventDefault();
            const rootBtn = submenu
              .closest("[data-primary-navigation-menu]")
              ?.querySelector(":scope > [data-nav-dropdown-trigger]");
            closeAllMenus();
            rootBtn?.focus();
          }
        });
      });
    });
  }

  for (const link of document.querySelectorAll("[data-primary-navigation-link]")) {
    link.addEventListener("click", () => closeAllMenus());
  }

  document.addEventListener("apd:close-nav-menus", closeAllMenus);

  document.addEventListener("click", (event) => {
    if (!rootItems.some((item) => item.contains(event.target))) {
      closeAllMenus();
    }
  });

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && openRootItem) {
      const rootBtn = openRootItem.querySelector(":scope > [data-nav-dropdown-trigger]");
      closeAllMenus();
      rootBtn?.focus();
    }
  });

  window.addEventListener(
    "resize",
    () => {
      document.querySelectorAll(".nav-submenu.open").forEach((submenu) => {
        positionSubmenu(submenu, Number(submenu.dataset.depth || 1));
      });
    },
    { passive: true },
  );

  // Mobile modal navigation sidebar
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
    closeAllMenus();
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