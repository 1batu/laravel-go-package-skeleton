# Changelog

All notable changes to this package are documented in this file.

## Unreleased

### Fixed

- Use the `--description` value in `package.go`'s package comment, wrapped to 80 columns.
- Rename method receivers from `s` to `p` across package files so renamed packages do not inherit a leftover `s` receiver.
- Make `Config.Greeting` documentation feature-independent.
- Guard SQLite driver, `DATABASE_URL`, and `RefreshDatabase` in `helpers_test.go` behind `skeleton:migrations` markers.
- Collapse repeated blank lines left behind after stripping marker blocks from `.md` and `.html` files.

## v0.1.0 - 2026-12-04

- Initial release.
