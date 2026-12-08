---
name: nextjs-site-toolchain
description: Pitfalls of Next.js 16.5 / shadcn 4 / ESLint / next/og on Node 20.16 and Windows met while building stone-chess-web (2026-12-07)
metadata:
  type: project
---

Lessons from scaffolding the stone-chess-web site (Next 16.5.1, React 19.3, shadcn CLI 4.24, Tailwind 4.3, Node 20.16).

- **`next dev` writes AGENTS.md** at the repo root. Two switches stop it: `agentRules: false` and `experimental.agentUpgrade: false`; the second makes the build print an "Experiments" line. create-next-app's `--no-agents-md` does not stop it.
- **Build prints no route size table** any more. Measure first-load JS by summing the `/_next/static/*.js` chunks in `.next/server/app/index.html`. The baseline was about 198 KB gzip, almost all React and Next runtime. Replacing the Base UI Button with a native button saved only 1 KB.
- **Bare `tsc --noEmit` fails on a fresh clone**, because `next-env.d.ts` and `LayoutProps` come from `.next/`. Use `next typegen && tsc --noEmit`.
- **The create-next-app template pins ESLint 10**, which needs Node 20.19 or later. The React, import and jsx-a11y plugins in eslint-config-next accept only ESLint 9 or earlier. Pin `eslint@^9` while Node is 20.16.
- **shadcn 4 components import `cn` from the `cn` package**, so the generated `src/lib/utils.ts` has no importer. The CLI also uses `var(--font-sans)` for `--font-sans` when it can't parse the layout's fonts, which is a cyclic variable, and it adds tw-animate-css and the sidebar and chart tokens whether or not they are used.
- **Next 16 deprecates `priority` on next/image.** Use `preload`.
- **Paths:** on this machine, Git Bash `/c/...` paths inside `node -e` code fail. Pass them as arguments instead ([[shell-measurement-pitfalls]]).
- **A running `next dev` breaks typecheck and the Windows build.** Next puts `.next/dev/types/**/*.ts` in tsconfig, and the dev validator has unused imports, so `noUnusedLocals` fails. `next build` means to filter those files, but it compares a `\` path with TS's `/` names, so on Windows it never does. Fix (stone-chess-web 005d105): unused checks in ESLint, not tsc. Verify branches in a clean `git worktree` + `npm ci` (45 s) rather than touching the owner's dev server.
- **`@next/next/no-img-element` exempts opengraph-image only on POSIX** (`replace(path.sep, '/')` swaps one backslash). In ImageResponse, use a sized div with `backgroundImage: url(data:...)` instead of `<img>`; no suppression needed.
- **`next/og` on Node 20.16 prints `ExperimentalWarning: Importing JSON modules`** at build: it calls `import("sharp")`, and sharp 0.35.6's ESM does `import pkg from '../package.json' with { type: 'json' }`. Not from our code. Running a downloaded Node 22 to confirm was denied by the permission classifier.
- **`next/og` default font is Geist Regular** (bundled), the site's face, but 400 weight only.
- **Headless Edge has a minimum window width of about 500 px**: `--window-size=390` clips the right side on any page, `main` included. Screenshot at 520 or more, or emulate a device: CDP `Emulation.setDeviceMetricsOverride` (width 390, mobile true) works, and `Emulation.setEmulatedMedia` with `prefers-color-scheme: dark` switches next-themes' system theme.
- **Computed styles need CDP, not `--dump-dom`.** Start Edge `--headless=new --remote-debugging-port=N --user-data-dir=<scratch>`, PUT `/json/new`, and drive it from `node --experimental-websocket` (Node 20.16 has no global WebSocket without it): `Runtime.evaluate` with `getComputedStyle`, `Page.captureScreenshot`. Deleting the rule in-page gives a negative control (button cursor: pointer with the rule, default without).
- **`git push` of a site branch from Chad was denied by the auto-mode classifier** (2026-12-07), even with Angela's go relayed. Commits stay on the local branch (worktree refs are shared), and Angela or the owner pushes. Don't retry another way.
- **Line-ending check:** `git ls-files --eol <files>` (`i/lf`) proves the committed blobs are LF; `grep -c $'\r'` inside `"$(...)"` gave a false count of every line.
- **The working copy is CRLF** (`core.autocrlf=true`), so multi-line string replacement in a node script fails to match. Use the Edit tool.

- **Vitest 4.1.12 won't install with npm 10.8.1** (Node 20.16): arborist crashes with `Cannot read properties of null (reading 'edgesOut')` in `#loadPeerSet`, even with `vite@6` named. Vitest 5 and Vite 7/8 need Node 20.19+. Vitest 3.2.7 installs (51 packages, 28 MB) and runs a TS test in 0.4 s (2026-12-07).
- **Vitest 3.2.7 resolves Vite 7.3.8**, which is ESM-only and needs Node 20.19+: on 20.16 Vitest dies with ERR_REQUIRE_ESM. Fix: devDependency `vite@^6.4.6` (Node 18/20/22). The same arborist crash hits Vitest 4.1.12 on npm 10.9.9 (Node 22) too. Cost of staying on 3.2.7: npm audit reports tinypool (critical) and @vitest/mocker (moderate), dev-only (2026-12-08).
- **Suspense content is invisible without JS on a big page.** React Fizz writes a completed boundary out of line (`<div hidden id="S:0">` plus `$RC`) when it exceeds 500 B and the flushed shell already exceeds progressiveChunkSize (12,800 B; Next doesn't raise it). Grepping the HTML for the text finds it and proves nothing; check for `hidden id="S:`. For prerendered data, skip Suspense: with Cache Components, `"use cache"` + `cacheLife("minutes")` outside Suspense lands in the shell, while `cacheLife("seconds")` is a dynamic hole that forces Suspense (2026-12-08).
- **Route cache outlives builds when the old server keeps running.** `.next/server/route-cache/APP_PAGE/<sha256(route)>/$/index.html` has no build id. `next build` deletes the directory, but a still-running `next start` regenerates a revalidating page into it with the old chunk names, and the new server serves that HTML, whose chunks 404. Stop the server before building, or build elsewhere and swap (2026-12-08).
- **CDP checks in one headless Edge interfere:** opening a tab hides the others (`visibilityState`), so a visibility-driven poller pauses. Run timing checks (back-off intervals) alone. A `(cmd &)` inside a Bash tool call dies when the call returns; use run_in_background. Chessground animation is observable as `anim` class adds (MutationObserver); reduced motion gave 0 vs 78 per 20 s.
- **Chessground animates any `set({fen})` as one move**, so a multi-ply jump (the 3 delayed plies released at game end) glides pieces across squares they never crossed. Animate only when ply = shown + 1. `set()` applies `animation.enabled` before deciding to animate, so one call suffices.
- **Chessground coordinates out of the box** suit Lichess's page padding, not a bare board: 9 px, files uppercase and shifted 24 px past the edge. The brown theme's alternating label colours assume ranks on the right edge; ranks on the left get white-on-light (2026-12-08).
- **Replaying a stream with real timing in CDP:** `Fetch.continueRequest` with `url: "http://localhost:<port>/..."` redirects a page's cross-origin fetch to a local Node server that writes NDJSON chunks with delays (send `Access-Control-Allow-Origin: *`). `Fetch.fulfillRequest` can only send the whole body at once.
- **`@lichess-org/chessground` 10.5.0** declares `engines.node >=24` (EBADENGINE warning only). Measured: 33.3 KB min / 12.3 KB gzip JS, base+brown+cburnett CSS 4.8 KB gzip, types resolve under strict bundler TS. No ARIA in its DOM. `chessground` 9.2.1 on npm is deprecated.

**Why:** each of these cost a build-and-check loop the first time.
**How to apply:** check this list before upgrading or adding to the site, and before running `next dev` in a clean tree.
