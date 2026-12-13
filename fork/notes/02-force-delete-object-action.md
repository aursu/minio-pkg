# 02 — policy action `s3:ForceDeleteObject`

Date: 2026-12-13. Branch `aursu/v3.1.3`, release `v3.1.3-aursu.2`.

## What

A new object action, `s3:ForceDeleteObject` (`ForceDeleteObjectAction`),
registered as a supported action and as an object action, with the common
condition keys. aursu/minio will require it for a DELETE of an object that
carries the MinIO header `x-minio-force-delete: true`
(`mc rm --force --purge <key>`).

## Why

That request does more than a delete. The server turns it into a prefix
delete: every version of `<key>` and every object under `<key>/`, in every
pool. Today it is authorized as an ordinary `s3:DeleteObject` on `<key>`.
Measured on aursu/minio `RELEASE.2026-12-12T17-34-29Z.aursu.15` (home KB
article `write-read-path/object-force-delete-scope.md`):

- a user denied `s3:DeleteObjectVersion` erased all versions of a key;
- a user denied `s3:DeleteObject` on `<bucket>/protected/*` erased
  everything under `protected/` by force-deleting `protected`, in versioned
  and unversioned buckets.

Buckets have the same split already: `s3:ForceDeleteBucket` next to
`s3:DeleteBucket`. Objects had no such action.

## How

- `policy/action.go`: the constant, an entry in `supportedActions` and in
  `supportedObjectActions`, and the common condition keys in the condition
  key map. No `s3:versionid` key: the request removes every version, so a
  condition on one version ID would mislead.
- `s3:*` covers the new action by its name, so the built-in `readwrite` and
  `consoleAdmin` policies grant it without a change.

## Alternatives rejected

- **Require `s3:DeleteObjectVersion` in versioned buckets** (option (b) of
  the plan). Closes the version bypass, not the prefix: a deny on
  `<prefix>/*` is still bypassed, also in unversioned buckets.
- **Check `s3:DeleteObject` on `<key>/` as well.** Catches denies written as
  `<prefix>/*`, but not a deny on one deeper key (`<prefix>/a`). Only a walk
  of every key under the prefix would, at the cost of a listing per request.
- **Reuse `s3:ForceDeleteBucket`.** That action is a bucket action; granting
  it on object resources would mix the two and widen existing bucket grants.

## Effect on existing policies

Policies that list actions explicitly and grant `s3:DeleteObject` lose
object force-delete until `s3:ForceDeleteObject` is added. Policies with
`s3:*` keep it.

## Tests

- `TestActionIsObjectAction`, `TestActionIsValid`: the new action is valid
  and an object action; `s3:ForceDeleteBucket` is not an object action.
- `TestForceDeleteObjectPolicy`: a policy naming the action on object
  resources parses; a deny on `protected*` applies to it; `s3:*` covers it.
- On `aursu/v3.1.3` the new tests do not build (`undefined:
  ForceDeleteObjectAction`). On the branch: `go test -race ./policy/...
  ./wildcard/...` ok, `go vet` ok, gofmt clean, golangci-lint v2.15.0
  0 issues (media-gw, go1.27.5).
