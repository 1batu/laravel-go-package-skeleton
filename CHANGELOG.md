# Changelog

All notable changes to this package are documented in this file.

## v0.1.4 - 2026-12-30

### Changed

- Upgrade `go.laravel.com` to `v0.7.0`.

## v0.1.3 - 2026-12-23

### Changed

- Upgrade `go.laravel.com` to `v0.5.0`.

## v0.1.2 - 2026-12-18

### Changed

- Upgrade `go.laravel.com` to `v0.4.0`.

## v0.1.1 - 2026-12-16

### Changed

- Upgrade `go.laravel.com` to `v0.3.0`.

### Fixed

- Use the `--description` value in `package.go`'s package comment, wrapped to 80 columns.
- Rename method receivers from `s` to `p` across package files so renamed packages do not inherit a leftover `s` receiver.
- Make `Config.Greeting` documentation feature-independent.
- Guard SQLite driver, `DATABASE_URL`, and `RefreshDatabase` in `helpers_test.go` behind `skeleton:migrations` markers.
- Collapse repeated blank lines left behind after stripping marker blocks from `.md` and `.html` files.

## v0.1.0 - 2026-12-04

- Initial release.
