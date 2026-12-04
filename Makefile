# Quality gates for consolizer. "make check" runs every gate that CI runs.

GO ?= go
BENCHMARK_BASELINE := test_data/benchmarks/update_display_baseline.txt
BENCHMARK_OUTPUT ?= $(shell mktemp -t consolizer-bench-XXXXXX.txt)

.PHONY: check fmt-check vet staticcheck staticcheck-baseline test test-east-asian api-check api-snapshot \
	goldens-update bench bench-baseline

check: fmt-check vet staticcheck test test-east-asian api-check

fmt-check:
	@unformatted="$$(gofmt -l $$(git ls-files '*.go'))"; \
	if [ -n "$$unformatted" ]; then \
		echo "These files are not gofmt-formatted; run 'gofmt -w' on them:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet:
	$(GO) vet ./...

staticcheck:
	scripts/staticcheck_baseline.sh check

staticcheck-baseline:
	scripts/staticcheck_baseline.sh update

# The frame-trace and key-contract golden checks run as part of the ordinary test suite.
test:
	$(GO) test -race -count=1 ./...

# Width tests that depend on the East Asian ambiguous-width setting run only when it is set.
test-east-asian:
	RUNEWIDTH_EASTASIAN=1 $(GO) test -count=1 -run 'TestOracleMatchesTcellCellBufferEastAsian' ./stringformat/

api-check:
	scripts/api_snapshot.sh check

api-snapshot:
	scripts/api_snapshot.sh update

goldens-update:
	UPDATE_FRAME_TRACES=true $(GO) test -count=1 -run 'TestFrameTraces' .
	UPDATE_KEY_CONTRACT=true $(GO) test -count=1 -run 'TestKeyNameContract' ./backend/tcellbackend/
	UPDATE_KEY_CONTRACT=true $(GO) test -count=1 -run 'TestKeyContractTableIsCurrent' ./backend/tcellbackend/

# Benchmark results only compare meaningfully on the machine that recorded the baseline.
bench:
	$(GO) test -run '^$$' -bench BenchmarkUpdateDisplay -count 10 . | tee $(BENCHMARK_OUTPUT)
	@echo "Compare with: benchstat $(BENCHMARK_BASELINE) $(BENCHMARK_OUTPUT)"

bench-baseline:
	$(GO) test -run '^$$' -bench BenchmarkUpdateDisplay -count 10 . > $(BENCHMARK_BASELINE)
