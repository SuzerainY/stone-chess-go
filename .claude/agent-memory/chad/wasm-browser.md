---
name: wasm-browser
description: Measured facts about Stone under Go js/wasm in Node and Edge - speed, stop delivery, memory, wasm SIMD (2026-12-17, Go 1.27.4, commit 97069f0)
metadata:
  type: project
---

Measured 2026-12-17 on the 5800X under an SPRT's load (pinned to core 15), so absolute NPS is low; ratios come from 5 interleaved rounds.

**Speed and size**
- Bench nodes are identical in native, js/wasm (Node and Edge) and wasip1 (Node WASI): 3182378 at 97069f0.
- Median NPS: native 3.88M, js/wasm in Node 1.24M (0.32x), wasip1 in Node 1.23M, js/wasm in an Edge 159 worker 1.07M (0.28x).
- `stone.wasm` (js): 3.16 MB raw, 905 KB gzip -9, 688 KB brotli -q 11.
- Edge worker: compile 25-50 ms, `new Worker` to uciok 87-110 ms on desktop.

**Stop never arrives in a browser without a yield.** Go wasm returns to the JS event loop only when no goroutine is runnable, so a busy search starves `onmessage`.
- Under Node, stop gets through only when the engine writes an info line, because os.Stdout goes through async `fs.write`. Latency is up to a whole iteration (4 s at depth 21). The browser shim's write is synchronous, so there it never arrives: no bestmove 20 s after stop.
- A yield every 32 polls (32k nodes) that posts to a MessageChannel and blocks on a Go channel: stop latency 23-28 ms in Edge, NPS -1.2% (median of 5). `time.Sleep(time.Millisecond)` as the yield: -10% (browser timer clamping). `time.Sleep(time.Nanosecond)` never yields: the expired timer runs without idling.
- In Node the MessageChannel ping-pong starves the stdin read, so test the browser yield in a browser, not Node.
- A `js.FuncOf` callback that does `go w.Write(...)` can reorder commands; queue them in order.

**Memory and GC**
- Wasm memory is about Hash + 26 MiB (Hash 16 gives 41 MiB, 256 gives 282, 4000 gives 4030 in Node). It never shrinks, and a resize holds old and new tables at once; restart the worker to change size.
- Two GCs at startup, then none in a 10 s search: the search allocates nothing.

**Wasm SIMD**: `GOEXPERIMENT=simd` archsimd targets wasm simd128 (Int16x8 etc., no dot product). 1024-lane int16 add/sub row: scalar 1570 ns, archsimd 144 ns in Node; amd64 Int16x8 77 ns. Go wasm has no threads.

**Driving the site's worker (2026-12-18, Next 16.5.1 Turbopack)**
- Turbopack turns `new Worker(new URL(...), { type: "module" })` into a classic bootstrap that calls `importScripts`: constructing that chunk URL yourself with `type: "module"` fails silently in a test. Use a classic Worker.
- With the site's async stdout write, v0.3.0 answers uci/isready 24 ms after `start` in desktop Edge.
- `playwright-core` with `channel: "msedge"` in the scratchpad works with no browser download. A second page brought to front does not hide the first in headless; override `visibilityState` and dispatch `visibilitychange`.
- CDP `Emulation.setCPUThrottlingRate` (page session) slows the main thread, not the worker: the median NPS at 4x and 6x (0.64-1.13M) matched 1x. It tests UI latency, not phone engine speed.
- A driver that feeds a native opponent must write castling as e1g1: chessops' king-takes-rook e1h1 is rejected by Stone, which then keeps its old position and searches it.
- lichess.org answers headless Edge with a Cloudflare 403 challenge: an analysis link can't be checked end to end. lila's `/analysis/pgn/` replaces `_` and `+` with spaces.
- Opening variety cost, v0.3.0 native: `go depth 6` on every root move warm-TT is 63k nodes at the start, 200-310k by ply 5-7; with `nodes 10000` half the roots at ply 5-7 stop at depth 4-5.

**How to apply:** start any browser-engine work from these numbers; re-measure on a quiet machine before quoting absolute NPS.
