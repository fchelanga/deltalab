GO ?= go
PYTHON ?= python3
export PYTHONDONTWRITEBYTECODE := 1
export TZ := UTC

.PHONY: build test parity audit study report check race fuzz bench smoke
build:
	mkdir -p bin
	$(GO) build -buildvcs=false -trimpath -o bin/ ./cmd/...
test:
	$(GO) test -buildvcs=false -cover ./...
	$(GO) vet -buildvcs=false ./...
race:
	$(GO) test -buildvcs=false -race ./...
fuzz:
	$(GO) test ./matcher -fuzz=FuzzAlignment -parallel=2 -fuzztime=5s
	$(GO) test ./patch -fuzz=FuzzInverse -parallel=2 -fuzztime=5s
	$(GO) test ./render -fuzz=FuzzHTML -parallel=2 -fuzztime=5s
bench:
	$(GO) test ./matcher -run '^$$' -bench=. -benchmem -count=3 -benchtime=100ms
parity: build
	$(PYTHON) study/compare.py
study: build
	./bin/delta-study
audit: study
	$(PYTHON) study/audit.py
report:
	$(PYTHON) study/report.py
smoke: build
	$(PYTHON) study/roundtrip.py
check: test parity smoke audit
