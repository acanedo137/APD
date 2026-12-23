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
    const cycle = document.querySelector("[data-theme-toggle]");
    const darker = document.querySelector("[data-theme-darker]");
    const lighter = document.querySelector("[data-theme-lighter]");
    const icon = document.querySelector("[data-theme-icon]");

    if (!cycle) return;

    const setTheme = (theme) => {
      const index = themes.indexOf(theme);
      const normalized = index >= 0 ? theme : "dark";
      const label = normalized.charAt(0).toUpperCase() + normalized.slice(1);
      root.dataset.theme = normalized;
      cycle.setAttribute("aria-pressed", String(normalized !== "dark"));
      cycle.setAttribute("aria-label", `Theme: ${label}. Click to cycle theme.`);
      cycle.setAttribute("title", `Theme: ${label} (click to cycle)`);
      if (icon) icon.src = `/static/images/brand/${label}.png`;
      if (darker) darker.disabled = normalized === themes[0];
      if (lighter) lighter.disabled = normalized === themes[themes.length - 1];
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
    cycle.addEventListener("click", () => stepTheme(root.dataset.theme === "light" ? -2 : 1));
    darker?.addEventListener("click", () => stepTheme(-1));
    lighter?.addEventListener("click", () => stepTheme(1));
  });
})();
