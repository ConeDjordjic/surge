build:
	go build -o surge .

test:
	go test ./... -v

bench:
	go test -bench=. -benchmem ./internal/stats/

lint:
	go vet ./...

install:
	go install .

clean:
	rm -f surge

.PHONY: build test bench lint install clean
