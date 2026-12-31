//
// B F B S . G O
//
// bfbs.go last edited on Wed Dec 25 23:04:33 2026 as v0.0.13 by O.H.
//
// This script reads one or more CSV files, containing one or more columns of
// numbers and calculates basic statistics for each column (including sum,
// average, variance and standard deviation) and outputs the results.
//

//
// The exit code for a successful execution is 0
//  1 is the exit code if the user failed to supply file names on the command line
//  2 is the exit code if the requested output file could not be created
//  bit 2 (i.e. 4) is set in the exit code if any input file could not be opened
//  bit 3 (i.e. 8) is set in the exit code if any error occurred while skipping start lines
//  bit 4 (i.e. 16) is set in the exit code if any error occurred while reading headers
//  bit 5 (i.e. 32) is set in the exit code if any error occurred while reading data
//  bit 6 (i.e. 64) is set in the exit code if any invalid data value(s) were encountered
//  bit 7 (i.e. 128) is set in the exit code if any column had no valid data
//

//
// This code is the results of the following ChatGPT prompts; -
//  1. Please write a golang program that reads one or more
//  comma separated value data files containing one or more
//  columns of numbers and calculates the sum, mean, variance
//  and standard deviation for each column using the arbitrary-
//  precision floating point arithmetic package math/big
//  and writes out the results grouped by column number.
//  2. Please adjust the code to tolerate leading spaces in front
//  of the numbers.
//  3. Please adjust the code so that when more than one file is provided
//  that the stats are reset for the new files data columns
//  and also output the name of each file as it is processed.
//  4. Please enhance the code to include column headers if they exist,
//  and to handle blank rows and handle missing values more gracefully.
//  5. Please enhance the code to ignore lines that begin with the hash
//  character as comment lines and allow a number of lines at the
//  start of each file to be skipped as specified by a command line
//  option.
//  6. Running the code with --headers code gives the following error:
//  >bfbs.exe --headers data.csv
//  Processing file: data.csv
//  2025/09/01 21:34:52 Error reading header in data.csv: record on line 2: wrong number of fields
//  7. Please provide a --precision option to control the precision of
//  the conversion and calculations and provide a --output_digits option
//  to control how many digits are output in the results.
//  8. Please add min, median, max, range, skew, kurtosis as additional statistics
//  9. Please add output to a CSV file.
//  10. Please add an option to show the output on scientific format.
//  11. Please add an announcement info at the start of output that has
//  the program name and version number, then the version of golang
//  that built the code and then the version numbers of the packages
//  used if they exist and finally output the precision and output
//  digits being used.
//

// This code has been tested on Windows 10 with Go 1.25.0 and
// appears to work correctly. It also builds and appears to work
// correctly with Go 1.25.0 on MacOS Sequoia/Tahoe. It should work on
// any platform that supports Go and the math/big package.``

// v0.0.13 2026-12-31 Added mid-range to output
// v0.0.12 2026-12-25 Changed skewness (G1) and excess kurtosis (G2) calculations.
// v0.0.11 2026-12-23 Removed float64 approximations for skewness and kurtosis.
// v0.0.10 2026-03-29 Changed output labels to use σ² and σ symbols.
//                    changed -output_digits to -print_digits option.
// v0.0.9 2025-11-15 -quiet now suppresses elapsed time output. Added some exit error codes.
// v0.0.8 2025-11-08 Added elapsed time output.
// v0.0.7 2025-09-29 Added --quiet option and rearranged CSV output order.
// v0.0.6 2025-09-12 Added Big kurtosis & skewness calculation and output.

package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math/big"
	"os"
	"runtime"
	"sort"
	"strings"
	"time" // time.Now()
)

const (
	programName    = "bfbs"
	programVersion = "v0.0.13"
)

type ColumnStats struct {
	Header   string
	Values   []*big.Float
	Sum      *big.Float
	Mean     *big.Float
	Var      *big.Float
	StdDev   *big.Float
	VarN     *big.Float
	StdDevN  *big.Float
	Min      *big.Float
	Max      *big.Float
	MidRange *big.Float
	Median   *big.Float
	Range    *big.Float
	SkewBig  *big.Float
	KurtBig  *big.Float
}

// MARK: Main function

func main() {
	// capture start time for later use to calc elapsed execution time
	start_time := time.Now()

	var exitCode int = 0                 // default to success
	defer func() { os.Exit(exitCode) }() // ensure exit code is set at end of main()

	// process any command line options
	headersFlag := flag.Bool("headers", false, "Indicates that the first non-skipped row of the CSV contains headers")
	skipLines := flag.Int("skip", 0, "Number of lines to skip at the start of each file (before headers or data)")
	precisionFlag := flag.Int("precision", 256, "Floating-point precision (in bits) for calculations")
	outputDigits := flag.Int("print_digits", 64, "Number of digits to show in output")
	outputCSV := flag.String("out", "", "Write computed statistics to a CSV file")
	scientificFlag := flag.Bool("scientific", false, "Show numeric output in scientific notation")
	quietFlag := flag.Bool("quiet", false, "Suppress version and elapsed execution time output")

	flag.Parse()
	files := flag.Args()

	//
	if !*quietFlag {
		fmt.Printf("%s %s\n", programName, programVersion)
		fmt.Printf("Built with Go version: %s\n", runtime.Version())
	}
	// Note: math/big is part of the Go standard library so no version number
	fmt.Printf("Using %d bits calculation precision", *precisionFlag)
	fmt.Printf(" and %d digits output precision\n", *outputDigits)

	// Check for input files
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "\nError: No input files specified. Please provide at least one file name.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n %s [options] <file1.csv> [<file2.csv> ...]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, " run command  \"%s -help\"  to see the available options\n", os.Args[0])
		exitCode = 1
		return // exit with code 1 for no files specified
	}

	// Prepare CSV output if requested
	var outFile *os.File
	var csvWriter *csv.Writer
	if *outputCSV != "" {
		var err error
		outFile, err = os.Create(*outputCSV)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nError: Failed to create output CSV file: %v\n", err)
			exitCode = 2
			return // exit with code 2 for output file creation failure
		}
		defer outFile.Close()

		csvWriter = csv.NewWriter(outFile)
		defer csvWriter.Flush() // Ensure data is written to file - this deferred Flush will run before outFile.Close()

		// Write CSV header
		csvWriter.Write([]string{
			"File", "Column", "Count", "Min", "Mean", "Median", "Mid-Range", "Max", "Range", "Sum", "Variance", "StdDev",
			"VarianceN", "StdDevN", "Skewness", "ExcessKurtosis",
		})
	}

	// Process each file
	for _, filename := range files {
		fmt.Printf("\nInfo: Processing file: \"%s\"\n", filename)

		file, err := os.Open(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nError: Failed to open file named \"%s\": %v\n", filename, err)
			exitCode |= 4 // set bit 2 for input file open error
			continue
		} else {
			defer file.Close()
		}

		reader := csv.NewReader(file)
		reader.LazyQuotes = true
		reader.FieldsPerRecord = -1

		var headers []string
		var columns = make(map[int]*ColumnStats)

		linesRead := 0
		for linesRead < *skipLines {
			_, err := reader.Read()
			if err != nil {
				fmt.Fprintf(os.Stderr, "\nError skipping line %d in %s: %v\n", linesRead+1, filename, err)
				exitCode |= 8 // set bit 3 for line skipping in input file read error
			}
			linesRead++
		}

		if *headersFlag {
			for {
				record, err := reader.Read()
				if err != nil {
					fmt.Fprintf(os.Stderr, "\nError reading header in %s: %v\n", filename, err)
					exitCode |= 16 // set bit 4 for header read error
				}
				linesRead++

				if isCommentOrBlank(record) {
					continue
				}

				headers = record
				break
			}
		}

		rowIndex := linesRead
		for {
			record, err := reader.Read()
			if err != nil {
				if err.Error() != "EOF" {
					fmt.Fprintf(os.Stderr, "\nError reading CSV data in %s: %v\n", filename, err)
					exitCode |= 32 // set bit 5 for header read error
				}
				break
			}
			rowIndex++

			if isCommentOrBlank(record) {
				continue
			}

			for i, field := range record {
				trimmed := strings.TrimSpace(field)
				if trimmed == "" {
					continue
				}

				val, _, err := big.ParseFloat(trimmed, 10, uint(*precisionFlag), big.ToNearestEven)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Warning: skipping invalid value '%s' at row %d, column %d in file %s\n",
						field, rowIndex, i+1, filename)
					exitCode |= 64 // set bit 6 for invalid data value(s) encountered
					continue
				}

				if _, exists := columns[i]; !exists {
					header := fmt.Sprintf("Column %d", i+1)
					if i < len(headers) {
						header = strings.TrimSpace(headers[i])
					}
					columns[i] = &ColumnStats{
						Header:   header,
						Min:      newFloatWithPrec(*precisionFlag),
						Mean:     newFloatWithPrec(*precisionFlag),
						Median:   newFloatWithPrec(*precisionFlag),
						MidRange: newFloatWithPrec(*precisionFlag),
						Max:      newFloatWithPrec(*precisionFlag),
						Range:    newFloatWithPrec(*precisionFlag),
						Sum:      newFloatWithPrec(*precisionFlag),
						Var:      newFloatWithPrec(*precisionFlag),
						StdDev:   newFloatWithPrec(*precisionFlag),
						VarN:     newFloatWithPrec(*precisionFlag),
						StdDevN:  newFloatWithPrec(*precisionFlag),
						SkewBig:  newFloatWithPrec(*precisionFlag),
						KurtBig:  newFloatWithPrec(*precisionFlag),
					}
				}

				columns[i].Values = append(columns[i].Values, val)
				columns[i].Sum.Add(columns[i].Sum, val)
			}
		}

		// Calculate stats
		for i := 0; i < len(columns); i++ {
			stats, ok := columns[i]
			if !ok || len(stats.Values) == 0 {
				fmt.Printf("  %s: No valid data\n", getColumnName(headers, i))
				exitCode |= 128 // set bit 7 for no valid data in at least one column
				continue
			}

			n := newFloatWithPrec(*precisionFlag).SetFloat64(float64(len(stats.Values)))
			stats.Mean.Quo(stats.Sum, n)

			sumSquares := newFloatWithPrec(*precisionFlag)
			sumCubes := newFloatWithPrec(*precisionFlag)
			sum4thPowers := newFloatWithPrec(*precisionFlag)
			for _, x := range stats.Values {
				diff := newFloatWithPrec(*precisionFlag).Sub(x, stats.Mean)
				square := newFloatWithPrec(*precisionFlag).Mul(diff, diff)
				sumSquares.Add(sumSquares, square)
				cube := newFloatWithPrec(*precisionFlag).Mul(square, diff)
				sumCubes.Add(sumCubes, cube)
				fourthPower := newFloatWithPrec(*precisionFlag).Mul(cube, diff)
				sum4thPowers.Add(sum4thPowers, fourthPower)
			}

			if len(stats.Values) <= 1 {
				stats.Var.SetFloat64(0)
				stats.StdDev.SetFloat64(0)
				stats.SkewBig.SetFloat64(0)
				stats.KurtBig.SetFloat64(0)
			} else {
				nMinus1 := newFloatWithPrec(*precisionFlag).Sub(n, big.NewFloat(1))
				stats.Var.Quo(sumSquares, nMinus1)
				stats.StdDev.Sqrt(stats.Var)
				stats.VarN.Quo(sumSquares, n)
				stats.StdDevN.Sqrt(stats.VarN)
				if len(stats.Values) <= 2 {
					stats.SkewBig.SetFloat64(0)
				} else {
					skewDenominator := newFloatWithPrec(*precisionFlag).Mul(stats.Var, stats.StdDev)
					skewDenominator.Mul(skewDenominator, nMinus1)
					nMinus2 := newFloatWithPrec(*precisionFlag).Sub(nMinus1, big.NewFloat(1))
					skewDenominator.Mul(skewDenominator, nMinus2)
					stats.SkewBig.Mul(sumCubes, n)
					stats.SkewBig.Quo(stats.SkewBig, skewDenominator)
					if len(stats.Values) <= 3 {
						stats.KurtBig.SetFloat64(0)
					} else {
						kurtNumerator := newFloatWithPrec(*precisionFlag).Mul(sum4thPowers, n)
						nPlus1 := newFloatWithPrec(*precisionFlag).Add(n, big.NewFloat(1))
						kurtNumerator.Mul(kurtNumerator, nPlus1)
						kurtDenominator := newFloatWithPrec(*precisionFlag).Mul(sumSquares, sumSquares)
						stats.KurtBig.Quo(kurtNumerator, kurtDenominator)
						kurtNumerator2 := newFloatWithPrec(*precisionFlag).Mul(nMinus1, big.NewFloat(3))
						stats.KurtBig.Sub(stats.KurtBig, kurtNumerator2)
						stats.KurtBig.Mul(stats.KurtBig, nMinus1)
						nMinus3 := newFloatWithPrec(*precisionFlag).Sub(nMinus2, big.NewFloat(1))
						kurtDenominator2 := newFloatWithPrec(*precisionFlag).Mul(nMinus2, nMinus3)
						stats.KurtBig.Quo(stats.KurtBig, kurtDenominator2)
					}
				}
			}

			// Sort values for median, min, max
			sorted := make([]*big.Float, len(stats.Values))
			copy(sorted, stats.Values)
			sort.Slice(sorted, func(i, j int) bool {
				return sorted[i].Cmp(sorted[j]) < 0
			})

			stats.Min = sorted[0]
			stats.Max = sorted[len(sorted)-1]
			stats.Range = newFloatWithPrec(*precisionFlag).Sub(stats.Max, stats.Min)
			stats.MidRange = newFloatWithPrec(*precisionFlag).Quo(newFloatWithPrec(*precisionFlag).Add(stats.Min, stats.Max), big.NewFloat(2))

			// Median
			mid := len(sorted) / 2
			if len(sorted)%2 == 1 {
				stats.Median = sorted[mid]
			} else {
				sum := newFloatWithPrec(*precisionFlag).Add(sorted[mid-1], sorted[mid])
				stats.Median = newFloatWithPrec(*precisionFlag).Quo(sum, big.NewFloat(2))
			}

			// Determine output format for big.Float numbers
			var format byte
			if *scientificFlag {
				format = 'e' // scientific notation
			} else {
				format = 'g' // fixed decimal or scientific based on size
			}

			// Output results to stdout
			fmt.Printf("%s:\n", stats.Header)
			fmt.Printf("  Count         : %s\n", n.Text('g', -1))
			fmt.Printf("  Minimum       : %s\n", stats.Min.Text(format, *outputDigits))
			fmt.Printf("  Mean          : %s\n", stats.Mean.Text(format, *outputDigits))
			fmt.Printf("  Median        : %s\n", stats.Median.Text(format, *outputDigits))
			fmt.Printf("  Mid-Range     : %s\n", stats.MidRange.Text(format, *outputDigits))
			fmt.Printf("  Maximum       : %s\n", stats.Max.Text(format, *outputDigits))
			fmt.Printf("  Range         : %s\n", stats.Range.Text(format, *outputDigits))
			fmt.Printf("  Sum           : %s\n", stats.Sum.Text(format, *outputDigits))
			fmt.Printf("  Variance (s²) : %s\n", stats.Var.Text(format, *outputDigits))
			fmt.Printf("  Std. Dev. (s) : %s\n", stats.StdDev.Text(format, *outputDigits))
			fmt.Printf("  Variance (σ²) : %s\n", stats.VarN.Text(format, *outputDigits))
			fmt.Printf("  Std. Dev. (σ) : %s\n", stats.StdDevN.Text(format, *outputDigits))
			fmt.Printf("  Skewness (G1) : %s\n", stats.SkewBig.Text(format, *outputDigits))
			fmt.Printf("  Excess Kurtosis (G2) : %s\n", stats.KurtBig.Text(format, *outputDigits))
			fmt.Println()

			// Output results to CSV if requested
			if csvWriter != nil {
				csvWriter.Write([]string{
					filename,
					stats.Header,
					n.Text('g', -1),
					stats.Min.Text(format, *outputDigits),
					stats.Mean.Text(format, *outputDigits),
					stats.Median.Text(format, *outputDigits),
					stats.MidRange.Text(format, *outputDigits),
					stats.Max.Text(format, *outputDigits),
					stats.Range.Text(format, *outputDigits),
					stats.Sum.Text(format, *outputDigits),
					stats.Var.Text(format, *outputDigits),
					stats.StdDev.Text(format, *outputDigits),
					stats.VarN.Text(format, *outputDigits),
					stats.StdDevN.Text(format, *outputDigits),
					stats.SkewBig.Text(format, *outputDigits),
					stats.KurtBig.Text(format, *outputDigits),
				})
			}
		}
	}
	if !*quietFlag {
		println("bfbs (go executable) time taken: ", time.Since(start_time).Microseconds(), "[uS]")
	}
	return // exit with code 0 for success, or other code if errors encountered
}

// Helper: create *big.Float with user-specified precision
func newFloatWithPrec(p int) *big.Float {
	return new(big.Float).SetPrec(uint(p))
}

// Helper: get column name or fallback
func getColumnName(headers []string, index int) string {
	if index < len(headers) {
		return strings.TrimSpace(headers[index])
	}
	return fmt.Sprintf("Column %d", index+1)
}

// Helper: detect blank or comment lines
func isCommentOrBlank(record []string) bool {
	if len(record) == 0 {
		return true
	}
	firstField := strings.TrimSpace(record[0])
	if strings.HasPrefix(firstField, "#") {
		return true
	}
	for _, field := range record {
		if strings.TrimSpace(field) != "" {
			return false
		}
	}
	return true
}
