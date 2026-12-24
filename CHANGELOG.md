# Changelog

## [3.1.0](https://github.com/dokod-fr/quadboard/compare/v3.0.0...v3.1.0) (2026-12-24)


### Features

* check that the applications answer ([dc8e3aa](https://github.com/dokod-fr/quadboard/commit/dc8e3aaaf49abe90b8affbc081f6aa567ac0ae52))
* **quadlet:** tell applications, services and tasks apart ([cd24fc1](https://github.com/dokod-fr/quadboard/commit/cd24fc1f43bb8fd34ed5655b30e873fbe80b8997))
* **ui:** new launcher home with favorites and a detail panel ([34f976e](https://github.com/dokod-fr/quadboard/commit/34f976ed91f4440767a155714ebdb1c83ddfda7a))


### Bug Fixes

* **quadlet:** hide oneshot containers and add the quadboard.hide label ([cf61917](https://github.com/dokod-fr/quadboard/commit/cf61917223cbf01e24b7d1c198d59750f7e2e2b1))

## [3.0.0](https://github.com/dokod-fr/quadboard/compare/v2.2.1...v3.0.0) (2026-12-23)


### ⚠ BREAKING CHANGES

* **config:** QuadBoard no longer starts when the configuration file is unreadable or invalid, when an environment variable has a malformed value, or when an oidc block lacks issuer, client_id or base_url. Such an oidc block used to silently disable authentication.
* **auth:** identity headers are ignored unless the reverse proxy address is listed in auth.trusted_proxies, which is empty by default. Deployments behind Authelia forward auth must set this option.
* **auth:** identity headers are ignored unless the reverse proxy address is listed in auth.trusted_proxies, which is empty by default. Deployments behind Authelia forward auth must set this option.
* **auth:** identity headers are ignored unless the reverse proxy address is listed in auth.trusted_proxies, which is empty by default. Deployments behind Authelia forward auth must set this option.
* **auth:** identity headers are ignored unless the reverse proxy address is listed in auth.trusted_proxies, which is empty by default. Deployments behind Authelia forward auth must set this option.
* **auth:** identity headers are ignored unless the reverse proxy address is listed in auth.trusted_proxies, which is empty by default. Deployments behind Authelia forward auth must set this option.
* **auth:** when OIDC is enabled, auth.secret_key (QUADBOARD_AUTH_SECRET_KEY) must be at least 32 characters long, otherwise QuadBoard refuses to start.

### Features

* **api:** trigger a catalog scan with POST /api/v1/catalog/refresh ([6d974a7](https://github.com/dokod-fr/quadboard/commit/6d974a7753fa013099c4534ee8149f3ba65aaf0b))
* **auth:** only trust identity headers from configured proxies ([54b6177](https://github.com/dokod-fr/quadboard/commit/54b6177e0941eac6937178f98974940c9f56db66))
* **auth:** only trust identity headers from configured proxies ([698fcd2](https://github.com/dokod-fr/quadboard/commit/698fcd2b79f974075da26cb1aa2c2488d039b77f))
* **auth:** only trust identity headers from configured proxies ([4cdf2d1](https://github.com/dokod-fr/quadboard/commit/4cdf2d1a5f5237701e4600eaece5bea8581be3b8))
* **auth:** only trust identity headers from configured proxies ([274fbd4](https://github.com/dokod-fr/quadboard/commit/274fbd4541f0cc05cd4b714b94f60452c3909bd8))
* **auth:** only trust identity headers from configured proxies ([fea162e](https://github.com/dokod-fr/quadboard/commit/fea162e4f9f9b6855f25efc84961c4294aacc329))
* **catalog:** make refresh safe to call repeatedly ([03be338](https://github.com/dokod-fr/quadboard/commit/03be338967e606f696c14217885e4e961736df44))
* **catalog:** rescan Quadlets periodically and stop gracefully ([16028fe](https://github.com/dokod-fr/quadboard/commit/16028fe96f790231fda8bc7acd68cc3530e1568d))
* **ui:** refresh the catalog from the dashboard ([672b55f](https://github.com/dokod-fr/quadboard/commit/672b55f23a2c4878a723073be1e10bde729e5e26))


### Bug Fixes

* **api:** hide details of unauthorized resources in the catalog ([3fd1f3e](https://github.com/dokod-fr/quadboard/commit/3fd1f3ed2401cfe209fc278aa6ef252155612b78))
* **auth:** expire OIDC sessions server side ([e652262](https://github.com/dokod-fr/quadboard/commit/e652262978d415237b7d5c84178c33bb7255140c))
* **auth:** handle provider errors before exchanging the code ([f46fce8](https://github.com/dokod-fr/quadboard/commit/f46fce8ce65ff36b3b5c2b1ca597bf4292982cf4))
* **auth:** refuse to start with an empty or short session secret key ([4e548e9](https://github.com/dokod-fr/quadboard/commit/4e548e9d707c67ee6a13c2e6352078aebcac2231))
* **build:** inject the release version into the Docker image ([b5f0bcc](https://github.com/dokod-fr/quadboard/commit/b5f0bcc04756413cd15739bec98d4296dd1fa6bd))
* **build:** make the Taskfile work from a fresh clone and with Podman ([477867e](https://github.com/dokod-fr/quadboard/commit/477867eb85d35fb62c557331a912015fb95df215))
* clear the golangci-lint findings ([9473f80](https://github.com/dokod-fr/quadboard/commit/9473f80cde8f6eac3c21874ff69cb9490959fc74))
* **config:** also scan ~/.config/containers/systemd/ by default ([4ac4322](https://github.com/dokod-fr/quadboard/commit/4ac4322aaef247cf464fb37d3cfd9c2dc9d57cbe))
* **config:** refuse to start on an invalid configuration ([07e42e8](https://github.com/dokod-fr/quadboard/commit/07e42e8197c5ae8c41c6c5a221319f56d104bb88))
* **deps:** update vulnerable frontend dependencies ([fddd42b](https://github.com/dokod-fr/quadboard/commit/fddd42b9a49df910d6b70f131ed0ebb4ba7a5a82))
* **provider:** identify Quadlet resources by file name ([b5aa57f](https://github.com/dokod-fr/quadboard/commit/b5aa57f81e73e69f175c403244271be2db5c8a03))
* **provider:** resolve logos in parallel, outside of the scan ([a943177](https://github.com/dokod-fr/quadboard/commit/a9431773033c65df4c62180f96603c01df903a57))
* **provider:** skip unreadable Quadlet files and failing providers ([81b7ec9](https://github.com/dokod-fr/quadboard/commit/81b7ec99fd0e87941a767b1e366c7d2b764585e1))
* **router:** serve the dashboard again when OIDC is disabled ([da0035b](https://github.com/dokod-fr/quadboard/commit/da0035b5a8007a8d9aceabbe5b0cea10fb804e32))
* **ui:** distinguish loading, empty catalog and errors ([ee3500b](https://github.com/dokod-fr/quadboard/commit/ee3500bd43305db6240f1435bac38d39b5681ef8))
* **ui:** filter by group even when it has a display label ([d737f2d](https://github.com/dokod-fr/quadboard/commit/d737f2deb99a1187364b167859b92f7ac66b2354))
* **ui:** give built assets hashed names so updates are not cached ([8a1fb76](https://github.com/dokod-fr/quadboard/commit/8a1fb769230f7722244ad3113a9472eabf4b1416))
* **ui:** send the browser to /login when the session expires ([f917186](https://github.com/dokod-fr/quadboard/commit/f91718632c159dfa0cc568b355d5c871b7ebf365))
* **ui:** support every Lucide icon in quadboard.icon ([0a82786](https://github.com/dokod-fr/quadboard/commit/0a82786cabc16839953b024193295d80d59094a5))

## [2.2.1](https://github.com/dokod-fr/quadboard/compare/v2.2.0...v2.2.1) (2026-07-31)


### Bug Fixes

* **config:** Don't block if config file is not OK. Use default instead ([a84ca0c](https://github.com/dokod-fr/quadboard/commit/a84ca0ca7c1ed211b6c71867fe3355476728ef5e))
* **provider:** Template in link was forgotten ([4a90044](https://github.com/dokod-fr/quadboard/commit/4a9004440f2691e7a056a785be10c8ceae852d5f))

## [2.2.0](https://github.com/dokod-fr/quadboard/compare/v2.1.0...v2.2.0) (2026-07-31)


### Features

* **quadlet:** Automatic log discovery based on cdn simpleicons ([2461675](https://github.com/dokod-fr/quadboard/commit/246167599aafa5b45a4c783cb58d020478e0f9ec))
* **route:** Add groups from session on /me ([c1c51d1](https://github.com/dokod-fr/quadboard/commit/c1c51d1222b99013e2790acc54034226143d9aa5))
* **ui:** Badge group and group/ungroup filter ([12611db](https://github.com/dokod-fr/quadboard/commit/12611dbc6f562d9297e43b4dda12a1b5e59fbffd))
* **ui:** Choose grouping default - no grouping by default ([04257f0](https://github.com/dokod-fr/quadboard/commit/04257f0b42667140a121d2188d8ddfe9f8c4555a))
* **ui:** Group OIDC management, config for group name ([7a5e31b](https://github.com/dokod-fr/quadboard/commit/7a5e31b21d24b2d46ff9247a5117f8f24312faa5))
* **ui:** Upgrade to framework svelte to improve maintenance ([8055284](https://github.com/dokod-fr/quadboard/commit/80552847fed9b51f24b40fbc2684c8af0a4cc8ca))


### Bug Fixes

* **router:** Fallback for API routes if no OIDC ([e263cf9](https://github.com/dokod-fr/quadboard/commit/e263cf9e143d56b75ccc71356512f1adf2c00c90))

## [2.1.0](https://github.com/dokod-fr/quadboard/compare/v2.0.1...v2.1.0) (2026-07-29)


### Features

* **auth:** Add Authelia header to bypass authentification ([bad8946](https://github.com/dokod-fr/quadboard/commit/bad8946291bdd09f2aa46cd0ba0549f1d702f876))
* Create Catalog resource to accelerate page loading and prepare SSE refresh ([fc768ac](https://github.com/dokod-fr/quadboard/commit/fc768ac4e6446e20eb84480fa3fb0217363234e9))
* **quadlet:** Don't show itself by default & don't show template ([07b564b](https://github.com/dokod-fr/quadboard/commit/07b564babfbae92b8826d94d502ae78b940c4095))
* **ui:** Add search bar, logo and favicon ([05272cd](https://github.com/dokod-fr/quadboard/commit/05272cd0d7903916981457ba812cf961b2ef125d))


### Bug Fixes

* **doc:** Update README.md ([cfee5e1](https://github.com/dokod-fr/quadboard/commit/cfee5e13bd81db6a9ba5642fff56f43a016a38a6))

## [2.0.1](https://github.com/dokod-fr/quadboard/compare/v2.0.0...v2.0.1) (2026-07-14)


### Bug Fixes

* ci process to create release, docker and metadata. Dockerfile using taskfile ([1aedb05](https://github.com/dokod-fr/quadboard/commit/1aedb05fb67c7a44373a23975b7574fa314e70a2))

## [2.0.0](https://github.com/dokod-fr/quadboard/compare/v1.0.0...v2.0.0) (2026-07-14)


### ⚠ BREAKING CHANGES

* Issue #14 Use base URL instead of Redirect URL

### Features

* **auth:** Add retries on connection with OIDC ([c89dffb](https://github.com/dokod-fr/quadboard/commit/c89dffb4e728dd1f65ad5bc914c0b749e879f9be))
* Issue [#14](https://github.com/dokod-fr/quadboard/issues/14) Use base URL instead of Redirect URL ([bfdb76f](https://github.com/dokod-fr/quadboard/commit/bfdb76f41e49266d84c97e9af412e48c221d3f33))


### Bug Fixes

* [#1](https://github.com/dokod-fr/quadboard/issues/1) default look-for directory for quadlet ([4e60bd7](https://github.com/dokod-fr/quadboard/commit/4e60bd778afa95d9feef7911922afff8ab11d482))
* issue [#13](https://github.com/dokod-fr/quadboard/issues/13) default quadlet dirs to look-for ([6eead5a](https://github.com/dokod-fr/quadboard/commit/6eead5abba517ea7c14233a16c53d0c90783b72d))

## 1.0.0 (2026-07-13)


### Features

* Add label management ([8fbef56](https://github.com/dokod-fr/quadboard/commit/8fbef568df543e311b007f3ccc59879384f29fd9))
* bootstrap application ([e636575](https://github.com/dokod-fr/quadboard/commit/e636575343494fe56a3e859dbd1ca3aa2bf2c2d6))
* **cli:** initial Cobra setup with logging and build metadata ([538f34c](https://github.com/dokod-fr/quadboard/commit/538f34cfdf4a7f63f1327d19dfb79f042b38d675))
* **config:** init config though yaml or environment vars ([5a105c9](https://github.com/dokod-fr/quadboard/commit/5a105c972c6733aeff066675bf2d941d989053dc))
* **config:** introduce configuration system with defaults and validation ([548ccea](https://github.com/dokod-fr/quadboard/commit/548ccea446e718a47d83d932c1b6bc9754dac122))
* **config:** Optional secure config for auth args ([0640d98](https://github.com/dokod-fr/quadboard/commit/0640d9894c0bc68dba555c714e93bbcee7736343))
* **config:** Update config and logging ([e737bc8](https://github.com/dokod-fr/quadboard/commit/e737bc88a18eddf1703daa95810c9e81769d2131))
* **domain:** introduce resource model and dashboard resource card ([50de201](https://github.com/dokod-fr/quadboard/commit/50de201ebd18917c8e499add9068173d228e8e26))
* **http:** Add auth oidc ([70a4066](https://github.com/dokod-fr/quadboard/commit/70a40667ec1b1fd2b3300a1bdf70cd5dc837c3ff))
* **http:** introduce chi server with health and version endpoints ([bf03680](https://github.com/dokod-fr/quadboard/commit/bf03680ee2c1b81dd88c3c3021d153f15852825f))
* **http:** Manage assets ([1f07a02](https://github.com/dokod-fr/quadboard/commit/1f07a0207605105accd1e74f671e975df4e226af))
* Initialize v0 ([59513c5](https://github.com/dokod-fr/quadboard/commit/59513c5933dc26619e7b874705869b789c99c489))
* Initialize v0 ([074d0c5](https://github.com/dokod-fr/quadboard/commit/074d0c561e2df4929ccbc751c399c20e39781f5a))
* **logic:** Add first version of quadlet  providers ([9ae4684](https://github.com/dokod-fr/quadboard/commit/9ae46841e1a223a6f63c7198465efbebde585def))
* **ui:** add templ-based dashboard with layout and home page ([2fe4c9c](https://github.com/dokod-fr/quadboard/commit/2fe4c9c50c80681f7764410ed7bfb66453ebe643))
* **ui:** First step ui design ([653fbf1](https://github.com/dokod-fr/quadboard/commit/653fbf1d2fd79c0ea0549eca405cdc7e8ec0923d))
* **ui:** idea from AI for design ([9aa05d7](https://github.com/dokod-fr/quadboard/commit/9aa05d7acc697efca8e23284b4963d4dfd181511))
* **ui:** update [#1](https://github.com/dokod-fr/quadboard/issues/1) to be closer to the branding ([3bb2384](https://github.com/dokod-fr/quadboard/commit/3bb23846bc98967c0c5b9c9bbfe2292922aed5c4))


### Bug Fixes

* **authen:** Fix PKCE exchange and add mock with Keycloak ([93d4e39](https://github.com/dokod-fr/quadboard/commit/93d4e39396c877bf9f4b62c6b6d92dead2075ff9))
