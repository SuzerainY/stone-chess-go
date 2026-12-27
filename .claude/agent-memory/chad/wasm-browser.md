---
name: wasm-browser
description: Measured facts about Stone under Go js/wasm in Node and Edge - speed, stop delivery, memory, wasm SIMD (2026-12-17, Go 1.27.4, commit 97069f0)
metadata:
  type: project
---

Measured 2026-12-17 under an SPRT's load: trust the ratios (5 interleaved rounds), re-measure absolute NPS on a quiet machine.

**Speed and size**
- Bench nodes are identical in native, js/wasm (Node and Edge) and wasip1 (Node WASI).
- Median NPS: native 3.88M, js/wasm in Node 1.24M (0.32x), wasip1 in Node 1.23M, js/wasm in an Edge 159 worker 1.07M (0.28x).
- `stone.wasm` (js): 3.16 MB raw, 688 KB brotli.

**Stop never arrives in a browser without a yield.** Go wasm returns to the JS event loop only when no goroutine is runnable, so a busy search starves `onmessage`.
- Under Node, stop arrives only when the engine writes an info line (async stdout); in the browser shim, never.
- A yield every 32 polls (32k nodes) that posts to a MessageChannel and blocks on a Go channel: stop latency 23-28 ms in Edge, NPS -1.2% (median of 5). `time.Sleep(time.Millisecond)` as the yield: -10% (browser timer clamping). `time.Sleep(time.Nanosecond)` never yields: the expired timer runs without idling.
- Node delivers MessageChannel messages ahead of timers and stdin, so a MessageChannel yield starves them (a 200 ms timer ran after 16.5 s); setImmediate does not. Our pauser picks setImmediate when present. A pause costs 5 allocations in syscall/js.

**Memory and GC**
- Wasm memory is about Hash + 26 MiB (Hash 16 gives 41 MiB, 256 gives 282, 4000 gives 4030 in Node). It never shrinks, and a resize holds old and new tables at once; restart the worker to change size.
- Two GCs at startup, then none in a 10 s search: the search allocates nothing.

**Wasm SIMD**: `GOEXPERIMENT=simd` archsimd targets simd128 (no dot product); an int16 row add ran 11x faster than scalar in Node. Go wasm has no threads.

**Driving the site's worker (2026-12-18, Next 16.5.1 Turbopack)**
- Turbopack turns `new Worker(new URL(...), { type: "module" })` into a classic bootstrap that calls `importScripts`: constructing that chunk URL yourself with `type: "module"` fails silently in a test. Use a classic Worker.
- `playwright-core` with `channel: "msedge"` works with no browser download.
- CDP `Emulation.setCPUThrottlingRate` (page session) slows the main thread, not the worker; it tests UI latency, not phone engine speed.
- A driver feeding a native opponent must write castling as e1g1: Stone rejects chessops' e1h1 and keeps its old position.
- lichess.org answers headless Edge with a Cloudflare 403 challenge: an analysis link can't be checked end to end.

