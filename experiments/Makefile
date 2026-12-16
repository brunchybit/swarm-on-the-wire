STUDY ?= 001-broadcasts
RAW ?= $(STUDY)/raw
export STUDY RAW

.PHONY: help summary verify report rerun collect historical
help:
	@echo 'Run from experiments/ or use make -C experiments <target>'
	@echo '  summary   Show the archived comparison table'
	@echo '  verify    Check hashes and regenerate every archived report in memory'
	@echo '  report    Write Markdown to stdout from RAW=$(RAW)'
	@echo '  rerun     Repeat the published commit under runs/'
	@echo "  collect   Measure a clean HEAD for a new evidence commit"
	@echo "  historical   Reconstruct the original pre-commit pilot with its patch"
	@echo '  Current study: $(STUDY)'

summary:
	@sed '/^## Every observation/,$$d' "$$STUDY/evidence.md"

verify:
	@cd "$$STUDY" && { if command -v sha256sum >/dev/null; then sha256sum -c SHA256SUMS; else shasum -a 256 -c SHA256SUMS; fi; }
	@cd "$$STUDY" && go test -count=1 .
	@cd "$$STUDY" && if test -d published; then cd published && { if command -v sha256sum >/dev/null; then sha256sum -c SHA256SUMS; else shasum -a 256 -c SHA256SUMS; fi; }; fi
	@echo 'Verified archive hashes and reports.'

report:
	@go run "./$$STUDY" "$$RAW"

rerun: verify
	@cd "$$STUDY" && sh run.sh rerun

collect:
	@cd "$$STUDY" && sh run.sh collect

historical: verify
	@cd "$$STUDY" && sh rerun.sh
