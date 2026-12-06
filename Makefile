d ?= 1
day := $(shell printf "day%02d" $(d))

.PHONY: gen run test bench

gen:
	go run ./cmd/gen $(d)

run:
	go run ./$(day)

test:
	go test -v ./$(day)

bench:
	go test -bench=. -benchmem ./$(day)
