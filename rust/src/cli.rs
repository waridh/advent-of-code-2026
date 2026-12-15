use std::path::PathBuf;

use clap::{Parser, ValueEnum};

#[derive(Copy, Clone, Debug, ValueEnum)]
pub enum Part {
    One,
    Two
}

#[derive(Parser, Debug)]
pub struct Cli {
    /// Which part to run (1 or 2)
    #[arg(short, long, value_enum)]
    pub part: Part,

    /// The path to the input
    pub input: PathBuf,
}
