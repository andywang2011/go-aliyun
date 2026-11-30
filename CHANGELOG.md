# Changelog

## [Unreleased]

## [0.2.3] - 2026-11-30


### Added

- `signer` subpackage: ACS3-HMAC-SHA256 request signing (stdlib only). Callers such as
  go-kyc may switch after a tagged release; go-kyc keeps its local ACS3 helper for now.


## [0.2.2] - 2026-11-29

### Added

- AI agent scaffolding
- Bump go-httplib to v0.2.1 and go-logging to v0.3.1.

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).



- **BREAKING:** `NewGreenAPI` returns `(API, error)` instead of a nil `API` on invalid config.

## [0.1.0]

- Initial release: Green text and image moderation with ACS HMAC-SHA1 signing.
- Config injection and httptest-friendly host override.
