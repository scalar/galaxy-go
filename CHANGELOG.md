# Changelog

## [0.4.1](https://github.com/scalar/galaxy-go/compare/v0.4.0...v0.4.1) (2026-12-11)


### Chores

* **api:** update generated SDK content ([7ea777f](https://github.com/scalar/galaxy-go/commit/7ea777f2af5e34e41a405ea7b40d765974bdfa18))
* **api:** update generated SDK content ([5443516](https://github.com/scalar/galaxy-go/commit/5443516214e4b36dc0f69ff361992e7c807a2e67))

## [0.4.0](https://github.com/scalar/galaxy-go/compare/v0.3.2...v0.4.0) (2026-11-25)


### ⚠ BREAKING CHANGES

* **api:** 2 breaking changes to the SDK surface.
    - Response of `planets.list` changed from `paginated_resource` to an unnamed `application/json` body.
    - Removed schema `paginated_resource`.
* **api:** 5 breaking changes to the SDK surface.
    - Removed operation `planets.listAllData` (`GET /planets`).
    - Removed operation `planets.delteImage` (`POST /planets/{planetId}/image`).
    - Removed schema `ListAllDataResponseHeaders`.
    - Removed schema `DelteImageResponseHeaders`.
    - Removed schema `DelteImageStatus400ResponseHeaders`.

### Features

* **api:** remove operation planets.listAllData (+9 more changes) ([357a50b](https://github.com/scalar/galaxy-go/commit/357a50b4577df640c1eb9306c109fce41e8a76b9))
* **api:** update response of planets.list (+2 more changes) ([fdcf24b](https://github.com/scalar/galaxy-go/commit/fdcf24b3a0ed8d00d28732ffc3a74b544f0e5888))


### Chores

* **api:** regenerate SDK ([1bae382](https://github.com/scalar/galaxy-go/commit/1bae382a3a843e380e267b4a9429ecd4dc4ccf34))
* **api:** regenerate SDK ([714bf51](https://github.com/scalar/galaxy-go/commit/714bf51f74b07da6ff34601879318bbaac9767c7))
* **api:** update generated SDK content ([2a3eb62](https://github.com/scalar/galaxy-go/commit/2a3eb622b360f331e24cb2a72bab714d68dbf85f))

## [0.3.2](https://github.com/scalar/galaxy-go/compare/v0.3.1...v0.3.2) (2026-10-07)


### Chores

* **api:** regenerate SDK ([1577938](https://github.com/scalar/galaxy-go/commit/15779388068aa031ba1d1efc553b2a1f25afedfe))
* **api:** regenerate SDK ([a0acf7a](https://github.com/scalar/galaxy-go/commit/a0acf7a187b4635887176be65722b45abba0df21))
* **api:** update generated SDK content ([fb2929b](https://github.com/scalar/galaxy-go/commit/fb2929b10d6f92a664f2089700cf3ded3b128d09))

## [0.3.1](https://github.com/scalar/galaxy-go/compare/v0.3.0...v0.3.1) (2026-09-15)


### ⚠ BREAKING CHANGES

* **api:** 3 breaking changes to the SDK surface.
    - Property `planet.habitabilityIndex` type changed from `number<float>` to `number<float>`.
    - Property `planet.physicalProperties` type changed from `object` to `object`.
    - Property `planet.atmosphere` type changed from `Array<object>` to `Array<object>`.

### Features

* **api:** update property planet.habitabilityIndex (+3 more changes) ([044ecb6](https://github.com/scalar/galaxy-go/commit/044ecb6f584778e7c9d39b9381047cb16ae09454))


### Chores

* **api:** regenerate SDK ([99fac39](https://github.com/scalar/galaxy-go/commit/99fac3956ffe140fb1ab3ef80988d43f5b6f9f86))
* **api:** regenerate SDK ([589c61f](https://github.com/scalar/galaxy-go/commit/589c61f78f7c2d0f8b30f3bc8c8288c48412c7b8))
* **api:** update generated SDK content ([a5d5a66](https://github.com/scalar/galaxy-go/commit/a5d5a6647b484e2ddbabf0a05a069a9e8de1f6ed))
* release 0.3.1 ([f81ddcd](https://github.com/scalar/galaxy-go/commit/f81ddcd1b5eed2489bed062795cbb41952401df5))
* release 0.3.1 ([ebf5d18](https://github.com/scalar/galaxy-go/commit/ebf5d1858621b4a817bbf9018c60d50a7c49d0dd))

## [0.3.0](https://github.com/scalar/galaxy-go/compare/v0.2.1...v0.3.0) (2026-08-28)


### ⚠ BREAKING CHANGES

* **api:** Removed environment `responds_with_your_request_data`.
* **api:** 3 breaking changes to the SDK surface.
    - Removed operation `planets.uploadImage` (`POST /planets/{planetId}/image`).
    - Removed schema `UploadImageResponseHeaders`.
    - Removed schema `UploadImageStatus400ResponseHeaders`.

### Features

* **api:** remove operation planets.uploadImage (+6 more changes) ([48b96ab](https://github.com/scalar/galaxy-go/commit/48b96abab18870ff0bc80fd3fbbd6255b635528e))
* **api:** update SDK surface (2 changes) ([e7e05c8](https://github.com/scalar/galaxy-go/commit/e7e05c892bcf050118a31507999fdbaf48e41f85))


### Chores

* **api:** regenerate SDK ([e3fb687](https://github.com/scalar/galaxy-go/commit/e3fb68753279bd8e4c331f0761c4f5170ecfc014))
* **api:** regenerate SDK ([13771c6](https://github.com/scalar/galaxy-go/commit/13771c64cd7168c537ed7e3a461c7cc180d1171a))
* **api:** regenerate SDK ([47f0408](https://github.com/scalar/galaxy-go/commit/47f0408ceef2dbcbb4c00f817a25867a53b3d09a))
* **api:** update generated SDK content ([625e9aa](https://github.com/scalar/galaxy-go/commit/625e9aac3905bc0484640b03f89d29df10e60888))
* **api:** update generated SDK content ([803426e](https://github.com/scalar/galaxy-go/commit/803426e0af17fc2adc33c268d78294c108cf10c0))

## [0.2.1](https://github.com/scalar/galaxy-go/compare/v0.2.0...v0.2.1) (2026-08-07)


### Chores

* **api:** regenerate SDK ([858d888](https://github.com/scalar/galaxy-go/commit/858d88838107f24bb68682ff5afbb801f28da37c))
* **api:** regenerate SDK ([9959e30](https://github.com/scalar/galaxy-go/commit/9959e30ec19a34929eac9b7f665fd73cf46ff5af))

## [0.2.0](https://github.com/scalar/galaxy-go/compare/v0.1.0...v0.2.0) (2026-08-04)


### Features

* **api:** initial SDK generation ([4c25742](https://github.com/scalar/galaxy-go/commit/4c2574274764a884a715cf65562e4f4614cab3f5))


### Chores

* **api:** update generated SDK content ([0433501](https://github.com/scalar/galaxy-go/commit/043350159c56f73d6aa87f9a3cb5a4de349a96b1))
