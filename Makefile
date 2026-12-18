.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1464-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1464 demo
grafico:
	./bin/ara1464 grafico assets/grafico.svg
serve:
	./bin/ara1464 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1464 grafico /tmp/ara1464-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1464-grafico-check.svg
	./bin/ara1464 demo > /dev/null
	./bin/ara1464 plan exemplo/constelacao.json > /dev/null
clean:
	rm -f bin/.ara1464-bin
