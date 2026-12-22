/**
 * Pure state and formatting helpers for the integrated PDF viewer.
 *
 * Kept free of DOM and pdf.js runtime dependencies so Node's built-in test
 * runner can verify query normalization, URL synchronization, zoom mapping,
 * find status formatting, and keyboard Escape precedence without a browser or
 * npm packages.
 */

export const MIN_ZOOM = 0.5;
export const MAX_ZOOM = 3;
export const ZOOM_STEP = 0.25;
export const MAX_FIND_CODE_POINTS = 200;

// Mirrors pdf.js FindState values from web/pdf_viewer.mjs.
export const FIND_STATE = Object.freeze({
  FOUND: 0,
  NOT_FOUND: 1,
  WRAPPED: 2,
  PENDING: 3,
});

/**
 * Collapses Unicode whitespace and caps a find query at MAX_FIND_CODE_POINTS
 * Unicode code points, matching the server's `NormalizePDFFindQuery` contract.
 */
export function normalizeFindQuery(raw) {
  const collapsed = String(raw ?? "").trim().replace(/\s+/g, " ");
  if (!collapsed) return "";
  const codePoints = Array.from(collapsed);
  if (codePoints.length > MAX_FIND_CODE_POINTS) {
    return codePoints.slice(0, MAX_FIND_CODE_POINTS).join("").trim();
  }
  return collapsed;
}

/**
 * Parses a strict positive integer 1-based page number, defaulting invalid or
 * malformed values (such as `"12xyz"` or `"1.9"`) to 1.
 */
export function parsePositivePage(raw) {
  const trimmed = String(raw ?? "").trim();
  if (!/^\d+$/.test(trimmed)) return 1;
  const parsed = Number.parseInt(trimmed, 10);
  return Number.isSafeInteger(parsed) && parsed >= 1 ? parsed : 1;
}

/**
 * Updates `page`, `reader`, and/or `find` query parameters while preserving
 * unrelated query parameters and hash fragments. Page <= 1 or non-integer
 * values omit `?page`; blank `find` values omit `?find`.
 */
export function buildViewerURL(currentHref, { page, reader, find } = {}) {
  const url = new URL(currentHref);
  if (page !== undefined) {
    if (!Number.isSafeInteger(page) || page <= 1) {
      url.searchParams.delete("page");
    } else {
      url.searchParams.set("page", String(page));
    }
  }
  if (reader !== undefined) {
    if (reader) {
      url.searchParams.set("reader", "1");
    } else {
      url.searchParams.delete("reader");
    }
  }
  if (find !== undefined) {
    const normalized = normalizeFindQuery(find);
    if (normalized) {
      url.searchParams.set("find", normalized);
    } else {
      url.searchParams.delete("find");
    }
  }
  return `${url.pathname}${url.search}${url.hash}`;
}

/**
 * Clamps a numeric zoom factor to the viewer's supported bounds [0.5, 3].
 */
export function clampZoom(value) {
  if (!Number.isFinite(value)) return 1;
  return Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, value));
}

/**
 * Translates an ArmyPubs zoom control value (`fit-width`, `fit-page`, or a
 * numeric scale string) to a pdf.js `PDFViewer.currentScaleValue` string.
 */
export function toPDFJSScaleValue(uiValue) {
  if (uiValue === "fit-width") return "page-width";
  if (uiValue === "fit-page") return "page-fit";
  const numeric = Number.parseFloat(String(uiValue));
  if (!Number.isFinite(numeric)) return null;
  return String(clampZoom(numeric));
}

/**
 * Translates pdf.js `scalechanging` event values back to ArmyPubs zoom mode
 * (`fit-width`, `fit-page`, or `custom`) and numeric scale.
 */
export function fromPDFJSScaleValue(presetValue, numericScale) {
  const scale = Number.isFinite(numericScale) ? numericScale : 1;
  if (presetValue === "page-width") {
    return { mode: "fit-width", scale };
  }
  if (presetValue === "page-fit") {
    return { mode: "fit-page", scale };
  }
  return { mode: "custom", scale: clampZoom(scale) };
}

/**
 * Steps a numeric zoom scale to the next 25% stop in `direction` (+1 or -1),
 * clamped to [MIN_ZOOM, MAX_ZOOM].
 */
export function stepZoomScale(currentScale, direction) {
  const current = Number.isFinite(currentScale) ? currentScale : 1;
  const nextStop =
    direction > 0
      ? Math.floor((current + 0.001) / ZOOM_STEP) * ZOOM_STEP + ZOOM_STEP
      : Math.ceil((current - 0.001) / ZOOM_STEP) * ZOOM_STEP - ZOOM_STEP;
  return clampZoom(Math.round(nextStop * 100) / 100);
}

/**
 * Formats pdf.js `PDFFindController` state and match counts into status text,
 * empty/not-found flag, and Previous/Next button disabled state.
 */
export function formatFindState({ query, state, matchesCount, previous = false } = {}) {
  if (!normalizeFindQuery(query)) {
    return { text: "", empty: false, controlsDisabled: true };
  }

  const rawCurrent = Number(matchesCount?.current);
  const rawTotal = Number(matchesCount?.total);
  const total = Number.isInteger(rawTotal) && rawTotal > 0 ? rawTotal : 0;
  const current =
    Number.isInteger(rawCurrent) && rawCurrent >= 1 && rawCurrent <= total ? rawCurrent : 0;

  if (state === FIND_STATE.PENDING) {
    if (total > 0 && current >= 1) {
      return {
        text: `${current} of ${total}`,
        empty: false,
        controlsDisabled: false,
      };
    }
    return { text: "Searching…", empty: false, controlsDisabled: true };
  }

  if (state === FIND_STATE.NOT_FOUND || total < 1 || current < 1) {
    return { text: "Phrase not found", empty: true, controlsDisabled: true };
  }

  if (state === FIND_STATE.WRAPPED) {
    const wrapLabel = previous
      ? "Reached top, wrapped to bottom"
      : "Reached bottom, wrapped to top";
    return {
      text: `${current} of ${total} (${wrapLabel})`,
      empty: false,
      controlsDisabled: false,
    };
  }

  return {
    text: `${current} of ${total}`,
    empty: false,
    controlsDisabled: false,
  };
}

/**
 * Resolves which overlay or mode Escape should close first:
 * fullscreen -> find (when open and focus is inside find or outline is closed) -> outline.
 */
export function resolveEscapeTarget({
  fullscreenActive = false,
  findOpen = false,
  focusInFind = false,
  outlineOpen = false,
} = {}) {
  if (fullscreenActive) return "fullscreen";
  if (findOpen && (focusInFind || !outlineOpen)) return "find";
  if (outlineOpen) return "outline";
  return null;
}
