# 01 — wildcard matching in bounded time

Date: 2026-12-12. Fork of `minio/pkg` at `v3.1.3`, the version aursu/minio
pins (aursu/minio note 49 explains why it stays there). Branch
`aursu/v3.1.3`, releases `v3.1.3-aursu.N`.

## What

`wildcard.deepMatchRune`, behind `Match` and `MatchSimple`, is replaced by a
search that keeps its semantics byte for byte and runs in O(N·M) steps for a
name of N bytes and a pattern of M bytes.

The old matcher was a plain recursion: at every `*` it tried "the star takes
nothing" and "the star takes one more byte", recursively. A pattern with K
stars that does not match a name therefore tried every way of placing K
stars in the name: about C(N, K) paths.

The new search walks the same alternatives in the same order, and records
for the k-th star the lowest name position from which the rest of the
pattern after it was found not to match. A star matches more of the name the
earlier it starts, so a failure from position i is a failure from every
later position too, and the search never repeats one. A true result
anywhere is the result of the whole match (the recursion only chooses
between alternatives), so only failures need recording.

- Patterns with at most one star keep the old work: the star is reached at
  most once, and nothing is recorded.
- Up to eight stars the record lives in the matcher on the stack; patterns
  with more allocate one slice per match.
- Recursion depth is the number of stars, not the length of the name.

`CI`: `go.yml` also runs for `aursu/**` branches and pull requests, and the
Makefile installs golangci-lint v2.15.0 (the version aursu/minio uses)
instead of whatever its `master` install script fetches on the day. The
install script is taken from the same tag, as in aursu/minio: the one on
golangci-lint `master` rejects the v2.15.0 tarball ("hash_sha256_verify
checksum … did not verify", the first PR run, 2026-12-12), while the
`v2.15.0` script installs it.

v3.1.3 had last been linted by an older golangci-lint, and v2.15.0 finds
five things in code this fork does not otherwise touch. Neither change
alters the compiled code:

- `ldap/validation.go`: the gofmt of Go 1.27 indents the composite literals
  of a two-value `return` one level less; the file is reformatted, whitespace
  only.
- `.golangci.yml`: upstream already excludes the deprecated
  `ldap.Dial`/`ldap.DialTLS` and `ne.Temporary` (SA1019). Newer staticcheck
  names them `github.com/go-ldap/ldap/v3.Dial` and `(net.Error).Temporary`,
  so the two exclusion patterns accept both forms. Replacing the calls would
  change LDAP and SFTP behaviour, which is not this branch's business.

`make test` on media-gw (golang 1.27.5, 2026-12-12): `0 issues`, 22
packages `ok` under `-race`.

Go: `go.mod`'s `toolchain` line is `go1.27.5` (was `go1.23.6`) and `go.yml`
takes its Go from `go.mod` (`setup-go@v6`, `go-version-file`), as aursu/minio
does. The upstream matrix tested Go 1.23, a compiler this code is never built
with: in a dependency the `toolchain` line is ignored, and aursu/minio's
`go1.27.5` compiles it. The `go 1.23.0` line, the minimum for importers,
stays. `ldap.yaml` and `vulncheck.yml` still name Go 1.23, but they run only
for `main`/`master`, which this fork does not use.

## Why

Every policy check matches with this package: resources and actions of
bucket and IAM policies (`policy/resource.go`, `policy/action.go`),
principals (`policy/principal.go`), `StringLike` conditions
(`policy/condition/stringfunc.go`) and CORS origins (`cors/cors.go`).
aursu/minio itself calls `wildcard.Match` in 12 files.

Measured on aursu/minio `RELEASE.2026-12-11T23-52-10Z.aursu.14`, four
drives on one host, `--cpus 2`, 2026-12-12:

- A user with `readwrite` on a bucket sets a bucket policy whose `Allow`
  for anonymous `s3:GetObject` has the resource
  `arn:aws:s3:::bucket/*a*a…*a*b`. An anonymous GET of an object named
  with 40 `a` then takes, for 6, 7, 8, 9, 10 stars, 0.116, 0.516, 1.974,
  6.665 and 19.849 s.
- With 14 stars and 60 bytes, four GETs dropped by the client after 3 s
  kept both CPUs at 200 % 20, 40 and 60 s later: the server does not stop
  evaluating when the client goes. An `mc ls` by root took 2 to 3 s
  meanwhile.
- The policy is stored with the bucket, so a restart does not end it.
  Anyone may send the GETs once the policy allows anonymous access.

The live check in aursu/minio (`fork/test/exploits/policy-wildcard-cpu`,
its note 141) gives, with this fork: 403 after 0.005 s for 6, 8 and 10
stars, 403 after at most 0.005 s for the four 14-star GETs, and 0.07 % CPU
20 s later; aursu.14 gave 0.122, 2.001 and 19.889 s, four timeouts and
200.72 %.

The same pattern costs the new search about 0.1 ms for a name of 1024
bytes and 20 stars (`BenchmarkMatchStarChain`).

Upstream `minio/pkg` v3.11.0 (the last release) has the same recursion.

## Alternatives rejected

- **The greedy two-pointer matcher** (back up to the last star on a
  mismatch), the usual answer to this problem. It is linear in practice,
  but it gives other answers than the recursion here: in `MatchSimple` a
  `?` met at the end of the name ends the whole match as a success, so an
  earlier star must sometimes take *more* of the name, which the greedy
  matcher never revisits. `MatchSimple("*a?*b", "axa")` is true for the
  recursion and false for the greedy matcher; the exhaustive test
  covers that case.
- **A full dynamic-programming table**, (N+1)·(M+1) cells per match:
  correct, but it pays N·M on every call, while the common patterns
  (`bucket/*`, `s3:*`) cost the recursion a single pass.
- **A limit on stars where policies are accepted** in aursu/minio, without
  touching this package: policies already stored stay dangerous, every
  entry point (bucket policy, IAM policies, session policies of STS,
  condition values) would need the limit, and valid policies would start to
  be refused.
- **A copy of the package inside aursu/minio** with a `replace` to a
  directory: a `replace` covers the whole module, so all of `minio/pkg`
  would move into the server repo for one changed file.

## Tests

`wildcard/match_bound_test.go`, with the old recursion kept there as the
reference:

- `TestBoundedMatchAgreesExhaustively`: every pattern of up to 6 bytes over
  `ab*?` against every name of up to 7 bytes over `ab`, in both modes,
  compared with the recursion (about 2.8 million pairs, two seconds with
  `-race`).
- `TestBoundedMatchManyStars`: patterns with 9 to 12 stars (the allocated
  record).
- `FuzzBoundedMatch`: the same comparison on arbitrary input with up to 6
  stars; 20.6 million runs in 60 s on media-gw found no difference.
- `TestMatchStarChainIsBounded`: 21 stars against 1044 bytes finishes in
  well under 2 s (the recursion would not finish).
- `TestMatchNoAllocation`: a policy pattern with three stars allocates
  nothing.
- Benchmarks: a policy pattern with three stars and two `?` costs 112 ns
  against the recursion's 133 ns; the existing `BenchmarkMatchSimple`
  cases run without allocation.

The existing `wildcard`, `policy`, `policy/condition` and `cors` tests pass
with `-race`. Mutations run against the new tests: reading the record one
position too low and stopping the star loop one position early are both
caught by the exhaustive test. Recording a failure one position too low
survives. That is expected: in this depth-first order a star is reached at
rising positions only, so its first visit runs the loop to the end of the
name and every later visit starts above the recorded position; the record
acts as a flag. It is kept as a position because that is correct whatever
the order.
