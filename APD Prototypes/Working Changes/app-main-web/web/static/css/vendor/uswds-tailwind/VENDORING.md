# USWDS Tailwind Theme

This directory vendors the CSS theme from
[`@uswds-tailwind/theme`](https://github.com/IHIutch/uswds-tailwind/tree/next/packages/theme)
version `2.0.0-beta.2`, licensed under the MIT license in `LICENSE`.

The application deliberately has no npm dependency or Node.js build step. The
standalone Tailwind CSS v4 CLI imports `theme.css` directly.

## Local changes

The vendored `src/index.css` was renamed to `theme.css`. The following package
manager directives were removed because their packages are not part of this
application:

- five optional `@fontsource-variable/*` imports;
- `@tailwindcss/forms`;
- `tailwindcss-animate`;
- `@iconify/tailwind4`;
- `@tailwindcss/typography`;
- the package-relative `@config` directive.

All USWDS design tokens, responsive breakpoints, font-family fallbacks, custom
variants, and core utility definitions remain unchanged. ArmyPubs supplies its
own embedded fonts and application components.

## Updating

1. Download the selected release tarball from the package's npm registry page
   or the matching source from the upstream repository.
2. Verify the version and MIT license against upstream.
3. Replace `theme.css` and `LICENSE`.
4. Reapply only the removals listed above and update the provenance comment.
5. Run `make check` and browser screenshot checks at desktop and mobile widths.