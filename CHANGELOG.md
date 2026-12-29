# Changelog

Every release of lazysecrets, newest first.

## v0.5.2 – 2026-12-29

### Fixed

- The app knows what lazysecrets update found ([#119](https://git.kebcloud.no/keb/lazysecrets/pulls/119)) ([dcce754](https://git.kebcloud.no/keb/lazysecrets/commit/dcce75490df70949a8e24e4935f08e7d18fdcf92))

## v0.5.1 – 2026-12-29

### Fixed

- Update runs with a config this version can't read ([#118](https://git.kebcloud.no/keb/lazysecrets/pulls/118)) ([0a0c8f7](https://git.kebcloud.no/keb/lazysecrets/commit/0a0c8f7fa9a0b0521da3ba07c6d665d5276fd0b7))

## v0.5.0 – 2026-12-29

### Added

- Bitwarden, through the bw CLI ([#116](https://git.kebcloud.no/keb/lazysecrets/pulls/116)) ([927b64c](https://git.kebcloud.no/keb/lazysecrets/commit/927b64c2aa3d92eaa65f691d75eccb7f684c937c))

### Fixed

- L signs in to the selected account only ([#117](https://git.kebcloud.no/keb/lazysecrets/pulls/117)) ([0d99ab7](https://git.kebcloud.no/keb/lazysecrets/commit/0d99ab7f3b87a818f21e91a2fe294142678fcc22))

## v0.4.5 – 2026-12-14

### Security

- Update module golang.org/x/net to v0.64.0 ([#111](https://git.kebcloud.no/keb/lazysecrets/pulls/111)) ([798226d](https://git.kebcloud.no/keb/lazysecrets/commit/798226d4020f1e7b8e045037fda88424d67d7ed4))

## v0.4.4 – 2026-12-02

### Security

- Update module go.opentelemetry.io/otel/trace to v1.47.0 ([#104](https://git.kebcloud.no/keb/lazysecrets/pulls/104)) ([013553a](https://git.kebcloud.no/keb/lazysecrets/commit/013553a0d3058918e686da8bd4dc2cbca5e2b482))

## v0.4.3 – 2026-11-12

### Security

- Update module golang.org/x/crypto to v0.59.0 ([#101](https://git.kebcloud.no/keb/lazysecrets/pulls/101)) ([dd80607](https://git.kebcloud.no/keb/lazysecrets/commit/dd80607d0b13eec6a4288882f7d7f29601c8cea3))

## v0.4.2 – 2026-10-28

### Added

- A link brings back the lazysecrets nvim hid; Azure shows its account ([#95](https://git.kebcloud.no/keb/lazysecrets/pulls/95)) ([99e6b7b](https://git.kebcloud.no/keb/lazysecrets/commit/99e6b7bcd84dab670427f38fa58e36c6dd5cd02a))

### Security

- Update module golang.org/x/net to v0.62.0 ([#94](https://git.kebcloud.no/keb/lazysecrets/pulls/94)) ([677bba4](https://git.kebcloud.no/keb/lazysecrets/commit/677bba4c4ab4102d585befc232e121d389b95935))

## v0.4.1 – 2026-10-27

### Fixed

- An opened link ends on the secret's details, also when its lists were loaded ([#93](https://git.kebcloud.no/keb/lazysecrets/pulls/93)) ([831031b](https://git.kebcloud.no/keb/lazysecrets/commit/831031bb4863805abc7e272f40d5a1d576364a77))

## v0.4.0 – 2026-10-19

### Added

- .NET appsettings files in repos ([#88](https://git.kebcloud.no/keb/lazysecrets/pulls/88)) ([a7db795](https://git.kebcloud.no/keb/lazysecrets/commit/a7db795cbec9425c743153a618dfe04741ac273e))
- A running lazysecrets says when a newer one was installed over it ([#90](https://git.kebcloud.no/keb/lazysecrets/pulls/90)) ([6a7f53e](https://git.kebcloud.no/keb/lazysecrets/commit/6a7f53e2364695e71db8107a21feffe2ddf1a7b9))

### Fixed

- --dry-run in release script ([59c1222](https://git.kebcloud.no/keb/lazysecrets/commit/59c1222f4df04613fb6e945100151568550e70c0))

## v0.3.0 – 2026-10-15

### Added

- Spring Boot config files in repos ([#79](https://git.kebcloud.no/keb/lazysecrets/pulls/79)) ([96395cb](https://git.kebcloud.no/keb/lazysecrets/commit/96395cb6a27a94293e35401790296a894821d075))
- Decrypt Jasypt values in .env and Spring files ([#80](https://git.kebcloud.no/keb/lazysecrets/pulls/80)) ([17da9ea](https://git.kebcloud.no/keb/lazysecrets/commit/17da9eaa3271dfa315a517ad0092ab5cda0b0597))
- H shows what's hidden; Spring keys that don't look secret are hidden ([#81](https://git.kebcloud.no/keb/lazysecrets/pulls/81)) ([913b3db](https://git.kebcloud.no/keb/lazysecrets/commit/913b3db6a938d21c6d8c9285a3111418495c7345))
- Secret patterns for all of a repo's config files, with per-type overrides ([#82](https://git.kebcloud.no/keb/lazysecrets/pulls/82)) ([4bac06a](https://git.kebcloud.no/keb/lazysecrets/commit/4bac06ae5ba6fcb8c96d46198f01235391e29f1a))
- Example env files are listed hidden, not skipped ([#83](https://git.kebcloud.no/keb/lazysecrets/pulls/83)) ([580c7ef](https://git.kebcloud.no/keb/lazysecrets/commit/580c7ef985599b98277d80be38e39abe169b2dc4))
- Docker Compose files in repos ([#84](https://git.kebcloud.no/keb/lazysecrets/pulls/84)) ([0f5248d](https://git.kebcloud.no/keb/lazysecrets/commit/0f5248d8f6d27e3f95f8b9cbc28310ee7b0581f7))
- Go to shows a repo file's icon before its name ([#85](https://git.kebcloud.no/keb/lazysecrets/pulls/85)) ([e2f289d](https://git.kebcloud.no/keb/lazysecrets/commit/e2f289da5c54dab869e7ba10ca35bdc1ab74bf28))

### Fixed

- Decrypt SOPS .env keys written with export or spaces ([#78](https://git.kebcloud.no/keb/lazysecrets/pulls/78)) ([39cbac9](https://git.kebcloud.no/keb/lazysecrets/commit/39cbac9aabcea11e9915363e4adae5873f9724de))

## v0.2.1 – 2026-10-15

### Fixed

- A link opens lazysecrets with your cache and next to your running instances ([#71](https://git.kebcloud.no/keb/lazysecrets/pulls/71)) ([bb41767](https://git.kebcloud.no/keb/lazysecrets/commit/bb41767cbad00bab4f1824f4e0754cc7abd98c59))

## v0.2.0 – 2026-10-14

### Added

- Lazysecrets list prints everything lazysecrets can find, for fzf and editor pickers ([#70](https://git.kebcloud.no/keb/lazysecrets/pulls/70)) ([39454d4](https://git.kebcloud.no/keb/lazysecrets/commit/39454d47a864c8628c50b023aee9539d33be2f44))

### Fixed

- Lazysecrets starts from fzf's become, on a non-blocking terminal ([#67](https://git.kebcloud.no/keb/lazysecrets/pulls/67)) ([4480e8f](https://git.kebcloud.no/keb/lazysecrets/commit/4480e8fed00024691091eb7096abb9dc83b8044d))
- Local builds are dev-<commit> again, not a Go pseudo-version ([#68](https://git.kebcloud.no/keb/lazysecrets/pulls/68)) ([e825a51](https://git.kebcloud.no/keb/lazysecrets/commit/e825a51b30261b55c536af18fefde79dc6308377))
- A wrapped value in the details keeps its colour on every line ([#69](https://git.kebcloud.no/keb/lazysecrets/pulls/69)) ([dbb0eb2](https://git.kebcloud.no/keb/lazysecrets/commit/dbb0eb2bbdf6d695cf0d9ac15a1b513af8ba431d))

## v0.1.2 – 2026-10-13

### Added

- Look for repos in the usual folders, not just ~/git ([#57](https://git.kebcloud.no/keb/lazysecrets/pulls/57)) ([47ef862](https://git.kebcloud.no/keb/lazysecrets/commit/47ef86293d757f965069b1ea100a4d53d5a9b876))
- Config grouped by area, with per-provider timeouts and an update interval ([#60](https://git.kebcloud.no/keb/lazysecrets/pulls/60)) ([10d1fc6](https://git.kebcloud.no/keb/lazysecrets/commit/10d1fc63c75fbb91088119a2e81884e44c36c4a3))
- The update changelog covers every version you missed ([#61](https://git.kebcloud.no/keb/lazysecrets/pulls/61)) ([75bab25](https://git.kebcloud.no/keb/lazysecrets/commit/75bab2528677086219817ff9bc08a36755c96dcd))

### Fixed

- Help and errors name sharing.key and sharing.keyRules, not share.* ([#64](https://git.kebcloud.no/keb/lazysecrets/pulls/64)) ([6b3edd4](https://git.kebcloud.no/keb/lazysecrets/commit/6b3edd45d83b9b2af06a40f1f7e67f35c6861a69))
- Unambiguous repo key names, clearer config and key names, and a newer lazysecrets's files no longer stop an older one ([#66](https://git.kebcloud.no/keb/lazysecrets/pulls/66)) ([a81fcaa](https://git.kebcloud.no/keb/lazysecrets/commit/a81fcaa5a6cef3ce0d07d6195f3e7bbb98808253))

## v0.1.1 – 2026-10-13

### Added

- `e` on the status pane edits the config ([#55](https://git.kebcloud.no/keb/lazysecrets/pulls/55)) ([2044341](https://git.kebcloud.no/keb/lazysecrets/commit/2044341b20d795fa7cadcabb9514631990993e0a))
- Share env files as encrypted links ([#54](https://git.kebcloud.no/keb/lazysecrets/pulls/54)) ([4377eb9](https://git.kebcloud.no/keb/lazysecrets/commit/4377eb98bf0dd523d5c4371bf84668412053290e))

### Security

- Update module go.opentelemetry.io/otel to v1.41.0 ([#42](https://git.kebcloud.no/keb/lazysecrets/pulls/42)) ([915d8bf](https://git.kebcloud.no/keb/lazysecrets/commit/915d8bf3bd081fccbfe810ce263d3b6de40d4b8e))
- Update module go.opentelemetry.io/otel to v1.42.0 ([#46](https://git.kebcloud.no/keb/lazysecrets/pulls/46)) ([f19ac78](https://git.kebcloud.no/keb/lazysecrets/commit/f19ac7845a666395f82517299013ec1116f156c1))
- Update security fixes ([#47](https://git.kebcloud.no/keb/lazysecrets/pulls/47)) ([3013d62](https://git.kebcloud.no/keb/lazysecrets/commit/3013d622e4220fcb587087af338f6721bdfaeed1))
- Update module google.golang.org/grpc to v1.83.2 ([#48](https://git.kebcloud.no/keb/lazysecrets/pulls/48)) ([00924a4](https://git.kebcloud.no/keb/lazysecrets/commit/00924a4a1ef3681b6a11abeaf58bfe4a262c5753))

## v0.1.0 – 2026-10-12

Hello world 👋

<!-- generated by git-cliff (cliff.toml) -->
