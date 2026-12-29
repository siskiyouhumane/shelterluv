.PHONY: test check

test:
	go test ./...

# What must stay clean: formatting, vet and the tests.
check:
	@unformatted="$$(gofmt -l .)"; if [ -n "$$unformatted" ]; then echo "gofmt wants to change:"; echo "$$unformatted"; exit 1; fi
	go vet ./...
	go test ./...
