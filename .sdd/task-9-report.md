# Task 9 Report: Update Frontend API Layer

## Status: Complete

## What Changed

**File:** `/opt/codes/ssh-ca/frontend/src/api/index.ts`

1. **Updated imports** -- Replaced `UserVO` and `UserForm` with `SSHUserVO`, `SSHUserForm`, and `SystemUserVO`.
2. **Removed old `userApi`** object (formerly `/users` endpoints, lines 103-120).
3. **Added `systemUserApi`** -- CRUD at `/system-users` with `list`, `create`, `update`, `delete`.
4. **Added `sshUserApi`** -- CRUD + `signCert` + `getCerts` at `/ssh-users`.

## TypeScript Check

Used `npx vue-tsc --noEmit` (the project's proper type checker, not plain `tsc`). The following **5 expected errors** were reported, all in files that will be addressed in subsequent tasks:

| File | Error |
|------|-------|
| `src/components/AppLayout.vue:64` | Property `display_name` does not exist on type `SystemUserVO` |
| `src/views/Dashboard.vue:27` | Property `total` does not exist on dashboard type |
| `src/views/Dashboard.vue:30` | Property `active` does not exist on dashboard type |
| `src/views/Users.vue:173` | Module `@/api` has no exported member `userApi` |
| `src/views/Users.vue:174` | Module `@/types` has no exported member `UserVO` |

These are all downstream references in view components that will be updated in Task 10 and Task 11.
