#!/usr/bin/env node
// Guards the release pipeline against a dependency-resolution drift that
// breaks changelog rendering only at release time.
//
// `conventional-changelog-conventionalcommits@10` refuses to render against
// `conventional-changelog-writer@8`, and the error surfaces as an opaque
// "Missing helper" from handlebars. The combination only fails when the
// release runs, so this script renders notes from a fixed set of commits and
// fails fast in CI when the tooling cannot produce them.
//
// It also pins the shape of the GitHub release body: only user-facing change
// types may appear, so merge commits and release chores must never leak into
// the notes.
import { generateNotes } from "@semantic-release/release-notes-generator";

const commits = [
  {
    hash: "0123456789abcdef0123456789abcdef01234567",
    message: "feat: add the dashboard\n\nA longer body.",
  },
  {
    hash: "89abcdef0123456789abcdef0123456789abcdef",
    message: "fix: correct the timezone",
  },
  {
    hash: "aaaabbbbccccddddeeeeffff0000111122223333",
    message: "Merge pull request #99 from acevedomiguel/feat/dashboard",
  },
  {
    hash: "bbbbccccddddeeeeffff00001111222233334444",
    message: "chore(release): v9.9.9 [skip ci]",
  },
  {
    hash: "ccccddddeeeeffff000011112222333344445555",
    message: "docs: describe the dashboard",
  },
  {
    hash: "ddddeeeeffff0000111122223333444455556666",
    message: "test: cover the timezone edge cases",
  },
];

const notes = await generateNotes(
  { preset: "conventionalcommits" },
  {
    options: { repositoryUrl: "https://github.com/acevedomiguel/burnblocks.git" },
    lastRelease: {},
    nextRelease: { version: "1.0.0", gitTag: "v1.0.0", gitHead: commits[0].hash },
    commits,
    logger: { log: () => {} },
    cwd: process.cwd(),
  },
);

const failures = [];
if (!/^## 1\.0\.0 \(\d{4}-\d{2}-\d{2}\)/.test(notes)) failures.push("the version heading is missing");
if (!notes.includes("### Features")) failures.push("the Features section is missing");
if (!notes.includes("### Bug Fixes")) failures.push("the Bug Fixes section is missing");
if (!notes.includes("add the dashboard")) failures.push("the feature summary is missing");
if (!notes.includes("correct the timezone")) failures.push("the fix summary is missing");
if (notes.includes("Missing helper")) failures.push("the writer guard fired");

// Non-releasable commit types and merge commits must never reach the notes.
for (const noise of ["Merge pull request", "chore(release)", "docs:", "test:"]) {
  if (notes.includes(noise)) failures.push(`a non-release commit leaked into the notes: ${noise}`);
}

if (failures.length > 0) {
  console.error("Release notes could not be rendered:");
  for (const failure of failures) console.error(`  - ${failure}`);
  console.error("\nRendered notes:\n");
  console.error(notes);
  process.exit(1);
}

console.log("Release notes render correctly.");
