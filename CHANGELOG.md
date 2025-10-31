# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Planned
- Add verbose mode with detailed logging
- Add support for validating existing fat binaries
- Add option to extract single architecture from fat binary
- Add tests

## [0.1.0] - 2025-10-31

### Added
- Initial release
- Support for creating macOS universal binaries
- Automatic CPU type and subtype detection from Mach-O files
- 16KB alignment for optimal performance
- Command-line interface compatible with Apple's lipo tool
- Support for multiple architectures (x86_64, arm64)
- Cross-platform support (build on Linux/Windows for macOS targets)

### Features
- Pure Go implementation with no external dependencies
- Big-endian format for Fat Binary headers
- Proper padding calculation for architecture alignment
- Comprehensive error handling and validation

[Unreleased]: https://github.com/puppywang/go-lipo/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/puppywang/go-lipo/releases/tag/v0.1.0
