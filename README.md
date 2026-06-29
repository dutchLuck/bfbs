# bfbs
The "big float basic statistics" (bfbs) project has morphed from a
<a href="https://julialang.org/">Julia</a> language
BigFloat exploration into an arbitrary-precision arithmetic multi-language basic
statistics project. Each bfbs program is a command line utility that reads data
files containing comma separated values (CSV), and outputs at least some of the
basic statistics for each column in the file. In this project the minimum set of
basic statistics are taken to be sum, mean, variance and standard deviation. So far
this project has c++, golang, java, julia, perl, python, Rscript, ruby, and rust language examples.
This does not exhaust the list of languages that have arbitrary-precision arithmetic
capability by any means as there are quite a lot of languages that have
arbitrary-precision arithmetic available. (See
<a href="https://en.wikipedia.org/wiki/List_of_arbitrary-precision_arithmetic_software">
Wikipedia's List of arbitrary-precision arithmetic software</a>
for more detail.)
Some languages like python and ruby don't just have arbitrary-precision integer capability,
but have decimal floating point packages. Compiled languages like rust and go also have
arbitrary-precision floating point capability. Even if a language does not have this
capability it does not mean it cannot be used to do basic statistics as lower precision
may be perfectly acceptable. If the original data being explored was acquired with a
high level of uncertainty then statistical analysis may be of great help, but this does
not imply that high precision statistical calculations are required.
(Note that other word choices fit "bfbs" too. Although extra precision provided
by arbitrary precision (big float) floating point arithmetic may reduce worry about
truncation, cancellation and accumulation errors effecting the results, other factors
about the data can still make using the results output by bfbs just BS.)
There are examples of basic statistics calculations in a large variety of computer
languages on the
<a href="https://rosettacode.org/wiki/Statistics/Basic">rosettacode.org</a> website.
There are examples of data files with known values of mean and standard deviation
in the
<a href="https://www.itl.nist.gov/div898/strd/univ/homepage.html">
Univariate Summary Statistics</a> section of the
<a href="https://www.itl.nist.gov/div898/strd/">NIST Statistical Reference Dataset</a> website.
## bfbs.cpp
The C++ version of bfbs uses the 
<a href="https://www.mpfr.org/">MPFR</a> (arbitrary-precision floating-point) library and the
<a href="https://gmplib.org/">GMP</a> (multiple-precision arithmetic) library code to provide
the basis of all the calculations. This program compiles on Ubuntu 22.04 LTS Linux after
the MPFR and GMP dev libraries are installed using the apt package manager. It also compiles
on MacOS after mpfr and gmp are installed with the homebrew package manager. It outputs
minimum, median, maximum and range in addition to sum, mean, both sample (s²) & population (σ²)
variances and both sample (s) and population (σ) standard deviations. The results are produced
without any noticeable delay.
## bfbs.ts
The <a href="https://deno.com">deno</a> (typescript) bfbs code uses the
<a href="https://mikemcl.github.io/decimal.js/">decimal.js</a>
package, which does decimal arbitrary-precision
calculations. Deno interprets bfbs.ts to output min, mean, median, max, range,
sum, variance and standard deviation. There is only a minor delay before results
appear.
## bfbs.f90
The Fortran version of bfbs, like the C++ version, uses the 
<a href="https://www.mpfr.org/">MPFR</a> (arbitrary-precision floating-point) library and the
<a href="https://gmplib.org/">GMP</a> (multiple-precision arithmetic) library code to provide
the basis of all the calculations. This program compiles on Ubuntu 22.04 LTS Linux after
the MPFR and GMP dev libraries and the gfortran compiler are installed using the apt package
manager. It also compiles on MacOS after mpfr and gmp libraries are installed with the homebrew
package manager. It outputs minimum, median, maximum and range in addition to sum, mean, sample
variance (s²) & sample standard deviation (s). The current version of fortran bfbs only handles a
single CSV file at a time, and isn't all fortran source anymore as it incorporates a c language
wrapper source file. The results are produced without any noticeable delay. This fortran version
of bfbs took a lot of interaction over a number of days to get a working version from free A.I.
## bfbs.go
The golang version of bfbs uses the
<a href="https://pkg.go.dev/math/big">math/big</a> package and builds and runs without trouble
on Linux, MacOS and Windows. It outputs min, median, max, range, skew and kurtosis in
addition to sum, mean, variance and standard deviation. N.B. that the skew and kurtosis
are calculated as both float64 values and big float values in versions since v0.0.9, but
the float64 values will be removed in a future version. The results are produced without
any noticeable delay. This golang version of bfbs only has long form command line
options, such as "-quiet", and does not have short form equivalents, like "-q".
## bfbs.java
The java bfbs code uses the
<a href="https://docs.oracle.com/javase/10/docs/api/index.html?java/math/BigDecimal.html">java.math.BigDecimal</a>
package, which is part of the standard
library. It provides decimal arbitrary-precision calculations and bfbs.java compiles ok
and runs ok on open JDK 21. The java code outputs min, median, max and range in addition
to sum, mean, both sample (s²) & population (σ²) variances and both sample (s) & population
(σ) standard deviations. There is no observable delay before results appear.
## bfbs.jl
The julia bfbs code uses the built-in
<a href="https://docs.julialang.org/en/v1/manual/integers-and-floating-point-numbers/#Arbitrary-Precision-Arithmetic">
BigFloat</a> number type and runs ok on Linux, 
MacOS and Windows. It outputs min, median, max and range in addition to sum, mean,
both sample (s²) & population (σ²) variances and both sample (s) & population (σ)
standard deviations. There is a noticeable delay before results appear
particularly on computers with modest specs. This code outputs stats for all rows
as well as columns of numbers, unless the -R option is specified. Analyzing rows
may be useful if the data was created by data acquisition software that sampled a
signal a number of time at a given set of test conditions and wrote all the data
for that set of test conditions into the same row, before taking the data for the
next and subsequent set of test conditions on following rows in the results file.
## bfbs.pl
The perl bfbs code uses the
<a href="https://perldoc.perl.org/Math::BigFloat">Math::BigFloat</a>
package, which does decimal arbitrary-precision
calculations and runs ok on Linux, MacOS and Windows. It outputs min, median, max, range
in addition to sum, mean, variance and standard deviation. Even though perl uses an
interpreter there is only a minor delay before results appear on the computer
with modest specs.
## bfbs.py
The
<a href="https://www.python.org">Python</a>
(python3) bfbs code uses the
<a href="https://docs.python.org/3/library/decimal.html">Decimal</a>
module, which does decimal arbitrary-precision
calculations and runs ok on Linux, MacOS and Windows. It outputs min, median, max and range
in addition to sum, mean, variance and standard deviation. Even though python uses an
interpreter there isn't a noticeable delay before results appear. 
## bfbs.rb
The
<a href="https://www.ruby-lang.org/en/">Ruby</a>
bfbs code uses the
<a href="https://ruby-doc.org/stdlib-3.1.0/libdoc/bigdecimal/rdoc/BigDecimal.html">bigdecimal</a>
module, which does decimal arbitrary-precision
calculations and runs on Linux, MacOS and Windows. It outputs min, median, max and range
in addition to sum, mean, variance and standard deviation. Even though ruby uses an
interpreter there is only a slight delay before results appear.
## bfbs.rs
The
<a href="https://rust-lang.org">Rust</a>
version of bfbs uses the
<a href="https://crates.io/crates/rug">rug crate</a> and builds and runs without trouble
on MacOS. On Ubuntu Linux the m4 macro processor needed to be installed before the
build was successful. It did not build for me on Windows and looks like it may require
modified library linking? It outputs minimum, maximum, sum, mean, median, variance and
standard deviation. The results are produced without any noticeable delay.
## bfbs.R
The
<a href= "https://www.r-project.org/about.html">R</a>
(Rscript) version of bfbs uses the
<a href="https://cran.r-project.org/web/packages/Rmpfr/vignettes/Rmpfr-pkg.pdf">
Rmpfr package</a>
and runs without trouble on Windows and Linux when executed by Rscript version 4.4 or 4.5.
It should run on MacOS too, as long as there is an up-to-date version of R installed,
but it has only been tested on Windows and Linux. It outputs sum, mean, variance, standard
deviation, skew, kurtosis and standard error. The standard error appears weird for the
version 0v1 code and the test/data.csv case, but was left for later investigation.
This script can output PDF graphics of the histogram of each column of the input data,
when the user provides the --histogram option in the command line. Unlike other bfbs
programs/scripts this script only handles a single CSV file at a time. The results are
produced after a very noticeable delay, particularly if there a lot of rows in each column.
It seems to be the slowest way to get results, but it does output more of them.
Since R is generally used in an interactive fashion, not in the Rscript form used in
this project, the speed of response is less of a negetive.
## bfbs.swift
The
<a href="https://developer.apple.com/swift/">Swift</a> version of bfbs uses the 
<a href="https://www.mpfr.org/">MPFR</a> (arbitrary-precision floating-point) library and the
<a href="https://gmplib.org/">GMP</a> (multiple-precision arithmetic) library code to provide
the basis of all the calculations. This program compiles
on MacOS after mpfr and gmp are installed with the homebrew package manager. It outputs
minimum, median, maximum and range in addition to sum, mean, sample variance (s²),
sample standard deviation (s) and autocorrelaton coefficient for a lag of 1 (i.e. r(1)).
The results are produced without any noticeable delay.
## bfbs.tcl
The 
<a href="https://wiki.tcl-lang.org/page/What+is+Tcl">tcl</a>
bfbs script uses the tcl version 8.5.9
<a href="https://core.tcl-lang.org/tcllib/doc/trunk/embedded/md/tcllib/files/modules/math/bigfloat.md">math::bigfloat</a>
package from
<a href="https://wiki.tcl-lang.org/page/Tcllib">tcllib</a>, which does decimal arbitrary-precision
calculations. tclsh interprets bfbs.tcl to output min, mean, median, max, range,
sum, variance and standard deviation. There is only a minor delay before results
appear. Currently this script is only known to work with tcl version 8.5.9 on MacOS. 

## CSV data files
The input data files (or file) are assumed by default to be in comma separated value (CSV)
format. (See
<a href="https://www.ietf.org/rfc/rfc4180.txt">RFC 4180</a>
for a formal CSV definition.)
All data files are assumed to have no missing entries and no NaN values
in the columns of numbers. Unlike the RFC 4180 standard bfbs.jl accepts data files
that contain blank lines and these are ignored. It also accepts data files that contain
comment lines, which also are ignored. Comment lines by default are assumed to start with
the hash ("#") character.

A suitable, but contrived file of test data has the following contents; -
```
% cat test/data.csv 
# Test file for julia bfbs.jl
#

1.000000000000000000000000000000000000001e+50, 4.000000000000000000000000000000000000004e+50, 7.000000000000000000000000000000000000007e+50

2.000000000000000000000000000000000000002e+50, 5.000000000000000000000000000000000000005e+50, 8.000000000000000000000000000000000000008e+50

3.000000000000000000000000000000000000003e+50, 6.000000000000000000000000000000000000006e+50, 9.000000000000000000000000000000000000009e+50
%
```
The results from bfbs.jl on the just shown file contents are; -
```
% julia bfbs.jl -p 80 -P 320 test/data.csv
bfbs version 0v13 (2026-03-30)
Julia version 1.12.5
BigFloat precision: 320 mantissa bits (about 96 decimal digits)
Results output using 80 digits in general number format

Basic Statistics for Data from file: "test/data.csv"
Row: 1
 Count       : 3
 Minimum     : 100000000000000000000000000000000000000100000000000
 Mean        : 400000000000000000000000000000000000000400000000000
 Median      : 400000000000000000000000000000000000000400000000000
 Maximum     : 700000000000000000000000000000000000000700000000000
 Range       : 600000000000000000000000000000000000000600000000000
 Sum         : 1200000000000000000000000000000000000001200000000000
 Variance s² : 9.000000000000000000000000000000000000018000000000000000000000000000000000000009e+100
 Std. Dev. s : 300000000000000000000000000000000000000300000000000
 Variance σ² : 6.000000000000000000000000000000000000012000000000000000000000000000000000000006e+100
 Std. Dev. σ : 244948974278317809819728407470589139196839697039945.3306530889851325666268849281
Row: 2
 Count       : 3
 Minimum     : 200000000000000000000000000000000000000200000000000
 Mean        : 500000000000000000000000000000000000000500000000000
 Median      : 500000000000000000000000000000000000000500000000000
 Maximum     : 800000000000000000000000000000000000000800000000000
 Range       : 600000000000000000000000000000000000000600000000000
 Sum         : 1500000000000000000000000000000000000001500000000000
 Variance s² : 9.000000000000000000000000000000000000018000000000000000000000000000000000000009e+100
 Std. Dev. s : 300000000000000000000000000000000000000300000000000
 Variance σ² : 6.000000000000000000000000000000000000012000000000000000000000000000000000000006e+100
 Std. Dev. σ : 244948974278317809819728407470589139196839697039945.3306530889851325666268849281
Row: 3
 Count       : 3
 Minimum     : 300000000000000000000000000000000000000300000000000
 Mean        : 600000000000000000000000000000000000000600000000000
 Median      : 600000000000000000000000000000000000000600000000000
 Maximum     : 900000000000000000000000000000000000000900000000000
 Range       : 600000000000000000000000000000000000000600000000000
 Sum         : 1800000000000000000000000000000000000001800000000000
 Variance s² : 9.000000000000000000000000000000000000018000000000000000000000000000000000000009e+100
 Std. Dev. s : 300000000000000000000000000000000000000300000000000
 Variance σ² : 6.000000000000000000000000000000000000012000000000000000000000000000000000000006e+100
 Std. Dev. σ : 244948974278317809819728407470589139196839697039945.3306530889851325666268849281
Column: 1
 Count       : 3
 Minimum     : 100000000000000000000000000000000000000100000000000
 Mean        : 200000000000000000000000000000000000000200000000000
 Median      : 200000000000000000000000000000000000000200000000000
 Maximum     : 300000000000000000000000000000000000000300000000000
 Range       : 200000000000000000000000000000000000000200000000000
 Sum         : 600000000000000000000000000000000000000600000000000
 Variance s² : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
 Std. Dev. s : 100000000000000000000000000000000000000100000000000
 Variance σ² : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
 Std. Dev. σ : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
Column: 2
 Count       : 3
 Minimum     : 400000000000000000000000000000000000000400000000000
 Mean        : 500000000000000000000000000000000000000500000000000
 Median      : 500000000000000000000000000000000000000500000000000
 Maximum     : 600000000000000000000000000000000000000600000000000
 Range       : 200000000000000000000000000000000000000200000000000
 Sum         : 1500000000000000000000000000000000000001500000000000
 Variance s² : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
 Std. Dev. s : 100000000000000000000000000000000000000100000000000
 Variance σ² : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
 Std. Dev. σ : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
Column: 3
 Count       : 3
 Minimum     : 700000000000000000000000000000000000000700000000000
 Mean        : 800000000000000000000000000000000000000800000000000
 Median      : 800000000000000000000000000000000000000800000000000
 Maximum     : 900000000000000000000000000000000000000900000000000
 Range       : 200000000000000000000000000000000000000200000000000
 Sum         : 2400000000000000000000000000000000000002400000000000
 Variance s² : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
 Std. Dev. s : 100000000000000000000000000000000000000100000000000
 Variance σ² : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
 Std. Dev. σ : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
bfbs.jl script execution time: 0.8751  [sec]
%
```
The useage information for bfbs.jl is; -
```
% julia bfbs.jl --help
usage: bfbs.jl [-c COMMENT_CHAR] [-C] [-d DELIMITER_CHAR] [-D] [-e]
               [-H] [-p PRINT_DIGITS] [-P PRECISION] [-R] [-s SKIP]
               [-v] [-V] [-q] [-h] [files...]

positional arguments:
  files                 Input files containing 1 or more columns of
                        numbers. Default file format has comma
                        separated columns.

optional arguments:
  -c, --comment_char COMMENT_CHAR
                        Define the Comment Delimiter character as
                        "COMMENT_CHAR". If not provided, hash ("#") is
                        used.
  -C, --no_column_stats
                        Disable column statistics calculation and
                        output.
  -d, --delimiter_char DELIMITER_CHAR
                        Define the Column Delimiter character as
                        "DELIMITER_CHAR". If not provided, comma (",")
                        is used.
  -D, --debug           Provide copious amounts of information about
                        the current run and the data.
  -e, --scientific      Output statistics results in scientific number
                        format.
  -H, --header          The first row is treated as a header.
  -p, --print_digits PRINT_DIGITS
                        Write output with "PRINT-DIGITS" digits. If
                        not provided, 64 output digits are used.
  -P, --precision PRECISION
                        Calculate using "PRECISION" bits. If not
                        provided, 256 bits of precision are used.
  -R, --no_row_stats    Disable row statistics calculation and output.
  -s, --skip SKIP       Skip first "SKIP" lines in data file(s). If
                        not provided, zero lines are skipped.
  -v, --verbose         Provide extra information about the current
                        run and the data.
  -V, --version         Provide version information.
  -q, --quiet           Suppress output of time and version
                        information and over-ride --verbose.
  -h, --help            show this help message and exit

%
```
This bfbs.jl code was produced out of a combination of curiosity as to what julia would
be like to code in and a desire to have better than double precision floating point
statistic calculations on my Apple Silicon laptop. Apple computers with Intel CPU's
appear to have (80 bit?) long double precision floating point available,
but at least in C language coding Apple Silicon computers have no difference in precision
between double and long double floating point calculations.
The output of the Number mode of the helloWorld (C code) utility on my MacOS
Sequoia 15.4.1 Apple Silicon laptop is; -
```
% ./helloWorld -N | tail -14
The double precision number has a size of ("__SIZEOF_DOUBLE__") 8 bytes
The double precision maximum floating point value ("DBL_MAX") is 1.79769e+308
The double precision minimum floating point value ("DBL_MIN") is 2.22507e-308
The double precision floating point value ("DBL_DIG") has 15 digits
The double precision floating point value ("DBL_DECIMAL_DIG") has 17 decimal digits
The double precision floating point value ("DBL_MANT_DIG") has 53 mantissa bits
The double precision epsilon floating point value ("DBL_EPSILON") is 2.22045e-16
The long double precision number has a size of ("__SIZEOF_LONG_DOUBLE__") 8 bytes
The long double precision maximum floating point value ("LDBL_MAX") is 1.79769e+308
The long double precision minimum floating point value ("LDBL_MIN") is 2.22507e-308
The long double precision floating point value ("LDBL_DIG") has 15 digits
The long double precision floating point value ("LDBL_DECIMAL_DIG") has 17 decimal digits
The long double precision floating point value ("LDBL_MANT_DIG") has 53 mantissa bits
The long double precision epsilon floating point value ("LDBL_EPSILON") is 2.22045e-16
%
```
By way of comparison the same C code run on MacOS High Sierra 10.13.6
on an Intel i7 machine outputs: -
```
% ./helloWorld -N | tail -14
The double precision number has a size of ("__SIZEOF_DOUBLE__") 8 bytes
The double precision maximum floating point value ("DBL_MAX") is 1.79769e+308
The double precision minimum floating point value ("DBL_MIN") is 2.22507e-308
The double precision floating point value ("DBL_DIG") has 15 digits
The double precision floating point value ("DBL_DECIMAL_DIG") has 17 decimal digits
The double precision floating point value ("DBL_MANT_DIG") has 53 mantissa bits
The double precision epsilon floating point value ("DBL_EPSILON") is 2.22045e-16
The long double precision number has a size of ("__SIZEOF_LONG_DOUBLE__") 16 bytes
The long double precision maximum floating point value ("LDBL_MAX") is 1.18973e+4932
The long double precision minimum floating point value ("LDBL_MIN") is 3.3621e-4932
The long double precision floating point value ("LDBL_DIG") has 18 digits
The long double precision floating point value ("LDBL_DECIMAL_DIG") has 21 decimal digits
The long double precision floating point value ("LDBL_MANT_DIG") has 64 mantissa bits
The long double precision epsilon floating point value ("LDBL_EPSILON") is 1.0842e-19
```
## Output from languages other than julia; -
### C++
```
$ ./bfbs_cpp --precision 320 --print_digits 80 test/data.csv
bfbs.cpp version 0v9
Info: Compiler version: 11.4.0
Info: MPFR version: 4.1.0
Info: GMP version:  6.2.1
Info: Using 320 mantissa bits calculation precision (about 96 decimal digits of precision)
Info: Using 80 decimal digits in print output
Info: Rounding mode: MPFR_RNDN (round to nearest)

Processing file: test/data.csv
Column: Column 1
  Count         : 3
  Minimum       : 1.0000000000000000000000000000000000000010000000000000000000000000000000000000000e50
  Mean          : 2.0000000000000000000000000000000000000020000000000000000000000000000000000000000e50
  Median        : 2.0000000000000000000000000000000000000020000000000000000000000000000000000000000e50
  Maximum       : 3.0000000000000000000000000000000000000030000000000000000000000000000000000000000e50
  Range         : 2.0000000000000000000000000000000000000020000000000000000000000000000000000000000e50
  Sum           : 6.0000000000000000000000000000000000000060000000000000000000000000000000000000000e50
  Variance (s²) : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e100
  Std. Dev. (s) : 1.0000000000000000000000000000000000000010000000000000000000000000000000000000000e50
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e99
  Std. Dev. (σ) : 8.1649658092772603273242802490196379732279899013315110217696328377522208961642699e49

Column: Column 2
  Count         : 3
  Minimum       : 4.0000000000000000000000000000000000000040000000000000000000000000000000000000000e50
  Mean          : 5.0000000000000000000000000000000000000050000000000000000000000000000000000000000e50
  Median        : 5.0000000000000000000000000000000000000050000000000000000000000000000000000000000e50
  Maximum       : 6.0000000000000000000000000000000000000060000000000000000000000000000000000000000e50
  Range         : 2.0000000000000000000000000000000000000020000000000000000000000000000000000000000e50
  Sum           : 1.5000000000000000000000000000000000000015000000000000000000000000000000000000000e51
  Variance (s²) : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e100
  Std. Dev. (s) : 1.0000000000000000000000000000000000000010000000000000000000000000000000000000000e50
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e99
  Std. Dev. (σ) : 8.1649658092772603273242802490196379732279899013315110217696328377522208961642699e49

Column: Column 3
  Count         : 3
  Minimum       : 7.0000000000000000000000000000000000000070000000000000000000000000000000000000000e50
  Mean          : 8.0000000000000000000000000000000000000080000000000000000000000000000000000000000e50
  Median        : 8.0000000000000000000000000000000000000080000000000000000000000000000000000000000e50
  Maximum       : 9.0000000000000000000000000000000000000090000000000000000000000000000000000000000e50
  Range         : 2.0000000000000000000000000000000000000020000000000000000000000000000000000000000e50
  Sum           : 2.4000000000000000000000000000000000000024000000000000000000000000000000000000000e51
  Variance (s²) : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e100
  Std. Dev. (s) : 1.0000000000000000000000000000000000000010000000000000000000000000000000000000000e50
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e99
  Std. Dev. (σ) : 8.1649658092772603273242802490196379732279899013315110217696328377522208961642699e49

./bfbs_cpp (c++ executable) time taken:  0.000653 [sec]
$
```
### deno
```
% deno run --allow-read bfbs.ts --precision 80 test/data.csv
bfbs.ts version 0.0.3
Processing files with 80 digits of precision 

Processing file: test/data.csv

Column: 1
Count.       : 3
Min.         : 1.000000000000000000000000000000000000001e+50
Mean.        : 2.000000000000000000000000000000000000002e+50
Median.      : 2.000000000000000000000000000000000000002e+50
Max.         : 3.000000000000000000000000000000000000003e+50
Range.       : 2.000000000000000000000000000000000000002e+50
Sum.         : 6.000000000000000000000000000000000000006e+50
Variance (s²): 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
Std. Dev. (s): 1.000000000000000000000000000000000000001e+50
Variance (σ²): 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
Std. Dev. (σ): 8.1649658092772603273242802490196379732279899013315110217696328377522208961642699e+49

Column: 2
Count.       : 3
Min.         : 4.000000000000000000000000000000000000004e+50
Mean.        : 5.000000000000000000000000000000000000005e+50
Median.      : 5.000000000000000000000000000000000000005e+50
Max.         : 6.000000000000000000000000000000000000006e+50
Range.       : 2.000000000000000000000000000000000000002e+50
Sum.         : 1.5000000000000000000000000000000000000015e+51
Variance (s²): 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
Std. Dev. (s): 1.000000000000000000000000000000000000001e+50
Variance (σ²): 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
Std. Dev. (σ): 8.1649658092772603273242802490196379732279899013315110217696328377522208961642699e+49

Column: 3
Count.       : 3
Min.         : 7.000000000000000000000000000000000000007e+50
Mean.        : 8.000000000000000000000000000000000000008e+50
Median.      : 8.000000000000000000000000000000000000008e+50
Max.         : 9.000000000000000000000000000000000000009e+50
Range.       : 2.000000000000000000000000000000000000002e+50
Sum.         : 2.4000000000000000000000000000000000000024e+51
Variance (s²): 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
Std. Dev. (s): 1.000000000000000000000000000000000000001e+50
Variance (σ²): 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
Std. Dev. (σ): 8.1649658092772603273242802490196379732279899013315110217696328377522208961642699e+49

bfbs.ts processing took 3.38 [mS].
%
```
### fortran
```
$ ./bfbs_fortran --precision 320 --print_digits 80 test/data.csv
bfbs version 0.0.2
Fortran compiler: GCC version 11.4.0
Using  320 bits of calculation precision and  80 digits output precision.
Column 1: 
  count  : 3
  min    : 100000000000000000000000000000000000000100000000000
  mean   : 200000000000000000000000000000000000000200000000000
  median : 200000000000000000000000000000000000000200000000000
  max    : 300000000000000000000000000000000000000300000000000
  range  : 200000000000000000000000000000000000000200000000000
  sum    : 600000000000000000000000000000000000000600000000000
  var    : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
  std    : 100000000000000000000000000000000000000100000000000
Column 2: 
  count  : 3
  min    : 400000000000000000000000000000000000000400000000000
  mean   : 500000000000000000000000000000000000000500000000000
  median : 500000000000000000000000000000000000000500000000000
  max    : 600000000000000000000000000000000000000600000000000
  range  : 200000000000000000000000000000000000000200000000000
  sum    : 1500000000000000000000000000000000000001500000000000
  var    : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
  std    : 100000000000000000000000000000000000000100000000000
Column 3: 
  count  : 3
  min    : 700000000000000000000000000000000000000700000000000
  mean   : 800000000000000000000000000000000000000800000000000
  median : 800000000000000000000000000000000000000800000000000
  max    : 900000000000000000000000000000000000000900000000000
  range  : 200000000000000000000000000000000000000200000000000
  sum    : 2400000000000000000000000000000000000002400000000000
  var    : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
  std    : 100000000000000000000000000000000000000100000000000
bfbs (fortran executable) time taken:  0.001 [sec]
$
```
### go
```
% go run bfbs.go -precision 340 -print_digits 80 test/data.csv
bfbs v0.0.10
Built with Go version: go1.26.0
Using 340 bits calculation precision and 80 digits output precision

Info: Processing file: "test/data.csv"
Column 1:
  Count         : 3
  Min           : 100000000000000000000000000000000000000100000000000
  Mean          : 200000000000000000000000000000000000000200000000000
  Median        : 200000000000000000000000000000000000000200000000000
  Max           : 300000000000000000000000000000000000000300000000000
  Range         : 200000000000000000000000000000000000000200000000000
  Sum           : 600000000000000000000000000000000000000600000000000
  Variance (s²) : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
  Std. Dev. (s) : 100000000000000000000000000000000000000100000000000
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
  Std. Dev. (σ) : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
  Skewness      : 0
  Excess Kurtosis: -1.5
  f64 Skew      : 0.000000
  f64 Kurt      : 0.000000

Column 2:
  Count         : 3
  Min           : 400000000000000000000000000000000000000400000000000
  Mean          : 500000000000000000000000000000000000000500000000000
  Median        : 500000000000000000000000000000000000000500000000000
  Max           : 600000000000000000000000000000000000000600000000000
  Range         : 200000000000000000000000000000000000000200000000000
  Sum           : 1500000000000000000000000000000000000001500000000000
  Variance (s²) : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
  Std. Dev. (s) : 100000000000000000000000000000000000000100000000000
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
  Std. Dev. (σ) : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
  Skewness      : 0
  Excess Kurtosis: -1.5
  f64 Skew      : 0.000000
  f64 Kurt      : 0.000000

Column 3:
  Count         : 3
  Min           : 700000000000000000000000000000000000000700000000000
  Mean          : 800000000000000000000000000000000000000800000000000
  Median        : 800000000000000000000000000000000000000800000000000
  Max           : 900000000000000000000000000000000000000900000000000
  Range         : 200000000000000000000000000000000000000200000000000
  Sum           : 2400000000000000000000000000000000000002400000000000
  Variance (s²) : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
  Std. Dev. (s) : 100000000000000000000000000000000000000100000000000
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
  Std. Dev. (σ) : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
  Skewness      : 0
  Excess Kurtosis: -1.5
  f64 Skew      : 0.000000
  f64 Kurt      : 0.000000

bfbs (go executable) time taken:  337 [uS]
% 
```
### java
```
> java bfbs --precision=80 test/data.csv
bfbs 0v12 (2026-04-19) - Big Decimal Basic Statistics in Java
Info: bfbs.java interpreted by Java version: 21.0.10
Info: Using java.math.BigDecimal (standard library)
Info: Calculation precision: 80 decimal digits
Info: Output rounding: full precision
Info: Output in engineering format: false

Processing file: test/data.csv
Column 1:
  Count         : 3
  Minimum       : 1.000000000000000000000000000000000000001E+50
  Mean          : 200000000000000000000000000000000000000200000000000
  Median        : 2.000000000000000000000000000000000000002E+50
  Maximum       : 3.000000000000000000000000000000000000003E+50
  Range         : 2.000000000000000000000000000000000000002E+50
  Sum           : 600000000000000000000000000000000000000600000000000
  Variance (s²) : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010E+100
  Std. Dev. (s) : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067E+99
  Std. Dev. (σ) : 81649658092772603273242802490196379732279899013315.110217696328377522208961642700

Column 2:
  Count         : 3
  Minimum       : 4.000000000000000000000000000000000000004E+50
  Mean          : 500000000000000000000000000000000000000500000000000
  Median        : 5.000000000000000000000000000000000000005E+50
  Maximum       : 6.000000000000000000000000000000000000006E+50
  Range         : 2.000000000000000000000000000000000000002E+50
  Sum           : 1500000000000000000000000000000000000001500000000000
  Variance (s²) : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010E+100
  Std. Dev. (s) : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067E+99
  Std. Dev. (σ) : 81649658092772603273242802490196379732279899013315.110217696328377522208961642700

Column 3:
  Count         : 3
  Minimum       : 7.000000000000000000000000000000000000007E+50
  Mean          : 800000000000000000000000000000000000000800000000000
  Median        : 8.000000000000000000000000000000000000008E+50
  Maximum       : 9.000000000000000000000000000000000000009E+50
  Range         : 2.000000000000000000000000000000000000002E+50
  Sum           : 2400000000000000000000000000000000000002400000000000
  Variance (s²) : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010E+100
  Std. Dev. (s) : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067E+99
  Std. Dev. (σ) : 81649658092772603273242802490196379732279899013315.110217696328377522208961642700

bfbs.java execution time: 110 [mS]
>
```
### perl
```
% perl bfbs.pl --precision 80 ./test/data.csv
bfbs.pl version 0v9 (2026-04-14)
Perl version: v5.34.1
Getopt::Long Version: 2.52
Math::BigFloat Version: 1.999818
Precision: 80 digits, Output Format: Decimal

File: ./test/data.csv

Column: 1
  Count        : 3
  Minimum      : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Mean         : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Median       : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Maximum      : 300000000000000000000000000000000000000300000000000.00000000000000000000000000000
  Range        : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Sum          : 600000000000000000000000000000000000000600000000000.00000000000000000000000000000
  Variance (s²): 10000000000000000000000000000000000000020000000000000000000000000000000000000010000000000000000000000
  Std. Dev. (s): 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Variance (σ²): 6666666666666666666666666666666666666680000000000000000000000000000000000000006700000000000000000000
  Std. Dev. (σ): 81649658092772603273242802490196379732279899013315.110217696328377522208961642699

Column: 2
  Count        : 3
  Minimum      : 400000000000000000000000000000000000000400000000000.00000000000000000000000000000
  Mean         : 500000000000000000000000000000000000000500000000000.00000000000000000000000000000
  Median       : 500000000000000000000000000000000000000500000000000.00000000000000000000000000000
  Maximum      : 600000000000000000000000000000000000000600000000000.00000000000000000000000000000
  Range        : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Sum          : 1500000000000000000000000000000000000001500000000000.0000000000000000000000000000
  Variance (s²): 10000000000000000000000000000000000000020000000000000000000000000000000000000010000000000000000000000
  Std. Dev. (s): 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Variance (σ²): 6666666666666666666666666666666666666680000000000000000000000000000000000000006700000000000000000000
  Std. Dev. (σ): 81649658092772603273242802490196379732279899013315.110217696328377522208961642699

Column: 3
  Count        : 3
  Minimum      : 700000000000000000000000000000000000000700000000000.00000000000000000000000000000
  Mean         : 800000000000000000000000000000000000000800000000000.00000000000000000000000000000
  Median       : 800000000000000000000000000000000000000800000000000.00000000000000000000000000000
  Maximum      : 900000000000000000000000000000000000000900000000000.00000000000000000000000000000
  Range        : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Sum          : 2400000000000000000000000000000000000002400000000000.0000000000000000000000000000
  Variance (s²): 10000000000000000000000000000000000000020000000000000000000000000000000000000010000000000000000000000
  Std. Dev. (s): 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Variance (σ²): 6666666666666666666666666666666666666680000000000000000000000000000000000000006700000000000000000000
  Std. Dev. (σ): 81649658092772603273242802490196379732279899013315.110217696328377522208961642699

bfbs.pl execution elapsed time: 0.003989 [sec]
%
```
### python
```
% python3 bfbs.py --precision 80 test/data.csv
bfbs.py version 0v6
python version: 3.14.3
csv module version: 1.0
decimal module version: 3.14.3
Using 80 digits of decimal precision.

Processing file: "test/data.csv"

Column 1:
  Count        : 3
  Minimum      : 1.000000000000000000000000000000000000001E+50
  Mean         : 200000000000000000000000000000000000000200000000000
  Median       : 2.000000000000000000000000000000000000002E+50
  Maximum      : 3.000000000000000000000000000000000000003E+50
  Range        : 2.000000000000000000000000000000000000002E+50
  Sum          : 600000000000000000000000000000000000000600000000000
  Variance (s²): 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010E+100
  Std. Dev. (s): 1.0000000000000000000000000000000000000010E+50
  Variance (σ²): 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067E+99
  Std. Dev. (σ): 81649658092772603273242802490196379732279899013315.110217696328377522208961642699

Column 2:
  Count        : 3
  Minimum      : 4.000000000000000000000000000000000000004E+50
  Mean         : 500000000000000000000000000000000000000500000000000
  Median       : 5.000000000000000000000000000000000000005E+50
  Maximum      : 6.000000000000000000000000000000000000006E+50
  Range        : 2.000000000000000000000000000000000000002E+50
  Sum          : 1500000000000000000000000000000000000001500000000000
  Variance (s²): 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010E+100
  Std. Dev. (s): 1.0000000000000000000000000000000000000010E+50
  Variance (σ²): 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067E+99
  Std. Dev. (σ): 81649658092772603273242802490196379732279899013315.110217696328377522208961642699

Column 3:
  Count        : 3
  Minimum      : 7.000000000000000000000000000000000000007E+50
  Mean         : 800000000000000000000000000000000000000800000000000
  Median       : 8.000000000000000000000000000000000000008E+50
  Maximum      : 9.000000000000000000000000000000000000009E+50
  Range        : 2.000000000000000000000000000000000000002E+50
  Sum          : 2400000000000000000000000000000000000002400000000000
  Variance (s²): 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010E+100
  Std. Dev. (s): 1.0000000000000000000000000000000000000010E+50
  Variance (σ²): 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067E+99
  Std. Dev. (σ): 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
bfbs.py execution time was:    15.836 [mS]
%
```
### Rscript
```
>Rscript.bat --version
Rscript (R) version 4.5.1 (2025-06-13)

>Rscript.bat bfbs.R --no-header -P 340 -p 80 test\data.csv
bfbs version 0v1
340  bit precision for calculations with  80  digits printed on output.
Column: V1
  Count      : 3
  Minimum    : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Mean       : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Maximum    : 300000000000000000000000000000000000000300000000000.00000000000000000000000000000
  Range      : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Sum        : 600000000000000000000000000000000000000600000000000.00000000000000000000000000000
  Variance   : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e+100
  StdDev     : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Skewness   : 0.0000000000000000000000000000000000000000000000000000000000000000000000000000000
  Kurtosis   : -1.5000000000000000000000000000000000000000000000000000000000000000000000000000000
  StdErr     : 57735026918962576450914878050195745564817910153931.650178311147526447962975858095

Column: V2
  Count      : 3
  Minimum    : 400000000000000000000000000000000000000400000000000.00000000000000000000000000000
  Mean       : 500000000000000000000000000000000000000500000000000.00000000000000000000000000000
  Maximum    : 600000000000000000000000000000000000000600000000000.00000000000000000000000000000
  Range      : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Sum        : 1500000000000000000000000000000000000001500000000000.0000000000000000000000000000
  Variance   : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e+100
  StdDev     : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Skewness   : 0.0000000000000000000000000000000000000000000000000000000000000000000000000000000
  Kurtosis   : -1.5000000000000000000000000000000000000000000000000000000000000000000000000000000
  StdErr     : 57735026918962576450914878050195745564817910153931.650178311147526447962975858095

Column: V3
  Count      : 3
  Minimum    : 700000000000000000000000000000000000000700000000000.00000000000000000000000000000
  Mean       : 800000000000000000000000000000000000000800000000000.00000000000000000000000000000
  Maximum    : 900000000000000000000000000000000000000900000000000.00000000000000000000000000000
  Range      : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Sum        : 2400000000000000000000000000000000000002400000000000.0000000000000000000000000000
  Variance   : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e+100
  StdDev     : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Skewness   : 0.0000000000000000000000000000000000000000000000000000000000000000000000000000000
  Kurtosis   : -1.5000000000000000000000000000000000000000000000000000000000000000000000000000000
  StdErr     : 57735026918962576450914878050195745564817910153931.650178311147526447962975858095


>
```
### ruby
```
% ruby bfbs.rb -P 80 test/data.csv
bfbs.rb version 0v6
ruby version: 2.6.10
csv module version: 3.0.9
bigdecimal module version: 1.4.1
Using 80 digits of bigdecimal precision.

Processing file: "test/data.csv"
Column: 1
  Count     : 3
  Minimum   : 0.1000000000000000000000000000000000000001e51
  Mean      : 0.2000000000000000000000000000000000000002e51
  Median    : 0.2000000000000000000000000000000000000002e51
  Maximum   : 0.3000000000000000000000000000000000000003e51
  Range     : 0.2000000000000000000000000000000000000002e51
  Sum       : 0.6000000000000000000000000000000000000006e51
  Variance  : 0.1000000000000000000000000000000000000002000000000000000000000000000000000000001e101
  Std. Dev. : 0.1000000000000000000000000000000000000001e51
Column: 2
  Count     : 3
  Minimum   : 0.4000000000000000000000000000000000000004e51
  Mean      : 0.5000000000000000000000000000000000000005e51
  Median    : 0.5000000000000000000000000000000000000005e51
  Maximum   : 0.6000000000000000000000000000000000000006e51
  Range     : 0.2000000000000000000000000000000000000002e51
  Sum       : 0.15000000000000000000000000000000000000015e52
  Variance  : 0.1000000000000000000000000000000000000002000000000000000000000000000000000000001e101
  Std. Dev. : 0.1000000000000000000000000000000000000001e51
Column: 3
  Count     : 3
  Minimum   : 0.7000000000000000000000000000000000000007e51
  Mean      : 0.8000000000000000000000000000000000000008e51
  Median    : 0.8000000000000000000000000000000000000008e51
  Maximum   : 0.9000000000000000000000000000000000000009e51
  Range     : 0.2000000000000000000000000000000000000002e51
  Sum       : 0.24000000000000000000000000000000000000024e52
  Variance  : 0.1000000000000000000000000000000000000002000000000000000000000000000000000000001e101
  Std. Dev. : 0.1000000000000000000000000000000000000001e51
bfbs.rb execution time was 0.000842 [sec]
%
```
### rust
```
% cargo run --release -- --precision 320 --print_digits 80 test/data.csv
    Finished `release` profile [optimized] target(s) in 0.09s
     Running `target/release/bfbs --precision 320 --print_digits 80 test/data.csv`
bfbs version v0.1.10
Info: Using 320 bit mantissa precision (about 96 decimal digits) for calculation.
Info: Using 80 digit decimal print out.

Processing file: "test/data.csv"
Column: 1
  Count         : 3
  Minimum       : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Mean          : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Median        : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Maximum       : 300000000000000000000000000000000000000300000000000.00000000000000000000000000000
  Range         : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Sum           : 600000000000000000000000000000000000000600000000000.00000000000000000000000000000
  Variance (s²) : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e100
  Std. Dev. (s) : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e99
  Std. Dev. (σ) : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
Column: 2
  Count         : 3
  Minimum       : 400000000000000000000000000000000000000400000000000.00000000000000000000000000000
  Mean          : 500000000000000000000000000000000000000500000000000.00000000000000000000000000000
  Median        : 500000000000000000000000000000000000000500000000000.00000000000000000000000000000
  Maximum       : 600000000000000000000000000000000000000600000000000.00000000000000000000000000000
  Range         : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Sum           : 1500000000000000000000000000000000000001500000000000.0000000000000000000000000000
  Variance (s²) : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e100
  Std. Dev. (s) : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e99
  Std. Dev. (σ) : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
Column: 3
  Count         : 3
  Minimum       : 700000000000000000000000000000000000000700000000000.00000000000000000000000000000
  Mean          : 800000000000000000000000000000000000000800000000000.00000000000000000000000000000
  Median        : 800000000000000000000000000000000000000800000000000.00000000000000000000000000000
  Maximum       : 900000000000000000000000000000000000000900000000000.00000000000000000000000000000
  Range         : 200000000000000000000000000000000000000200000000000.00000000000000000000000000000
  Sum           : 2400000000000000000000000000000000000002400000000000.0000000000000000000000000000
  Variance (s²) : 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e100
  Std. Dev. (s) : 100000000000000000000000000000000000000100000000000.00000000000000000000000000000
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e99
  Std. Dev. (σ) : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699
bfbs (rust executable) time taken: 0.001182 [sec]
%
```
### swift
```
$ ./bfbs_swift --precision 320 --print_digits 80 test/data.csv
bfbs_swift version 0v3 (2026-04-05)
Info: MPFR version: 4.2.2
Info: Using 320 bit mantissa precision (about 96 decimal digits)
Info: Using 80 output digits

Processing file: test/data.csv
Column: Column 1
  Count         : 3
  Minimum       : 100000000000000000000000000000000000000100000000000
  Mean          : 200000000000000000000000000000000000000200000000000
  Median        : 200000000000000000000000000000000000000200000000000
  Maximum       : 300000000000000000000000000000000000000300000000000
  Range         : 200000000000000000000000000000000000000200000000000
  Sum           : 600000000000000000000000000000000000000600000000000
  Variance (s²) : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
  Std.Dev. (s)  : 100000000000000000000000000000000000000100000000000
  Autocorr r(1) : 0
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
  Std.Dev. (σ)  : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699

Column: Column 2
  Count         : 3
  Minimum       : 400000000000000000000000000000000000000400000000000
  Mean          : 500000000000000000000000000000000000000500000000000
  Median        : 500000000000000000000000000000000000000500000000000
  Maximum       : 600000000000000000000000000000000000000600000000000
  Range         : 200000000000000000000000000000000000000200000000000
  Sum           : 1500000000000000000000000000000000000001500000000000
  Variance (s²) : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
  Std.Dev. (s)  : 100000000000000000000000000000000000000100000000000
  Autocorr r(1) : 0
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
  Std.Dev. (σ)  : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699

Column: Column 3
  Count         : 3
  Minimum       : 700000000000000000000000000000000000000700000000000
  Mean          : 800000000000000000000000000000000000000800000000000
  Median        : 800000000000000000000000000000000000000800000000000
  Maximum       : 900000000000000000000000000000000000000900000000000
  Range         : 200000000000000000000000000000000000000200000000000
  Sum           : 2400000000000000000000000000000000000002400000000000
  Variance (s²) : 1.000000000000000000000000000000000000002000000000000000000000000000000000000001e+100
  Std.Dev. (s)  : 100000000000000000000000000000000000000100000000000
  Autocorr r(1) : 0
  Variance (σ²) : 6.6666666666666666666666666666666666666800000000000000000000000000000000000000067e+99
  Std.Dev. (σ)  : 81649658092772603273242802490196379732279899013315.110217696328377522208961642699

Info: bfbs (swift) execution time: 1.755 ms
$
```
### tcl
```
% tclsh bfbs.tcl -P 80 test/data.csv
Info: bfbs.tcl version 0.1.1
Info: tclsh version 8.5.9
Info: math::bigfloat version info is 1.2.2 2.0.1
Info: precision: 80, print digits: 10
Warning: math::bigfloat::precision command not available.

Processing: test/data.csv  (precision: 80 bits)
Column 1:
    Count        : 3
    Minimum      : 100000000000000000000000000000000000000100000000000.0000000000
    Mean         : 200000000000000000000000000000000000000200000000000.0000000000
    Median       : 200000000000000000000000000000000000000200000000000.0000000000
    Maximum      : 300000000000000000000000000000000000000300000000000.0000000000
    Range        : 200000000000000000000000000000000000000200000000000.0000000000
    Sum          : 600000000000000000000000000000000000000600000000000.0000000000
    Variance (s²): 1.00000000000000000000000000000000000000200000000000000000000000000000000000000100e+100
    Std. Dev. (s): 100000000000000000000000000000000000000100000000000.0000000000
    Variance (σ²): 6.666666666666666666666666666666666666680000000000000000000000000000000000000007e+99
    Std. Dev. (σ): 81649658092772603273242802490196379732279899013315.1102176963
Column 2:
    Count        : 3
    Minimum      : 400000000000000000000000000000000000000400000000000.0000000000
    Mean         : 500000000000000000000000000000000000000500000000000.0000000000
    Median       : 500000000000000000000000000000000000000500000000000.0000000000
    Maximum      : 600000000000000000000000000000000000000600000000000.0000000000
    Range        : 200000000000000000000000000000000000000200000000000.0000000000
    Sum          : 1500000000000000000000000000000000000001500000000000.0000000000
    Variance (s²): 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e+100
    Std. Dev. (s): 100000000000000000000000000000000000000100000000000.0000000000
    Variance (σ²): 6.66666666666666666666666666666666666668000000000000000000000000000000000000001e+99
    Std. Dev. (σ): 81649658092772603273242802490196379732279899013315.1102176963
Column 3:
    Count        : 3
    Minimum      : 700000000000000000000000000000000000000700000000000.0000000000
    Mean         : 800000000000000000000000000000000000000800000000000.0000000000
    Median       : 800000000000000000000000000000000000000800000000000.0000000000
    Maximum      : 900000000000000000000000000000000000000900000000000.0000000000
    Range        : 200000000000000000000000000000000000000200000000000.0000000000
    Sum          : 2400000000000000000000000000000000000002400000000000.0000000000
    Variance (s²): 1.0000000000000000000000000000000000000020000000000000000000000000000000000000010e+100
    Std. Dev. (s): 100000000000000000000000000000000000000100000000000.0000000000
    Variance (σ²): 6.66666666666666666666666666666666666668000000000000000000000000000000000000001e+99
    Std. Dev. (σ): 81649658092772603273242802490196379732279899013315.1102176963

Info: bfbs (tcl) time taken: 0.008000 [sec]
%
```
### Comparison Table
Straw poll of current preformance numbers for versions of bfbs using 80 decimal digits of output when run on Ubuntu 25.10 linux (please note: the numbers are meant to be generally indicative and comparing them depends on all manner of dubious assumptions - so use with extreme caution); -

| language | version | src lines | exe size | 3x3 time | 1001x1 time | 2113x4 time |
|:--------|:-------:|:---------:|:--------:|:--------:|:-----------:|:-----------:|
| go      | v0.0.10 | 342       | -    Mb  | 0.4 mS   | 2.4 mS      | 14 mS.      |
| c++     | 0v9     | 223       | -    Mb  | 0.4 mS   | 2.6 mS      | 14 mS.      |
| rust    | v0.1.10 | 277       | -    Mb  | 1 mS     | 6 mS        | 20 mS.      |
| python  | 0v5     | 122       | -    Mb  | 4.1 mS   | 7 mS        | 22 mS.      |
| swift   | 0v3     | 309       | -    Mb  | 1.7 mS   | 14 mS       | 53 mS.      |
| deno    | 0.0.3   | 167       | -    Mb  | 5 mS     | 20 mS       | 95 mS.      |
| java    | 0v11    | 207       | 8387 b   | 31 mS    | 41 mS       | 104 mS.     |
| fortran | 0.0.2   | 472       | -    Mb  | 1 mS     | 9 mS        | 146 mS.     |
| ruby    | 0v6     | 153       | -    Mb  | 1.2 mS   | 10 mS       | 1.1 S.      |
| julia   | 0v13    | 303       | -    Mb  | 2.2 S    | 2.2 S       | 2.3 S.      |
| perl    | 0v8     | 123       | -    Mb  | 4.7 mS   | 0.2 S       | 3 S.        |
| tcl     | 0.1.0   | 264       | -    Mb  | 15 mS    | 0.4 S       | 3.3 S.      |
| Rscript | 0v1     | 191       | -    Mb  | - mS     | 8.6 S       | 68 S.       |
