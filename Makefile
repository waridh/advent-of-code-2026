d ?= 1
day := $(shell printf "day%02d" $(d))

gen-rs:
	@mkdir -p rust/src/bin
	@printf '\n\nfn main() {\n\n    }\n\nfn part1(_input: &str) -> usize { 0 }\nfn part2(_input: &str) -> usize { 0 }\n' > rust/src/bin/$(day).rs

