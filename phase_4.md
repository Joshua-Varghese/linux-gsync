# Phase 4: Interactive Pull / Diff View (Refactored)

- [x] Fix diff to use `operations/list` (two calls: remote + local) with Go-side comparison.
- [x] Fix `CopySelectedFiles` to use correct RC parameter names (`srcRemote`/`dstRemote`).
- [x] Add folder picker to diff GUI so user can compare any local folder.
- [x] Display file sizes and status badges (Remote Only / Local Only / Modified).
- [x] Only pre-check "Remote Only" files for safe default pull.
- [x] Working "Pull Selected Files" button with progress feedback.
