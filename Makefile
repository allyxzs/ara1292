.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1292-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1292 demo
grafico:
	./bin/ara1292 grafico assets/grafico.svg
serve:
	./bin/ara1292 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1292 grafico .grafico-check.svg
	diff assets/grafico.svg .grafico-check.svg
	rm -f .grafico-check.svg
	./bin/ara1292 demo > /dev/null
	./bin/ara1292 panel exemplo/painel.json > /dev/null
clean:
	rm -f bin/.ara1292-bin .grafico-check.svg
