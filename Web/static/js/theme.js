(() => {
  const root = document.documentElement;
  let savedTheme = "dark";

  try {
    savedTheme = localStorage.getItem("apd-theme") || "dark";
  } catch {
    // The default theme remains usable when storage is unavailable.
  }

  root.dataset.theme = savedTheme === "light" ? "light" : "dark";

  document.addEventListener("DOMContentLoaded", () => {
    const toggle = document.querySelector("[data-theme-toggle]");

    if (!toggle) {
      return;
    }

    const setTheme = (theme) => {
      root.dataset.theme = theme;
      const light = theme === "light";
      toggle.setAttribute("aria-pressed", String(light));
      toggle.setAttribute("aria-label", `Switch to ${light ? "dark" : "light"} theme`);
    };

    setTheme(root.dataset.theme);

    toggle.addEventListener("click", () => {
      const theme = root.dataset.theme === "light" ? "dark" : "light";
      setTheme(theme);
      try {
        localStorage.setItem("apd-theme", theme);
      } catch {
        // Theme selection still works for this page when storage is unavailable.
      }
    });
  });
})();
