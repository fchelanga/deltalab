# Architecture and correctness arguments

## Separation of responsibilities

The CLI translates options and reads files. The matcher accepts comparable Go tokens, so the same algorithm handles lines, individual runes or bytes. Renderers consume half-open coordinate ranges. The patch codec works independently of human-readable text rendering. The research runner does not influence CLI defaults.

The key distinction is between reconstructing a target, minimizing edit count and preserving upstream presentation. All three can be checked separately. Two equally short scripts can place duplicate lines differently.

## Indexed longest contiguous matches

For a search rectangle A[x:y] × B[u:v], build the occurrence lists in B once for the whole comparison. A cell ending at (i,j) has length one plus its northwest predecessor if the symbols agree and are eligible. A missing predecessor contributes zero. A dense implementation scans every cell. Here a sorted position list restricts visits to equal values in B. Binary search skips positions at or beyond v and the scan stops before u.

The DP row is updated in descending B order so that a cell never uses an already updated predecessor. A cell's epoch must equal the previous row's epoch. An extra increment between regions invalidates all prior cells without clearing the full array. Ties select the earliest A start and then the earliest B start, even though the B traversal runs backwards. A candidate may extend in both directions across equal non-junk values, then across matching junk. The search applies the same extension rule to a zero-length seed at a region boundary.

For B length at least 200, a non-junk token appearing more than floor(len(B)/100)+1 times is excluded as a seed by default. Extension can still include the token. In character matching, space and tab are junk. In line matching there is no explicit junk predicate. Popularity is calculated globally on B, never independently per rectangle.

After choosing an anchor, only the two order-preserving rectangles before and after it can supply further matches. An explicit stack avoids recursive descent for this search. The output is sorted and contiguous blocks on both axes are merged. For k final blocks, storage includes O(m) indexed positions and rolling state, plus O(k) output and split bookkeeping, where m is the right length. The probe counter records eligible matching cells. It excludes binary searches, extension comparisons, formatting, sorting and repeated scans of left rows. It is not elapsed time.

## Why the exact engine works

For insertions and deletions of unit cost with substitution charged two, a script preserving L matched tokens costs n + m − 2L. Every retained subsequence supplies a valid script by deleting other source tokens and inserting remaining target tokens. Every such script supplies a common subsequence. Maximizing L therefore minimizes cost.

Split A at its midpoint. Compute LCS lengths for its left half against every prefix of B and for its right half against every suffix of B using reversed traversal. Every common subsequence has a boundary in B between its matches on the left and on the right. Conversely, the two optimal subsequences attached at any boundary concatenate in order. The maximum sum of the two row entries therefore equals the optimum. Choose the first maximum, recurse into the two resulting rectangles and append unit matches in order. Empty ranges terminate immediately. A one-token left range uses its earliest match.

Two reusable arrays are allocated on the shorter axis. Their contents are dead after choosing a boundary. Reusing them across the recursive calls avoids retaining a full table. Work is O(nm) for positive dimensions. Auxiliary frontier space is O(min(n,m)), recursion adds O(log(max(n,m))) and output storage is separate. Swapping axes can change the chosen optimum when multiple answers exist.

## Independent distance certificate

FrontierDistance uses diagonal k = x − y. At edit depth d it keeps the furthest reachable x on each permitted diagonal. An insertion arrives from k+1. A deletion arrives from k−1 and advances x by one. Greedily follow equal symbols after that edit. Keeping the furthest reach is sufficient because an earlier path cannot pass a later path on the same diagonal using only its equal run. The first depth reaching both endpoints is the minimum. The implementation returns a success flag and stops at the caller's budget. Its allocated frontier has O(budget) entries and worst-case work through depth D is O((n+m+1)(D+1)).

The study offers the LCS cost as an upper bound. A smaller frontier answer or failure to reach the end invalidates the run. The tests also try one less than the true distance and use a dense table for an independent third check.

## Parallel design

Each sweep job has its own seeded generator and a unique result index. Workers read immutable job values and write disjoint slots of a preallocated array. The parent waits for every worker and serializes results in design order. Arrival order has no effect on the CSV. This avoids locks on the hot path. The race detector checks exercised paths. The serial replay tests deterministic scheduling independence for this design.

## Known scalability limits

Files and rendered text are materialized. Character-level alignment can compare every line in one replacement block with every line in the other. It can recurse deeply for long runs of similar lines. Candidate bounds prune work without changing the selected strictly better match. No linear-time guarantee is made for the compatible renderer. A future implementation could stream completed groups while bounding the replacement queue and recording any fallback policy as a distinct mode.
