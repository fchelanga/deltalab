# DeltaLab
**A Go port of CPython’s diff command, with an independent study of edit optimality.**

A user changes one line in a 200-line file. Why might a diff report 200 removals and 200 additions? DeltaLab reproduces the behavior, explains the matching rule behind it and provides a second path when a minimal edit script matters.

[Research report](DeltaLab_Report.pdf) · [Architecture](docs/architecture.md) · [Methods and findings](docs/methods.md) · [CLI contract](docs/contract.md) · [Patch format](docs/patch.md) · [Reproduction](docs/reproduce.md)

![The jump in edit count at the popularity threshold](evidence/threshold.png)

## Three Go executables

| Program | Purpose | Main implementation |
|---|---|---|
| pydiff | Compare two UTF-8 files in context, unified, ndiff or HTML format | Indexed contiguous matching, character alignment, hunk grouping |
| deltapatch | Make, apply or reverse a checked binary-preserving patch | Linear-workspace LCS reconstruction, explicit source and target digests |
| delta-study | Measure edit cost, order dependence and frequency filtering | Exhaustive enumeration, concurrent controlled experiments and an independent edit frontier |

The three executables use only the Go standard library. Python is used for the reference tests, second audit and optional charts. This repository contains the source and measured evidence. Build executables locally.

## Quick start on macOS and Linux

Run in the extracted deltalab directory with Go 1.22 or later. No module downloads are required.

```sh
make build
./bin/pydiff -u examples/before.txt examples/after.txt
./bin/pydiff -n examples/before.txt examples/after.txt
./bin/pydiff -cm -l 1 examples/before.txt examples/after.txt > bin/comparison.html
```

Open bin/comparison.html in a browser to inspect the side-by-side output. The default format is context. The port returns zero on a successful comparison even when the files differ.

### Recover the original bytes

```sh
work=$(mktemp -d)
./bin/deltapatch make examples/before.txt examples/after.txt "$work/change.json"
./bin/deltapatch apply examples/before.txt "$work/change.json" "$work/rebuilt"
./bin/deltapatch reverse "$work/rebuilt" "$work/change.json" "$work/original"
cmp examples/after.txt "$work/rebuilt" && cmp examples/before.txt "$work/original"
```

All patch commands require a fresh output path. They preserve raw bytes including CRLF, invalid UTF-8 and a missing final newline. The JSON format is specific to DeltaLab. It does not consume unified diff output.

## Reference results

| Test | Observed outcome |
|---|---|
| Subprocess compatibility | 557 exact comparisons, 8 exception checks, 2 documented policy differences |
| Exhaustive domain | All 261,121 ordered pairs of binary words of length 0 through 8 |
| Longer-than-minimum scripts | 51,392 pairs, about 19.68% of this finite domain |
| Cost changes on reversal | 22,824 ordered pairs |
| Controlled sweep | 1,290 cases across five workload families |
| Independent audit | Python reproduced every aggregate and maximum-gap witness in 81 length combinations |
| Determinism | Serial and concurrent CSV outputs matched byte for byte |

The numbers describe the included synthetic populations. No claim about the prevalence of these cases in production repositories follows from them.

![Suboptimal percentage for each pair of input lengths](evidence/enumeration.png)

## Verification

```sh
make check PYTHON=python3.12
make race
make fuzz
make bench
```

The reference run used Go 1.24.11 and CPython 3.12.16 on Linux amd64. The race detector needs a supported C toolchain. The test suite includes subprocess comparisons, a reversible-patch smoke test and a separate Python audit of the exhaustive results. Tests regenerate evidence in place. To keep a pristine comparison, work from a copy. The report is optional and has its own installation instructions.

## What to inspect during review

1. Read [the sparse matcher](matcher/match.go). The epoch array prevents matches crossing region boundaries. Reverse traversal needs explicit tie breaking.
2. Compare [the two exact algorithms](matcher/exact.go). One recovers the actual matches. The other answers a bounded distance question.
3. Inspect [the subprocess harness](study/compare.py) and [its per-case output](evidence/compatibility.json). The acceptance rule is explicit for each case.
4. Trace the [patch verifier](patch/patch.go) before looking at its [file creation policy](cmd/deltapatch/main.go).
5. Reproduce the counterexample in [the study](docs/methods.md), then change the generator and record a new result.

## Attribution

This AI-generated project uses CPython v3.10.14 as a pinned reference. See [NOTICE](NOTICE), the [upstream license](reference/LICENSE) and [provenance notes](docs/reproduce.md). The data are generated. This is an engineering study, without claims of peer review, thesis authorship or production deployment.
