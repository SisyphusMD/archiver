# #417 chore(deps): update golangci/golangci-lint docker tag to v2.16.0

- Kind: pull, state: open, by renovate, created 2026-12-09T05:03:49-08:00
- Labels: none; milestone: none
- renovate/golangci-golangci-lint-2.x -> main, merged: False

This PR contains the following updates:

| Package | Update | Change |
|---|---|---|
| [golangci/golangci-lint](https://github.com/golangci/golangci-lint) | minor | `v2.15.0` → `v2.16.0` |

---

### Release Notes

<details>
<summary>golangci/golangci-lint</summary>

### [`v2.16.0`](https://github.com/golangci/golangci-lint/blob/HEAD/CHANGELOG.md#v2160)

[Compare Source](https://github.com/golangci/golangci-lint/compare/v2.15.0...v2.16.0)

*Released on 2026-12-09*

1. Linters new features or changes
   - `depguard`: from 2.2.1 to 2.3.0
   - `errchkjson`: from 0.4.1 to 0.5.0
   - `exhaustive`: from 0.15.0 to 0.18.0
   - `gosec`: from 2.29.0 to 2.30.0
   - `govet-modernize`: from 0.52.0 to 0.53.0
   - `predeclared`: from 0.3.0 to 0.4.0
   - `unparam`: to [`394cd0a`](https://github.com/golangci/golangci-lint/commit/394cd0a56cd5)
2. Linters bug fixes
   - `bodyclose`: to [`8bb60b1`](https://github.com/golangci/golangci-lint/commit/8bb60b19bea4)
   - `canonicalheader`: from [`e18e5c5`](https://github.com/golangci/golangci-lint/commit/e18e5c5a078) to v1.1.3
   - `errorlint`: from 1.9.0 to 1.9.1
   - `funcorder`: from 0.6.0 to 0.6.1
   - `golines`: from 0.16.0 to 0.16.1
   - `loggercheck`: from 0.13.0 to 0.13.1
   - `protogetter`: from 1.0.1 to 1.0.2
   - `recvcheck`: from 0.3.1 to 0.3.2
3. Bug fixes
   - fix: don't copy the facts of the dependencies into each action
   - fix: remove empty line when fixing unused nolint directives
   - fix: split CompiledGoFiles and IgnoredFiles hash
   - fix: use GOOS/GOARCH as cache salt
   - fix(teamcity): don't cut on escaped characters
   - fix(teamcity): filepath encoding

</details>

---

### Configuration

📅 **Schedule**: (UTC)

- Branch creation
  - At any time (no schedule defined)
- Automerge
  - At any time (no schedule defined)

🚦 **Automerge**: Disabled by config. Please merge this manually once you are satisfied.

♻ **Rebasing**: Whenever PR becomes conflicted, or you tick the rebase/retry checkbox.

🔕 **Ignore**: Close this PR and you won't be reminded about this update again.

---

 - [ ] <!-- rebase-check -->If you want to rebase/retry this PR, check this box

---

Refs #349: standing issue for dependency updates.
<!--renovate-debug:eyJjcmVhdGVkSW5WZXIiOiI0NS4yNC42IiwibGFiZWxzIjpbImRvY2tlciIsIm1pbm9yLXVwZGF0ZSJdLCJ0YXJnZXRCcmFuY2giOiJtYWluIiwidXBkYXRlZEluVmVyIjoiNDUuNDguNSJ9-->


## forgejo-actions, 2026-12-09T05:05:43-08:00

<!-- ai-review -->
**AI review** of `9cf9b08368`: Straightforward Renovate minor-version bump of the golangci-lint Docker image (v2.15.0 → v2.16.0) with updated digest, referencing the standing dependency-update issue #349. Single-line change in a CI workflow; no functional code affected.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
