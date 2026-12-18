.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1768-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1768 demo
grafico:
	./bin/ara1768 grafico assets/grafico.svg
serve:
	./bin/ara1768 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1768 grafico /tmp/ara1768-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1768-grafico-check.svg
	./bin/ara1768 demo > /dev/null
	./bin/ara1768 lab exemplo/partidas.json > /dev/null
clean:
	rm -f bin/.ara1768-bin
