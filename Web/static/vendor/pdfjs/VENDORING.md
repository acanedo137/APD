# pdf.js

The JavaScript files in this directory come from `pdfjs-dist` version `6.5.438`, licensed
under the Apache License 2.0 in `LICENSE`:

- `build/pdf.min.mjs`
- `build/pdf.worker.min.mjs`
- `web/pdf_viewer.mjs`
- `LICENSE`

A scoped subset of `web/pdf_viewer.css`, updated for the page scaling variables
used by this release, is vendored at
`web/static/css/vendor/pdfjs/pdf_viewer.css` and imported into
`web/static/css/app.css`.

Source: <https://registry.npmjs.org/pdfjs-dist/-/pdfjs-dist-6.5.438.tgz>

## Local changes

- `pdf.min.mjs`, `pdf.worker.min.mjs`, and `pdf_viewer.mjs` are vendored
  verbatim from upstream so the application requires no Node.js or npm
  toolchain and serves the pdf.js worker from the same origin
  (`worker-src 'self'`).
- `web/static/css/vendor/pdfjs/pdf_viewer.css` keeps only the `.pdfViewer`,
  `.textLayer`, and read-only `.annotationLayer` link rules inside
  `@layer components`. Unused editor, XFA, and message-bar styles as well as
  `data:` and `images/` URLs were removed so strict CSP (`img-src 'self'`)
  produces zero violations and no missing-icon requests occur. `.pdfViewer
  .page` sets `box-sizing: content-box` and `.pdfViewer .canvasWrapper canvas`
  sets `max-width: none` to preserve pdf.js geometry under Tailwind Preflight.
- The scoped CSS remains intentionally pinned to the reviewed application subset.
  The upstream stylesheet includes editor, XFA, message-bar, and image URL rules
  that this read-only viewer does not use.
- The application-side find controller scrolls selected matches in the viewer
  pane without moving the surrounding page. The vendored modules are unchanged.

## Updating

1. Select a reviewed upstream release and verify its Apache 2.0 license.
2. Replace `pdf.min.mjs`, `pdf.worker.min.mjs`, `pdf_viewer.mjs`, and `LICENSE`
   from the same release, and re-extract the scoped rules in
   `web/static/css/vendor/pdfjs/pdf_viewer.css`.
3. Update the version, `../SBOM.json`, and `../SHA256SUMS`.
4. Bump the versioned module and worker URLs, including in the search popup,
   so cached assets cannot mix versions.
5. Run `make check`, `make test-js`, and `make test-js-e2e`.
