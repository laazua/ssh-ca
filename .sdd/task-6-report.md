# Task 6 Report: 更新仪表盘处理器

## Status: Completed

### Changes Made

**File:** `/opt/codes/ssh-ca/backend/internal/handlers/dashboard_handler.go`

1. **User statistics counting** (lines 29-33): Replaced the single `models.User{}` counting code with separate `models.SystemUser{}` and `models.SSHUser{}` counts, tracking `total` and `active` for each.

2. **JSON response** (lines 70-79): Updated the `"users"` field from a flat `{total, active}` structure to a nested structure:
   ```json
   "users": {
     "system_users": { "total": N, "active": N },
     "ssh_users": { "total": N, "active": N }
   }
   ```

### Build Verification

- `go build ./cmd/server/` reports errors **only** in `user_handler.go` (5 references to the now-removed `models.User{}`), confirming `dashboard_handler.go` compiles correctly.
- All remaining build errors are expected and will be addressed in subsequent tasks.

### Report File
`/opt/codes/ssh-ca/.sdd/task-6-report.md`
