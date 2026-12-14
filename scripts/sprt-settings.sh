# Sourced by sprt.sh and scripts/ci/check-bench.sh: the SPRT settings, allowed bounds and LTC paths of CONTRIBUTING.md section 4.
sprt_stc_tc=8+0.08
sprt_ltc_tc=40+0.4
sprt_stc_hash=16
sprt_ltc_hash=64
sprt_alpha=0.05
sprt_beta=0.05
sprt_gainer_bounds="0,5"
sprt_nonreg_bounds="-5,0"
sprt_early_gainer_bounds="0,10"
sprt_allowed_bounds="$sprt_gainer_bounds $sprt_nonreg_bounds $sprt_early_gainer_bounds"
sprt_ltc_paths="internal/search/ nets/"
sprt_early_ltc_paths="internal/search/limits.go internal/search/timecontrol.go internal/search/tt.go internal/search/ttrules.go nets/"
