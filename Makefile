.PHONY: check check-saves check-tools build
build:
	go build -o mrss ./cmd/mrss
check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt needed"; exit 1; }
	go vet ./...
	go test ./...

# The comparisons with files RSS saved, which make check skips. The files
# hold serial numbers, so they are only in archives/ (not in git).
check-saves:
	MRSS_ARCHIVES=archives/rss-oracle MRSS_RSS_ARCHIVES=archives/rss-oracle \
	MRSS_RSS_MODELS=archives/rss-oracle-models \
	MRSS_GM300_ARCHIVES=archives/gm300-oracle MRSS_GM300_ORACLE=archives/gm300-oracle \
	go test -count=1 ./archive ./codeplug ./gm300
	MRSS_GM300_ARCHIVES=archives/gm300-real go test -count=1 -run TestRSSArchives ./gm300

# The VM scripts' own tests: python3 and 7z, no VM.
check-tools:
	python3 -I tools/rssvm/test_floppy.py
