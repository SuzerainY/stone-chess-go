---
name: dev-machine-toolchain
description: Windows dev PC quirks that affect test runs and speed measurements (GOAMD64 default, Smart App Control)
metadata:
  type: project
---

On the Windows dev PC (checked 2026-12-06, go1.27.4): `go env GOAMD64` is `v1`, while the Makefile and releases use `v3`.

**Why:** a perft or bench NPS figure built without `GOAMD64=v3` is not comparable to release builds or to CI's `make build`.
**How to apply:** set `GOAMD64=v3` and `-trimpath` explicitly for every NPS measurement on this machine, and state it in the report.

Smart App Control blocked `bench.test.exe` from the default temp dir on 2026-12-06. Setting `GOTMPDIR` to the session scratchpad fixed it for all packages. Expect the same for fuzz workers.
