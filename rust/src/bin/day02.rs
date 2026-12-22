use std::collections::HashMap;
use std::fmt::Display;

use clap::Parser;
use rust::cli::Cli;

#[derive(Clone, Debug)]
enum Error {
    BadRoute { input_string: String },
    OutOfBound { position: usize, size: usize },
    NoChar { char: u8 },
}

impl Display for Error {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        let err_string = match self {
            Self::BadRoute { input_string } => format!("Bad pattern: {}", input_string),
            Self::OutOfBound { position, size } => format!("{} is not in {}", position, size),
            Self::NoChar { char } => format!("{} is not available", char),
        };
        write!(f, "{}", err_string)
    }
}

impl std::error::Error for Error {}

// I would like to design a type that represents the path
// since this is the second time that I am doing this, I know
// that there is no repeats in the solution.
/// Invariants:
///   - curr_pos is always a valid index of `pattern`.
struct Route {
    pattern: String,
    curr_pos: usize,
}

impl Route {
    pub fn new(value: &str) -> Result<Route, Error> {
        let mut seen = std::collections::HashSet::new();
        for i in value.bytes() {
            if !seen.insert(i) {
                return Err(Error::BadRoute {
                    input_string: value.to_string(),
                });
            }
        }
        Ok(Route {
            pattern: value.to_string(),
            curr_pos: 0,
        })
    }

    fn len(&self) -> usize {
        self.pattern.len()
    }

    /// method that will return the distance to the next char
    pub fn find_char_distance(&self, name: u8) -> Option<usize> {
        if let Some(loc) = self.find_char_index(name) {
            let curr_pos = self.curr_pos;
            if loc == curr_pos {
                Some(self.len())
            } else if loc > curr_pos {
                Some(loc - curr_pos)
            } else {
                Some((self.len() - curr_pos) + loc)
            }
        } else {
            None
        }
    }
    /// method that will return the distance to the next char
    pub fn find_char_index(&self, name: u8) -> Option<usize> {
        for (idx, char) in self.pattern.bytes().enumerate() {
            if name == char {
                return Some(idx);
            }
        }
        None
    }
    pub fn set_idx(&mut self, idx: usize) -> Result<(), Error> {
        if idx >= self.len() {
            return Err(Error::OutOfBound {
                position: idx,
                size: self.len(),
            });
        }
        self.curr_pos = idx;
        Ok(())
    }
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let cli = Cli::parse();
    let input_aux = std::fs::read_to_string(cli.input)?;
    let input = input_aux.trim();
    println!("Part 1: {}", part1(input)?);
    println!("Part 2: {}", part2(input)?);
    Ok(())
}

fn part1(input: &str) -> Result<usize, Error> {
    println!("{}", input);
    let mut pattern = Route::new("roygbv")?;
    let mut acc = 0;
    for instr in input.bytes() {
        let dist = pattern
            .find_char_distance(instr)
            .ok_or(Error::NoChar { char: instr })?;
        // println!("char: {}, dist: {}",instr, dist);
        let idx = pattern
            .find_char_index(instr)
            .ok_or(Error::NoChar { char: instr })?;
        // println!("idx: {}",idx);
        acc += dist;
        pattern.set_idx(idx)?;
    }
    Ok(acc)
}
fn part2(input: &str) -> Result<usize, Box<dyn std::error::Error>> {
    let pattern = "rvbgyo";
    let mut route = Route::new("roygbv")?;
    let counter = input.bytes().fold(HashMap::new(), |mut acc, item| {
        *acc.entry(item).or_insert(0) += 1;
        acc
    });
    let mut acc = 0;
    for key in pattern.bytes() {
        if let Some(v) = counter.get(&key) {
            for _ in 0..*v {
                acc += route
                    .find_char_distance(key)
                    .ok_or(Error::NoChar { char: key })?;
                route.set_idx(
                    route
                        .find_char_index(key)
                        .ok_or(Error::NoChar { char: key })?,
                )?;
            }
        }
    }
    Ok(acc)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_route_find_idx() -> Result<(), Box<dyn std::error::Error>> {
        let pattern = Route::new("roygbv")?;
        assert_eq!(0, pattern.find_char_index(b'r').unwrap());
        assert_eq!(1, pattern.find_char_index(b'o').unwrap());
        assert_eq!(2, pattern.find_char_index(b'y').unwrap());
        assert_eq!(3, pattern.find_char_index(b'g').unwrap());
        assert_eq!(4, pattern.find_char_index(b'b').unwrap());
        assert_eq!(5, pattern.find_char_index(b'v').unwrap());
        assert_eq!(None, pattern.find_char_index(b'x'));
        Ok(())
    }
    #[test]
    fn test_route_find_dist() -> Result<(), Box<dyn std::error::Error>> {
        let pattern = Route::new("roygbv")?;
        assert_eq!(6, pattern.find_char_distance(b'r').unwrap());
        assert_eq!(1, pattern.find_char_distance(b'o').unwrap());
        assert_eq!(2, pattern.find_char_distance(b'y').unwrap());
        assert_eq!(3, pattern.find_char_distance(b'g').unwrap());
        assert_eq!(4, pattern.find_char_distance(b'b').unwrap());
        assert_eq!(5, pattern.find_char_distance(b'v').unwrap());
        assert_eq!(None, pattern.find_char_distance(b'x'));
        Ok(())
    }
    #[test]
    fn test_part1_examples() -> Result<(), Box<dyn std::error::Error>> {
        assert_eq!(11, part1("roygbv").unwrap());
        assert_eq!(30, part1("vbgyor").unwrap());
        assert_eq!(35, part1("vvvvvv").unwrap());
        Ok(())
    }
    #[test]
    fn test_part2_examples() -> Result<(), Box<dyn std::error::Error>> {
        assert_eq!(32, part2("rybryb").unwrap());
        assert_eq!(33, part2("vrvbvg").unwrap());
        assert_eq!(55, part2("groovyyoyo").unwrap());
        assert_eq!(103, part2("roygbvroygbvroygbv").unwrap());
        Ok(())
    }
}
