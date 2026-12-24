# Changelog

## [0.10.2](https://github.com/googleapis/mcp-toolbox-sdk-go/compare/tbgenkit/v0.10.1...tbgenkit/v0.10.2) (2026-12-24)


### Miscellaneous Chores

* **deps:** update all non-major dependencies ([#378](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/378)) ([a42f4d7](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/a42f4d7cf11419c41570fd6eb03fcee280d7070c))

## [0.10.1](https://github.com/googleapis/mcp-toolbox-sdk-go/compare/tbgenkit/v0.10.0...tbgenkit/v0.10.1) (2026-12-16)


### Miscellaneous Chores

* **ci:** move CI to Go 1.26 ([#370](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/370)) ([81ee963](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/81ee963007151202ba8b3a7a3f9f9c12a09e858e))
* **deps:** bump go.opentelemetry.io/otel/sdk in /tbgenkit ([#352](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/352)) ([7b28866](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/7b28866c37f2856f476d27ce5047c987b81a4a54))
* **deps:** bump google.golang.org/grpc in /tbgenkit ([#346](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/346)) ([b9cd670](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/b9cd6701e7f61fbe11ef3970683ebd7aca6173c0))
* **deps:** bump google.golang.org/grpc in /tbgenkit ([#355](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/355)) ([af7e868](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/af7e86857009462d06c9c719fbb1de04485e22ab))
* **deps:** update all non-major dependencies ([#153](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/153)) ([fdcdbfa](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/fdcdbfa03503304c972d759aafc1c170cc4ef783))
* **deps:** update mcp toolbox server for integration tests to v1.11.0 ([#349](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/349)) ([2dd3c58](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/2dd3c58d86faa697c0ae8a104ba73926b3fa54a2))
* **deps:** update mcp toolbox server for integration tests to v1.17.0 ([#353](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/353)) ([4e28752](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/4e28752db666217f727a043aeed9229b1c5f233d))
* **deps:** update mcp toolbox server for integration tests to v1.19.0 ([#374](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/374)) ([d553e92](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/d553e927b95dd980087260312343d3c04bc71c00))
* **deps:** update mcp toolbox server for integration tests to v1.20.0 ([#379](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/379)) ([4aac33b](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/4aac33b24fb9b50c6c51d8e441de28d6a3f5d6be))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.1.6 [security] ([#358](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/358)) ([30df890](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/30df8909f46b2e3bd946ed15c697a611b3969689))
* **deps:** update module go.opentelemetry.io/otel/sdk to v1.47.0 [security] ([#363](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/363)) ([3a59079](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/3a590796bdeff9cb724d021b8989baf865967784))
* **main:** release tbadk 1.3.1 ([#350](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/350)) ([4f11596](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/4f115960c7c83fd31b253877798ff8e9a3f1e628))
* **tbadk:** bump adk/v2 to v2.9.1 and CI Go to 1.26.10 ([#377](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/377)) ([c4e771a](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/c4e771a7e5e2d3053b73e294ac6aade64ccd2f32))

## [0.10.0](https://github.com/googleapis/mcp-toolbox-sdk-go/compare/tbgenkit/v0.9.0...tbgenkit/v0.10.0) (2026-09-01)

### Features
* **tbgenkit:** support secure parameters in TBGenkit ([#333](https://github.com/googleapis/mcp-toolbox-sdk-go/pull/333))([66d1ff3](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/66d1ff34cd7eb31608cd53220dcaa52804ca2e0a))

### Bug Fixes

* **mcp:** include tool output in error message on execution failure ([#324](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/324)) ([910b97e](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/910b97ee7fddc7facca50bbd3cdbc4b774d00c7a))


## [0.9.0](https://github.com/googleapis/mcp-toolbox-sdk-go/compare/tbgenkit/v0.8.0...tbgenkit/v0.9.0) (2026-08-04)


### Features

* **core:** add MCP 2026 (July spec) stateless protocol support and auto-negotiation ([#317](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/317)) ([be1e47a](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/be1e47a551bfe300733480488fd6ff37d2e04451))

## [0.8.0](https://github.com/googleapis/mcp-toolbox-sdk-go/compare/tbgenkit/v0.7.0...tbgenkit/v0.8.0) (2026-04-01)


### Bug Fixes

* **core:** resolve dropped default parameter values in MCP transport parsing ([#215](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/215)) ([76e39ec](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/76e39ec88686a9684b5c8a1b1e2d9ed7d98dda51))


### Documentation

* Documentation migrated to the MCP Toolbox official docsite ([#201](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/201)) ([7dac748](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/7dac74880ef0ed2055e34dc6deae09509a01fc5f))

## [0.7.0](https://github.com/googleapis/mcp-toolbox-sdk-go/compare/tbgenkit/v0.6.0...tbgenkit/v0.7.0) (2026-03-06)


### ⚠ BREAKING CHANGES

* Remove support for Native Toolbox transport ([#189](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/189))

### Features

* Add support for default parameters ([#185](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/185)) ([6c2bf7a](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/6c2bf7ac95ba4983794d40e70064217bb71fe015))
* Remove support for Native Toolbox transport ([#189](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/189)) ([d596ef8](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/d596ef87f0dfbb361b11b85a71fb597414c5d904))

## [0.6.0](https://github.com/googleapis/mcp-toolbox-sdk-go/compare/tbgenkit/v0.5.1...tbgenkit/v0.6.0) (2026-02-16)

> [!IMPORTANT]
> **Breaking Change Notice**: As of version `0.6.0`, this repository has transitioned to a multi-module structure.
> *   **For new versions (`v0.6.0`+)**: You must import specific modules (e.g., `go get github.com/googleapis/mcp-toolbox-sdk-go/tbgenkit`).
> *   **For older versions (`v0.5.1` and below)**: The repository remains a single-module library (`go get github.com/googleapis/mcp-toolbox-sdk-go`).
> *   Please update your imports and `go.mod` accordingly when upgrading.

### Refactor

* Convert mcp-toolbox-go-sdk into multi-module repository ([#159](https://github.com/googleapis/mcp-toolbox-sdk-go/issues/159)) ([da52e20](https://github.com/googleapis/mcp-toolbox-sdk-go/commit/da52e2084095ec62df2b36824ebebccd8b82ceaf))
## Changelog
