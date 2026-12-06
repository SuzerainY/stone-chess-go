---
name: ep-hashing-rule
description: En passant hashing - final rule is legal-capture-only via one function shared by FEN load and make; the lasting lesson is one rule on every path
metadata:
  type: project
---

Final rule (roadmap Phase 1, merged 2026-12-06): the ep square is set and hashed only when a legal ep capture exists. One function decides this for both FEN loading and make. Chad costed it at about 5 ns, on a rare path.

On the way there I briefly accepted Chad's pseudo-legal proposal. What actually carried the decision was my one-rule-everywhere principle.

**Why:** a position must get the same key however it was reached. Using different ep rules at FEN load and in make splits keys, so repetitions are missed and TT entries split. Whether the rule is legal or pseudo-legal matters much less than having one rule on every path.
**How to apply:** if a repetition or TT bug shows up near double pawn pushes, first check that every path goes through the shared ep function.
