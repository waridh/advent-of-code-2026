# Intended use here is that you can choose the day by
# assigning d=<day-num>
#
# Usage:
#     make gen d=1 
d ?= 1
day := $(shell printf "day%02d" $(d))

.PHONY: gen run test bench

gen:
	go run ./cmd/gen $(d)

test:
	go test -v ./$(day)

bench:
	go test -bench=. -benchmem ./$(day)
