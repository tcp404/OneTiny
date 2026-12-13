# Changelog

## [0.14.1](https://github.com/tcp404/OneTiny/compare/v0.14.0...v0.14.1) (2026-12-13)


### Bug Fixes

* **cli:** return non-zero exit codes on failure ([#47](https://github.com/tcp404/OneTiny/issues/47)) ([3f7acd5](https://github.com/tcp404/OneTiny/commit/3f7acd55f8fdb725fab68cd68ee2b62234e374d9))
* **http:** return actionable errors without leaking internals ([#48](https://github.com/tcp404/OneTiny/issues/48)) ([57ac922](https://github.com/tcp404/OneTiny/commit/57ac922785d4210749d5bd29121285220cea0eb2))
* **server:** report switch cleanup warnings instead of rolling back ([#50](https://github.com/tcp404/OneTiny/issues/50)) ([8661d1e](https://github.com/tcp404/OneTiny/commit/8661d1e0d78ae5076af35142f32c4d6cad37f841))
* **updater:** restore abandoned backup before installing ([#46](https://github.com/tcp404/OneTiny/issues/46)) ([389da21](https://github.com/tcp404/OneTiny/commit/389da218f8a44f242be9e754f22b96f34f43630d))
* **upload:** publish uploads atomically and report real failures ([#45](https://github.com/tcp404/OneTiny/issues/45)) ([9d713db](https://github.com/tcp404/OneTiny/commit/9d713db53d6bab406b2227fd1c01903cb795d88b))
* **upload:** retire resumable sessions that cannot finish ([#49](https://github.com/tcp404/OneTiny/issues/49)) ([1a4c2fb](https://github.com/tcp404/OneTiny/commit/1a4c2fbcee7409dc21e2f8daa9c9803737b36a73))

## [0.14.0](https://github.com/tcp404/OneTiny/compare/v0.13.0...v0.14.0) (2026-12-13)


### Features

* **download:** resume ordinary file transfers ([#34](https://github.com/tcp404/OneTiny/issues/34)) ([3662592](https://github.com/tcp404/OneTiny/commit/36625926d2d5ede11f37b4974a4edfc89b78ba25))
* **logs:** correlate events and bound retention ([#43](https://github.com/tcp404/OneTiny/issues/43)) ([b17acd7](https://github.com/tcp404/OneTiny/commit/b17acd7415a9f835e1f113820ae02d83ff9cd186))
* **ui:** rebuild desktop panel and share pages ([#44](https://github.com/tcp404/OneTiny/issues/44)) ([64705a5](https://github.com/tcp404/OneTiny/commit/64705a5f8460b87234439e30d8191b7a5a79b405))
* **upload:** resume interrupted browser uploads ([#35](https://github.com/tcp404/OneTiny/issues/35)) ([013cb0f](https://github.com/tcp404/OneTiny/commit/013cb0f5ac42ae9989a7cc63376306af35af144f))


### Bug Fixes

* **share:** correct archive size and directory reads ([#37](https://github.com/tcp404/OneTiny/issues/37)) ([9be3abb](https://github.com/tcp404/OneTiny/commit/9be3abbac3736311711bf86d38225c7a5ba1b101))


### Performance Improvements

* **build:** stream release archive checksums ([#42](https://github.com/tcp404/OneTiny/issues/42)) ([6eb6428](https://github.com/tcp404/OneTiny/commit/6eb642853995cbdc362de23b08332f3dfcf62995))


### Code Refactoring

* **app:** centralize runtime config mapping ([#38](https://github.com/tcp404/OneTiny/issues/38)) ([3cf02a1](https://github.com/tcp404/OneTiny/commit/3cf02a1b8ca8091f6dddd499bb63d945757c84ac))
* **file:** separate shared path responses ([#39](https://github.com/tcp404/OneTiny/issues/39)) ([b63a238](https://github.com/tcp404/OneTiny/commit/b63a238b583aca605e5db835c5416dc6f251f5bf))
* **go:** modernize typed helpers and test contexts ([#40](https://github.com/tcp404/OneTiny/issues/40)) ([f791a32](https://github.com/tcp404/OneTiny/commit/f791a325f52ddc9d8a36cef79f98f34cd446b654))

## [0.13.0](https://github.com/tcp404/OneTiny/compare/v0.12.1...v0.13.0) (2026-12-12)


### Features

* **gui:** migrate desktop panel to native MyGo ([#32](https://github.com/tcp404/OneTiny/issues/32)) ([5396fee](https://github.com/tcp404/OneTiny/commit/5396fee9570f1b17728f03c93803a684f052c283))

## [0.12.1](https://github.com/tcp404/OneTiny/compare/v0.12.0...v0.12.1) (2026-08-17)


### Bug Fixes

* **updater:** cast WAIT_TIMEOUT for windows wait status compare ([#29](https://github.com/tcp404/OneTiny/issues/29)) ([2df422a](https://github.com/tcp404/OneTiny/commit/2df422a39cb6f968d1fdd6a1980871715ddaa939))

## [0.12.0](https://github.com/tcp404/OneTiny/compare/v0.11.0...v0.12.0) (2026-08-17)


### Features

* **updater:** add GitHub Releases auto update for CLI and GUI ([#28](https://github.com/tcp404/OneTiny/issues/28)) ([6464783](https://github.com/tcp404/OneTiny/commit/64647839c9ff2681983ffd922deb9e719517b669))


### Documentation

* **build:** update just recipe names after namespacing ([#26](https://github.com/tcp404/OneTiny/issues/26)) ([9ff4a50](https://github.com/tcp404/OneTiny/commit/9ff4a507a7961dba1899923d87da8e191a974315))

## [0.11.0](https://github.com/tcp404/OneTiny/compare/v0.10.1...v0.11.0) (2026-07-09)


### Features

* **web:** add upload progress feedback ([#23](https://github.com/tcp404/OneTiny/issues/23)) ([85cb643](https://github.com/tcp404/OneTiny/commit/85cb643a9a6ce73aae02da9471167fa19b498e53))

## [0.10.1](https://github.com/tcp404/OneTiny/compare/v0.10.0...v0.10.1) (2026-07-09)


### Bug Fixes

* **gui:** polish tray and browser controls ([#21](https://github.com/tcp404/OneTiny/issues/21)) ([d675b90](https://github.com/tcp404/OneTiny/commit/d675b90a82242f3c5354ad6306a1bed13011f7dc))

## [0.10.0](https://github.com/tcp404/OneTiny/compare/v0.9.0...v0.10.0) (2026-07-09)


### Features

* add scratch list ([#20](https://github.com/tcp404/OneTiny/issues/20)) ([4ca096c](https://github.com/tcp404/OneTiny/commit/4ca096ca6dba6821d2691118f47fce2324f243f8))


### Documentation

* document architecture standards ([9f6dbff](https://github.com/tcp404/OneTiny/commit/9f6dbffb96dfb0d17114ebba77784be9548ec64c))

## [0.9.0](https://github.com/tcp404/OneTiny/compare/v0.8.0...v0.9.0) (2026-07-08)


### ⚠ BREAKING CHANGES

* Go module path changed from github.com/TCP404/OneTiny-cli to github.com/tcp404/OneTiny.

### Code Refactoring

* centralize config and internal architecture ([0578371](https://github.com/tcp404/OneTiny/commit/057837151ad1833b332c3542635a999cd0868702))
* normalize module layout ([612b4a8](https://github.com/tcp404/OneTiny/commit/612b4a8f35eaf48fcbac9b9036bda759eab0f428))

## [0.8.0](https://github.com/tcp404/OneTiny/compare/v0.7.0...v0.8.0) (2026-07-07)


### Features

* **web:** polish file browser page ([0be1905](https://github.com/tcp404/OneTiny/commit/0be190572ff7ebe1326b359942c410b56ee5fce0))
* **web:** polish file browser page ([ada7dc3](https://github.com/tcp404/OneTiny/commit/ada7dc3b268177b25aa2484a67d90ab533c5e234))

## [0.7.0](https://github.com/tcp404/OneTiny/compare/v0.6.2...v0.7.0) (2026-07-07)


### Features

* **gui:** enforce single instance ([22e2195](https://github.com/tcp404/OneTiny/commit/22e2195a87bc90abaa12069ca863b98c001e09b8))
* **gui:** enforce single instance ([76f8b98](https://github.com/tcp404/OneTiny/commit/76f8b9896245febafab57ced4a47dba3b0906d3e))

## [0.6.2](https://github.com/tcp404/OneTiny/compare/v0.6.1...v0.6.2) (2026-07-02)


### Bug Fixes

* **ci:** build draft releases from release-please ([1b240b4](https://github.com/tcp404/OneTiny/commit/1b240b4ff2a7f92a0699e28a5cde3e52b66e5e3b))
* **ci:** build draft releases from release-please ([44dd343](https://github.com/tcp404/OneTiny/commit/44dd34311eb8f4a6445f12ac98897a0fa13095b1))
* **deps:** update eutil to v0.0.11 ([6c0ea5c](https://github.com/tcp404/OneTiny/commit/6c0ea5cac8d9cdf333eccc759385a71fb3c11acb))
* **deps:** update eutil to v0.0.11 ([d8c8529](https://github.com/tcp404/OneTiny/commit/d8c8529e1bf1006110a4f47959dfba95daa592ad))

## [0.6.1](https://github.com/tcp404/OneTiny/compare/v0.6.0...v0.6.1) (2026-07-01)


### Bug Fixes

* **ci:** run release-please on main ([1633a52](https://github.com/tcp404/OneTiny/commit/1633a5204a0d1fcb5b1e6b9641182d11873ec274))
* **ci:** run release-please on main ([6c3527b](https://github.com/tcp404/OneTiny/commit/6c3527bc5408e731c4b3734d7f6d1f6be533d1be))

## Changelog

All notable changes to this project will be documented in this file.
