# Reproduction and provenance

## Upstream snapshot

- [Command](https://github.com/python/cpython/blob/v3.10.14/Tools/scripts/diff.py)
- [Matching and presentation library](https://github.com/python/cpython/blob/v3.10.14/Lib/difflib.py)
- [CPython licensing](https://github.com/python/cpython/blob/v3.10.14/LICENSE)

The source files are included under reference/ for offline comparisons. The renderer shell derives from HtmlDiff output with dynamic labels and body replaced by placeholders. The help page is the script's command help formatted by the reference runtime. The repository retains the upstream notices and records changes in NOTICE. The upstream Python source is reference code, excluded from Go compilation.

## Independent reproduction

The recorded environment used Go 1.24.11, Python 3.12.16 and Linux amd64. Start from the project root. The Go tools do not require any third-party modules.

```sh
go version
python3.12 --version
make build
make test
make parity PYTHON=python3.12
make smoke PYTHON=python3.12
make audit PYTHON=python3.12
make race
make fuzz
make bench
```

The default audit runs the full study and then validates the Python reference file checksums and the 81 exhaustive cells. To repeat the sweep serially without overwriting the original files, run the following.

```sh
./bin/delta-study -workers 1 -out bin/serial
cmp evidence/sweep.csv bin/serial/sweep.csv
cmp evidence/exhaustive.csv bin/serial/exhaustive.csv
```

For a shorter exploration, run ./bin/delta-study -depth 4 -out bin/small. The Python census audit and report require the default depth of eight. The maximum accepted depth is ten. Enumeration grows quadratically in the number of words and roughly fourfold per added depth.

### Optional figures and report

```sh
python3.12 -m venv .venv
.venv/bin/python -m pip install -r requirements-report.txt
make report PYTHON=.venv/bin/python
```

The chart script regenerates contrast.csv, four PNG files and the four-page PDF. The narrative is written for the checked-in design. Revisit it when changing the experiment. PDF metadata, performance benchmarks, coverage timings and fuzz execution counts can vary. Compare numerical tables and case results separately from these artifacts.

### Evidence map

- compatibility.json contains the result for every paired CLI invocation.
- exhaustive.csv records the finite-domain counts by input length and first worst witnesses.
- sweep.csv includes per-seed observations. Records are ordered by family, size and seed.
- contrast.csv contains paired effects and the descriptive intervals.
- go-tests.txt shows a local race-enabled Go coverage run. The pydiff main wrapper is exercised as an external executable by study/compare.py, outside Go unit coverage.
- benchmarks.txt contains three timing samples per microbenchmark on the disclosed CPU.

A GitHub Actions workflow is provided for Linux and macOS. Local validation ran on Linux. Cross-compiling a binary is separate from running the workflow on its target platform.
