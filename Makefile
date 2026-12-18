.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2072-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2072 demo
grafico:
	./bin/ara2072 grafico assets/grafico.svg
serve:
	./bin/ara2072 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2072 grafico /tmp/ara2072-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2072-grafico-check.svg
	./bin/ara2072 demo > /dev/null
	./bin/ara2072 notebook exemplo/sessoes.json > /dev/null
clean:
	rm -f bin/.ara2072-bin
