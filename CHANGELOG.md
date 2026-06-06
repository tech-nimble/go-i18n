# Changelog

All notable changes to this package are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project follows
[Semantic Versioning](https://semver.org/).

## [1.0.0]

First release under Nimble Tech.

### Added
- Context-based language resolution with default fallback.
- Per-language localizer with fallback to the default language.
- Gin middleware reading `X-Language` / `Accept-Language`.
- Translation bundle initializer.
- golangci-lint config, GitHub Actions CI and dependabot.

### Changed
- Default supported languages are `ru`, `kk`, `en`.
