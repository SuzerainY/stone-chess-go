---
name: go-major-version-stamping
description: Go 1.27.4 ignores a v2+ git tag when the module path lacks /vN; the binary reports the last v0/v1 tag; tested 2026-12-09
metadata:
  type: reference
---

Tested on 2026-12-09 in a scratch repo with go1.27.4. `debug.ReadBuildInfo().Main.Version` is how `internal/version` gets the version.
- Module path without a suffix, at a clean checkout of tag `v2.0.0`, with `v1.0.0` on the same commit: it stamps **`v1.0.0`**. One commit later it stamps the pseudo-version `v1.0.1-0.<time>-<rev>`. The v2 tag is ignored silently, with no warning.
- With `module .../v2` in go.mod and tag `v2.0.1`, it stamps `v2.0.1`.
- Any untracked file in the working tree (the built binary included) adds `+dirty`. Build the binary outside the tree.

**Why:** a v2.0.0 release would ship binaries whose `id name` says 1.0.0. `check-release.sh` doesn't compare the stamped version with the tag.
**How to apply:** every MAJOR from 2 onward needs a PR that changes the module path to `/vN` before the rc tag. That PR touches go.mod, every import (98 files on 2026-12-09) and `const module` in `internal/conventions/conventions_test.go`. Also propose a release check that the built binary's version equals the tag. See [[dev-machine-toolchain]].
