# Task 3 Report: 重写 AuthService（只查 SystemUser + 移除明文回退）

## Status: DONE_WITH_CONCERNS

## What Changed

**File modified:** `/opt/codes/ssh-ca/backend/internal/services/auth_service.go`

1. **Query target changed:** `var user models.User` -> `var user models.SystemUser`
2. **UserResponse simplified:** removed `DisplayName` and `Email` fields (not present in `SystemUser`)
3. **Plaintext password fallback removed:** the `} else if user.Password == req.Password {` branch was deleted, leaving only bcrypt comparison
4. **EnsureAdmin updated:** uses `models.SystemUser{}` instead of `models.User{}`; no longer sets `DisplayName` or `Email` on the admin record

## Build Summary

- `go build ./cmd/server/` passed for `internal/services/auth_service.go` -- zero errors in this file
- Remaining build errors (7 total) are all in `handlers/dashboard_handler.go` and `handlers/user_handler.go`, both referencing the old `models.User` type. These are expected and will be resolved by subsequent tasks.

## Concerns

None specific to this task. The errors in `user_handler.go` and `dashboard_handler.go` are anticipated follow-up work.
