/**
 * Interactive right-hand PDF citation pop-up for the publication search page.
 *
 * Clicking a citation opens a preview drawer, loads the catalog-resolved
 * `/publications/{id}/viewer/pdf/source?product={productID}` endpoint with vendored
 * pdf.js, jumps to the cited page, and draws `source_spans_json` highlights directly
 * onto the canvas using top-left PDF-point coordinates.
 */
import { initializeSearchPDFPopup } from "./search-pdf-popup-controller.js";
import * as pdfjsLib from "/static/vendor/pdfjs/pdf.min.mjs?v=6.5.438";

initializeSearchPDFPopup({ pdfjsLib });
