use std::collections::HashMap;
use std::fs::File;
use std::io::{BufRead, BufReader};

use clap::Parser;
/// the main module for the first day
use rust::cli::{Cli, Part};

enum Order {
    Ascending,
    Descending,
}
fn lookup<I, S>(reader: I, order: Order) -> Result<i64, Box<dyn std::error::Error>>
where
    I: IntoIterator<Item = S>,
    S: AsRef<str>,
{
    let mut alist: Vec<_> = reader
        .into_iter()
        .map(|ele| ele.as_ref().parse::<i64>())
        .try_fold(HashMap::new(), |mut acc, ele| {
            acc.entry(ele?).and_modify(|c| *c += 1).or_insert(1);
            Ok::<HashMap<i64, i64>, Box<dyn std::error::Error>>(acc)
        })?
        .into_iter()
        .collect();
    alist.sort_by(|a, b| {
        let ord = a.1.cmp(&b.1);
        match order {
            Order::Ascending => ord,
            Order::Descending => ord.reverse(),
        }
    });
    Ok(alist
        .into_iter()
        .map(|(k, _)| k)
        .take(3)
        .fold(1, |acc, ele| acc * ele))
}

fn part1<I, S>(reader: I) -> Result<i64, Box<dyn std::error::Error>>
where
    I: IntoIterator<Item = S>,
    S: AsRef<str>,
{
    lookup(reader, Order::Descending)
}
fn part2<I, S>(reader: I) -> Result<i64, Box<dyn std::error::Error>>
where
    I: IntoIterator<Item = S>,
    S: AsRef<str>,
{
    lookup(reader, Order::Ascending)
}

fn cons_iterator(reader: impl BufRead) -> impl IntoIterator<Item = impl AsRef<str>>
{
    reader
        .lines()
        .map_while(Result::ok)
        .filter(|s| !s.trim().is_empty())
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let cli = Cli::parse();
    let file = File::open(cli.input)?;
    let reader = BufReader::new(file);
    match cli.part {
        Part::One => println!("{}", part1(cons_iterator(reader))?),
        Part::Two => println!("{}", part2(cons_iterator(reader))?),
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    const SAMPLE: &str = "57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76";

    #[test]
    fn test_part1() -> Result<(), Box<dyn std::error::Error>> {
        let res = part1(SAMPLE.lines().map(String::from));

        assert_eq!(res?, 186276);
        Ok(())
    }
    #[test]
    fn test_part2() -> Result<(), Box<dyn std::error::Error>> {
        let res = part2(SAMPLE.lines().map(String::from));

        assert_eq!(res?, 193050);
        Ok(())
    }
}
