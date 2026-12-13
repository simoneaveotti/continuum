# Changelog

## [0.9.3] - 2026-12-13

### Fixed

- `ctx context` now resumes correctly after a handoff. Objective, current state
  and next step come from the newest of the task's snapshot and handoff, in both
  the full and `--compact` views, instead of showing a stale next step or
  "not yet defined". Values taken from the handoff are labelled
  (`(from handoff)` / `source handoff:` in the full view, `FROM_HANDOFF:` in the
  compact view). The compact view also reads handoff risks or unresolved
  questions as `ISSUES` and merges confirmed handoff decisions into `DECIDED`.
- Concurrent `ctx` commands on the same storage now wait for each other instead
  of failing at once with "another Continuum operation is already using this
  storage". The wait is limited by `CONTINUUM_LOCK_TIMEOUT` (default `10s`;
  `0` restores the fail-fast behaviour), and a notice is printed to stderr while
  waiting.
- Captures and handoffs written within the same second are now ordered by
  creation time, so the latest one is chosen reliably when several agents write
  at once. Existing artifact names remain readable by old and new versions.

### Documentation

- ADR 007 documents the snapshot/handoff precedence rule; the storage guide
  describes concurrent agents on one storage.

## [0.9.2] - 2026-12-11

### Fixed

- CLI help now uses the terminal's default text color and bold emphasis, so
  commands and options remain readable on light and dark backgrounds.

## [0.9.1] - 2026-09-30

### Fixed

- Remote HTTPS authentication failures during fetch, pull, and push now explain
  that a token may be expired, revoked, or invalid and tell users to renew it,
  reauthenticate, and update saved Git credentials. Context-loading warnings
  use the same guidance.
- SSH public-key failures now suggest checking key loading and repository
  authorization. Network and push-policy errors are not labeled token failures.
- Authentication guidance avoids exposing raw Git diagnostics or credential-bearing
  URLs and retains the underlying error for internal inspection.

### Maintenance

- Split CLI argument parsers by command family and separated context loading,
  rendering, and collaboration helpers; removed unused wrappers.
- Expanded parser and context characterization tests, separated watch activity
  coverage from view tests, and moved path-containment tests to the filestore package.
- Documented credential renewal and the consequences of preferred sync strategies.

[0.9.3]: https://github.com/simoneaveotti/continuum/compare/v0.9.2...v0.9.3
[0.9.2]: https://github.com/simoneaveotti/continuum/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/simoneaveotti/continuum/compare/v0.9.0...v0.9.1
