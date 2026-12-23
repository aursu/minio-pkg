# 04 — `admin:ForceUnlock` and `admin:InspectData` can be granted

Date: 2026-12-23. Branch `aursu/v3.1.3`, release `v3.1.3-aursu.4`.

## What

`ForceUnlockAdminAction` and `InspectDataAction` join
`supportedAdminActions`, as upstream minio/pkg did in #222 (`3af2f0f`) and
#158 (`1ec730d`). Only these two lines of those commits are taken: #222's
scoped canned policies and `GenerateBatchJobAction` are not.

## Why

aursu/minio checks `admin:ForceUnlock` (`mc admin lock clear`, the
force-unlock API) and `admin:InspectData` (`mc support inspect`). A policy
naming either was refused as invalid, so only root could use them (Karl's
second docs audit, item 11; plan D47). Of the 74 admin actions defined
here, these are the only two the server checks that a policy could not
grant (all `policy.*Action` names in aursu/minio `cmd/`, 2026-12-23). The
other seven not grantable (`ClusterInfo`, `DriveInfo`, `GenerateBatchJob`,
`LicenseInfo`, `PoolInfo`, `PoolList`, `SetInfo`) are not checked by the
server.

## Alternatives rejected

- **The whole of #222:** new canned policies change what an administrator
  sees in `mc admin policy list`; not asked for.

## Tests

- `policy/admin-action-grantable_test.go`, `TestAdminActionsGrantable`: a
  policy allowing each action parses and allows it. On `aursu/v3.1.3`
  (`f9396f3`) it fails to parse ("Resource must not be empty": the action is
  not known as an admin action).
- Mutations, each caught: either line removed.
