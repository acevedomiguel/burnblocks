# Image sources

Editable sources for the README screenshot and the images published under
`site/assets/images/`. Nothing in this directory is deployed; only the
generated outputs in `site/` ship.

All imagery uses the in-process fakes in `cmd/burnblocks`: `fakeKimiSource`,
`fakeOpenRouterAPI`, `syntheticKimiReading` and `exampleAnalytics`. Never
capture a real account.

## Terminal demo

`burnblocks` has no `demo` subcommand, so the frame is produced by a throwaway
Go test in `cmd/burnblocks` that runs `runWithDeps` with the fakes, captures the
`burnblocks kimi` and `burnblocks openrouter` text reports, and writes them to
one plain-text file. The test is deleted before committing; only the PNG lands in
the repository. The values are the same synthetic ones the runnable examples
assert: `25%` of the 5-hour quota, `$87.50` remaining of `$100.00`, `$3.00` over
thirty days.

1. Render the frame with the throwaway test.
2. Convert the plain text to a terminal-styled PNG.
3. `node scripts/build-site-images.mjs` writes the deployed AVIF/WebP pair.

> Kimiburn, RouteBurn and DashBurn capture theirs with `vhs` against a `demo`
> command. Adding `burnblocks demo` would make this capture reproducible the same
> way, and is a separate follow-up.

## Social preview

```sh
node scripts/capture-social-preview.mjs  # writes site/assets/images/social-preview.png
```

Renders `assets-src/social-preview.html` with Playwright at 1200 x 630 and
commits the result. Edit the HTML to change the design.
