# Command compatibility contract

## pydiff

The reference is CPython v3.10.14 Tools/scripts/diff.py run with its sibling difflib.py under CPython 3.12.16. Python's argparse and text decoding behavior can vary by runtime. Use UTC, UTF-8 and an 80-column terminal to reproduce the fixtures.

| Invocation | Result |
|---|---|
| pydiff A B | Context diff with three surrounding lines |
| pydiff -u A B | Unified hunks with modification times |
| pydiff -n A B | Annotated line and character changes |
| pydiff -m A B | Standalone side-by-side XHTML |
| pydiff -cm -l 2 A B | Limited HTML context with two neighboring lines |
| pydiff -u -l0 -- -A -B | No context and literal option-like filenames |

Unified takes precedence over ndiff, then HTML, then context. Text output uses universal newline handling and can preserve a missing final newline. Header timestamps come from filesystem metadata. Exit 0 means successful processing, including differing files. Exit 1 signals an operational error. Exit 2 indicates command syntax or validation failure. Successful HTML output is written to stdout. Redirect it to a fresh path distinct from both inputs.

## Rules used by the comparison harness

Each invocation uses a fresh temporary directory. The two processes read the same files with fixed timestamps and run with a timeout. After each process the harness checks contents, file mode and modification time. CPython's script name in usage text is deliberately retained. The Python reference modules remain separate from the compiled program.

| Policy | Checks | Reference count |
|---|---|---:|
| exact | Equal return code, stdout bytes and stderr bytes | 557 |
| exception | Equal status and stdout plus complete final Python exception line | 4 |
| class | Same unsuccessful status and stdout, both diagnostics identify UnicodeDecodeError | 4 |
| reject | Negative context must return Go status 2 and a nonnegative-size diagnostic | 1 |
| escape | Filename markup must be escaped in the generated HTML heading | 1 |

The JSON includes the option vector, policy, pass flag, status and Go stdout digest for each comparison. Read the policy before counting parity. The last two rows describe intentional changes. Reject does not require matching Python output. Escape compares against a transformed reference header. Generated entries use deterministic seed 10314. The standard CLI inputs are UTF-8 text, including tabs, CRLF, lone CR, combining marks, empty lines, markup and missing final terminators.

## Limits

This is a targeted port. Arbitrary argparse abbreviations, unusual short-flag bundles, option values with underscores, invalid filename bytes, special files, locale-dependent quoting, mixed daylight-saving policies and sub-microsecond timestamp ties may differ. Some malformed options need further refinement. Help uses the recorded width. HTML has been compared on the included cases. Embedded control characters and unusual tab sequences can alter presentation. Python's stack frames and byte-offset details are deliberately excluded from some failure checks. Inputs are expected to fit in memory. The program has no resource sandbox.

## Scope outside the reference

deltapatch, the exact solvers and delta-study are extensions. They are tested separately. A pydiff report cannot be passed to deltapatch apply. JSON deltas contain enough information to recover both sides, including deleted text. Treat them with the same confidentiality as the source files.
