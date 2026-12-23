(() => {
  "use strict";

  const THEMES = {
    dark: { label: "Dark", icon: "/static/images/brand/Dark.png" },
    mid: { label: "Mid", icon: "/static/images/brand/Mid.png" },
    light: { label: "Light", icon: "/static/images/brand/Light.png" },
  };
  const ORDER = ["dark", "mid", "light"];
  const STORAGE_KEY = "apd-theme";

  const root = document.documentElement;

  const readSavedTheme = () => {
    try {
      const saved = localStorage.getItem(STORAGE_KEY) || "dark";
      return ORDER.includes(saved) ? saved : "dark";
    } catch {
      return "dark";
    }
  };

  const persistTheme = (theme) => {
    try {
      localStorage.setItem(STORAGE_KEY, theme);
    } catch {
      // Theme selection still works for this page when storage is unavailable.
    }
  };

  // Apply before first paint to avoid a flash of the wrong theme.
  root.dataset.theme = readSavedTheme();

  document.addEventListener("DOMContentLoaded", () => {
    const darkerBtn = document.querySelector("[data-theme-step='darker'], #theme-darker");
    const lighterBtn = document.querySelector("[data-theme-step='lighter'], #theme-lighter");
    const cycleBtn = document.querySelector("[data-theme-toggle], #theme-cycle");
    const iconImg = document.querySelector("[data-theme-icon], #theme-icon-img");

    const applyTheme = (theme) => {
      const validTheme = ORDER.includes(theme) ? theme : "dark";
      const idx = ORDER.indexOf(validTheme);
      const cfg = THEMES[validTheme];

      root.dataset.theme = validTheme;
      persistTheme(validTheme);

      if (iconImg instanceof HTMLImageElement) {
        iconImg.src = cfg.icon;
      }
      if (cycleBtn) {
        cycleBtn.setAttribute("aria-pressed", String(validTheme !== "dark"));
        cycleBtn.setAttribute(
          "aria-label",
          `Theme: ${cfg.label}. Click to cycle theme.`,
        );
        cycleBtn.setAttribute(
          "title",
          `Theme: ${cfg.label} (click to cycle)`,
        );
      }
      if (darkerBtn instanceof HTMLButtonElement) {
        darkerBtn.disabled = idx === 0;
      }
      if (lighterBtn instanceof HTMLButtonElement) {
        lighterBtn.disabled = idx === ORDER.length - 1;
      }
    };

    applyTheme(root.dataset.theme);

    darkerBtn?.addEventListener("click", () => {
      const idx = ORDER.indexOf(root.dataset.theme || "dark");
      if (idx > 0) {
        applyTheme(ORDER[idx - 1]);
      }
    });

    lighterBtn?.addEventListener("click", () => {
      const idx = ORDER.indexOf(root.dataset.theme || "dark");
      if (idx >= 0 && idx < ORDER.length - 1) {
        applyTheme(ORDER[idx + 1]);
      }
    });

    cycleBtn?.addEventListener("click", () => {
      const idx = ORDER.indexOf(root.dataset.theme || "dark");
      const current = idx >= 0 ? idx : 0;
      applyTheme(ORDER[(current + 1) % ORDER.length]);
    });
  });
})();