---
name: windows-download-trust
description: What Windows does to the unsigned Stone release exe after a browser download (MOTW, SmartScreen, Defender, SAC) — observed 2026-12-07 on v0.1.0
metadata:
  type: project
---

Observed on the dev PC (Windows 11 26300, Edge 158, SAC off, Defender real-time on), 2026-12-07, with `stone-v0.1.0-windows-amd64-v3.exe` (unsigned, SHA-256 matches SHA256SUMS):

- **Headless Edge download via CDP** (`Browser.setDownloadBehavior`) completes with no prompt and writes MOTW `ZoneId=3` plus HostUrl `release-assets.githubusercontent.com`. Headless shows no SmartScreen download UI, so it cannot test the "isn't commonly downloaded" prompt. smartscreen.exe started at the moment of the download.
- **CreateProcess launch** (Node `child_process.spawn`, and Git Bash) of the MOTW exe ran `uci`/`quit` at once, exit 0, no prompt, MOTW left in place. That is how chess GUIs start engines. Matches Eric Lawrence (ex-SmartScreen): SmartScreen AppRep is hooked into ShellExecuteEx only, so "Windows protected your PC" appears only on an Explorer double-click.
- **Defender** `MpCmdRun -Scan -ScanType 3 -File ... -DisableRemediation`: no threats; no detection history.
- **Smart App Control** (from Microsoft's FAQ, not tested): unsigned + unknown reputation is blocked, "no way to bypass ... for individual apps"; applies to all loads, including child processes and console apps. SAC can be re-enabled since 25H2.

**Why:** website copy and support answers about "run anyway" depend on these; testing them cost a download-and-launch loop.
**How to apply:** for launch-path questions, a GUI user never sees SmartScreen; SAC-on users cannot run Stone at all until releases are signed. Never toggle SAC or Defender to test. See [[dev-machine-toolchain]].
