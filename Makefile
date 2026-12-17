.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1212-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1212 demo
grafico:
	./bin/ara1212 grafico assets/grafico.svg
serve:
	./bin/ara1212 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1212 grafico /tmp/ara1212-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1212-grafico-check.svg
	./bin/ara1212 demo > /dev/null
	./bin/ara1212 panel exemplo/prateleiras.json > /dev/null
clean:
	rm -f bin/.ara1212-bin
