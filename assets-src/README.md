# Image sources

Editable sources for the README screenshot and the images published under
`site/assets/images/`. Nothing in this directory is deployed; only the
generated outputs in `site/` ship.

All imagery comes from `burnblocks demo`, which prints the synthetic fixtures in
`internal/demo`. Every value is invented: no credential, configuration, cache,
or network access is involved. Never capture a real account.

## Terminal demo

```sh
make build
vhs assets-src/terminal-demo.tape   # writes assets-src/terminal-demo.png
node scripts/build-site-images.mjs  # writes site/assets/images/terminal-demo.{avif,webp}
```

The PNG is the README screenshot and the source for the deployed AVIF/WebP pair.
VHS is a local-only tool (`brew install vhs`); CI never regenerates images.

The fixtures are fixed, so a recapture stays meaningful: `25%` of the 5-hour
quota, `$87.50` remaining of `$100.00`, `$3.00` over thirty days. The same
fixtures back the runnable examples in `cmd/burnblocks`, so the documented output
and the capture cannot drift.

## Social preview

```sh
node scripts/capture-social-preview.mjs  # writes site/assets/images/social-preview.png
```

Renders `assets-src/social-preview.html` with Playwright at 1200 x 630 and
commits the result. Edit the HTML to change the design.
