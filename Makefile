d ?= 1
day := $(shell printf "day%02d" $(d))

gen-rs:
	@mkdir -p rust/src/bin
	@printf '\n\nfn main() {\n\n    println!("Part 1: {}", part1(input));\n    println!("Part 2: {}", part2(input));\n}\n\nfn part1(_input: &str) -> usize { 0 }\nfn part2(_input: &str) -> usize { 0 }\n' > rust/src/bin/$(day).rs

rs:
	cargo run --manifest-path rust/Cargo.toml --release --bin $(day)
