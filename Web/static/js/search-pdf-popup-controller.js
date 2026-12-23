/**
 * Controller for the search page PDF citation preview.
 *
 * The server-rendered search page supplies a docked right-hand preview drawer on
 * desktop and a full-screen modal dialog on mobile (at `<= 63.99rem`). It emits
 * `[data-search-shell]`, `[data-search-results]`, `[data-search-pdf-popup]`,
 * citation `[data-citation-trigger]` buttons, and the popup child data attributes
 * queried below. `document`, `window`, and `pdfjsLib` are injectable so the
 * controller can be unit-tested in Node without a browser.
 */
import { parsePositivePage } from "./pdf-viewer-state.js";

// Keep this breakpoint in sync with web/search/search.css.
const MOBILE_OVERLAY_MEDIA = "(max-width: 63.99rem)";
const FOCUSABLE_SELECTOR = "a[href], button:not([disabled]), [tabindex]:not([tabindex='-1'])";
const STAGE_PADDING_X_PX = 24;
const MIN_RENDER_WIDTH_PX = 480;
const FALLBACK_DRAWER_WIDTH_RATIO = 0.44;
const MAX_OUTPUT_SCALE = 4;
const MIN_DPR_FOR_SUPERSAMPLE = 2;
const SUPERSAMPLE_FACTOR = 1.5;
const HIGHLIGHT_PADDING_PX = 2;
const HIGHLIGHT_FILL = "rgba(255, 204, 1, 0.36)";
const HIGHLIGHT_STROKE = "rgba(180, 128, 0, 0.92)";
const HIGHLIGHT_LINE_WIDTH = 1.5;
const HIGHLIGHT_SCROLL_OFFSET_RATIO = 0.35;
const RESIZE_DEBOUNCE_MS = 150;

export function parseSpans(raw) {
  if (!raw) return [];
  try {
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

export function readCitationDataset(button) {
  const { dataset } = button;
  return {
    pubNumber: dataset.pubNumber || "",
    pubTitle: dataset.pubTitle || "",
    heading: dataset.citationHeading || "",
    label: dataset.citationLabel || "",
    pageLabel: dataset.pageLabel || "",
    sourceURL: dataset.pdfSource || "",
    viewerURL: dataset.pdfViewer || "",
    pubURL: dataset.pubUrl || "/browse",
    snippet: dataset.snippet || "",
    pageNumber: parsePositivePage(dataset.pageNumber),
    spans: parseSpans(dataset.spans),
  };
}

export function computeRenderViewport(page, stageWidth, windowWidth, devicePixelRatio) {
  const baseViewport = page.getViewport({ scale: 1 });
  const measuredWidth = stageWidth > 0 ? stageWidth - STAGE_PADDING_X_PX : windowWidth * FALLBACK_DRAWER_WIDTH_RATIO;
  const availableWidth = Math.max(MIN_RENDER_WIDTH_PX, Math.floor(measuredWidth));
  const scale = availableWidth / baseViewport.width;
  const viewport = page.getViewport({ scale });
  const outputScale = Math.min(
    MAX_OUTPUT_SCALE,
    Math.max(devicePixelRatio || 1, MIN_DPR_FOR_SUPERSAMPLE) * SUPERSAMPLE_FACTOR,
  );
  return { scale, viewport, outputScale };
}

export function nextAnimationFrame(windowRef) {
  return new Promise((resolve) => windowRef.requestAnimationFrame(resolve));
}

// getClientRects().length catches elements hidden by an ancestor as well as themselves.
export function isElementVisible(element) {
  return !element.hidden && element.getClientRects().length > 0;
}

export function queryElements(documentRef) {
  const shell = documentRef.querySelector("[data-search-shell]");
  const popup = documentRef.querySelector("[data-search-pdf-popup]");
  if (!shell || !popup) return null;

  return {
    shell,
    popup,
    results: shell.querySelector("[data-search-results]"),
    searchInput: shell.querySelector("#search-q"),
    pub: popup.querySelector("[data-popup-pub]"),
    citation: popup.querySelector("[data-popup-citation]"),
    fullLink: popup.querySelector("[data-popup-full-link]"),
    close: popup.querySelector("[data-popup-close]"),
    toolbar: popup.querySelector("[data-popup-toolbar]"),
    prev: popup.querySelector("[data-popup-prev]"),
    next: popup.querySelector("[data-popup-next]"),
    jump: popup.querySelector("[data-popup-jump]"),
    pageStatus: popup.querySelector("[data-popup-page-status]"),
    stage: popup.querySelector("[data-popup-stage]"),
    status: popup.querySelector("[data-popup-status]"),
    pageWrap: popup.querySelector("[data-popup-page-wrap]"),
    canvas: popup.querySelector("[data-popup-canvas]"),
    fallback: popup.querySelector("[data-popup-fallback]"),
    fallbackMsg: popup.querySelector("[data-popup-fallback-msg]"),
    fallbackSnippet: popup.querySelector("[data-popup-fallback-snippet]"),
    fallbackLink: popup.querySelector("[data-popup-fallback-link]"),
  };
}

export function initializeSearchPDFPopup({
  document: documentRef = document,
  window: windowRef = window,
  pdfjsLib,
} = {}) {
  const elements = queryElements(documentRef);
  if (!elements) return null;

  const {
    shell, popup, results, searchInput, pub: pubEl, citation: citEl, fullLink, close: closeBtn,
    toolbar, prev: prevBtn, next: nextBtn, jump: jumpBtn, pageStatus, stage, status: statusEl,
    pageWrap, canvas, fallback: fallbackEl, fallbackMsg, fallbackSnippet, fallbackLink,
  } = elements;

  pdfjsLib.GlobalWorkerOptions.workerSrc = popup.dataset.worker;
  const docCache = new Map();
  let activeButton = null;
  let currentDoc = null;
  let currentPage = 1;
  let targetPage = 1;
  let currentSpans = [];
  // Rejects async work left behind by citation opens and closes.
  let previewGeneration = 0;
  // Rejects a stale page render after a rapid page flip or resize.
  let renderSeq = 0;
  // pdf.js forbids concurrent draws on one canvas. cancelRender waits for the
  // expected RenderingCancelledException before starting the next task.
  let activeRenderTask = null;
  let resizeTimer = 0;

  const isCurrent = (generation) => generation === previewGeneration && !popup.hidden;
  const isMobileOverlay = () => windowRef.matchMedia(MOBILE_OVERLAY_MEDIA).matches;
  const scheduleTimeout = windowRef.setTimeout.bind(windowRef);
  const clearScheduledTimeout = windowRef.clearTimeout.bind(windowRef);

  function focusableElements() {
    return Array.from(popup.querySelectorAll(FOCUSABLE_SELECTOR)).filter(isElementVisible);
  }

  function setModalState() {
    const modal = !popup.hidden && isMobileOverlay();
    if (modal) {
      popup.setAttribute("role", "dialog");
      popup.setAttribute("aria-modal", "true");
      // The mobile drawer is modal, so background result controls must be inert.
      if (results) results.inert = true;
      return;
    }
    popup.removeAttribute("role");
    popup.removeAttribute("aria-modal");
    if (results) results.inert = false;
  }

  function moveFocusToResults(event) {
    if (popup.hidden || isMobileOverlay() || event.key !== "Tab" || !event.shiftKey) return;
    const focusable = focusableElements();
    if (documentRef.activeElement !== focusable[0]) return;
    event.preventDefault();
    if (activeButton?.isConnected) activeButton.focus();
    else searchInput?.focus();
  }

  function trapFocusInMobileDialog(event) {
    if (event.key !== "Tab" || popup.hidden || !isMobileOverlay()) return;
    const focusable = focusableElements();
    if (focusable.length === 0) return;
    const first = focusable[0];
    const last = focusable[focusable.length - 1];
    if (event.shiftKey && documentRef.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && documentRef.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  }

  function handleKeydown(event) {
    moveFocusToResults(event);
    if (event.defaultPrevented) return;
    if (event.key === "Escape" && !popup.hidden) {
      event.preventDefault();
      closePopup();
      return;
    }
    trapFocusInMobileDialog(event);
  }

  function restoreFocus() {
    if (activeButton?.isConnected) activeButton.focus();
    else searchInput?.focus();
  }

  function resetDocumentState() {
    currentDoc = null;
    currentPage = 1;
    prevBtn.disabled = true;
    nextBtn.disabled = true;
    jumpBtn.hidden = true;
    pageStatus.textContent = "Page –";
    pageWrap.hidden = true;
  }

  async function cancelRender() {
    const task = activeRenderTask;
    activeRenderTask = null;
    if (!task) return;
    task.cancel();
    try {
      await task.promise;
    } catch (err) {
      if (err?.name !== "RenderingCancelledException") throw err;
    }
  }

  function setActiveButton(button) {
    if (activeButton) activeButton.removeAttribute("aria-pressed");
    activeButton = button;
    if (activeButton) activeButton.setAttribute("aria-pressed", "true");
  }

  function closePopup() {
    previewGeneration++;
    renderSeq++;
    popup.hidden = true;
    shell.classList.remove("search-shell-has-popup");
    setModalState();
    restoreFocus();
    setActiveButton(null);
    resetDocumentState();
    cancelRender();
  }

  function showFallback(message, snippet, pubURL) {
    toolbar.hidden = true;
    pageWrap.hidden = true;
    statusEl.textContent = "";
    fallbackMsg.textContent = message;
    fallbackSnippet.textContent = snippet || "";
    fallbackLink.href = pubURL || "/browse";
    fallbackEl.hidden = false;
  }

  function loadDocument(sourceURL) {
    if (docCache.has(sourceURL)) return docCache.get(sourceURL);
    // Cache the in-flight promise; evict failed loads so transient errors retry.
    const promise = pdfjsLib.getDocument({ url: sourceURL }).promise.catch((err) => {
      docCache.delete(sourceURL);
      throw err;
    });
    docCache.set(sourceURL, promise);
    return promise;
  }

  function drawHighlightsOnCanvas(ctx, pageIndex, scale, generation) {
    let firstTop = null;
    // source_spans_json uses 0-based page_index and top-left PDF-point bounds
    // [x0, y0, x1, y1] at scale 1.0, hence renderPage passes clamped - 1.
    ctx.save();
    ctx.fillStyle = HIGHLIGHT_FILL;
    ctx.strokeStyle = HIGHLIGHT_STROKE;
    ctx.lineWidth = HIGHLIGHT_LINE_WIDTH;
    for (const span of currentSpans) {
      if (!isCurrent(generation)) return null;
      if (span.page_index !== pageIndex || !Array.isArray(span.bounds)) continue;
      for (const box of span.bounds) {
        if (!Array.isArray(box) || box.length !== 4) continue;
        const [x0, y0, x1, y1] = box;
        const x = Math.max(0, x0 * scale - HIGHLIGHT_PADDING_PX);
        const y = Math.max(0, y0 * scale - HIGHLIGHT_PADDING_PX);
        const width = Math.max(4, (x1 - x0) * scale + HIGHLIGHT_PADDING_PX * 2);
        const height = Math.max(4, (y1 - y0) * scale + HIGHLIGHT_PADDING_PX * 2);
        ctx.fillRect(x, y, width, height);
        ctx.strokeRect(x, y, width, height);
        if (firstTop === null || y < firstTop) firstTop = y;
      }
    }
    ctx.restore();
    return firstTop;
  }

  async function renderPage(pageNum, scrollToHighlight, generation = previewGeneration) {
    if (!currentDoc || !isCurrent(generation)) return;
    const seq = ++renderSeq;
    const clamped = Math.max(1, Math.min(pageNum, currentDoc.numPages));
    currentPage = clamped;
    prevBtn.disabled = clamped <= 1;
    nextBtn.disabled = clamped >= currentDoc.numPages;
    pageStatus.textContent = `Page ${clamped} / ${currentDoc.numPages}`;
    jumpBtn.hidden = clamped === targetPage || currentSpans.length === 0;
    statusEl.textContent = `Rendering page ${clamped}…`;

    let page;
    try {
      page = await currentDoc.getPage(clamped);
    } catch (err) {
      if (isCurrent(generation)) throw err;
      return;
    }
    if (seq !== renderSeq || !isCurrent(generation)) return;

    // Wait for drawer/pageWrap CSS layout before reading clientWidth.
    await nextAnimationFrame(windowRef);
    if (seq !== renderSeq || !isCurrent(generation)) return;

    const { scale, viewport, outputScale } = computeRenderViewport(
      page,
      stage.clientWidth,
      windowRef.innerWidth,
      windowRef.devicePixelRatio,
    );
    await cancelRender();
    if (seq !== renderSeq || !isCurrent(generation)) return;

    canvas.width = Math.floor(viewport.width * outputScale);
    canvas.height = Math.floor(viewport.height * outputScale);
    const ctx = canvas.getContext("2d");
    // Keep drawing in CSS pixels while the canvas buffer renders at high DPI.
    ctx.setTransform(outputScale, 0, 0, outputScale, 0, 0);
    const renderTask = page.render({ canvasContext: ctx, viewport, intent: "display" });
    activeRenderTask = renderTask;
    try {
      await renderTask.promise;
    } catch (err) {
      if (err?.name === "RenderingCancelledException") return;
      throw err;
    } finally {
      if (activeRenderTask === renderTask) activeRenderTask = null;
    }
    if (seq !== renderSeq || !isCurrent(generation)) return;

    const firstTop = drawHighlightsOnCanvas(ctx, clamped - 1, scale, generation);
    if (seq !== renderSeq || !isCurrent(generation)) return;
    statusEl.textContent = "";
    pageWrap.hidden = false;
    if (scrollToHighlight && firstTop !== null) {
      // Wait for the visible page before calculating the scroll position.
      await nextAnimationFrame(windowRef);
      if (seq !== renderSeq || !isCurrent(generation)) return;
      const displayScale = canvas.clientWidth > 0 ? canvas.clientWidth / viewport.width : 1;
      stage.scrollTo({
        top: Math.max(0, firstTop * displayScale - stage.clientHeight * HIGHLIGHT_SCROLL_OFFSET_RATIO),
        behavior: "smooth",
      });
    } else if (scrollToHighlight) {
      stage.scrollTo({ top: 0 });
    }
  }

  async function openCitation(button) {
    const generation = ++previewGeneration;
    renderSeq++;
    setActiveButton(button);
    const citation = readCitationDataset(button);
    pubEl.textContent = citation.pubTitle ? `${citation.pubNumber} — ${citation.pubTitle}` : citation.pubNumber;
    citEl.textContent = [citation.heading, citation.label, citation.pageLabel].filter(Boolean).join(" · ");
    fullLink.hidden = !citation.viewerURL;
    if (citation.viewerURL) fullLink.href = citation.viewerURL;
    currentSpans = citation.spans;
    targetPage = citation.pageNumber;
    popup.hidden = false;
    shell.classList.add("search-shell-has-popup");
    setModalState();
    closeBtn.focus();
    fallbackEl.hidden = true;
    resetDocumentState();
    cancelRender();

    if (!citation.sourceURL) {
      showFallback("Inline PDF preview is unavailable for this publication in the current environment.", citation.snippet, citation.pubURL);
      return;
    }

    toolbar.hidden = false;
    pageWrap.hidden = true;
    statusEl.textContent = "Loading PDF…";
    try {
      const doc = await loadDocument(citation.sourceURL);
      if (!isCurrent(generation)) return;
      currentDoc = doc;
      await renderPage(targetPage, true, generation);
    } catch {
      if (isCurrent(generation)) {
        showFallback("Could not load the publication PDF right now.", citation.snippet, citation.pubURL);
      }
    }
  }

  shell.addEventListener("click", (event) => {
    const button = event.target.closest("[data-citation-trigger]");
    if (button) openCitation(button);
  });
  closeBtn.addEventListener("click", closePopup);
  prevBtn.addEventListener("click", () => renderPage(currentPage - 1, false));
  nextBtn.addEventListener("click", () => renderPage(currentPage + 1, false));
  jumpBtn.addEventListener("click", () => renderPage(targetPage, true));
  // Capture makes Escape and modal tab trapping reliable before page handlers run.
  documentRef.addEventListener("keydown", handleKeydown, true);
  windowRef.addEventListener("resize", () => {
    if (popup.hidden) return;
    setModalState();
    if (!currentDoc) return;
    clearScheduledTimeout(resizeTimer);
    const generation = previewGeneration;
    resizeTimer = scheduleTimeout(() => renderPage(currentPage, false, generation), RESIZE_DEBOUNCE_MS);
  });

  popup.dataset.popupReady = "true";
  return { closePopup, openCitation };
}
