# Changelog

## [0.4.1](https://github.com/icoretech/mattermost-voice-messages/compare/v0.4.0...v0.4.1) (2026-12-24)


### Dependencies

* update dependency @types/react to v19.3.4 ([#108](https://github.com/icoretech/mattermost-voice-messages/issues/108)) ([6963416](https://github.com/icoretech/mattermost-voice-messages/commit/69634168e499a27963ff78643f4ae939264d87a3))
* update dependency @vitejs/plugin-react to v6.4.0 ([#116](https://github.com/icoretech/mattermost-voice-messages/issues/116)) ([dbcd016](https://github.com/icoretech/mattermost-voice-messages/commit/dbcd0169ebad2e104512efcba8b03f906de96d4f))
* update dependency global-agent to v4.1.10 ([#105](https://github.com/icoretech/mattermost-voice-messages/issues/105)) ([0148939](https://github.com/icoretech/mattermost-voice-messages/commit/014893997d9bb62b859d3fc5ec09a5c4cbb388a0))
* update dependency global-agent to v4.1.11 ([#112](https://github.com/icoretech/mattermost-voice-messages/issues/112)) ([63b9c57](https://github.com/icoretech/mattermost-voice-messages/commit/63b9c57c9401a97d35b1d453b2323925521c1b93))
* update dependency jsdom to v31.3.0 ([#107](https://github.com/icoretech/mattermost-voice-messages/issues/107)) ([cf8c34f](https://github.com/icoretech/mattermost-voice-messages/commit/cf8c34f91e6c7f6d43fceedfcbb8fab979ca57ac))
* update dependency node to v26.15.1 ([#113](https://github.com/icoretech/mattermost-voice-messages/issues/113)) ([d822d53](https://github.com/icoretech/mattermost-voice-messages/commit/d822d53e017db9b22f6c0c35b26a52c1ba6da309))
* update dependency vite to v8.4.3 ([#97](https://github.com/icoretech/mattermost-voice-messages/issues/97)) ([365f6cf](https://github.com/icoretech/mattermost-voice-messages/commit/365f6cf0f1fb2604d4e606a4af5b827aca8f264b))
* update dependency vite to v8.4.4 ([#110](https://github.com/icoretech/mattermost-voice-messages/issues/110)) ([11484ce](https://github.com/icoretech/mattermost-voice-messages/commit/11484ce1fa2d673a7c979b945da50867ce139f5a))
* update dependency vite to v8.4.5 ([#115](https://github.com/icoretech/mattermost-voice-messages/issues/115)) ([8d65113](https://github.com/icoretech/mattermost-voice-messages/commit/8d651131163c75c723b0160290d61c0e0d1391d4))
* update dependency vite to v8.4.6 ([#117](https://github.com/icoretech/mattermost-voice-messages/issues/117)) ([b02febc](https://github.com/icoretech/mattermost-voice-messages/commit/b02febc4ae5100b6d37758e415be495ef7d4ed18))
* update googleapis/release-please-action action to v5.0.3 ([#109](https://github.com/icoretech/mattermost-voice-messages/issues/109)) ([4bd8b4b](https://github.com/icoretech/mattermost-voice-messages/commit/4bd8b4b361fd11115c6f2e82bb64bc8464debe82))
* update googleapis/release-please-action action to v5.0.4 ([#114](https://github.com/icoretech/mattermost-voice-messages/issues/114)) ([5c34adb](https://github.com/icoretech/mattermost-voice-messages/commit/5c34adb95f1439486bf1d309a3fa50d3b879a17d))

## [0.4.0](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.10...v0.4.0) (2026-12-11)


### Bug Fixes

* **build:** escape literal manifest values for JavaScript templates ([c5ddf43](https://github.com/icoretech/mattermost-voice-messages/commit/c5ddf4300ee0cfe2e465aacd3c45d65e75df9957))
* **build:** preserve literal manifest text and stop on compiler failure ([cf72fc1](https://github.com/icoretech/mattermost-voice-messages/commit/cf72fc1239253d615524ee21a3b6c21f3df8b900))
* **config:** load canonical recorder settings before activation ([d369b99](https://github.com/icoretech/mattermost-voice-messages/commit/d369b999053e0835229237f38975dd1c1efa23d5))
* **pluginctl:** retain per-node log cursors across pages ([f537fb3](https://github.com/icoretech/mattermost-voice-messages/commit/f537fb31bfa3c7552ee63828b32bfa32e8d6fc30))
* **pluginctl:** verify activation on the requested deployment target ([7525fba](https://github.com/icoretech/mattermost-voice-messages/commit/7525fba188187f3466a288512e15206a4136dbb2))
* preserve voice recording, playback and native attachment previews ([c8b54fb](https://github.com/icoretech/mattermost-voice-messages/commit/c8b54fbb150644898b87bc991c7fd31f192a6bd4))
* report failed preview provisioning and close bootstrap sessions ([d093237](https://github.com/icoretech/mattermost-voice-messages/commit/d0932372387ad71bd39fa73a98a8109a3b00c28b))
* **transcription:** run isolated and non-isolated inference in the plugin frame ([fcf9aa9](https://github.com/icoretech/mattermost-voice-messages/commit/fcf9aa92cd877bd9d18bb2abd3296e8566620f3b))
* **upload:** enforce Mattermost attachment and conversation permissions ([d2b9689](https://github.com/icoretech/mattermost-voice-messages/commit/d2b96894dfda38365410fc4d149a1baf478b1183))


### Dependencies

* refresh the audio runtime lockfile and install permissions ([5bba919](https://github.com/icoretech/mattermost-voice-messages/commit/5bba919851208a2c92d9bc0f5af30578a7d1783f))
* update dependency @types/node to v26.6.12 ([#102](https://github.com/icoretech/mattermost-voice-messages/issues/102)) ([634fd7e](https://github.com/icoretech/mattermost-voice-messages/commit/634fd7e43d2d7ef621a1b69458d29c8ab554cd97))
* update dependency jsdom to v31.2.0 ([#103](https://github.com/icoretech/mattermost-voice-messages/issues/103)) ([866d68c](https://github.com/icoretech/mattermost-voice-messages/commit/866d68cada59bb83d0baf6d2d0e700c9d196157d))
* update dependency node to v26.15.0 ([#101](https://github.com/icoretech/mattermost-voice-messages/issues/101)) ([228aabd](https://github.com/icoretech/mattermost-voice-messages/commit/228aabd72d39c909ed8fca8b55740348b3f2fbf2))
* update dependency sass-embedded to v1.109.0 ([#99](https://github.com/icoretech/mattermost-voice-messages/issues/99)) ([068ed3f](https://github.com/icoretech/mattermost-voice-messages/commit/068ed3f9b6930c9407b25cae280df801044fef19))
* update go module directive to v1.27.5 ([#98](https://github.com/icoretech/mattermost-voice-messages/issues/98)) ([d74fcd1](https://github.com/icoretech/mattermost-voice-messages/commit/d74fcd1c12fa175ae4aa9c56a0800067c84e9214))
* update gRPC and Go support libraries ([01099ef](https://github.com/icoretech/mattermost-voice-messages/commit/01099efae90f3ab55a7c247fdbab1f5cbefabbcd))


### Miscellaneous Chores

* release Voice Messages 0.4.0 ([9ee379e](https://github.com/icoretech/mattermost-voice-messages/commit/9ee379e52e468de9e38c01f7fb85adfbacf7ee0f))

## [0.3.10](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.9...v0.3.10) (2026-12-08)


### Dependencies

* update dependency @biomejs/biome to v2.6.10 ([#96](https://github.com/icoretech/mattermost-voice-messages/issues/96)) ([3c98980](https://github.com/icoretech/mattermost-voice-messages/commit/3c98980c07f68bc7e758cc07eb364ce7e7b86a73))
* update dependency node to v26.14.0 ([#94](https://github.com/icoretech/mattermost-voice-messages/issues/94)) ([50a4442](https://github.com/icoretech/mattermost-voice-messages/commit/50a444284621dd833863a08566e09345a46d724d))
* update dependency sharp to v0.35.6 ([#92](https://github.com/icoretech/mattermost-voice-messages/issues/92)) ([2114ff3](https://github.com/icoretech/mattermost-voice-messages/commit/2114ff312cd451ec91f9c5f53a1c15d86e83db70))
* update Go, webapp, and CI dependencies ([c4d071b](https://github.com/icoretech/mattermost-voice-messages/commit/c4d071b91abb1549883336cfc04dea9570d932e0))
* update vite-ecosystem ([#95](https://github.com/icoretech/mattermost-voice-messages/issues/95)) ([9b887ec](https://github.com/icoretech/mattermost-voice-messages/commit/9b887ec205b01368d72ba51e9589d63aad5f7278))

## [0.3.9](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.8...v0.3.9) (2026-11-27)


### Dependencies

* update dependency @biomejs/biome to v2.6.9 ([#85](https://github.com/icoretech/mattermost-voice-messages/issues/85)) ([7694e67](https://github.com/icoretech/mattermost-voice-messages/commit/7694e6781191d25ffb2e9c70bc104dde665a9a14))
* update dependency @types/node to v26.6.10 ([#88](https://github.com/icoretech/mattermost-voice-messages/issues/88)) ([099716c](https://github.com/icoretech/mattermost-voice-messages/commit/099716c16b37a2ee9517053cf55184b9b8c6cfbc))
* update dependency @types/node to v26.6.11 ([#90](https://github.com/icoretech/mattermost-voice-messages/issues/90)) ([9697cb7](https://github.com/icoretech/mattermost-voice-messages/commit/9697cb7285537ff1527a76463d8677c3e34a476c))
* update dependency @types/node to v26.6.7 ([#86](https://github.com/icoretech/mattermost-voice-messages/issues/86)) ([74f44e0](https://github.com/icoretech/mattermost-voice-messages/commit/74f44e0147a42ecad4db1fdff138fc80d4bd8469))
* update dependency @types/react to v19.3.3 ([#87](https://github.com/icoretech/mattermost-voice-messages/issues/87)) ([623f2ee](https://github.com/icoretech/mattermost-voice-messages/commit/623f2eed9fa4a5eb5eac8aa929e93c52e137413b))
* update dependency global-agent to v4.1.8 ([#84](https://github.com/icoretech/mattermost-voice-messages/issues/84)) ([be51f23](https://github.com/icoretech/mattermost-voice-messages/commit/be51f23ef42bb5ba63e6902423b07f8c7c0324f8))
* update dependency vite to v8.4.0 ([#91](https://github.com/icoretech/mattermost-voice-messages/issues/91)) ([2fa0119](https://github.com/icoretech/mattermost-voice-messages/commit/2fa01199b095c32e8c1fc77558af3d390ab47c4e))
* update dependency vitest to v5.1.2 ([#89](https://github.com/icoretech/mattermost-voice-messages/issues/89)) ([d0bb6e2](https://github.com/icoretech/mattermost-voice-messages/commit/d0bb6e22b28cffc2a118061af18f7b459e9c0154))
* update gosaml2, logr and golang.org/x modules ([e5221f1](https://github.com/icoretech/mattermost-voice-messages/commit/e5221f10921cb7245634bb54fb9f72f956e5cbf3))
* update jest-dom to 8.0.0 and refresh transcription dependencies ([61b7724](https://github.com/icoretech/mattermost-voice-messages/commit/61b7724678ec26b452b602274da8912ad7e574d6))
* update Vitest to 5.1.1 ([#81](https://github.com/icoretech/mattermost-voice-messages/issues/81)) ([40096ea](https://github.com/icoretech/mattermost-voice-messages/commit/40096ea1a013144853e293c4f68c249ef3ab3c5e))

## [0.3.8](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.7...v0.3.8) (2026-11-16)


### Dependencies

* migrate webapp to TypeScript 7.0.2 ([ff70ccf](https://github.com/icoretech/mattermost-voice-messages/commit/ff70ccf68a2ef704b9770949f93feb0d8a8c1b24))
* update dependency @biomejs/biome to v2.6.8 ([#80](https://github.com/icoretech/mattermost-voice-messages/issues/80)) ([6044384](https://github.com/icoretech/mattermost-voice-messages/commit/604438498799a6722903bec5fd99310a2b80ff6a))
* update dependency global-agent to v4.1.7 ([#67](https://github.com/icoretech/mattermost-voice-messages/issues/67)) ([e3e84a5](https://github.com/icoretech/mattermost-voice-messages/commit/e3e84a5a05022f77803e42239cec9d34d2bd5280))

## [0.3.7](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.6...v0.3.7) (2026-11-13)


### Bug Fixes

* **transcription:** run non-isolated fallback in CSP-safe frame ([3ae38bd](https://github.com/icoretech/mattermost-voice-messages/commit/3ae38bdc76a690e7cfc35177094842f812c118ac))

## [0.3.6](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.5...v0.3.6) (2026-11-13)


### Bug Fixes

* **transcription:** allow non-isolated browser fallback ([9176d70](https://github.com/icoretech/mattermost-voice-messages/commit/9176d70c6b1852c55a948abc4254ffeeb0be4dc0))


### Dependencies

* update dependency @biomejs/biome to v2.6.5 ([#62](https://github.com/icoretech/mattermost-voice-messages/issues/62)) ([fea2af3](https://github.com/icoretech/mattermost-voice-messages/commit/fea2af3c4d2ca806cd3f2078691f91fb8b5eb2fb))
* update dependency @biomejs/biome to v2.6.6 ([#66](https://github.com/icoretech/mattermost-voice-messages/issues/66)) ([8161b30](https://github.com/icoretech/mattermost-voice-messages/commit/8161b30407dbcaef7a2667eacd861dd63591cfef))
* update dependency @biomejs/biome to v2.6.7 ([#74](https://github.com/icoretech/mattermost-voice-messages/issues/74)) ([ecc2f11](https://github.com/icoretech/mattermost-voice-messages/commit/ecc2f11648ffb1a40958f37187cca336427fdb95))
* update dependency node to v26.13.1 ([#75](https://github.com/icoretech/mattermost-voice-messages/issues/75)) ([b53f635](https://github.com/icoretech/mattermost-voice-messages/commit/b53f635079529f460c0489d844871591658a7e1d))
* update dependency react-doctor to v0.9.23 ([#76](https://github.com/icoretech/mattermost-voice-messages/issues/76)) ([a47d50a](https://github.com/icoretech/mattermost-voice-messages/commit/a47d50ac412c6572c5d22fa886240a6a1474181b))
* update dependency sass-embedded to v1.108.0 ([#65](https://github.com/icoretech/mattermost-voice-messages/issues/65)) ([75b384d](https://github.com/icoretech/mattermost-voice-messages/commit/75b384dd3131b67ed4cb566dca6b6e75c16724d7))
* update dependency sass-embedded to v1.108.1 ([#68](https://github.com/icoretech/mattermost-voice-messages/issues/68)) ([5660090](https://github.com/icoretech/mattermost-voice-messages/commit/5660090f2f5e5b923b6db440b5df8fe253bec636))
* update dependency sass-embedded to v1.108.2 ([#72](https://github.com/icoretech/mattermost-voice-messages/issues/72)) ([49fabe6](https://github.com/icoretech/mattermost-voice-messages/commit/49fabe685e5e66c65512db63b6ebe47a60d4d954))
* update dependency vite to v8.3.6 ([#61](https://github.com/icoretech/mattermost-voice-messages/issues/61)) ([027e84a](https://github.com/icoretech/mattermost-voice-messages/commit/027e84a89dc9a6a59fc478aeb7d4369c27380fd3))
* update dependency vite to v8.3.8 ([#73](https://github.com/icoretech/mattermost-voice-messages/issues/73)) ([dc054cd](https://github.com/icoretech/mattermost-voice-messages/commit/dc054cd206de3b6c7c766b38e5a80160911a3618))
* update go module directive to v1.27.4 ([#70](https://github.com/icoretech/mattermost-voice-messages/issues/70)) ([c2e65b2](https://github.com/icoretech/mattermost-voice-messages/commit/c2e65b2d3bf1b5cc14f41c3d2037f799a72a431f))
* update module github.com/mattermost/mattermost/server/public to v0.6.1 ([#71](https://github.com/icoretech/mattermost-voice-messages/issues/71)) ([0e1d5c7](https://github.com/icoretech/mattermost-voice-messages/commit/0e1d5c79741004a7e428509f68fe93e14dc190e3))
* update vite-ecosystem ([#69](https://github.com/icoretech/mattermost-voice-messages/issues/69)) ([a5f23c9](https://github.com/icoretech/mattermost-voice-messages/commit/a5f23c967c42b2d933db962cd8772a6e3a1c6f82))

## [0.3.5](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.4...v0.3.5) (2026-11-02)


### Dependencies

* update dependency @biomejs/biome to v2.6.4 ([#56](https://github.com/icoretech/mattermost-voice-messages/issues/56)) ([2092a01](https://github.com/icoretech/mattermost-voice-messages/commit/2092a01e475f18f8d2477aa43e90652c63e40b04))
* update dependency node to v24.22.2 ([#57](https://github.com/icoretech/mattermost-voice-messages/issues/57)) ([bd317ed](https://github.com/icoretech/mattermost-voice-messages/commit/bd317ed26bb0b639bfc2a26af49afa1c7704663c))
* update dependency react-doctor to v0.9.21 ([#59](https://github.com/icoretech/mattermost-voice-messages/issues/59)) ([f9d6752](https://github.com/icoretech/mattermost-voice-messages/commit/f9d675225e8170be81faa76e9613b49ae967f376))
* update dependency react-doctor to v0.9.22 ([#60](https://github.com/icoretech/mattermost-voice-messages/issues/60)) ([56a99a7](https://github.com/icoretech/mattermost-voice-messages/commit/56a99a7227084150ffa9e2cb694c631015f8b45a))
* update dependency sass-embedded to v1.107.0 ([#55](https://github.com/icoretech/mattermost-voice-messages/issues/55)) ([ca5b3c6](https://github.com/icoretech/mattermost-voice-messages/commit/ca5b3c6a22944227e668855c1fdbb94f89b27aed))
* update dependency sass-embedded to v1.107.1 ([#58](https://github.com/icoretech/mattermost-voice-messages/issues/58)) ([1c4582b](https://github.com/icoretech/mattermost-voice-messages/commit/1c4582b67fab42a9ff1f9dc093dc70d8642fbad7))
* update dependency vite-plugin-css-injected-by-js to v5.0.3 ([#52](https://github.com/icoretech/mattermost-voice-messages/issues/52)) ([3ed7f9a](https://github.com/icoretech/mattermost-voice-messages/commit/3ed7f9a79d89a78e464aecc8d079b1df6592fcf8))
* update gRPC and Mattermost logging modules ([c61047f](https://github.com/icoretech/mattermost-voice-messages/commit/c61047fc23179cb09bcf6135fb507253ce2ba247))
* update Vite plugin and Vitest ([6f59152](https://github.com/icoretech/mattermost-voice-messages/commit/6f591527926665d4c216643bffafa807e868e26c))
* update workflow Node.js to 26.13.0 ([f931c9c](https://github.com/icoretech/mattermost-voice-messages/commit/f931c9ce8a8674406d2c3e3d462a9992f37a7202))

## [0.3.4](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.3...v0.3.4) (2026-10-25)


### Dependencies

* synchronize global-agent override and transitive lockfile ([7012792](https://github.com/icoretech/mattermost-voice-messages/commit/70127925f3a8ec8d98993c9f2fec62c3cd269c15))
* update dependency @biomejs/biome to v2.6.3 ([#47](https://github.com/icoretech/mattermost-voice-messages/issues/47)) ([bc2e160](https://github.com/icoretech/mattermost-voice-messages/commit/bc2e160e6a07b402f7d154c6d5fcc143faaff11d))
* update dependency sass-embedded to v1.106.1 ([#48](https://github.com/icoretech/mattermost-voice-messages/issues/48)) ([fe4f8ee](https://github.com/icoretech/mattermost-voice-messages/commit/fe4f8eea17c7b67117b859564469bcac1311ae62))
* update module github.com/mattermost/mattermost/server/public to v0.6.0 ([#51](https://github.com/icoretech/mattermost-voice-messages/issues/51)) ([0f202c9](https://github.com/icoretech/mattermost-voice-messages/commit/0f202c99b8927bf87a7d0bf1710ba322c9a8b8f7))

## [0.3.3](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.2...v0.3.3) (2026-10-21)


### Dependencies

* update Biome, Go modules, and build tooling ([537fb04](https://github.com/icoretech/mattermost-voice-messages/commit/537fb040433b807584195308712d34cd085d489a))
* update dependency sass-embedded to v1.106.0 ([#44](https://github.com/icoretech/mattermost-voice-messages/issues/44)) ([9d7c94e](https://github.com/icoretech/mattermost-voice-messages/commit/9d7c94ec4c056f14e0397227a040685b209228c2))
* update dependency vite to v8.3.5 ([#46](https://github.com/icoretech/mattermost-voice-messages/issues/46)) ([9b95e0d](https://github.com/icoretech/mattermost-voice-messages/commit/9b95e0d3c722cd1e504f5f1d75a3eaa01821d77c))

## [0.3.2](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.1...v0.3.2) (2026-10-20)


### Bug Fixes

* include session CSRF token in voice uploads ([5c166de](https://github.com/icoretech/mattermost-voice-messages/commit/5c166de69f4b9f32199fa4a76f1b20495802b426))


### Dependencies

* update go module directive to v1.27.3 ([#40](https://github.com/icoretech/mattermost-voice-messages/issues/40)) ([eec7db3](https://github.com/icoretech/mattermost-voice-messages/commit/eec7db39ab4040407cb90da752f9f6a774eed452))

## [0.3.1](https://github.com/icoretech/mattermost-voice-messages/compare/v0.3.0...v0.3.1) (2026-10-19)


### Bug Fixes

* render project links in Mattermost 12 settings ([04ba651](https://github.com/icoretech/mattermost-voice-messages/commit/04ba6519f96ebd3553ce9fe6ff3b6247a00cac44))

## [0.3.0](https://github.com/icoretech/mattermost-voice-messages/compare/v0.2.2...v0.3.0) (2026-10-19)


### Features

* configure voice recording size and duration limits ([297a381](https://github.com/icoretech/mattermost-voice-messages/commit/297a381b0a6a914567026ea332e94ef11b210e76))


### Bug Fixes

* keep model credits out of the recording popover ([e75db40](https://github.com/icoretech/mattermost-voice-messages/commit/e75db4058a625de200db059ebb21121c6d0a91ae))
* stabilize recording preview and transcription feedback ([c0fd68d](https://github.com/icoretech/mattermost-voice-messages/commit/c0fd68de65633ca4817e6f142ce4df4cdc72a692))
* transcribe parakeet recordings without silence padding ([776563a](https://github.com/icoretech/mattermost-voice-messages/commit/776563aa753c97e16d2f2fb35840c064c60094f0))


### Dependencies

* update dependency jsdom to v30.1.3 ([#35](https://github.com/icoretech/mattermost-voice-messages/issues/35)) ([b372ffa](https://github.com/icoretech/mattermost-voice-messages/commit/b372ffaf04a2a7aba00b7c26587e60e292eceb8e))
* update dependency node to v24.22.0 ([#34](https://github.com/icoretech/mattermost-voice-messages/issues/34)) ([5696b10](https://github.com/icoretech/mattermost-voice-messages/commit/5696b10263c14718acb3d98f964d8b1e2138e277))
* update dependency sass-embedded to v1.105.2 ([#37](https://github.com/icoretech/mattermost-voice-messages/issues/37)) ([fab38f4](https://github.com/icoretech/mattermost-voice-messages/commit/fab38f4a42524bfbfc8970c917007c530bd3a65c))
* update dependency vitest to v5.0.5 ([#36](https://github.com/icoretech/mattermost-voice-messages/issues/36)) ([ee2496c](https://github.com/icoretech/mattermost-voice-messages/commit/ee2496cd44cc3a32a1b4d863ac865d05612cc027))
* update react-ecosystem to v19.3.1 ([#32](https://github.com/icoretech/mattermost-voice-messages/issues/32)) ([addb84d](https://github.com/icoretech/mattermost-voice-messages/commit/addb84d276b58fa4b13c6625ca6d5dfab1b477d9))
* upgrade browser-whisper to v2 with model migration ([2573baf](https://github.com/icoretech/mattermost-voice-messages/commit/2573baf8fa9e1a78f5b292909881d3d02ee5885f))


### Documentation

* add product update and repository links ([154efd0](https://github.com/icoretech/mattermost-voice-messages/commit/154efd0802e36500263e3d3b1a9d5d78c63fe9d4))


### Miscellaneous Chores

* release 0.3.0 ([3c3e4b8](https://github.com/icoretech/mattermost-voice-messages/commit/3c3e4b83d0714e4a59ee5e40087a7ae5c6a17bc9))

## [0.2.2](https://github.com/icoretech/mattermost-voice-messages/compare/v0.2.1...v0.2.2) (2026-10-13)


### Features

* add Parakeet client transcription model ([0bfaa5e](https://github.com/icoretech/mattermost-voice-messages/commit/0bfaa5ec46f3af7751eb47e1c1fcb9242415c749))


### Documentation

* describe hosted client transcription requirements ([1094dfe](https://github.com/icoretech/mattermost-voice-messages/commit/1094dfe592ab5679e1fcf7cefa787f6cc3acf48a))
* document real transcription smoke evidence ([2cea02a](https://github.com/icoretech/mattermost-voice-messages/commit/2cea02a531c399d8c787b54a870f36d226079436))

## [0.2.1](https://github.com/icoretech/mattermost-voice-messages/compare/v0.2.0...v0.2.1) (2026-10-13)


### Dependencies

* refresh voice dependencies and verify SDK post sanitization ([2e25b46](https://github.com/icoretech/mattermost-voice-messages/commit/2e25b4687795f8ccc38f5e97a4f9a9181d8dc10f))
* update dependency @types/node to v26.6.4 ([#18](https://github.com/icoretech/mattermost-voice-messages/issues/18)) ([f9103de](https://github.com/icoretech/mattermost-voice-messages/commit/f9103de35b989882569fa6952eb0391802996432))
* update dependency @types/node to v26.6.5 ([#25](https://github.com/icoretech/mattermost-voice-messages/issues/25)) ([4310f42](https://github.com/icoretech/mattermost-voice-messages/commit/4310f42e89416ba35a75c19c65966a3bf161e444))
* update dependency @vitejs/plugin-react to v6.1.2 ([#21](https://github.com/icoretech/mattermost-voice-messages/issues/21)) ([753d0d6](https://github.com/icoretech/mattermost-voice-messages/commit/753d0d631e8899856bc625937c2f6af228412791))
* update dependency browser-whisper to v1.1.1 ([#26](https://github.com/icoretech/mattermost-voice-messages/issues/26)) ([7e36cf2](https://github.com/icoretech/mattermost-voice-messages/commit/7e36cf26e86df668bb84a63685981403cdd941d9))
* update dependency browser-whisper to v1.2.0 ([#27](https://github.com/icoretech/mattermost-voice-messages/issues/27)) ([293ff85](https://github.com/icoretech/mattermost-voice-messages/commit/293ff850108d2d065cc1c7c97a5323a231254a4f))
* update dependency jsdom to v30.1.2 ([#20](https://github.com/icoretech/mattermost-voice-messages/issues/20)) ([47327c6](https://github.com/icoretech/mattermost-voice-messages/commit/47327c692e63a28b6f65b52cb79eecd3c677c7bf))
* update dependency react-doctor to v0.9.17 ([#12](https://github.com/icoretech/mattermost-voice-messages/issues/12)) ([093fe9b](https://github.com/icoretech/mattermost-voice-messages/commit/093fe9b594a1be9ea145e9e9ce00239829350045))
* update dependency react-doctor to v0.9.18 ([#30](https://github.com/icoretech/mattermost-voice-messages/issues/30)) ([c5c11d1](https://github.com/icoretech/mattermost-voice-messages/commit/c5c11d13d9a31450f1e175a146a80eeedfbe2032))
* update dependency vite to v8.3.3 ([#22](https://github.com/icoretech/mattermost-voice-messages/issues/22)) ([efe4ffb](https://github.com/icoretech/mattermost-voice-messages/commit/efe4ffb5cd7033bd15b02389b63887f5b9057e0a))
* update dependency vite to v8.3.4 ([#23](https://github.com/icoretech/mattermost-voice-messages/issues/23)) ([837de89](https://github.com/icoretech/mattermost-voice-messages/commit/837de896711f68c428a346c44a5bd8b5022025ad))
* update dependency vitest to v5.0.4 ([#28](https://github.com/icoretech/mattermost-voice-messages/issues/28)) ([9b9e7cf](https://github.com/icoretech/mattermost-voice-messages/commit/9b9e7cf08457d2f916d425f57bc6a35b8596e5cf))
* update go module directive to v1.27.2 ([#24](https://github.com/icoretech/mattermost-voice-messages/issues/24)) ([b6d12b9](https://github.com/icoretech/mattermost-voice-messages/commit/b6d12b9932882a906debd117f64fb0c3f1ba201b))
* update module github.com/mattermost/mattermost/server/public to v0.5.0 ([#29](https://github.com/icoretech/mattermost-voice-messages/issues/29)) ([2a60b54](https://github.com/icoretech/mattermost-voice-messages/commit/2a60b5469732af7046915329f39d9e41e63ddefa))

## [0.2.0](https://github.com/icoretech/mattermost-voice-messages/compare/v0.1.4...v0.2.0) (2026-10-01)


### Bug Fixes

* **player:** reset audio sessions and ignore stale playback completion ([c9a8af2](https://github.com/icoretech/mattermost-voice-messages/commit/c9a8af26368ca9a7a36250dffd85197c2643bb94))
* **recorder:** cancel pending audio work when recordings or drafts change ([43a2837](https://github.com/icoretech/mattermost-voice-messages/commit/43a28373c395b0a3e5464d7186be116beb1407ea))
* **uploads:** remove temporary audio files and reject archived channels ([dcccff6](https://github.com/icoretech/mattermost-voice-messages/commit/dcccff64936b0fd72f15be8afdecf9d4c6ae1c34))


### Dependencies

* update frontend packages, Go modules and CI actions ([669e734](https://github.com/icoretech/mattermost-voice-messages/commit/669e734f53bae9fed326b951ff93dfb8f20d75b1))


### Miscellaneous Chores

* release 0.2.0 ([d9e758b](https://github.com/icoretech/mattermost-voice-messages/commit/d9e758be4e3b115e245521991f21dad8d73d1755))

## [0.1.4](https://github.com/icoretech/mattermost-voice-messages/compare/v0.1.3...v0.1.4) (2026-06-21)


### Bug Fixes

* harden voice audio upload validation ([e12bf4b](https://github.com/icoretech/mattermost-voice-messages/commit/e12bf4b6408d63b7cb14bcb3d726769e5253ce90))

## [0.1.3](https://github.com/icoretech/mattermost-voice-messages/compare/v0.1.2...v0.1.3) (2026-06-21)


### Features

* add configurable local voice transcription ([b373756](https://github.com/icoretech/mattermost-voice-messages/commit/b3737563eac9bb7e7f7e4d5ef3c4eea9b5f05abd))


### Bug Fixes

* generate manifests before server CI checks ([5cdf293](https://github.com/icoretech/mattermost-voice-messages/commit/5cdf293287c0992ba17550da17c1b7d06d7b4f52))
* preserve multipart parse errors ([531f18b](https://github.com/icoretech/mattermost-voice-messages/commit/531f18b8e8e1188cee2944107939be1f5cc87e9c))

## [0.1.2](https://github.com/icoretech/mattermost-voice-messages/compare/v0.1.1...v0.1.2) (2026-06-20)


### Features

* create voice posts as mobile-safe audio attachments ([2ad2c90](https://github.com/icoretech/mattermost-voice-messages/commit/2ad2c90a5356cfc74b647fc9e5e37426f05ff83b))
* prefer mobile-friendly voice recording audio ([53d6584](https://github.com/icoretech/mattermost-voice-messages/commit/53d6584e477d0c02947b91820ae96e1a448ead72))
* render voice attachments on normal posts ([7d83084](https://github.com/icoretech/mattermost-voice-messages/commit/7d83084abcf1a08df933f889998346d09377d46d))

## [0.1.1](https://github.com/icoretech/mattermost-voice-messages/compare/v0.1.0...v0.1.1) (2026-06-19)


### Bug Fixes

* handle voice upload close errors ([361cd0d](https://github.com/icoretech/mattermost-voice-messages/commit/361cd0d6fa9fa6dc50e1eca64959f4e66f96a08b))
* keep microphone permission state icon-only ([e587ba3](https://github.com/icoretech/mattermost-voice-messages/commit/e587ba38ee6169f7e303f63e8a63aa585ff252bf))

## [0.1.0](https://github.com/icoretech/mattermost-voice-messages/compare/v0.1.0...v0.1.0) (2026-06-18)


### Features

* initial release ([c21a61d](https://github.com/icoretech/mattermost-voice-messages/commit/c21a61da0a3e37ab315c5e32928b2a97ea4c4767))
