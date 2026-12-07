# Changelog

v3.14.0 through v3.18.0 are listed only on the [releases page](https://github.com/customerio/go-customerio/releases).

## [3.13.0](https://github.com/customerio/go-customerio/compare/v3.12.0...v3.13.0) (2026-11-04)

### Features

* add Suppress and Unsuppress ([1ad3056](https://github.com/customerio/go-customerio/commit/1ad30569680d70b18254fcae93110a4cf5890e64))

### Bug Fixes

* trim whitespace from API keys ([e4010d0](https://github.com/customerio/go-customerio/commit/e4010d049f97cd149629140abbcc6847454f098a))

## [v3.12.0]
### Changed
- `Device` now exposes a `Token` field for transactional push custom-device payloads to match the `token` JSON field.

### Fixed
- Default clients now use a 30 second HTTP timeout, and Basic auth continues to use the previous URL-safe base64 encoding.
- Made the default transport safe when `http.DefaultTransport` is replaced by instrumentation.
- Hardened client options and region selection against nil options and mutable package-level region values.

## [v3.8.0]
### Added
- Add support for sending transactional in-app messages ([#55](https://github.com/customerio/go-customerio/pull/55))

## [v3.4.1](https://github.com/customerio/go-customerio/compare/v3.4.0...v3.4.1) (2022-05-19)
### Fixed
- Resolved issue where some attachments were truncated due to not flushing all the data from the buffer.

## [v3.4.0](https://github.com/customerio/go-customerio/compare/v3.3.0...v3.4.0) (2022-04-26)
### Added
- Added support for sending a blank value for anonymous activity, which will be treated as unassociated with a profile within Customer.io.

## [v3.3.0](https://github.com/customerio/go-customerio/compare/v.3.2.0...v3.3.0) (2021-12-22)
### Added
- Added support for context to all API calls.

## [v3.2.0](https://github.com/customerio/go-customerio/compare/v3.1.0...v.3.2.0) (2021-10-04)
### Added
- **client:** adds a default User-Agent header on requests and the option to set a custom User-Agent value. ([2123497](https://github.com/customerio/go-customerio/commit/212349768ba234d6c4ad3684aa6450f770f35cb8))

## [v3.1.0](https://github.com/customerio/go-customerio/compare/3.0.0...v3.1.0) (2021-09-27)
### Added
- Added new method to merge duplicate customers. More details in [API Documentation](https://customer.io/docs/api/#operation/merge)

## [v3.0.0](https://github.com/customerio/go-customerio/compare/v2.2.0...3.0.0) (2021-07-08)
### Changed
- `trackAnonymous` now requires an `anonymous_id` parameter and will no longer trigger campaigns. If you previously used anonymous events to trigger campaigns, you can still do so [directly through the API](https://customer.io/docs/api/#operation/trackAnonymous). We now refer to anonymous events that trigger campaigns as ["invite events"](https://customer.io/docs/anonymous-events/#anonymous-or-invite). 

## [v2.2.0](https://github.com/customerio/go-customerio/compare/2.1.0...v2.2.0) (2021-06-17)

### Added
- Modules support
- Updated license date
- Upgraded version support

## [v2.1.0](https://github.com/customerio/go-customerio/compare/v2.0.0...2.1.0) (2021-03-29)
### Added
- Support for EU region
- Allow using custom `*http.Client`

### Changed
- `customerio.NewAPIClient` and `customerio.NewTrackClient`  have a new variadic parameter for options in order to choose US/EU region and/or customer HTTP client.

## [v2.0.0](https://github.com/customerio/go-customerio/compare/v1.2.0...v2.0.0) (2020-12-03)
### Added
- Support for transactional api

### Removed
- Manual segmentation functions `AddCustomersToSegment` & `RemoveCustomersFromSegment`

### Changed
- ID fields in requests are url escaped
- Improved validations for required fields
- Updated `CustomerIO` struct to use a URL field instead of separate Host and SSL fields
- Improved test suite

## [v1.2.0](https://github.com/customerio/go-customerio/compare/v1.1.0...v1.2.0) (2020-09-08)
### Fixed
- Read response body regardless of content length


## [v1.1.0](https://github.com/customerio/go-customerio/compare/v1.0.0...v1.1.0) (2019-10-24)
### Added
- `TrackAnonymous` method
- `AddDevice` and `DeleteDevice` methods
- `AddCustomersToSegment` and `RemoveCustomersFromSegment` methods

### Changed
- Increase default client connection pool size to 100

## [v1.0.0](https://github.com/customerio/go-customerio/compare/4a9e70a...v1.0.0) (2017-09-12)
### Added
- Initial API client library
  - Create Identify call
  - Create Track call
  - Create Customer Delete call
  - Test suite for API calls

## [v0.0.0](https://github.com/customerio/go-customerio/commit/4a9e70a) (2015-01-12)
### Added
- Initial commit
