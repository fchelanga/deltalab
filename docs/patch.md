# Reversible patch format v1

The document has integer version 1, before_sha256 and after_sha256 as lowercase hexadecimal strings, and an ordered changes array. Bytes in old and new are encoded using standard padded base64 by Go's JSON encoder. Omitted payloads represent empty byte strings. A change contains keep_bytes followed by the replacement. A final unchanged suffix is implicit.

For source bytes "a\\nb" and target "a\\nc" where the separator is an actual LF, the edit keeps two bytes and replaces b with c. The change alone is shown below.

```json
{"keep_bytes":2,"old":"Yg==","new":"Yw=="}
```

To reverse the edit, exchange the endpoint digests and the old and new payloads. The unchanged gap is identical in either direction. Gaps are relative to the end of the preceding edit, so length changes do not shift later offsets.

## Validation sequence

1. Reject input files larger than 16 MiB or serialized patches larger than 64 MiB. The encoder accepts fewer than 250,000 LF characters per input and at most 25 million record pairs for nonempty sequences.
2. Reject unknown JSON fields and trailing documents. The standard Go decoder accepts duplicate keys with its usual semantics. This is not a canonical serialization.
3. Require version 1 and the correct input digest. Check change count, nonnegative gap sizes and bounds before arithmetic. Reject identical payloads.
4. Confirm every removed byte matches the source. Check the output length budget before appending. Copy the final suffix.
5. Require the expected output digest before opening the destination. Use exclusive creation with mode 0600 and sync the result. Existing files must remain untouched.

A successful make/apply/reverse round trip preserves content, including NUL, invalid UTF-8, CRLF and final LF state. It does not encode file modes, timestamps or directory metadata. LF is the only record separator here. The shortest record edit count does not imply minimum payload length or minimum number of byte edits.

## Operational limits

The command works with trusted, stationary local paths and has no in-place mode. It attempts cleanup after an ordinary write error. A process or power failure during the final write can leave a partial output. It does not sync the parent directory or implement a transactional filesystem protocol. The digests detect accidental changes. Anyone able to replace a document can replace its digests, so obtain patches from a trusted source. Very large or malicious JSON documents can consume significant memory during decoding. Limits refer to byte counts and work dimensions rather than peak memory.
