(() => {
  const root = document.documentElement;
  const themes = ["dark", "mid", "light"];
  let savedTheme = "dark";
  try {
    savedTheme = localStorage.getItem("apd-theme") || "dark";
  } catch {
    // The default theme remains usable when storage is unavailable.
  }
  root.dataset.theme = themes.includes(savedTheme) ? savedTheme : "dark";

  document.addEventListener("DOMContentLoaded", () => {
    const cycles = [...document.querySelectorAll("[data-theme-toggle]")];
    const darkers = [...document.querySelectorAll("[data-theme-darker]")];
    const lighters = [...document.querySelectorAll("[data-theme-lighter]")];
    const icons = [...document.querySelectorAll("[data-theme-icon]")];
    if (cycles.length === 0) return;

    const setTheme = (theme) => {
      const index = themes.indexOf(theme);
      const normalized = index >= 0 ? theme : "dark";
      const label = normalized.charAt(0).toUpperCase() + normalized.slice(1);
      root.dataset.theme = normalized;

      cycles.forEach((button) => {
        button.setAttribute("aria-pressed", String(normalized !== "dark"));
        button.setAttribute("aria-label", `Theme: ${label}. Click to cycle theme.`);
        button.setAttribute("title", `Theme: ${label} (click to cycle)`);
      });
      icons.forEach((img) => {
        img.src = `/static/images/brand/${label}.png`;
      });
      darkers.forEach((button) => {
        button.disabled = normalized === themes[0];
      });
      lighters.forEach((button) => {
        button.disabled = normalized === themes[themes.length - 1];
      });

      try {
        localStorage.setItem("apd-theme", normalized);
      } catch {
        // Theme selection still works for this page when storage is unavailable.
      }
    };

    const stepTheme = (offset) => {
      const current = Math.max(0, themes.indexOf(root.dataset.theme));
      setTheme(themes[Math.max(0, Math.min(themes.length - 1, current + offset))]);
    };

    setTheme(root.dataset.theme);
    cycles.forEach((button) => {
      button.addEventListener("click", () => stepTheme(root.dataset.theme === "light" ? -2 : 1));
    });
    darkers.forEach((button) => {
      button.addEventListener("click", () => stepTheme(-1));
    });
    lighters.forEach((button) => {
      button.addEventListener("click", () => stepTheme(1));
    });
  });
})();