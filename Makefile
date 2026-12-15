.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara660-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara660 demo

grafico:
	./bin/ara660 grafico assets/grafico.svg

serve:
	./bin/ara660 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara660 grafico /tmp/ara660-grafico-check.svg
	diff assets/grafico.svg /tmp/ara660-grafico-check.svg
	./bin/ara660 demo > /dev/null
	./bin/ara660 classificar exemplo/documentos.json > /dev/null

clean:
	rm -f bin/.ara660-bin
