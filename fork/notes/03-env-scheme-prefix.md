# 03 — only `env://` and `env+tls://` values are fetched from a server

Date: 2026-12-21. Branch `aursu/v3.1.3`, release `v3.1.3-aursu.3`.

## What

`env.LookupEnv` fetches a variable's value from a remote server only when
the value starts with `env://` or `env+tls://`. Any other value is
returned as it is, including values that merely start with `env`
(`envuser`, `environment-secret`).

## Why

`LookupEnv` tested `strings.HasPrefix(v, "env")`. A value such as `envuser`
then went to `getEnvValueFromHTTP`, whose URL parse has no `env` scheme to
accept: "invalid arguments", and the value came back empty. `env.Get`
reads an empty value as unset and returns the default. So a root user,
password, KMS key or any other setting starting with `env` was silently
replaced by its default.

Measured on the published aursu/minio `RELEASE.2026-12-20T17-23-16Z.aursu.19`
with `MINIO_ROOT_USER=envuser`: the server does not start, with
"Refusing to start with the default credentials: no root credentials are
set". The server's own check stops it there. Upstream servers fall back
to `minioadmin` instead. The test added here fails on the old code for
`envuser`, `env`, `environment-secret`, `env+tls`, `env:x` and `env+tlsfoo`
(all come back empty).

## Alternatives rejected

- **Parse the value as a URL and fetch only for the two schemes.** It is
  the same rule with more work, and `url.Parse` accepts odd strings
  (`env:x` parses with the scheme `env`).
- **Fix it in each caller.** Every `env.Get` in the server and mc goes
  through `LookupEnv`.

## Files

- `env/web_env.go`: the prefix test in `LookupEnv`.
- `env/env_test.go`: `TestGetEnv` covers the values above.
