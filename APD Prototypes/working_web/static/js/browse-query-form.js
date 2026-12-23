(() => {
  let focusResultsHeading = false;
  const desktop = window.matchMedia("(min-width: 64rem)");

  const isImplicitDefault = (control) => {
    if (control.dataset.implicitDefault !== undefined) return true;
    if (control instanceof HTMLSelectElement) {
      const selected = control.selectedOptions[0];
      return selected !== undefined && selected.dataset.implicitDefault !== undefined;
    }
    return false;
  };

  const setResultsBusy = (busy) => {
    const results = document.querySelector("#browse-results");
    if (results instanceof HTMLElement) {
      results.setAttribute("aria-busy", busy ? "true" : "false");
    }
  };

  // Clean query parameters for HTMX form submissions without mutating DOM controls.
  document.addEventListener("htmx:configRequest", (event) => {
    const form = event.detail?.elt;
    if (!(form instanceof HTMLFormElement) || !form.matches("form[data-browse-query-form]")) {
      return;
    }

    const params = event.detail.parameters;
    const implicitFields = new Set();
    for (const control of form.elements) {
      if (!(control instanceof HTMLInputElement || control instanceof HTMLSelectElement)) continue;
      if (!control.name || control.disabled) continue;
      if ((control.type === "checkbox" || control.type === "radio") && !control.checked) continue;
      if (isImplicitDefault(control)) {
        implicitFields.add(`${control.name}\u0000${control.value.trim()}`);
      }
    }

    for (const key of Object.keys(params)) {
      const raw = Array.isArray(params[key]) ? params[key] : [params[key]];
      const seen = new Set();
      const cleaned = [];
      for (const item of raw) {
        const value = String(item ?? "").trim();
        if (value === "") continue;
        if (key === "sort" && value === "number") continue;
        if (implicitFields.has(`${key}\u0000${value}`)) continue;
        if (seen.has(value)) continue;
        seen.add(value);
        cleaned.push(value);
      }
      if (cleaned.length === 0) {
        delete params[key];
      } else if (cleaned.length === 1) {
        params[key] = cleaned[0];
      } else {
        params[key] = cleaned;
      }
    }
  });

  // Native non-HTMX form fallback normalization.
  document.addEventListener("submit", (event) => {
    if (event.defaultPrevented) return;
    const form = event.target;
    if (!(form instanceof HTMLFormElement) || !form.matches("form[data-browse-query-form]")) return;

    const disabledControls = [];
    const seen = new Set();
    for (const control of form.elements) {
      if (!(control instanceof HTMLInputElement || control instanceof HTMLSelectElement)) continue;
      if (!control.name || control.disabled || control.type === "submit") continue;
      if ((control.type === "checkbox" || control.type === "radio") && !control.checked) continue;

      const value = control.value.trim();
      const key = `${control.name}\u0000${value}`;
      const sortDefault = control.name === "sort" && value === "number";
      if (value === "" || isImplicitDefault(control) || sortDefault || seen.has(key)) {
        control.disabled = true;
        disabledControls.push(control);
        continue;
      }
      seen.add(key);
    }

    if (disabledControls.length > 0) {
      window.setTimeout(() => {
        disabledControls.forEach((control) => {
          control.disabled = false;
        });
      }, 0);
    }
  });

  // Auto-submit the header Sort selector on change.
  document.addEventListener("change", (event) => {
    const select = event.target;
    if (!(select instanceof HTMLSelectElement)) return;
    const form = select.closest("form[data-browse-sort-form]");
    if (form instanceof HTMLFormElement) {
      form.requestSubmit();
    }
  });

  // Track mobile "Show results" activation so focus moves to results heading after swap.
  document.addEventListener("click", (event) => {
    const target = event.target;
    if (target instanceof Element && target.closest("[data-focus-results]")) {
      focusResultsHeading = true;
    }
  });

  document.addEventListener("htmx:beforeRequest", () => {
    setResultsBusy(true);
  });

  document.addEventListener("htmx:afterRequest", () => {
    setResultsBusy(false);
  });

  document.addEventListener("htmx:responseError", () => {
    setResultsBusy(false);
  });

  document.addEventListener("htmx:afterSwap", (event) => {
    setResultsBusy(false);
    const targetID = event.detail?.target?.id;
    const isBrowseSwap = targetID === "browse-workspace" || targetID === "browse-results";
    if (focusResultsHeading) {
      focusResultsHeading = false;
      if (!desktop.matches) {
        const pane = document.querySelector("[data-browse-filter-pane]");
        if (pane instanceof HTMLDetailsElement) {
          pane.open = false;
        }
      }
      if (isBrowseSwap) {
        window.scrollTo({ top: 0, left: 0, behavior: "auto" });
      }
      const heading = document.querySelector("#browse-results-heading");
      if (heading instanceof HTMLElement) {
        heading.focus({ preventScroll: true });
      }
      return;
    }
    if (isBrowseSwap) {
      window.scrollTo({ top: 0, left: 0, behavior: "auto" });
    }
  });
})();
