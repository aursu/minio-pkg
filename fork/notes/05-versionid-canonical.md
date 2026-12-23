# 05 — `s3:versionid` is compared in canonical form

Date: 2026-12-23. Branch `aursu/v3.1.3`, release `v3.1.3-aursu.4`.

## What

The string condition functions (`StringEquals`, `StringNotEquals` and their
`IgnoreCase` forms) compare values of `s3:versionid` in canonical form on
both sides: a UUID in its lower-case hyphenated form (`canonicalVersionID`,
the same as aursu/minio's), any other value (`null`) as written. The policy
keeps the value as written; only the comparison changes.

## Why

aursu/minio compares the request's version ID in canonical form, so a
Deny cannot be passed by writing the ID in another case or with braces
(aursu/minio fork note 194). A value in a policy was compared as written:
an Allow for `3B241101-…` (upper case), `{…}` or `urn:uuid:…` stopped
matching the version it names (review 16 backlog item 9; aursu/minio plan
D60). Comparing both sides canonically makes such a policy work again with
no change by its author.

## Alternatives rejected

- **Rewrite the value when the policy is stored (in aursu/minio):** the
  policy read back would differ from the one written, and every place that
  stores policies would need it.

## Limits

- `StringLike` patterns are matched as written: a pattern is not a UUID.

## Tests

- `policy/condition/versionid-canonical_test.go`,
  `TestStringFuncVersionIDCanonical`: upper case, braces and `urn:uuid:` in
  the policy, upper case in the request, another version, `null`; for
  `StringEquals` and `StringNotEquals`. On `aursu/v3.1.3` the four forms do
  not match.
- Mutations, each caught: the request side or the policy side not made
  canonical.
