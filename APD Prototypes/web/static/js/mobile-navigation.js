/**
 * Enhances the mobile primary navigation as a modal side panel. Native dialog
 * behavior supplies focus containment and Escape handling.
 */
(() => {
  "use strict";

  const desktopMenus = Array.from(
    document.querySelectorAll("[data-primary-navigation-menu]"),
  );

  const closeDesktopMenus = (except) => {
    for (const menu of desktopMenus) {
      if (menu !== except) {
        menu.open = false;
      }
    }
  };

  for (const menu of desktopMenus) {
    menu.querySelector(":scope > summary")?.addEventListener("click", () => {
      closeDesktopMenus(menu);
    });
  }

  for (const link of document.querySelectorAll("[data-primary-navigation-link]")) {
    link.addEventListener("click", () => closeDesktopMenus());
  }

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