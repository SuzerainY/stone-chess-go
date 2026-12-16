# Sourced by sprt.sh, ltc-batch.sh and scripts/ci/check-bench.sh: the SPRT settings, bounds, game caps, LTC paths, paths the bench is blind to and the path of the bench itself, of CONTRIBUTING.md section 4.
sprt_stc_tc=8+0.08
sprt_ltc_tc=40+0.4
sprt_stc_hash=16
sprt_ltc_hash=64
sprt_alpha=0.05
sprt_beta=0.05
sprt_gainer_bounds="0,10"
sprt_nonreg_bounds="-10,0"
sprt_stc_max_games=8000
sprt_ltc_max_games=3000
sprt_release_gainer_bounds="0,5"
sprt_release_nonreg_bounds="-5,0"
sprt_ltc_paths="internal/search/limits.go internal/search/timecontrol.go internal/search/tt.go internal/search/ttrules.go nets/"
sprt_exemptible_paths="internal/search/"
sprt_bench_blind_paths="internal/search/limits.go internal/search/timecontrol.go internal/search/searcher.go"
sprt_bench_path="internal/bench/"
sprt_ltc_batch_size=5
