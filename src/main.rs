//
// B F B S . R S
//
// main.rs last edited on Thu Dec 31 22:42:03 2026 as v0.1.12 by O.H.
//
// This ChatGPT code appears to calculate test cases correctly
// However cargo did not successfully compile the needed 
// dependencies on Windows, like it did on linux and MacOS.
//
// The rug crate provides arbitrary precision calculation
// capability (using gmp-mpfr-sys) and the csv crate provides
// the ability to read in comma separated variable data.
//
// requires Cargo.toml as follows; -
// [package]
// name = "bfbs"
// version = "0.1.12"
// edition = "2024"
//
// [dependencies]
// csv = "1.3"
// rug = "1"
// clap = { version = "4", features = ["derive"] }
//
// Build with `cargo build --release`
// Run with `cargo run -- <options> <csv file>`
// Options are shown with `cargo run -- --help`
//
// Command line run examples:
//   cargo run -- test/heights.csv
//   cargo r -- -P 80 -p 16 -s 60 test/NIST_StRD_NumAcc4.dat
//   cargo run --release -- --precision 320 --print_digits 80 test/data.csv
//
// Building on Ubuntu may require installation of m4 (i.e. sudo apt install m4)
// to allow gmp-mpfr-sys to build correctly.
//

//
// v0.1.12 Added mid-range to output
// v0.1.11 Added skewness (Y1) and excess kurtosis (Y2) to output
// v0.1.10 Added population variance (σ²) and population standard deviation (σ) to output
// v0.1.9 AI fix for output column order, and added some comments to code
// v0.1.8 suppress time output with --quiet option
// v0.1.7 Added elapsed execution time output
// v0.1.6 Added median to output
// v0.1.3 Added minimum, maximum and range to output
//

//
// Known issues, not yet fixed; -
//

use clap::Parser;
use csv::ReaderBuilder;
use std::io::{BufRead, BufReader};
use rug::{Float};
use std::collections::HashMap;
use std::fs::File;
use std::path::PathBuf;
use std::time::Instant;

/// Default precision to use for calculations (in bits)
const DEFAULT_PRECISION: u32 = 256;
const DEFAULT_DIGITS: usize = 64;

pub const MAIN_NAME: &'static str = env!("CARGO_PKG_NAME");
pub const MAIN_VERSION: &'static str = env!("CARGO_PKG_VERSION");

// MARK: - Command-line arguments
/// Command-line arguments
#[derive(Parser, Debug)]
#[command(name = "bfbs:")]
#[command(about = "Calculate stats (minimum, mean, maximum, range, sum, variance, stddev) from CSV columns")]
#[clap(author, version, about = None, long_about = None)]
struct Args {
    /// Input CSV files
    #[arg(required = true)]
    files: Vec<PathBuf>,

    /// Comment line prefix character
    #[arg(short = 'c', long = "comment_char", default_value = "#")]
    comment_char: char,

    /// Display numbers using scientific notation
    #[arg(short = 'e', long = "scientific" )]
    scientific: bool,

    /// Specify if the CSV has a header row
    #[arg(short = 'H', long = "header")]
    has_header: bool,

    /// Number of digits to show in output
    #[arg(short = 'p', long = "print_digits", default_value_t = DEFAULT_DIGITS)]
    digits: usize,

    /// Bit precision for calculations (between 16 and 1024)
    #[arg(short = 'P', long = "precision", default_value_t = DEFAULT_PRECISION,
        value_parser = clap::value_parser!(u32).range(16..=1024))]
    precision: u32,

    /// Number of lines to skip at the start of each file
    #[arg(short = 's', long = "skip", default_value_t = 0)]
    skip_lines: usize,

    /// Output extra information
    #[arg(short = 'v', long = "verbose")]
    verbose: bool,

    /// Don't output version or timing information
    #[arg(short = 'q', long = "quiet")]
    quiet: bool,
    
}

#[derive(Debug)]
struct ColumnStats {
    count: usize,
    sum: Float,
    max: Float,
    min: Float,
    values: Vec<Float>,
    sum_sq_diff: Option<Float>,     // Cache sum of differences squared
    std_dev: Option<Float>,         // Cache standard deviation
    sum_cube_diff: Option<Float>,   // Cache sum of differences cubed
    sum_quad_diff: Option<Float>,   // Cache sum of differences to the fourth power
}

// MARK: - ColumnStats implementation

impl ColumnStats {
    fn new(precision: u32) -> Self {
        Self {
            count: 0,
            sum: Float::with_val(precision, 0),
            max: Float::with_val(precision, 0),
            min: Float::with_val(precision, 0),
            values: Vec::new(),
            sum_sq_diff: None,  // Initialize as None
            std_dev: None,  // Initialize as None
            sum_cube_diff: None,  // Initialize as None
            sum_quad_diff: None,  // Initialize as None
        }
    }

    fn add(&mut self, value: Float) {
        self.sum += &value;
        if self.count == 0 {
            self.max = value.clone();
            self.min = value.clone();
        } else {
            if self.max < value {
                self.max = value.clone()
            }
            if self.min > value {
                self.min = value.clone()
            } 
        }
        self.values.push(value);
        self.count += 1;
    }

    fn cnt(&self) -> &usize {
        &self.count
    }

    fn sum(&self, _precision: u32) -> &Float {
        &self.sum
    }

    fn maximum(&self, _precision: u32) -> &Float {
        &self.max
    }

    fn minimum(&self, _precision: u32) -> &Float {
        &self.min
    }

    fn range(&self, _precision: u32) -> Float {
        &self.max - self.min.clone()
    }

    fn mid_range(&self, _precision: u32) -> Float {
        (&self.max + self.min.clone()) / Float::with_val(_precision, 2)
    }

    fn mean(&self, precision: u32) -> Float {
        if self.count == 0 {
            return Float::with_val(precision, 0);
        }
        &self.sum / Float::with_val(precision, self.count)
    }

    fn sum_of_differences_squared(&mut self, precision: u32) -> Float {
        if self.sum_sq_diff.is_none() {
            if self.count == 0 {
                self.sum_sq_diff = Some(Float::with_val(precision, 0));
            } else {
                let mean = self.mean(precision);
                let mut sum_sq_diff = Float::with_val(precision, 0);
                for v in &self.values {
                    let diff = Float::with_val(precision, v - &mean);
                    sum_sq_diff += diff.square();
                }
                self.sum_sq_diff = Some(sum_sq_diff);
            }
        }
        self.sum_sq_diff.as_ref().unwrap().clone()
    }

    fn sum_of_differences_cubed(&mut self, precision: u32) -> Float {
        if self.sum_cube_diff.is_none() {
            if self.count == 0 {
                self.sum_cube_diff = Some(Float::with_val(precision, 0));
            } else {
                let mean = self.mean(precision);
                let mut sum_cube_diff = Float::with_val(precision, 0);
                for v in &self.values {
                    let diff = Float::with_val(precision, v - &mean);
                    sum_cube_diff += &diff.clone() * diff.square();
                }
                self.sum_cube_diff = Some(sum_cube_diff);
            }
        }
        self.sum_cube_diff.as_ref().unwrap().clone()
    }

    fn sum_of_differences_quartic(&mut self, precision: u32) -> Float {
        if self.sum_quad_diff.is_none() {
            if self.count == 0 {
                self.sum_quad_diff = Some(Float::with_val(precision, 0));
            } else {
                let mean = self.mean(precision);
                let mut sum_quad_diff = Float::with_val(precision, 0);
                for v in &self.values {
                    let diff = Float::with_val(precision, v - &mean);
                    sum_quad_diff += &diff.clone().square() * diff.square();
                }
                self.sum_quad_diff = Some(sum_quad_diff);
            }
        }
        self.sum_quad_diff.as_ref().unwrap().clone()
    }

    fn variance(&mut self, precision: u32) -> Float {
        self.sum_of_differences_squared(precision) / Float::with_val(precision, self.count - 1)
    }

    fn population_variance(&mut self, precision: u32) -> Float {
        self.sum_of_differences_squared(precision) / Float::with_val(precision, self.count)
    }

    fn stddev(&mut self, precision: u32) -> Float {
        if self.std_dev.is_none() {
            self.std_dev = Some(self.variance(precision).sqrt());
        }
        self.std_dev.as_ref().unwrap().clone()
    }

    fn population_stddev(&mut self, precision: u32) -> Float {
        self.population_variance(precision).sqrt()
    }

    fn kurtosis(&mut self, precision: u32) -> Float {
        let n = Float::with_val(precision, self.count);
        let sum_quad_diff = self.sum_of_differences_quartic(precision);
        let sum_sq_diff = self.sum_of_differences_squared(precision);

        if self.count < 4 {
            return Float::with_val(precision, 0); // Not enough data for kurtosis
        }

        let numerator = n.clone() * (n.clone() + 1) * sum_quad_diff / sum_sq_diff.square();
        let numerator2 = numerator - Float::with_val(precision, 3) * (n.clone() - 1);
        let excess_kurtosis = numerator2 * (n.clone() - 1) / ((n.clone() - 2) * (n.clone() - 3));
 
        excess_kurtosis
    }

    fn skewness(&mut self, precision: u32) -> Float {
        let n = Float::with_val(precision, self.count);
        let sum_cube_diff = self.sum_of_differences_cubed(precision);

        if self.count < 3 {
            return Float::with_val(precision, 0); // Not enough data for skewness
        }

        let numerator = n.clone() * sum_cube_diff;
        let denominator = (n.clone() - 1) * (n.clone() - 2) * self.stddev(precision) * self.stddev(precision) * self.stddev(precision); // stddev^3

        numerator / denominator
    }

    /// Compute the median of all values
    fn median(&self, precision: u32) -> Float {
        if self.count == 0 {
            return Float::with_val(precision, 0);
        }

        let mut sorted = self.values.clone();
        sorted.sort_by(|a, b| a.partial_cmp(b).unwrap());

        if self.count % 2 == 1 {
            // Odd number of elements — middle value
            sorted[self.count / 2].clone()
        } else {
            // Even number of elements — average of two middle values
            let mid = self.count / 2;
            let sum_of_mids = Float::with_val(precision, &sorted[mid - 1]) + &sorted[mid].clone();
            sum_of_mids / Float::with_val(precision, 2)
        }
    }
}

fn format_float(value: &Float, scientific: bool, digits: usize) -> String {
    if scientific {
        format!("{:.*e}", digits, value)
    } else {
        format!("{:.*}", digits, value)
    }
}

// MARK: - Process CSV file

fn process_file(
    path: &PathBuf,
    precision: u32,
    has_header: bool,
    skip_lines: usize,
    comment_char: char,
) -> csv::Result<(Vec<String>, HashMap<String, ColumnStats>)> {
    let file = File::open(path)?;
    let reader = BufReader::new(file);

    // Filter lines: skip blank and comment lines
    let filtered_lines: Vec<String> = reader
        .lines()
        .skip(skip_lines) // Skip N lines at the start
        .filter_map(|line| {
            if let Ok(ref l) = line {
                let trimmed = l.trim();
                if trimmed.is_empty() || trimmed.starts_with(comment_char) {
                    return None;
                }
            }
            line.ok()
        })
        .collect();

    let csv_data = filtered_lines.join("\n");
    let mut rdr = ReaderBuilder::new()
        .has_headers(has_header)
        .from_reader(csv_data.as_bytes());
        
    let headers: Vec<String>;
    let mut stats: HashMap<String, ColumnStats>;

    if has_header {
        let hdrs = rdr.headers()?.clone();
        headers = hdrs.iter().map(|s| s.to_string()).collect();
    } else {
        // Read first record to get column count and generate default headers
        let mut records = rdr.records();
        let first_record = match records.next() {
            Some(Ok(rec)) => rec,
            Some(Err(e)) => return Err(e),
            None => return Ok((Vec::new(), HashMap::new())), // empty file
        };

        let col_count = first_record.len();
        headers = (1..=col_count)
            .map(|i| format!("{}", i))
            .collect();

        stats = headers
            .iter()
            .map(|h| (h.clone(), ColumnStats::new(precision)))
            .collect();

        for (header, value_str) in headers.iter().zip(first_record.iter()) {
            if let Ok(value) = Float::parse(value_str) {
                if let Some(col) = stats.get_mut(header) {
                    col.add(Float::with_val(precision, value));
                }
            }
        }

        // Continue with remaining records
        for result in records {
            let record = result?;
            for (header, value_str) in headers.iter().zip(record.iter()) {
                if let Ok(value) = Float::parse(value_str) {
                    if let Some(col) = stats.get_mut(header) {
                        col.add(Float::with_val(precision, value));
                    }
                }
            }
        }

        return Ok((headers, stats));
    }

    // Case: has_header = true
    stats = headers
        .iter()
        .map(|h| (h.clone(), ColumnStats::new(precision)))
        .collect();

    for result in rdr.records() {
        let record = result?;
        for (header, value_str) in headers.iter().zip(record.iter()) {
            if let Ok(value) = Float::parse(value_str) {
                if let Some(col) = stats.get_mut(header) {
                    col.add(Float::with_val(precision, value));
                }
            }
        }
    }

    Ok((headers, stats))
}

// MARK: - Main function

fn main() {
    // Record the start time
    let start = Instant::now();

    // Parse command-line arguments
    let mut args = Args::parse();
    args.digits = args.digits.clamp(0, 256);    // No user warning, but limit number of digits to output
    args.skip_lines = args.skip_lines.clamp(0, 2048);    // No user warning, but limit skipped input lines

    // Output version and environment information
    if ! args.quiet {
        println!("{} version v{}", MAIN_NAME, MAIN_VERSION);
    }
    println!(
        "Info: Using {} bit mantissa precision (about {} decimal digits) for calculation.",
        args.precision, (0.30103 * args.precision as f32).floor() as i32
    );
    println!(
        "Info: Using {} digit {} print out.",
        args.digits,
        if args.scientific { "scientific" } else { "decimal" }
    );
    if args.skip_lines > 0 {
        println!(
            "Info: Skipping {} lines at the start of each file.",
            args.skip_lines
        );
    }
    println!();     // Add blank line for better readability

    for file in args.files.iter() {
        println!("Processing file: {:?}", file);

        match process_file(
            file,
            args.precision,
            args.has_header,
            args.skip_lines,
            args.comment_char,
        ) {
            Ok((headers, mut stats)) => {  // Make stats mutable here
                // iterate in the original column order stored in headers
                for col in headers {
                    if let Some(data) = stats.get_mut(&col) {  // Use get_mut to allow mutation for caching
                        println!("Column: {}", col);
                        println!("  Count         : {}", data.cnt());
                        println!("  Minimum       : {}", format_float(&data.minimum(args.precision), args.scientific, args.digits));
                        println!("  Mean          : {}", format_float(&data.mean(args.precision), args.scientific, args.digits));
                        println!("  Median        : {}", format_float(&data.median(args.precision), args.scientific, args.digits));
                        println!("  Mid-Range     : {}", format_float(&data.mid_range(args.precision), args.scientific, args.digits));
                        println!("  Maximum       : {}", format_float(&data.maximum(args.precision), args.scientific, args.digits));
                        println!("  Range         : {}", format_float(&data.range(args.precision), args.scientific, args.digits));
                        println!("  Sum           : {}", format_float(&data.sum(args.precision), args.scientific, args.digits));
                        println!("  Variance (s²) : {}", format_float(&data.variance(args.precision), args.scientific, args.digits));
                        println!("  Std. Dev. (s) : {}", format_float(&data.stddev(args.precision), args.scientific, args.digits));
                        println!("  Variance (σ²) : {}", format_float(&data.population_variance(args.precision), args.scientific, args.digits));
                        println!("  Std. Dev. (σ) : {}", format_float(&data.population_stddev(args.precision), args.scientific, args.digits));
                        println!("  Skewness (G1) : {}", format_float(&data.skewness(args.precision), args.scientific, args.digits));
                        println!("  Excess Kurtosis (G2) : {}", format_float(&data.kurtosis(args.precision), args.scientific, args.digits));
                        println!();     // Add blank line for better readability between columns
                    }
                }
            }
            Err(e) => eprintln!("Error processing {:?}: {}\n", file, e),
        }
    }
    
    if ! args.quiet {
        // Calculate the elapsed time
        let duration = start.elapsed();
        // Print the elapsed time
        println!("bfbs (rust executable) time taken: {:.6} [sec]", duration.as_secs_f64());
    }
}
