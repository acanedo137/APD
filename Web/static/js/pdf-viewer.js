/**
 * Client-side controller for the integrated PDF publication viewer.
 *
 * Uses vendored PDF.js (`pdf.min.mjs` + `pdf_viewer.mjs`: EventBus,
 * PDFLinkService, PDFFindController, PDFViewer) inside ArmyPubs's server-
 * rendered shell to provide lazy page rendering, aligned selectable text
 * layers, embedded PDF outline navigation, `?page=N` / `?reader=1` / `?find=`
 * URL synchronization, and accessible in-document find.
 *
 * Required server-rendered attributes on `[data-pdf-viewer]`:
 * - `data-source`: same-origin inline PDF endpoint (never an external URL or
 *   raw storage blob key).
 * - `data-worker`: same-origin vendored pdf.js worker module URL.
 * - `data-initial-page`: validated 1-based initial page number from `?page=`.
 * - `data-initial-find`: optional normalized initial search query from `?find=`.
 */
import * as pdfjsLib from "/static/vendor/pdfjs/pdf.min.mjs?v=6.5.438";
import * as pdfjsViewer from "/static/vendor/pdfjs/pdf_viewer.mjs?v=6.5.438";
import {
  FIND_STATE,
  MAX_ZOOM,
  MIN_ZOOM,
  buildViewerURL,
  formatFindState,
  fromPDFJSScaleValue,
  normalizeFindQuery,
  parsePositivePage,
  resolveEscapeTarget,
  stepZoomScale,
  toPDFJSScaleValue,
} from "./pdf-viewer-state.js";

const OUTLINE_RESOLUTION_CONCURRENCY = 8;
const root = document.querySelector("[data-pdf-viewer]");

if (root) {
  pdfjsLib.GlobalWorkerOptions.workerSrc = root.dataset.worker;

  const pagesList = root.querySelector("[data-pdf-pages-list]");
  const documentPane = root.querySelector("[data-pdf-document]");
  const status = root.querySelector("[data-pdf-status]");
  const pageInput = root.querySelector("[data-pdf-page]");
  const pageCount = root.querySelector("[data-pdf-pages]");
  const zoomSelect = root.querySelector("[data-pdf-zoom-select]");
  const previous = root.querySelector("[data-pdf-previous]");
  const next = root.querySelector("[data-pdf-next]");
  const zoomOut = root.querySelector("[data-pdf-zoom-out]");
  const zoomIn = root.querySelector("[data-pdf-zoom-in]");
  const contents = root.querySelector("[data-pdf-contents]");
  const contentsClose = root.querySelector("[data-pdf-contents-close]");
  const outline = root.querySelector("[data-pdf-outline]");
  const outlineStatus = root.querySelector("[data-pdf-outline-status]");
  const outlineList = root.querySelector("[data-pdf-outline-list]");
  const readerMode = root.querySelector("[data-pdf-reader-mode]");
  const fullscreen = root.querySelector("[data-pdf-fullscreen]");
  const fullscreenHint = root.querySelector("[data-pdf-fullscreen-hint]");
  const findOpen = root.querySelector("[data-pdf-find-open]");
  const findBar = root.querySelector("[data-pdf-find]");
  const findInput = root.querySelector("[data-pdf-find-input]");
  const findPrevious = root.querySelector("[data-pdf-find-previous]");
  const findNext = root.querySelector("[data-pdf-find-next]");
  const findCase = root.querySelector("[data-pdf-find-case]");
  const findWholeWord = root.querySelector("[data-pdf-find-whole-word]");
  const findStatus = root.querySelector("[data-pdf-find-status]");
  const findClose = root.querySelector("[data-pdf-find-close]");
  const mobileViewport = window.matchMedia("(max-width: 48rem)");

  const initialURL = new URL(window.location.href);
  let pdf = null;
  let pageNumber = parsePositivePage(
    initialURL.searchParams.get("page") ?? root.dataset.initialPage,
  );
  const initialFind = normalizeFindQuery(
    root.dataset.initialFind ?? initialURL.searchParams.get("find") ?? "",
  );
  let zoomMode = "fit-width";
  let currentScale = 1;
  let urlSyncTimer = 0;
  let resizeTimer = 0;
  let findDebounceTimer = 0;
  let lastPaneWidth = 0;
  let lastPaneHeight = 0;
  let activeFindQuery = "";
  let lastFindState = FIND_STATE.FOUND;
  let lastFindPrevious = false;
  let lastFindMatchesCount = { current: 0, total: 0 };
  const outlineButtons = [];
  // Tracks an explicitly clicked bookmark so sibling entries on the same page
  // stay highlighted until scroll or another navigation changes pages.
  let selectedOutlineEntry = null;

  // Hidden option reused to display intermediate +/- zoom percentages (such as
  // 175%) that are not listed among the preset <select> choices.
  const customZoomOption = document.createElement("option");
  customZoomOption.hidden = true;
  zoomSelect.append(customZoomOption);

  const eventBus = new pdfjsViewer.EventBus();
  const linkService = new pdfjsViewer.PDFLinkService({
    eventBus,
    externalLinkTarget: pdfjsViewer.LinkTarget.BLANK,
    externalLinkRel: "noopener noreferrer",
  });
  class PaneFindController extends pdfjsViewer.PDFFindController {
    scrollMatchIntoView({ element, pageIndex, matchIndex }) {
      if (
        !this._scrollMatches || !element || pageIndex !== this.selected.pageIdx ||
        matchIndex !== this.selected.matchIdx
      ) return;
      this._scrollMatches = false;
      // Scroll only the document pane; scrollIntoView also scrolls its ancestors.
      const pane = documentPane.getBoundingClientRect();
      const highlight = element.getBoundingClientRect();
      documentPane.scrollBy({
        top: highlight.top - pane.top - 50,
        left: highlight.left - pane.left - documentPane.clientWidth / 2,
        behavior: "instant",
      });
    }
  }
  const findController = new PaneFindController({
    linkService,
    eventBus,
    updateMatchesCountOnProgress: true,
  });
  const pdfViewer = new pdfjsViewer.PDFViewer({
    container: documentPane,
    viewer: pagesList,
    eventBus,
    linkService,
    findController,
    textLayerMode: 1,
    annotationMode: pdfjsLib.AnnotationMode.ENABLE,
    annotationEditorMode: pdfjsLib.AnnotationEditorType.DISABLE,
    removePageBorders: false,
  });
  linkService.setViewer(pdfViewer);

  const replaceURL = (updates) => {
    const nextURL = buildViewerURL(window.location.href, updates);
    const currentURL = `${window.location.pathname}${window.location.search}${window.location.hash}`;
    if (nextURL !== currentURL) {
      window.history.replaceState(null, "", nextURL);
    }
  };

  // Keep the address bar shareable via `?page=N` using replaceState so
  // scrolling does not flood browser history.
  const syncPageURL = (page, immediate = false) => {
    const apply = () => {
      urlSyncTimer = 0;
      replaceURL({ page });
    };

    if (urlSyncTimer) {
      window.clearTimeout(urlSyncTimer);
      urlSyncTimer = 0;
    }
    if (immediate) {
      apply();
    } else {
      urlSyncTimer = window.setTimeout(apply, 120);
    }
  };

  const setStatus = (message, { error = false, visible = false } = {}) => {
    status.textContent = message;
    status.classList.toggle("pdf-viewer-status-error", error);
    status.classList.toggle("pdf-viewer-status-sr", !visible && !error);
  };

  const syncOutlineCurrent = () => {
    let active = null;
    if (selectedOutlineEntry && selectedOutlineEntry.page === pageNumber) {
      active = selectedOutlineEntry;
    } else {
      selectedOutlineEntry = null;
      for (const entry of outlineButtons) {
        if (entry.page <= pageNumber && (!active || entry.page >= active.page)) {
          active = entry;
        }
      }
    }
    for (const entry of outlineButtons) {
      if (entry === active) {
        entry.button.setAttribute("aria-current", "page");
      } else {
        entry.button.removeAttribute("aria-current");
      }
    }
  };

  const syncZoomSelect = () => {
    if (zoomMode === "fit-width" || zoomMode === "fit-page") {
      customZoomOption.hidden = true;
      zoomSelect.value = zoomMode;
      return;
    }
    const matching = [...zoomSelect.options].find(
      (option) =>
        option !== customZoomOption &&
        Math.abs(Number.parseFloat(option.value) - currentScale) < 0.005,
    );
    if (matching) {
      customZoomOption.hidden = true;
      zoomSelect.value = matching.value;
    } else {
      customZoomOption.value = String(currentScale);
      customZoomOption.textContent = `${Math.round(currentScale * 100)}%`;
      customZoomOption.hidden = false;
      zoomSelect.value = customZoomOption.value;
    }
  };

  const syncControls = () => {
    const pages = pdf?.numPages ?? 1;
    if (document.activeElement !== pageInput) {
      pageInput.value = String(pageNumber);
    }
    pageInput.max = String(pages);
    pageInput.disabled = !pdf;
    previous.disabled = !pdf || pageNumber <= 1;
    next.disabled = !pdf || pageNumber >= pages;
    zoomOut.disabled = !pdf || currentScale <= MIN_ZOOM + 0.001;
    zoomIn.disabled = !pdf || currentScale >= MAX_ZOOM - 0.001;
    zoomSelect.disabled = !pdf;
    if (findOpen) findOpen.disabled = !pdf;
    syncZoomSelect();
    syncOutlineCurrent();
  };

  const applyFindStatus = (query, state, matchesCount, findPreviousFlag = false) => {
    if (!findStatus || !findPrevious || !findNext) return;
    const formatted = formatFindState({
      query,
      state,
      matchesCount,
      previous: findPreviousFlag,
    });
    findStatus.textContent = formatted.text;
    findStatus.classList.toggle("pdf-viewer-find-status-empty", formatted.empty);
    findPrevious.disabled = !pdf || formatted.controlsDisabled;
    findNext.disabled = !pdf || formatted.controlsDisabled;
  };

  const clearFindDebounce = () => {
    if (findDebounceTimer) {
      window.clearTimeout(findDebounceTimer);
      findDebounceTimer = 0;
    }
  };

  const clearFindHighlights = ({ syncURL = true } = {}) => {
    clearFindDebounce();
    activeFindQuery = "";
    lastFindState = FIND_STATE.FOUND;
    lastFindPrevious = false;
    lastFindMatchesCount = { current: 0, total: 0 };
    applyFindStatus("", FIND_STATE.FOUND, lastFindMatchesCount, false);
    if (syncURL) {
      replaceURL({ find: "" });
    }
    if (pdf) {
      eventBus.dispatch("findbarclose", { source: findBar });
    }
  };

  const dispatchFind = (type, { findPrevious: findPrev = false } = {}) => {
    if (!pdf || !findInput) return;
    const query = normalizeFindQuery(findInput.value);
    if (!query) {
      clearFindHighlights({ syncURL: true });
      return;
    }
    activeFindQuery = query;
    replaceURL({ find: query });
    eventBus.dispatch("find", {
      source: findBar,
      type,
      query,
      caseSensitive: Boolean(findCase?.checked),
      entireWord: Boolean(findWholeWord?.checked),
      highlightAll: true,
      findPrevious: findPrev,
    });
  };

  const setFindOpen = (open, { focus = false, restoreFocus = false, syncURL = true } = {}) => {
    if (!findBar || !findOpen) return;
    if (open && !pdf) return;
    findBar.hidden = !open;
    findOpen.setAttribute("aria-expanded", String(open));
    if (open) {
      if (focus && findInput) {
        findInput.focus();
        findInput.select();
      }
      const query = normalizeFindQuery(findInput?.value);
      if (pdf && query && activeFindQuery !== query) {
        dispatchFind("find", { findPrevious: false });
      }
    } else {
      clearFindHighlights({ syncURL });
      if (restoreFocus && !findOpen.disabled) {
        findOpen.focus();
      }
    }
  };

  const goToPage = (value, { immediateURL = true, focusDocument = false } = {}) => {
    if (!pdf) return;
    const trimmed = String(value ?? "").trim();
    if (!/^\d+$/.test(trimmed)) {
      pageInput.value = String(pageNumber);
      return;
    }
    const requested = Number.parseInt(trimmed, 10);
    if (!Number.isSafeInteger(requested) || requested < 1) {
      pageInput.value = String(pageNumber);
      return;
    }
    const clamped = Math.min(pdf.numPages, Math.max(1, requested));
    selectedOutlineEntry = null;
    pageNumber = clamped;
    pdfViewer.currentPageNumber = clamped;
    syncControls();
    syncPageURL(pageNumber, immediateURL);
    setStatus(`Page ${pageNumber} of ${pdf.numPages}`);
    if (focusDocument) {
      documentPane.focus();
    }
  };

  const applyZoom = (uiValue) => {
    if (!pdf) return;
    const mapped = toPDFJSScaleValue(uiValue);
    if (!mapped) return;
    if (uiValue === "fit-width" || uiValue === "fit-page") {
      zoomMode = uiValue;
    } else {
      zoomMode = "custom";
    }
    pdfViewer.currentScaleValue = mapped;
    lastPaneWidth = documentPane.clientWidth;
    lastPaneHeight = documentPane.clientHeight;
  };

  const stepZoom = (direction) => {
    if (!pdf) return;
    const nextScale = stepZoomScale(currentScale, direction);
    zoomMode = "custom";
    pdfViewer.currentScaleValue = String(nextScale);
  };

  // Hide the toolbar Contents trigger while the outline panel is open (the
  // panel renders its own Close control) to keep chrome minimal; moveFocus is
  // false on initial desktop load so opening a PDF does not steal page focus.
  const setContentsOpen = (open, moveFocus = false) => {
    outline.hidden = !open;
    contents.hidden = open;
    contents.setAttribute("aria-expanded", String(open));
    root.classList.toggle("pdf-viewer-contents-open", open);
    if (open && moveFocus) outline.querySelector("button")?.focus();
  };

  const setReaderMode = (enabled, updateURL = true) => {
    document.body.classList.toggle("pdf-reader-mode", enabled);
    readerMode.textContent = enabled ? "Exit reader view" : "Reader view";
    readerMode.setAttribute("aria-pressed", String(enabled));
    if (updateURL) {
      replaceURL({ reader: enabled });
    }
  };

  const setViewerUnavailable = () => {
    pdf = null;
    setFindOpen(false, { syncURL: false });
    setReaderMode(false, false);
    if (document.fullscreenElement === root) {
      document.exitFullscreen().catch(() => {});
    }
    setContentsOpen(false);
    contents.disabled = true;
    contents.hidden = true;
    readerMode.disabled = true;
    if (fullscreen) fullscreen.disabled = true;
    syncControls();
    setStatus("This PDF could not be opened. Download the PDF to continue.", {
      error: true,
      visible: true,
    });
    outlineStatus.textContent = "Contents unavailable.";
    status.tabIndex = -1;
    status.focus();
  };

  readerMode.addEventListener("click", () => {
    if (!pdf) return;
    setReaderMode(readerMode.getAttribute("aria-pressed") !== "true");
  });
  setReaderMode(initialURL.searchParams.get("reader") === "1", false);

  if (fullscreen && document.fullscreenEnabled) {
    fullscreen.hidden = false;
    const syncFullscreen = () => {
      const expanded = document.fullscreenElement === root;
      fullscreen.textContent = expanded ? "Exit full screen" : "Full screen";
      fullscreen.setAttribute("aria-pressed", String(expanded));
      if (fullscreenHint) fullscreenHint.hidden = !expanded;
    };
    fullscreen.addEventListener("click", async () => {
      if (!pdf) return;
      try {
        if (document.fullscreenElement === root) {
          await document.exitFullscreen();
        } else {
          await root.requestFullscreen();
        }
      } catch {
        syncFullscreen();
      }
    });
    document.addEventListener("fullscreenchange", syncFullscreen);
  }

  const resolveOutlinePage = async (destination) => {
    const resolved =
      typeof destination === "string" ? await pdf.getDestination(destination) : destination;
    if (!Array.isArray(resolved) || resolved[0] == null) return null;
    const reference = resolved[0];
    return Number.isInteger(reference) ? reference + 1 : (await pdf.getPageIndex(reference)) + 1;
  };

  const collectOutlineDestItems = (items, result = []) => {
    for (const item of items) {
      if (item.dest) result.push(item);
      if (item.items?.length) collectOutlineDestItems(item.items, result);
    }
    return result;
  };

  const resolveOutlinePages = async (items, concurrency = OUTLINE_RESOLUTION_CONCURRENCY) => {
    const destItems = collectOutlineDestItems(items);
    const pageByItem = new Map();
    if (!destItems.length) return pageByItem;

    let cursor = 0;
    const workerCount = Math.min(concurrency, destItems.length);
    const workers = Array.from({ length: workerCount }, async () => {
      while (cursor < destItems.length) {
        const item = destItems[cursor++];
        try {
          const targetPage = await resolveOutlinePage(item.dest);
          if (targetPage) pageByItem.set(item, targetPage);
        } catch {
          // Skip unresolvable destinations while preserving remaining bookmarks.
        }
      }
    });
    await Promise.all(workers);
    return pageByItem;
  };

  const renderOutlineList = (items, pageByItem) => {
    const list = document.createElement("ul");
    for (const item of items) {
      const targetPage = pageByItem.get(item) ?? null;
      const children = item.items?.length ? renderOutlineList(item.items, pageByItem) : null;
      if (!targetPage && !children?.childElementCount) continue;
      const row = document.createElement("li");
      if (targetPage) {
        const button = document.createElement("button");
        button.type = "button";
        button.textContent = item.title?.trim() || `Page ${targetPage}`;
        const entry = { button, page: targetPage };
        outlineButtons.push(entry);
        button.addEventListener("click", async () => {
          selectedOutlineEntry = entry;
          try {
            await linkService.goToDestination(item.dest);
          } catch {
            goToPage(targetPage, { immediateURL: true });
          }
          pageNumber = pdfViewer.currentPageNumber;
          syncControls();
          syncPageURL(pageNumber, true);
          if (mobileViewport.matches) setContentsOpen(false);
          documentPane.focus();
        });
        row.append(button);
      } else {
        const label = document.createElement("span");
        label.textContent = item.title?.trim() || "Section";
        row.append(label);
      }
      if (children?.childElementCount) row.append(children);
      list.append(row);
    }
    return list;
  };

  const buildOutline = async (items) => {
    const pageByItem = await resolveOutlinePages(items);
    return renderOutlineList(items, pageByItem);
  };

  eventBus.on("pagesinit", () => {
    pdfViewer.currentScaleValue = toPDFJSScaleValue(zoomMode);
    currentScale = pdfViewer.currentScale;
    lastPaneWidth = documentPane.clientWidth;
    lastPaneHeight = documentPane.clientHeight;
    pageNumber = Math.min(pdf.numPages, Math.max(1, pageNumber));
    if (pageNumber > 1) {
      pdfViewer.currentPageNumber = pageNumber;
    }
    syncControls();
    setStatus(`Page ${pageNumber} of ${pdf.numPages}`);

    if (initialFind && findInput) {
      findInput.value = initialFind;
      setFindOpen(true, { focus: false });
    }
  });

  eventBus.on("pagechanging", (event) => {
    if (!pdf) return;
    if (event.pageNumber !== pageNumber) {
      pageNumber = event.pageNumber;
      if (selectedOutlineEntry && selectedOutlineEntry.page !== pageNumber) {
        selectedOutlineEntry = null;
      }
      syncControls();
      syncPageURL(pageNumber, false);
      setStatus(`Page ${pageNumber} of ${pdf.numPages}`);
    }
  });

  eventBus.on("scalechanging", (event) => {
    const mapped = fromPDFJSScaleValue(event.presetValue, event.scale);
    zoomMode = mapped.mode;
    currentScale = mapped.scale;
    syncControls();
  });

  eventBus.on("updatefindmatchescount", (event) => {
    if (!findBar || findBar.hidden || !normalizeFindQuery(findInput?.value)) {
      return;
    }
    lastFindMatchesCount = event.matchesCount ?? { current: 0, total: 0 };
    applyFindStatus(findInput.value, lastFindState, lastFindMatchesCount, lastFindPrevious);
  });

  eventBus.on("updatefindcontrolstate", (event) => {
    if (!findBar || findBar.hidden || !normalizeFindQuery(findInput?.value)) {
      return;
    }
    lastFindState = event.state;
    lastFindPrevious = Boolean(event.previous);
    lastFindMatchesCount = event.matchesCount ?? { current: 0, total: 0 };
    applyFindStatus(findInput.value, lastFindState, lastFindMatchesCount, lastFindPrevious);
  });

  previous.addEventListener("click", () => goToPage(pageNumber - 1));
  next.addEventListener("click", () => goToPage(pageNumber + 1));
  pageInput.addEventListener("change", () => goToPage(pageInput.value));
  zoomOut.addEventListener("click", () => stepZoom(-1));
  zoomSelect.addEventListener("change", () => applyZoom(zoomSelect.value));
  zoomIn.addEventListener("click", () => stepZoom(1));
  contents.addEventListener("click", () => {
    if (!pdf) return;
    setContentsOpen(true, true);
  });
  contentsClose.addEventListener("click", () => {
    setContentsOpen(false);
    if (!contents.hidden && !contents.disabled) contents.focus();
  });

  if (findOpen && findBar && findInput) {
    findOpen.addEventListener("click", () => {
      setFindOpen(findBar.hidden, { focus: true, restoreFocus: true });
    });

    findClose?.addEventListener("click", () => {
      setFindOpen(false, { restoreFocus: true });
    });

    findInput.addEventListener("input", () => {
      clearFindDebounce();
      const query = normalizeFindQuery(findInput.value);
      if (!query) {
        clearFindHighlights({ syncURL: true });
        return;
      }
      findDebounceTimer = window.setTimeout(() => {
        findDebounceTimer = 0;
        dispatchFind("find", { findPrevious: false });
      }, 150);
    });

    findInput.addEventListener("keydown", (event) => {
      if (event.key !== "Enter") return;
      event.preventDefault();
      clearFindDebounce();
      const query = normalizeFindQuery(findInput.value);
      if (!query) return;
      if (query !== activeFindQuery) {
        dispatchFind("find", { findPrevious: event.shiftKey });
      } else {
        dispatchFind("again", { findPrevious: event.shiftKey });
      }
    });

    findPrevious?.addEventListener("click", () => {
      clearFindDebounce();
      if (!normalizeFindQuery(findInput.value)) return;
      dispatchFind("again", { findPrevious: true });
    });

    findNext?.addEventListener("click", () => {
      clearFindDebounce();
      if (!normalizeFindQuery(findInput.value)) return;
      dispatchFind("again", { findPrevious: false });
    });

    findCase?.addEventListener("change", () => {
      clearFindDebounce();
      if (!normalizeFindQuery(findInput.value)) return;
      dispatchFind("casesensitivitychange", { findPrevious: false });
    });

    findWholeWord?.addEventListener("change", () => {
      clearFindDebounce();
      if (!normalizeFindQuery(findInput.value)) return;
      dispatchFind("entirewordchange", { findPrevious: false });
    });
  }

  document.addEventListener("keydown", (event) => {
    const keyLower = event.key.toLowerCase();
    if ((event.ctrlKey || event.metaKey) && !event.altKey && keyLower === "f") {
      if (!pdf) return;
      event.preventDefault();
      setFindOpen(true, { focus: true });
      return;
    }

    if (event.key === "F3") {
      if (!pdf) return;
      event.preventDefault();
      if (!normalizeFindQuery(findInput?.value)) {
        setFindOpen(true, { focus: true });
        return;
      }
      clearFindDebounce();
      if (findBar?.hidden) {
        setFindOpen(true, { focus: false });
      }
      dispatchFind("again", { findPrevious: event.shiftKey });
      return;
    }

    if (event.key === "Escape") {
      const target = resolveEscapeTarget({
        fullscreenActive: document.fullscreenElement === root,
        findOpen: Boolean(findBar && !findBar.hidden),
        focusInFind: Boolean(findBar && findBar.contains(document.activeElement)),
        outlineOpen: !outline.hidden,
      });
      if (target === "fullscreen") {
        document.exitFullscreen();
      } else if (target === "find") {
        setFindOpen(false, { restoreFocus: true });
      } else if (target === "outline") {
        setContentsOpen(false);
        if (!contents.hidden && !contents.disabled) contents.focus();
      }
    }
  });

  if (typeof ResizeObserver === "function") {
    const resizeObserver = new ResizeObserver(() => {
      if (!pdf || (zoomMode !== "fit-width" && zoomMode !== "fit-page")) return;
      const width = documentPane.clientWidth;
      const height = documentPane.clientHeight;
      if (
        Math.abs(width - lastPaneWidth) < 4 &&
        (zoomMode !== "fit-page" || Math.abs(height - lastPaneHeight) < 4)
      ) {
        return;
      }
      lastPaneWidth = width;
      lastPaneHeight = height;
      if (resizeTimer) window.clearTimeout(resizeTimer);
      resizeTimer = window.setTimeout(() => {
        resizeTimer = 0;
        if (pdf && (zoomMode === "fit-width" || zoomMode === "fit-page")) {
          pdfViewer.currentScaleValue = toPDFJSScaleValue(zoomMode);
        }
      }, 120);
    });
    resizeObserver.observe(documentPane);
  }

  setContentsOpen(!mobileViewport.matches);
  setStatus("Loading PDF…", { visible: true });
  syncControls();

  try {
    pdf = await pdfjsLib.getDocument({ url: root.dataset.source, enableXfa: false }).promise;
    pageCount.textContent = String(pdf.numPages);
    pdfViewer.setDocument(pdf);
    linkService.setDocument(pdf, null);
  } catch {
    setViewerUnavailable();
  }

  if (pdf) {
    try {
      const items = await pdf.getOutline();
      const list = items?.length ? await buildOutline(items) : null;
      if (list?.childElementCount) {
        outlineList.replaceChildren(list);
        outlineStatus.remove();
        syncOutlineCurrent();
      } else {
        outlineStatus.textContent = "Contents unavailable for this PDF.";
      }
    } catch {
      outlineStatus.textContent = "Contents unavailable for this PDF.";
    }
  }
}
