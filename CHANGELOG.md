# Changelog

v3.14.0 through v3.18.0 are listed only on the [releases page](https://github.com/customerio/go-customerio/releases).

## [3.28.0](https://github.com/customerio/go-customerio/compare/v3.27.0...v3.28.0) (2026-12-31)


### Features

* **campaigns:** read webhook, audience and trigger fields, and archived message headers ([#179](https://github.com/customerio/go-customerio/issues/179)) ([dd74244](https://github.com/customerio/go-customerio/commit/dd742449768adb01cba797fa8cbd83f40f85eb1d))
* **customers:** add an IdentifierTypePhone constant ([#178](https://github.com/customerio/go-customerio/issues/178)) ([39f4b4a](https://github.com/customerio/go-customerio/commit/39f4b4a9fc1f4c709cb0e22915dab2af07961dee))

## [3.27.0](https://github.com/customerio/go-customerio/compare/v3.26.0...v3.27.0) (2026-12-29)


### Features

* **live_notifications:** accept cio_id as a live notification identifier ([#176](https://github.com/customerio/go-customerio/issues/176)) ([f454833](https://github.com/customerio/go-customerio/commit/f454833030c485a1d9a43759f8fa55a11a8a2c40))

## [3.26.0](https://github.com/customerio/go-customerio/compare/v3.25.0...v3.26.0) (2026-12-29)


### Features

* **live_notifications:** let a start or update say when the content goes out of date ([#173](https://github.com/customerio/go-customerio/issues/173)) ([34c3358](https://github.com/customerio/go-customerio/commit/34c3358e2cbdccf86ab519220b418f64159f0408))
* **live_notifications:** let a start send its own instance_id ([#171](https://github.com/customerio/go-customerio/issues/171)) ([a7360ba](https://github.com/customerio/go-customerio/commit/a7360bab11327fc3d0788d4e701dafe543828a9c))
* **live_notifications:** let an end set when iOS removes the activity ([#172](https://github.com/customerio/go-customerio/issues/172)) ([c1699a5](https://github.com/customerio/go-customerio/commit/c1699a53494f523c30b49bff7ec8706b782619ed))

## [3.25.0](https://github.com/customerio/go-customerio/compare/v3.24.1...v3.25.0) (2026-12-16)


### Features

* **newsletters:** activate a repeatable send ([#168](https://github.com/customerio/go-customerio/issues/168)) ([b076ca9](https://github.com/customerio/go-customerio/commit/b076ca9f34f740214b1ee3807621e922d9ff0a84))

## [3.24.1](https://github.com/customerio/go-customerio/compare/v3.24.0...v3.24.1) (2026-12-11)


### Bug Fixes

* check required create fields before sending ([#164](https://github.com/customerio/go-customerio/issues/164)) ([a2daf7c](https://github.com/customerio/go-customerio/commit/a2daf7c1cb05b38a50f75f021f56fcf6ce58c6ed))
* check required send and metric fields before sending ([#163](https://github.com/customerio/go-customerio/issues/163)) ([a3034f9](https://github.com/customerio/go-customerio/commit/a3034f9dcacc90476dcf287cd1f97a1b6a83db94))

## [3.24.0](https://github.com/customerio/go-customerio/compare/v3.23.0...v3.24.0) (2026-12-10)


### Features

* **track:** report delivery metrics ([#159](https://github.com/customerio/go-customerio/issues/159)) ([3dfc912](https://github.com/customerio/go-customerio/commit/3dfc9124c979077010cc1d83bed1e1787a90c370))
* **track:** unsubscribe a person from a delivery ([#160](https://github.com/customerio/go-customerio/issues/160)) ([1bd3e42](https://github.com/customerio/go-customerio/commit/1bd3e420fb486d4cb20ce93c9dc8962002a62dcb))


### Bug Fixes

* **transactional:** let send email omit identifiers when to is a single address ([#158](https://github.com/customerio/go-customerio/issues/158)) ([68c92af](https://github.com/customerio/go-customerio/commit/68c92af8a09688879e4adfe0f075b68306cbeaac))

## [3.23.0](https://github.com/customerio/go-customerio/compare/v3.22.0...v3.23.0) (2026-12-10)


### Features

* **customers:** list opted-out people ([#151](https://github.com/customerio/go-customerio/issues/151)) ([c545d11](https://github.com/customerio/go-customerio/commit/c545d117ad5895329405b2a13023bf4d43071342))
* **imports:** add geoset imports and export ids ([#154](https://github.com/customerio/go-customerio/issues/154)) ([49dee5b](https://github.com/customerio/go-customerio/commit/49dee5b30a8068e6a16bdb986e7208af44009d21))
* **newsletters:** trigger a repeatable send and cancel its triggers ([#156](https://github.com/customerio/go-customerio/issues/156)) ([a54416c](https://github.com/customerio/go-customerio/commit/a54416c3c53b66a889536b1669f9a4d37791400c))
* **pipelines:** accept SentAt and OriginalTimestamp ([#155](https://github.com/customerio/go-customerio/issues/155)) ([9c3009e](https://github.com/customerio/go-customerio/commit/9c3009ecdeae9c5bd31e2c969c2fe6c12ac50a3e))
* **track:** add account region, form submit, v2 batch and entity ([#152](https://github.com/customerio/go-customerio/issues/152)) ([d4652da](https://github.com/customerio/go-customerio/commit/d4652daa26e19e3b9e45470852eb83ef06a5cf98))

## [3.22.0](https://github.com/customerio/go-customerio/compare/v3.21.0...v3.22.0) (2026-12-08)


### Features

* **audit-logs:** add the audit log list and lookup calls ([#147](https://github.com/customerio/go-customerio/issues/147)) ([4c67a39](https://github.com/customerio/go-customerio/commit/4c67a3901b029fe352f4ff0d465d46ff988586b6))
* **data-index:** add the attribute and event metadata calls ([#143](https://github.com/customerio/go-customerio/issues/143)) ([6fa77ff](https://github.com/customerio/go-customerio/commit/6fa77ffe8de8d96479c890662b40153cf326660d))
* **live-notifications:** add the live notification start, update, end and status calls ([#148](https://github.com/customerio/go-customerio/issues/148)) ([4e86d0b](https://github.com/customerio/go-customerio/commit/4e86d0ba5acf2f7bb46663db40ee615ae83e20a4))
* **workspaces:** add the list workspaces call ([#144](https://github.com/customerio/go-customerio/issues/144)) ([e452756](https://github.com/customerio/go-customerio/commit/e452756e611c915ea2ef2bb5c2b7bc9cb505684e))

## [3.21.0](https://github.com/customerio/go-customerio/compare/v3.20.0...v3.21.0) (2026-12-08)


### Features

* **assets:** add asset file and folder calls ([#137](https://github.com/customerio/go-customerio/issues/137)) ([d1fea71](https://github.com/customerio/go-customerio/commit/d1fea7125bd825aa0dbd7648e9e45bc4004f79dd))
* **esp:** add the email suppression calls ([#142](https://github.com/customerio/go-customerio/issues/142)) ([7a77c45](https://github.com/customerio/go-customerio/commit/7a77c450040681ec239011a2ce356630650cb237))
* **info:** add the IP address list call ([#141](https://github.com/customerio/go-customerio/issues/141)) ([4d75df8](https://github.com/customerio/go-customerio/commit/4d75df8b6575366248da00a63561053517aaa565))
* **sender-identities:** add sender identity calls ([#138](https://github.com/customerio/go-customerio/issues/138)) ([926dad1](https://github.com/customerio/go-customerio/commit/926dad16fa6194c5be48c2f1c9fcbe1e5ecebbca))
* **subscription-center:** add subscription topic, channel and token calls ([#140](https://github.com/customerio/go-customerio/issues/140)) ([c86c37b](https://github.com/customerio/go-customerio/commit/c86c37b7246e6e8fbc6d29e1479fac18821b1c2e))


### Bug Fixes

* **pipelines:** accept the identity shapes the API takes and check batch items ([#139](https://github.com/customerio/go-customerio/issues/139)) ([e372010](https://github.com/customerio/go-customerio/commit/e3720108bc4c302be4a0d01ee285c2e064e1bd7a))

## [3.20.0](https://github.com/customerio/go-customerio/compare/v3.19.0...v3.20.0) (2026-12-07)


### Features

* **pipelines:** add pipelines client ([#135](https://github.com/customerio/go-customerio/issues/135)) ([2a8cdc6](https://github.com/customerio/go-customerio/commit/2a8cdc6abdaade815d7aeeb1dd5809738eff4076))

## [3.19.0](https://github.com/customerio/go-customerio/compare/v3.18.0...v3.19.0) (2026-12-07)


### Features

* **campaigns:** add campaign action and translation update calls ([#123](https://github.com/customerio/go-customerio/issues/123)) ([a7ea318](https://github.com/customerio/go-customerio/commit/a7ea31836bd9c69882c3c72144e4b1d864c7daca))
* **campaigns:** add campaign list, lookup, action, metrics and message reads ([#121](https://github.com/customerio/go-customerio/issues/121)) ([f58b5d3](https://github.com/customerio/go-customerio/commit/f58b5d3188f34cb39aa3f23d0ddabc7553154e42))
* **campaigns:** add the webhook request method to campaign actions ([#124](https://github.com/customerio/go-customerio/issues/124)) ([52fa826](https://github.com/customerio/go-customerio/commit/52fa826bb8e61f26307aed81b45a4c9731bed67d))
* **campaigns:** add trigger scheduling, phones and filter options, and trigger status, errors and cancel calls ([#122](https://github.com/customerio/go-customerio/issues/122)) ([f083eb5](https://github.com/customerio/go-customerio/commit/f083eb5dd120b08fac28ec705b6229399f34549d))
* **collections:** add collection, content, write, sync and source reads ([#128](https://github.com/customerio/go-customerio/issues/128)) ([2c20fd0](https://github.com/customerio/go-customerio/commit/2c20fd0e96ec6814f5c78af65d69346fe32613b8))
* **collections:** add collection, content, write, sync and source writes ([#132](https://github.com/customerio/go-customerio/issues/132)) ([ed9c47e](https://github.com/customerio/go-customerio/commit/ed9c47e93db31c2a4b9e7c1160f0e493a4a6e2b4))
* **newsletters:** add create, delete, send and schedule for one-time sends ([#127](https://github.com/customerio/go-customerio/issues/127)) ([d4e0e04](https://github.com/customerio/go-customerio/commit/d4e0e0474304b6a299aeed6acf287066d0237a9c))
* **newsletters:** add one-time send read requests ([#125](https://github.com/customerio/go-customerio/issues/125)) ([676fd0e](https://github.com/customerio/go-customerio/commit/676fd0ef7a4830518c922039a0c50cf7b2d5fb7f))
* **newsletters:** add one-time send variant, translation and test group requests ([#126](https://github.com/customerio/go-customerio/issues/126)) ([0a7a90b](https://github.com/customerio/go-customerio/commit/0a7a90b9b6a32c87d44c0b60203b23d3b2f34d71))
* **reporting_webhooks:** add reporting webhook list, get, create, update and delete calls ([a322566](https://github.com/customerio/go-customerio/commit/a322566ae2bd7e18dee6b5981b9bb29563f4dd7d))


### Bug Fixes

* **collections:** read collection content past 1 MB ([#130](https://github.com/customerio/go-customerio/issues/130)) ([cf2e316](https://github.com/customerio/go-customerio/commit/cf2e316e93bd71e9c11cf7704043d01a7a13ce54))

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
