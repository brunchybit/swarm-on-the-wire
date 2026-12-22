STUDY ?= $(if $(filter observe replay,$(MAKECMDGOALS)),006-calibration,001-broadcasts)
DATA = $(if $(filter 001-broadcasts,$(STUDY)),$(STUDY),$(STUDY)/published)
RAW ?= $(DATA)/raw
export STUDY RAW DATA

.PHONY: help summary verify report rerun collect historical
help:
	@echo 'Run from experiments/ or use make -C experiments <target>'
	@echo '  summary   Show the archived comparison table'
	@echo '  verify    Check hashes and regenerate every archived report in memory'
	@echo '  report    Write Markdown to stdout from RAW=$(RAW)'
	@echo '  rerun     Repeat the published commit under runs/'
	@echo "  collect   Measure a clean HEAD for a new evidence commit"
	@echo "  historical   Reconstruct the original pre-commit pilot with its patch"
	@echo "  observe   Stream local 006 responses (optional REQUEST=4)"
	@echo "  replay    Play recorded 006 responses (REQUEST=4 SPEED=0.25, 0 = instant)"
	@echo '  Current study: $(STUDY)'

summary:
	@sed '/^## Every observation/,$$d' "$$DATA/evidence.md"

verify:
	@cd "$$DATA" && { if command -v sha256sum >/dev/null; then sha256sum -c SHA256SUMS; else shasum -a 256 -c SHA256SUMS; fi; }
	@cd "$$STUDY" && go test -count=1 .
	@cd "$$STUDY" && if test "$$STUDY" = 001-broadcasts; then cd published && { if command -v sha256sum >/dev/null; then sha256sum -c SHA256SUMS; else shasum -a 256 -c SHA256SUMS; fi; }; fi
	@cd "$$STUDY" && if test -f verify.sh; then sh verify.sh; fi
	@echo 'Verified archive hashes and reports.'

report:
	@go run "./$$STUDY" "$$RAW"

rerun: verify
	@cd "$$STUDY" && sh ../run.sh rerun

collect:
	@cd "$$STUDY" && sh ../run.sh collect

historical: verify
	@cd "$$STUDY" && sh rerun.sh

.PHONY: observe replay check-viewer
observe replay: check-viewer
check-viewer:
	@test "$$STUDY" = 006-calibration || { echo 'Only 006-calibration supports this viewer.' >&2; exit 1; }

observe:
	@cd .. && sh experiments/006-calibration/measure.sh --observe

replay:
	@go run ./006-calibration replay
