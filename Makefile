.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1972-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1972 demo
grafico:
	./bin/ara1972 grafico assets/grafico.svg
serve:
	./bin/ara1972 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1972 grafico /tmp/ara1972-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1972-grafico-check.svg
	./bin/ara1972 demo > /dev/null
	./bin/ara1972 vinegar exemplo/vinegar.json > /dev/null
clean:
	rm -f bin/.ara1972-bin
