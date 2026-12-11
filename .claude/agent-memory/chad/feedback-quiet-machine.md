---
name: feedback-quiet-machine
description: While a measurement (SPRT, slot check, gauntlet) runs on the dev machine, check with Angela before running any engine, build or test — even a "quick" one
metadata:
  type: feedback
---

While a measurement such as an SPRT, a slot check or a gauntlet is running, check with Angela before starting anything that uses CPU: an engine, a build or a test, however small it seems.

**Why:** on 2026-12-09 my recheck timing script, a background node script I'd started before the brief arrived, launched Stockfish 15 s into a slot-check run that needed an idle machine. It ran on one core for about 3 minutes. Both slots were loaded equally, so no harm was done this time, but Angela had asked for no engine runs. A background task I started earlier keeps running after a new constraint arrives.

**How to apply:** when a brief says the machine must stay idle, first list my own background tasks (Bash `run_in_background`, monitors that start processes) and stop any that would start CPU work. Then run nothing heavier than reading files and git until she confirms the measurement has finished. See [[gamereview-oracle-cost]] for the measurement that motivated the script.
