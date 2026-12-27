# Controlled study of diff quality

## Questions

1. How often does greedy contiguous matching lose common subsequence length on an entirely enumerated finite domain?
2. How often does reversing the inputs change the reported cost?
3. What part of an apparent jump between lengths 199 and 200 can be attributed to the frequency filter?
4. How much search work does that filter suppress in selected cases?

## Finite census

The population is the union of all binary words of lengths 0 through 8. There are 511 words including the empty word. The design is their ordered Cartesian product, including identical pairs. The unit of analysis is an ordered pair. A longer word length contributes more words, so this is not uniform weighting over lengths. Do not use binomial confidence intervals on this fully enumerated population.

The Go program records counts and the lexicographically first largest-gap pair for each pair of lengths. The Python audit recreates the population with itertools.product, computes a full LCS table independently, and invokes the pinned Python matcher in both directions. It compares all aggregate fields and witnesses. Aggregate agreement cannot rule out offsetting per-pair discrepancies. The Go exact solvers compare every individual distance.

The maximum observed gap is eight edits. To inspect a witness locally, run from the project root.

```sh
python3 - <<'PY'
import sys
sys.path.insert(0, "reference")
from difflib import SequenceMatcher
a,b="01011010","01110010"
m=SequenceMatcher(None,a,b)
print(m.get_matching_blocks())
print("Greedy edits",len(a)+len(b)-2*sum(s.size for s in m.get_matching_blocks()))
PY
```

The benchmark tokens are individual symbols. Treat each symbol as its own line to reproduce the same line-level matching rule with pydiff.

## Matched workloads

The sampled lengths are 64, 128, 192, 198, 199, 200, 201, 202, 256 and 384. The generators use seed 90177 + index, where the index runs from 0 through 31. Each length uses the same random prefix for a given family and index. The periodic case has one deterministic instance per length. Total rows equal 10 × (4 × 32 + 1) = 1,290.

| Family | Construction |
|---|---|
| prefix | Uniform four-symbol input. Replace the first symbol with an unseen sentinel. |
| rotation | Shift the input right by one and insert a sentinel at the start, discarding the final symbol. |
| periodic | Cycle through three symbols and shift the phase by one. |
| sparse | Four symbols and independent 10% substitution decisions. |
| wide | Same substitution rule on a 64-symbol alphabet. |

Each record contains default forward cost, unfiltered cost, exact cost, reversed default cost, eligible cell visits and the number of filtered token types in B. Costs refer to insertions plus deletions, regardless of the number of printed hunks. The second column of evidence/exhaustive.csv gives the right-hand sequence length. Read witnesses as strings to preserve leading zeros.

## Paired contrast

For a given seed define D(n) = default(n) − unfiltered(n). Compare D(200) − D(199), matching seeds across length. The within-size subtraction keeps the underlying input fixed. The between-size subtraction controls for baseline changes across the threshold. Below 200 the filter is disabled and D is exactly zero. Above the threshold there is no general sign constraint on this difference. Removing a poor anchor can occasionally improve an alignment.

The sparse mean change is 342.5 edits. The wide mean is 16.3125. The script samples 32 seed-level contrast values with replacement 4,000 times using Python seed 741. It saves the 100th and 3,900th sorted means, counted from one. These are descriptive percentile limits over the chosen generator. The periodic case has no resampling interval. Results are in evidence/contrast.csv.

## Constructive boundary result

Take A = x repeated n times and B = y followed by n−1 copies of x where y differs from x. At n ≥ 200 the right-side x is always popular. The only indexed token is y, which never occurs in A. No nonempty seed exists, and boundary extension fails at the first symbol. The compatible matching length is zero. The exact LCS length is n−1, since the shared tail is achievable and the first right symbol is unavailable in A. The default cost is 2n while optimum is 2. Hence the cost ratio on this family is n. This proof applies to the stated family and policy. It makes no claim about human judgments of readability.

## Benchmark interpretation

The microbenchmark uses this same repeated-symbol construction. It includes allocation and matching, excluding file reads, subprocess startup and rendering. The frontier benchmark receives a known bound of two and returns only distance. Comparing that timing directly with the cost of producing an edit script would be misleading. Compare each method across input sizes. Shared runner timings fluctuate. For a latency study, collect independent sessions on controlled hardware with a prespecified warmup and compare complete CLI workflows.

## Reproducible extensions

- Replace generated tokens with public source revisions held out by project. Predefine a sampling frame before inspecting outcomes.
- Evaluate whether edit count predicts review effort using a blinded task with the same source pairs. Report agreement between reviewers separately.
- Add an adaptive solver that starts with a small edit budget. Measure time lost in unsuccessful frontier attempts before switching to linear-space reconstruction.
- Test asymmetric filtering against a policy that indexes both orientations. Compare reconstruction, runtime and stability of repeated edits.
