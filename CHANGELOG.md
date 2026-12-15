# Changelog

## [1.16.0](https://github.com/soerenschneider/acmevault/compare/v1.15.2...v1.16.0) (2026-12-15)


### Features

* allow specifying key type per cert and globally ([8828031](https://github.com/soerenschneider/acmevault/commit/8828031e5f024d4fe8fbed4664082f84c70d3f8c))

## [1.15.2](https://github.com/soerenschneider/acmevault/compare/v1.15.1...v1.15.2) (2026-12-07)


### Bug Fixes

* cancel running checks on shutdown and log out of vault afterwards ([568d116](https://github.com/soerenschneider/acmevault/commit/568d116f23ffaefec5203e81ecc9d50fc9e39bda))
* check vault write permissions before requesting certs ([7476221](https://github.com/soerenschneider/acmevault/commit/74762212da89f20b23b2b9fe91a5c8e8477d5cf4))
* **deps:** bump distroless debian to 13 ([e74d9c8](https://github.com/soerenschneider/acmevault/commit/e74d9c8456ae706a1b63d446a6ec764c85cef0ff))
* **deps:** bump go to 1.27.4 ([4acc4ab](https://github.com/soerenschneider/acmevault/commit/4acc4abf124b72b0639fe04d9fc96c05a1372503))
* only obtain new certs if none or invalid ones are stored ([756ef52](https://github.com/soerenschneider/acmevault/commit/756ef525539142b5bbc727829e9ff6590ac247b6))
* prevent crash on startup when using token or implicit vault auth ([3e8a8fd](https://github.com/soerenschneider/acmevault/commit/3e8a8fd3dc4ab0a8a59de3ba709ac0484e82a552))
* retry vault login until it succeeds and stop renewal on shutdown ([d410625](https://github.com/soerenschneider/acmevault/commit/d410625f2ffd3ac30b66feb77fb28932d7bf5e42))
* wrap errors with %w and enable errorlint ([7790164](https://github.com/soerenschneider/acmevault/commit/7790164e6b7331ac88390ce7bdc920f6538172c0))

## [1.15.1](https://github.com/soerenschneider/acmevault/compare/v1.15.0...v1.15.1) (2026-10-28)


### Bug Fixes

* correct vault renewal metric descriptions and remove unused token_percent metric ([328135c](https://github.com/soerenschneider/acmevault/commit/328135cb8f6bba508bbc2c772f2652204376d794))
* **deps:** update dependencies ([d44b50e](https://github.com/soerenschneider/acmevault/commit/d44b50e33f519e4d383ce5778ed4472ecafc5f4d))
* derive default vault path prefix from acme url ([e29a54b](https://github.com/soerenschneider/acmevault/commit/e29a54ba61f4258eea00f0aa30fa43d9870ff3a0))
* fix goroutine leak ([#517](https://github.com/soerenschneider/acmevault/issues/517)) ([410131f](https://github.com/soerenschneider/acmevault/commit/410131fc58f06bf9d96fe501cf23dc8c63dd7295))
* fix missing .Msg() ([55fb990](https://github.com/soerenschneider/acmevault/commit/55fb9901e34a58d839cd7dff8053d1ecd54e1654))
* include issuer chain in renewed certificates ([99354ec](https://github.com/soerenschneider/acmevault/commit/99354ecab3d9eec0d1ce95afe5fe69f3938a5e00))
* prevent nil pointer dereference on empty certificate ([39825fa](https://github.com/soerenschneider/acmevault/commit/39825fa36d507e051684e619c1fad80a383a0b76))
* set cert expiry metrics in the correct branch ([ddebf4b](https://github.com/soerenschneider/acmevault/commit/ddebf4b9b53dd04cc3d3bd9b729412ba3b957f51))
* use default kubernetes auth mount path if none is configured ([3a5ffc3](https://github.com/soerenschneider/acmevault/commit/3a5ffc39f4f72ab5b4155ca2a33cdcc9c81a89c9))
* use domain name in renewal error message ([6e62ae1](https://github.com/soerenschneider/acmevault/commit/6e62ae1532f6c50cfa41206f655083c7e5b69fa5))
* wrap errors with %w ([678d063](https://github.com/soerenschneider/acmevault/commit/678d063e8ad423335150e842f1c7938d42b0000b))

## [1.15.0](https://github.com/soerenschneider/acmevault/compare/v1.14.0...v1.15.0) (2024-10-23)


### Features

* option to set loglevel ([0f6c5c9](https://github.com/soerenschneider/acmevault/commit/0f6c5c94d9a9b941f80273125ccf9e4c19380c8c))


### Bug Fixes

* **deps:** bump github.com/aws/aws-sdk-go-v2 from 1.25.2 to 1.26.1 ([#428](https://github.com/soerenschneider/acmevault/issues/428)) ([f96b514](https://github.com/soerenschneider/acmevault/commit/f96b514cffb69f18fd737d7c3995f0682ee692bb))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config ([#431](https://github.com/soerenschneider/acmevault/issues/431)) ([79b2492](https://github.com/soerenschneider/acmevault/commit/79b249266648efebd8509986d698ecedbaa5c1df))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config ([#487](https://github.com/soerenschneider/acmevault/issues/487)) ([05d171e](https://github.com/soerenschneider/acmevault/commit/05d171e96d4294bf6bad90eb2e71abf29948b621))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/route53 ([#429](https://github.com/soerenschneider/acmevault/issues/429)) ([509d6dd](https://github.com/soerenschneider/acmevault/commit/509d6ddd776c150376446b933ebff61d01efd3f4))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/route53 ([#485](https://github.com/soerenschneider/acmevault/issues/485)) ([41e0ac0](https://github.com/soerenschneider/acmevault/commit/41e0ac066dd8455eb5612a745c8deac0ab7c563d))
* **deps:** bump github.com/go-acme/lego/v4 from 4.14.2 to 4.16.1 ([#415](https://github.com/soerenschneider/acmevault/issues/415)) ([fe27216](https://github.com/soerenschneider/acmevault/commit/fe27216930b1122a450a366019404c342768768a))
* **deps:** bump github.com/go-playground/validator/v10 ([#426](https://github.com/soerenschneider/acmevault/issues/426)) ([a18aa9c](https://github.com/soerenschneider/acmevault/commit/a18aa9ccc059b699b7e7fa68cf823765dc85d96f))
* **deps:** bump github.com/hashicorp/vault/api from 1.10.0 to 1.13.0 ([#423](https://github.com/soerenschneider/acmevault/issues/423)) ([e82f8bd](https://github.com/soerenschneider/acmevault/commit/e82f8bdd9dc613912611d659cb79b60be30b1511))
* **deps:** bump github.com/hashicorp/vault/api/auth/approle ([#411](https://github.com/soerenschneider/acmevault/issues/411)) ([7b00800](https://github.com/soerenschneider/acmevault/commit/7b0080018f5a3547c7640d90c6afb2ac27eab95a))
* **deps:** bump github.com/hashicorp/vault/api/auth/kubernetes ([#430](https://github.com/soerenschneider/acmevault/issues/430)) ([f721e69](https://github.com/soerenschneider/acmevault/commit/f721e69a718cc82758ddb25c84d15853febbe9e3))
* **deps:** bump github.com/prometheus/client_golang ([#410](https://github.com/soerenschneider/acmevault/issues/410)) ([5aa9420](https://github.com/soerenschneider/acmevault/commit/5aa942087f150ec58df09c5e8de1b6b5231d965e))
* **deps:** bump github.com/rs/zerolog from 1.31.0 to 1.33.0 ([#446](https://github.com/soerenschneider/acmevault/issues/446)) ([b2a510c](https://github.com/soerenschneider/acmevault/commit/b2a510c638f12f9ec18f4db133c2072b2c15d47b))
* **deps:** bump github.com/stretchr/testify from 1.8.4 to 1.9.0 ([#435](https://github.com/soerenschneider/acmevault/issues/435)) ([c8d267b](https://github.com/soerenschneider/acmevault/commit/c8d267b0598bc20e3faec4d2357a646a8d18faa4))
* **deps:** bump golang from 1.22.0 to 1.22.2 ([#422](https://github.com/soerenschneider/acmevault/issues/422)) ([cf4bb9e](https://github.com/soerenschneider/acmevault/commit/cf4bb9e52b0a00fdb7b88bb3dfd38796318cf81a))
* **deps:** bump golang from 1.22.2 to 1.23.1 ([#483](https://github.com/soerenschneider/acmevault/issues/483)) ([b075635](https://github.com/soerenschneider/acmevault/commit/b0756354bd6c881ae4af6b8f0336dd787f360992))
* **deps:** bump golang.org/x/net from 0.21.0 to 0.24.0 ([#432](https://github.com/soerenschneider/acmevault/issues/432)) ([9ac7941](https://github.com/soerenschneider/acmevault/commit/9ac7941e16ca6b67d00d8154202889d64f8794f3))
* **deps:** bump golang.org/x/net from 0.24.0 to 0.29.0 ([#486](https://github.com/soerenschneider/acmevault/issues/486)) ([3fd7205](https://github.com/soerenschneider/acmevault/commit/3fd72053613ca1768aead718301ed1c4766f7b07))
* wait for vault to be ready ([965a4cb](https://github.com/soerenschneider/acmevault/commit/965a4cbecd44f07f0d0ca5849ae97daa312beca5))

## [1.14.0](https://github.com/soerenschneider/acmevault/compare/v1.13.2...v1.14.0) (2024-03-01)


### Features

* add feature to read config from env variables ([e3680dd](https://github.com/soerenschneider/acmevault/commit/e3680dd7dc8a2f851e40c57480a17734057849c3))

## [1.13.2](https://github.com/soerenschneider/acmevault/compare/v1.13.1...v1.13.2) (2024-02-26)


### Bug Fixes

* **deps:** bump github.com/aws/aws-sdk-go-v2/config ([#405](https://github.com/soerenschneider/acmevault/issues/405)) ([62a688a](https://github.com/soerenschneider/acmevault/commit/62a688a2efdebba7ebdde158201f9e7c519b3f36))
* **deps:** bump github.com/go-playground/validator/v10 ([#399](https://github.com/soerenschneider/acmevault/issues/399)) ([8610ceb](https://github.com/soerenschneider/acmevault/commit/8610cebd46941ac454fddf46679558a8fd34c380))
* **deps:** bump github.com/prometheus/client_golang ([#385](https://github.com/soerenschneider/acmevault/issues/385)) ([05b4a0a](https://github.com/soerenschneider/acmevault/commit/05b4a0a414a497eb57e0f6c350466e674b982aca))
* **deps:** bump golang from 1.21.5 to 1.22.0 ([#398](https://github.com/soerenschneider/acmevault/issues/398)) ([b2d2618](https://github.com/soerenschneider/acmevault/commit/b2d2618dff7f8e8de412e13c838f03d6b2467592))

## [1.13.1](https://github.com/soerenschneider/acmevault/compare/v1.13.0...v1.13.1) (2023-12-26)


### Bug Fixes

* actually wrap translated error ([06811c1](https://github.com/soerenschneider/acmevault/commit/06811c1a091a61bd1fe039fd2594928b7a791d92))
* **deps:** bump github.com/aws/aws-sdk-go-v2 from 1.23.0 to 1.24.0 ([#378](https://github.com/soerenschneider/acmevault/issues/378)) ([ee65fab](https://github.com/soerenschneider/acmevault/commit/ee65fab02f257654debdfde72ba78d6f42d95f9c))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/route53 ([#382](https://github.com/soerenschneider/acmevault/issues/382)) ([691cf44](https://github.com/soerenschneider/acmevault/commit/691cf4438258f537192ccf33f2540fadca5d53a4))
* **deps:** bump golang from 1.21.4 to 1.21.5 ([#372](https://github.com/soerenschneider/acmevault/issues/372)) ([e834683](https://github.com/soerenschneider/acmevault/commit/e83468355d419d5e2cc4b38db1e32facd8ed65f0))
* **deps:** bump golang.org/x/net from 0.18.0 to 0.19.0 ([#367](https://github.com/soerenschneider/acmevault/issues/367)) ([1012169](https://github.com/soerenschneider/acmevault/commit/10121694d1bb6102478999999462e14a5ef255e7))

## [1.13.0](https://github.com/soerenschneider/acmevault/compare/v1.12.1...v1.13.0) (2023-11-20)


### Features

* write version field to vault ([ba7f4ad](https://github.com/soerenschneider/acmevault/commit/ba7f4adba1b4a5c6895140ffc70ea542eafa84c8))

## [1.12.1](https://github.com/soerenschneider/acmevault/compare/v1.12.0...v1.12.1) (2023-11-17)


### Bug Fixes

* **deps:** bump github.com/aws/aws-sdk-go-v2 from 1.21.2 to 1.22.2 ([#356](https://github.com/soerenschneider/acmevault/issues/356)) ([2f37ba7](https://github.com/soerenschneider/acmevault/commit/2f37ba7eac267a04d27366cf2db4c925449353c4))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config ([#359](https://github.com/soerenschneider/acmevault/issues/359)) ([60aa08c](https://github.com/soerenschneider/acmevault/commit/60aa08c3b7036f995f838277b7d797aa41d8c6b9))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/route53 ([#354](https://github.com/soerenschneider/acmevault/issues/354)) ([85d1eb3](https://github.com/soerenschneider/acmevault/commit/85d1eb3c8e50b356a2a9d60cb3ed5f0a1217f124))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/route53 ([#360](https://github.com/soerenschneider/acmevault/issues/360)) ([303662c](https://github.com/soerenschneider/acmevault/commit/303662cf60f8350f465b31cc30af4b3450e1d5ff))
* **deps:** bump github.com/go-playground/validator/v10 ([#351](https://github.com/soerenschneider/acmevault/issues/351)) ([bc45157](https://github.com/soerenschneider/acmevault/commit/bc45157de43756ab6bd8cef2d007837e4cdbcff5))
* **deps:** bump golang from 1.21.3 to 1.21.4 ([#352](https://github.com/soerenschneider/acmevault/issues/352)) ([d982a36](https://github.com/soerenschneider/acmevault/commit/d982a36d9183e241a4b91e2805c8b53b50a0765c))
* **deps:** bump golang.org/x/net from 0.17.0 to 0.18.0 ([#355](https://github.com/soerenschneider/acmevault/issues/355)) ([2af7be6](https://github.com/soerenschneider/acmevault/commit/2af7be6f494a2eb8c8180ac8209f5e49a2de37da))
* fix format of received certs ([aa0fe38](https://github.com/soerenschneider/acmevault/commit/aa0fe38bc78a637a8517f865d99b15c632fae0dd))
* fix map key ([5ea2352](https://github.com/soerenschneider/acmevault/commit/5ea2352d89897b74c00e8aa322e3b54e9142f0ba))

## [1.12.0](https://github.com/soerenschneider/acmevault/compare/v1.11.0...v1.12.0) (2023-10-17)


### Features

* automatically renew vault token before expiry ([e317ba1](https://github.com/soerenschneider/acmevault/commit/e317ba1148403464d2a651421c371fca73953ad1))
* yaml config file support ([#340](https://github.com/soerenschneider/acmevault/issues/340)) ([ab7577b](https://github.com/soerenschneider/acmevault/commit/ab7577bc3eb646fbc23595094b33240d5837c006))


### Bug Fixes

* Bump github.com/go-acme/lego/v4 from 4.14.0 to 4.14.2 ([1393e09](https://github.com/soerenschneider/acmevault/commit/1393e091926fe7bb6b2d0d4a14c1ad57517eec04))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config ([79e1fd3](https://github.com/soerenschneider/acmevault/commit/79e1fd32c31463434ea509c786374435a8174078))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config ([#339](https://github.com/soerenschneider/acmevault/issues/339)) ([3a561ab](https://github.com/soerenschneider/acmevault/commit/3a561abe455c6559ae22ceae1c9537643ad3ddcc))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config ([#344](https://github.com/soerenschneider/acmevault/issues/344)) ([dab082f](https://github.com/soerenschneider/acmevault/commit/dab082feeb7586e3c384fb1c1b68e18d8abdf712))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/route53 ([586af28](https://github.com/soerenschneider/acmevault/commit/586af282cc7689ff2f4f4c835d9204b202b97b1b))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/route53 ([#343](https://github.com/soerenschneider/acmevault/issues/343)) ([2151f48](https://github.com/soerenschneider/acmevault/commit/2151f489bbefe9895e0e72d5d309aee0707e1d0d))
* **deps:** bump github.com/go-playground/validator/v10 ([#338](https://github.com/soerenschneider/acmevault/issues/338)) ([699d9bb](https://github.com/soerenschneider/acmevault/commit/699d9bb3269c8700e920aecbb31262b35909a787))
* **deps:** bump github.com/prometheus/client_golang ([4d2c991](https://github.com/soerenschneider/acmevault/commit/4d2c991cf650ee9a895f1d8b2fd8c7cf19d14dbe))
* **deps:** bump github.com/rs/zerolog from 1.30.0 to 1.31.0 ([eb81c37](https://github.com/soerenschneider/acmevault/commit/eb81c37b28ee2ad79f747a73e13cf059cafc0e86))
* **deps:** bump golang from 1.21.1 to 1.21.2 ([#334](https://github.com/soerenschneider/acmevault/issues/334)) ([1022bef](https://github.com/soerenschneider/acmevault/commit/1022bef84c254e5e4f6e8b9e8d24b2a44be61b02))
* **deps:** bump golang to 1.21.3 ([68c02fc](https://github.com/soerenschneider/acmevault/commit/68c02fcd202bdc95059e2205c1a0c769b268fd90))
* **deps:** bump golang.org/x/net from 0.15.0 to 0.17.0 ([#341](https://github.com/soerenschneider/acmevault/issues/341)) ([d8ec969](https://github.com/soerenschneider/acmevault/commit/d8ec969b1c1f6df60129e70dffa6142e8c768baa))

## [1.11.0](https://github.com/soerenschneider/acmevault/compare/v1.10.0...v1.11.0) (2023-09-11)


### Features

* add kubernetes vault auth ([0abdc46](https://github.com/soerenschneider/acmevault/commit/0abdc46f717db8c621e3e8675c07ac250c263b6e))


### Bug Fixes

* add 'implicit' as oneof option ([d3852bf](https://github.com/soerenschneider/acmevault/commit/d3852bf531a70b347add47874977a673c1bf0fcd))
* fix implicit vault auth ([917bfdf](https://github.com/soerenschneider/acmevault/commit/917bfdfaa34eda5a680013d9f2f84aa0528f9b26))
* fix log statement ([43a2b4a](https://github.com/soerenschneider/acmevault/commit/43a2b4a6d30045683f8bf7a0671da3a82cc4b5ac))
* fix logline for good ([75c3744](https://github.com/soerenschneider/acmevault/commit/75c3744c9f021fd28814972e4314088e6cf79b00))

## [1.10.0](https://github.com/soerenschneider/acmevault/compare/v1.9.0...v1.10.0) (2023-07-13)


### Features

* add support for more dynamic renewal ([995437f](https://github.com/soerenschneider/acmevault/commit/995437f690a438740263709e172939e53ac88303))
* validate using validator package ([a3cada0](https://github.com/soerenschneider/acmevault/commit/a3cada06fcbbc660403ec6fd3a3a84e31ae71a83))


### Bug Fixes

* check for error ([a075efc](https://github.com/soerenschneider/acmevault/commit/a075efc746096c07ef879797dc43642e1e494082))
* fix logic ([ba0ffc9](https://github.com/soerenschneider/acmevault/commit/ba0ffc999c680e561b1205cb20e0e47db2f2b883))

## [1.9.0](https://github.com/soerenschneider/acmevault/compare/v1.8.0...v1.9.0) (2022-08-17)


### Features

* Implement custom dns servers ([1759626](https://github.com/soerenschneider/acmevault/commit/17596261e2ddd28c5723c923abf54b1202d8dab5))

## [1.8.0](https://github.com/soerenschneider/acmevault/compare/v1.7.3...v1.8.0) (2022-06-17)


### Features

* Support SANs ([#157](https://github.com/soerenschneider/acmevault/issues/157)) ([c2953ee](https://github.com/soerenschneider/acmevault/commit/c2953eeaee0e94aa3c3334cf88caf6774756c475))

## [1.7.3](https://github.com/soerenschneider/acmevault/compare/v1.7.2...v1.7.3) (2022-06-06)


### Bug Fixes

* Fix metric dimension ([ad633ad](https://github.com/soerenschneider/acmevault/commit/ad633ad40cee2cdb815de5c87536cbfe14bc0d68))

### [1.7.2](https://www.github.com/soerenschneider/acmevault/compare/v1.7.1...v1.7.2) (2022-06-04)


### Miscellaneous Chores

* release 1.7.2 ([ee42f8f](https://www.github.com/soerenschneider/acmevault/commit/ee42f8f21091251f6bcce38a90399f23892688d3))

### [1.7.1](https://www.github.com/soerenschneider/acmevault/compare/v1.7.0...v1.7.1) (2022-02-07)


### Miscellaneous Chores

* release 1.7.1 ([615d63a](https://www.github.com/soerenschneider/acmevault/commit/615d63a159f7160ffdc88d70b81e0c23020a4a38))

## [1.7.0](https://www.github.com/soerenschneider/acmevault/compare/v1.6.2...v1.7.0) (2022-01-29)


### Features

* domain format ([#108](https://www.github.com/soerenschneider/acmevault/issues/108)) ([25f0779](https://www.github.com/soerenschneider/acmevault/commit/25f0779bf921900280ad353f08f59182ba39d9ca))

### [1.6.2](https://www.github.com/soerenschneider/acmevault/compare/v1.6.1...v1.6.2) (2021-12-31)


### Bug Fixes

* Also write metrics in case of no error ([c6b28fb](https://www.github.com/soerenschneider/acmevault/commit/c6b28fb055f980abc35cc1a8728273e0e563b7f4))
* authenticate before reading acme account from storage ([d6d0324](https://www.github.com/soerenschneider/acmevault/commit/d6d0324cf837de3ba9f087ddf06de0c87309bc76))

### [1.6.1](https://www.github.com/soerenschneider/acmevault/compare/v1.6.0...v1.6.1) (2021-10-20)


### Bug Fixes

* Always write prom metrics before exit ([c254b0c](https://www.github.com/soerenschneider/acmevault/commit/c254b0c802692376dc206dd1ffcd073ae9554851))

## [1.6.0](https://www.github.com/soerenschneider/acmevault/compare/v1.5.0...v1.6.0) (2021-10-19)


### Features

* enable loading wrapped token from disk ([d07494c](https://www.github.com/soerenschneider/acmevault/commit/d07494c41295cfedaee4481aea00084cbbdbf792))

## [1.5.0](https://www.github.com/soerenschneider/acmevault/compare/v1.4.0...v1.5.0) (2021-10-18)


### Features

* Support for response wrapped secret_ids ([#79](https://www.github.com/soerenschneider/acmevault/issues/79)) ([8c1c29d](https://www.github.com/soerenschneider/acmevault/commit/8c1c29d2825d8726ee58153fd7340c08111bc5ae))


### Bug Fixes

* always write cert expiry metrics ([33535b7](https://www.github.com/soerenschneider/acmevault/commit/33535b799944a56df16a8313dcd3260b88857ae5))
* eliminate possible newline after the secret_id ([e7452b9](https://www.github.com/soerenschneider/acmevault/commit/e7452b9168f0b52e07cf401f4de5a795f3a74693))

## [1.4.0](https://www.github.com/soerenschneider/acmevault/compare/v1.3.1...v1.4.0) (2021-10-14)


### Features

* Allow writing data as PEM file ([5678f14](https://www.github.com/soerenschneider/acmevault/commit/5678f14cc0380d9621dd06dfec4f957c8a8b9af1))


### Bug Fixes

* check if files are configured before trying to write ([496b116](https://www.github.com/soerenschneider/acmevault/commit/496b116a75f480b27e09374200badb0f4c15ac61))
* do not include issuer cert in pem ([ef0b324](https://www.github.com/soerenschneider/acmevault/commit/ef0b3246edacf0d846777d877c5cf24e865bc86d))
* fix incorrect check using the wrong predicate ([1b9f667](https://www.github.com/soerenschneider/acmevault/commit/1b9f6672a10c5ef632a3a9ff0173423578915c35))
* fix json key name ([1c234e1](https://www.github.com/soerenschneider/acmevault/commit/1c234e1fd17139550bca47e39518459eabd3769a))

### [1.3.1](https://www.github.com/soerenschneider/acmevault/compare/v1.3.0...v1.3.1) (2021-10-13)


### Bug Fixes

* Actually validate config for server ([6d9b969](https://www.github.com/soerenschneider/acmevault/commit/6d9b96992e477fa103952daedb2b3104d962717b))
* Check if pathPrefix is empty ([28cc23f](https://www.github.com/soerenschneider/acmevault/commit/28cc23fd016081486d053c1af1f9a491a901e026))

## [1.3.0](https://www.github.com/soerenschneider/acmevault/compare/v1.2.1...v1.3.0) (2021-10-12)


### Features

* Better validation ([06fec46](https://www.github.com/soerenschneider/acmevault/commit/06fec462ccc9bd48db8c69e99970a4b0057659c3))
* Enable separation for reading private keys and pub cert data ([413e281](https://www.github.com/soerenschneider/acmevault/commit/413e281ff6c3208ea0574b9ee8b0a5c05817a5ab))
* print version information in log ([19c9788](https://www.github.com/soerenschneider/acmevault/commit/19c97887bf5d91f7d5daa849918e3059ae8953db))


### Bug Fixes

* fix log output when printing config ([89751cb](https://www.github.com/soerenschneider/acmevault/commit/89751cbf3e08abe4c040cf7b8a069f4b9a6f9b72))
* increase privacy of not recycling old private keys ([e2cbad8](https://www.github.com/soerenschneider/acmevault/commit/e2cbad89b4fb08c260d3cc3b16d1c0a4e33d633d))

### [1.2.1](https://www.github.com/soerenschneider/acmevault/compare/v1.2.0...v1.2.1) (2021-10-05)


### Bug Fixes

* Remove role_id prefix from domain ([74006b7](https://www.github.com/soerenschneider/acmevault/commit/74006b77c5df5f7176ef3cac7b1743252edfb69f))

## [1.2.0](https://www.github.com/soerenschneider/acmevault/compare/v1.1.0...v1.2.0) (2021-10-05)


### Features

* Add metric for errors retrieving aws credentials ([a17db0a](https://www.github.com/soerenschneider/acmevault/commit/a17db0a0dadc2ed2cb6597876f7b45fa65d1ff68))
* support for KV2 secret engine ([d3d9337](https://www.github.com/soerenschneider/acmevault/commit/d3d93379782a6eabb745504ef8ba60921805475c))


### Bug Fixes

* Fix logic of dynamic credential providers ([46e83f0](https://www.github.com/soerenschneider/acmevault/commit/46e83f0123c22fda6ad28d1a281a0be2439146e3))
* Fix using wrong function ([31cfef6](https://www.github.com/soerenschneider/acmevault/commit/31cfef678760ee51bf2e00f5a10aaa11090650a8))

## [1.1.0](https://www.github.com/soerenschneider/acmevault/compare/v1.0.2...v1.1.0) (2021-09-28)


### Features

* Print version info ([c716245](https://www.github.com/soerenschneider/acmevault/commit/c716245980ef7710023be79a85c697f07c59eb73))

### [1.0.2](https://www.github.com/soerenschneider/acmevault/compare/v1.0.1...v1.0.2) (2021-09-13)


### Bug Fixes

* fix insufficient error handling ([de707ab](https://www.github.com/soerenschneider/acmevault/commit/de707ab49f5435a08310c8eff85d249d400df5d5))
* fix insufficient error handling ([86bcde2](https://www.github.com/soerenschneider/acmevault/commit/86bcde2728fdf38004db070fd2344fd164c61117))

### [1.0.1](https://www.github.com/soerenschneider/acmevault/compare/v1.0.0...v1.0.1) (2021-09-13)


### Miscellaneous Chores

* release 1.0.1 ([6b28d83](https://www.github.com/soerenschneider/acmevault/commit/6b28d837945f77b1c039005fcd91f6aaeecdf4a4))

## 1.0.0 (2021-06-16)


### Features

* Init ([66ef063](https://www.github.com/soerenschneider/acmevault/commit/66ef0639375236678cffccf59a3eb47f553bcb7f))
