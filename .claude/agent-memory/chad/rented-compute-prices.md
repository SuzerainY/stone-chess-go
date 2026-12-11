---
name: rented-compute-prices
description: Rented CPU prices checked 2026-12-09 (Hetzner AX, auction, CCX; AWS c7a spot) and throughput-per-dollar estimates against one 5800X
metadata:
  type: reference
---

Checked on the providers' pages on 2026-12-09, excl. VAT:
- **Hetzner AX** (hetzner.com/dedicated-rootserver/matrix-ax): AX42 Ryzen 7 PRO 8700GE 8C, 64 GB, €99/month + €49 setup (page also shows €0.1586/h); AX102 7950X3D 16C €259 + €129; AX162 EPYC 9454P 48C €614 + €304. Prices roughly doubled after the June 2026 rises.
- **Hetzner server auction** (hetzner.com/sb): "from €76.70 per month", no setup fee. The list is dynamic; the CPUs on offer were not visible to WebFetch.
- **Hetzner Cloud CCX** (dedicated vCPU, AMD; 1 vCPU is a hyperthread): CCX33 8 vCPU €0.1891/h, €117.99 (HEL1) to €141.49 (US) a month; CCX43 16 vCPU €0.3766/h.
- **AWS c7a.4xlarge** (16 vCPU, Zen 4 Genoa, max 3.7 GHz, SMT off so 16 physical cores; AWS docs): on-demand $0.8211/h; spot $0.3048/h lowest AZ (us-east-1d) per doit.com, no date shown, interruption 5–10%.

Estimates, not measured: AX42 about 0.85–1.05x a 5800X (35 W part, Zen 4); c7a.4xlarge about 1.4x. $100 buys about 330 spot hours of c7a.4xlarge, about 19 5800X-days; AX42 for a month is about 25–30 5800X-days but costs about $115 plus setup.

**How to apply:** re-check before quoting to the owner; prices moved a lot in 2026. Measure real throughput (datagen positions/hour, bench node count as fingerprint) on a short rental before any monthly commitment. Related: [[nnue-training-data-facts]], [[fastchess-local]].
