
## [v5.32.0] - 2026-12-08
### :white_check_mark: Tests
- [`26e00eb`](https://github.com/rmhubbert/rmhttp/commit/26e00ebe3075ac433430c47b41169f4c3525db4e) - fix leaky benchmarks *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.31.0] - 2026-12-06
### :zap: Performance Improvements
- [`df31075`](https://github.com/rmhubbert/rmhttp/commit/df310755939bfdc377892241693c824b90fe5b76) - reduce allocations in middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.30.0] - 2026-12-02
### :bug: Bug Fixes
- [`583701a`](https://github.com/rmhubbert/rmhttp/commit/583701afa6ff25b32567276d6d423f47bd917888) - reused requests can retain wildcard routing *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :zap: Performance Improvements
- [`a9021f9`](https://github.com/rmhubbert/rmhttp/commit/a9021f9d27d0e8face37af701407182cd95688f8) - early return if logger is disabled *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.28.0] - 2026-10-02
### :bug: Bug Fixes
- [`65b22c2`](https://github.com/rmhubbert/rmhttp/commit/65b22c2de7531a7a578b15760d3caa3cdab97483) - computing headers broken *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :zap: Performance Improvements
- [`15ec336`](https://github.com/rmhubbert/rmhttp/commit/15ec3367bd5edd57681fb9cbb7f5650ace3cb3b3) - more performance improvements *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`c39744b`](https://github.com/rmhubbert/rmhttp/commit/c39744be8f899935abf4a90f69347c38a3555e55) - match std lib expected behaviour *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`9d7a293`](https://github.com/rmhubbert/rmhttp/commit/9d7a293c43a65ef58049ab3de20e6e5362b838e4) - update tests to reflect new functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.27.0] - 2026-10-02
### :bug: Bug Fixes
- [`85466bf`](https://github.com/rmhubbert/rmhttp/commit/85466bf765e7e104c2a153302f121cbfba282082) - package shadowing *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :zap: Performance Improvements
- [`236cca4`](https://github.com/rmhubbert/rmhttp/commit/236cca43fe5139175c4a671612b5fd1923980c9e) - remove body alloc on every request *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`ecbf506`](https://github.com/rmhubbert/rmhttp/commit/ecbf506498c0432dd5e8b136085c9ff3f6144bcc) - discard if log level is not supported *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`af5c947`](https://github.com/rmhubbert/rmhttp/commit/af5c94772f86404bb5dca76e7e513022cfd0ea23) - pool error handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`de46ff4`](https://github.com/rmhubbert/rmhttp/commit/de46ff4986af1f6b00dee44ea4f24c6a8fbc2838) - remove best router check *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`6ca1149`](https://github.com/rmhubbert/rmhttp/commit/6ca1149b0508e4afee032eedc3439bbd436701ce) - update tests to reflect new functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`e509d6b`](https://github.com/rmhubbert/rmhttp/commit/e509d6b9ef361ac9e1e24f37c286ad6fbd06a101) - perf tests *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.26.5] - 2026-10-02
### :zap: Performance Improvements
- [`492780b`](https://github.com/rmhubbert/rmhttp/commit/492780ba6273b3f6090ef038bd46481870f961e4) - httplogger performance refactor *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`7df8dcc`](https://github.com/rmhubbert/rmhttp/commit/7df8dcc2c887cef9c9362749ec75e3d4c7c20771) - improved IP address detection *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.25.0] - 2026-08-02
### :white_check_mark: Tests
- [`a9deee8`](https://github.com/rmhubbert/rmhttp/commit/a9deee83f874fb853eb56e7d770f93b97c0220b4) - remove assumption that test is not being run by root user *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`d55532a`](https://github.com/rmhubbert/rmhttp/commit/d55532a134c4959db4f0ff8f89d039202c6abf01) - linting error *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.24.0] - 2026-07-13
### :white_check_mark: Tests
- [`5f7f810`](https://github.com/rmhubbert/rmhttp/commit/5f7f810c6cfd38abdcfb61a568eb34448410efce) - ensure middleware ordering is maintained *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.23.0] - 2026-07-13
### :recycle: Refactors
- [`fa1ee1b`](https://github.com/rmhubbert/rmhttp/commit/fa1ee1b1fcfb3e18e057521e7deb114f231260b7) - modernise code *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.22.0] - 2026-07-12
### :bug: Bug Fixes
- [`26d59d4`](https://github.com/rmhubbert/rmhttp/commit/26d59d462dd08c6035df116d211677bf8218bf3d) - caprturewriter pool is never returned to *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`ffceb5d`](https://github.com/rmhubbert/rmhttp/commit/ffceb5d0398a44a77a697e3a2ec3a3050c514902) - update tests to reflect new functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :wrench: Chores
- [`333a750`](https://github.com/rmhubbert/rmhttp/commit/333a750ae08db53b5ca13986c5a11959bc268822) - linting fixes *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.20.0] - 2026-06-01
### :zap: Performance Improvements
- [`ab132ca`](https://github.com/rmhubbert/rmhttp/commit/ab132ca08bf3eaaa32db85d96f743551f364ab54) - reduce more allocations *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.19.0] - 2026-06-01
### :bug: Bug Fixes
- [`ac091a9`](https://github.com/rmhubbert/rmhttp/commit/ac091a9640fa434f944b79142d59c36c0b2aa156) - default router not properly set when there are no custom error handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :zap: Performance Improvements
- [`f3552d9`](https://github.com/rmhubbert/rmhttp/commit/f3552d988fdfd2626e0322f43a1e2bd44c5492ad) - reduce allocations in httplogger *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.18.0] - 2026-05-16
### :sparkles: New Features
- [`dc51515`](https://github.com/rmhubbert/rmhttp/commit/dc51515e2f9ee6e286586e8cfc1b6ea7696ea0f5) - merge user configs for http2 and protocols *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`8bcf9c1`](https://github.com/rmhubbert/rmhttp/commit/8bcf9c1d7914be775d2b08500d7fe8b0284a44be) - update tests to reflect new functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.17.0] - 2026-05-15
### :sparkles: New Features
- [`78cd7e7`](https://github.com/rmhubbert/rmhttp/commit/78cd7e7f2cd2d2a1e590fc04dfa7b9af97a1c62a) - add default http2 and protocol settings *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`2f179c1`](https://github.com/rmhubbert/rmhttp/commit/2f179c10290b0cf95001519b73c49cd4c7a7771a) - capturewriter performance improvements *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`90dbf97`](https://github.com/rmhubbert/rmhttp/commit/90dbf97ab08d8ee744f4035d16f9ecbab3ab538f) - skip allocation on every request by directly using net/http timeout handler *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`2d5a3fb`](https://github.com/rmhubbert/rmhttp/commit/2d5a3fbc7c2496d8891148c6f336cb7c057d8fba) - reduce per request allocations by using a sync.Pool *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`cc7de09`](https://github.com/rmhubbert/rmhttp/commit/cc7de0996a29404a6e776e7cfc137996486c4b8d) - update tests to reflect new functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`08bda32`](https://github.com/rmhubbert/rmhttp/commit/08bda3270409d9d747fc703f36465f1096b64b80) - update tests to reflect new functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`eba38cb`](https://github.com/rmhubbert/rmhttp/commit/eba38cb98c2587dce897823bec0f9f52fd81613e) - update benchmarks to reflect new functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.16.4] - 2026-05-11
### :white_check_mark: Tests
- [`cbfb3da`](https://github.com/rmhubbert/rmhttp/commit/cbfb3da04cb4edda7d96ea57723680e23c6fc720) - update tests to reflect new default values *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :wrench: Chores
- [`6fcba2d`](https://github.com/rmhubbert/rmhttp/commit/6fcba2db92fd8a4d5c92402de4b745590ff66200) - relax default config timeouts *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.15.2] - 2026-04-19
### :zap: Performance Improvements
- [`b3fd7a2`](https://github.com/rmhubbert/rmhttp/commit/b3fd7a28c3c53db89365d60f078b1fb4a4131e4d) - performance improvements *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`02c9452`](https://github.com/rmhubbert/rmhttp/commit/02c9452c994108967833b8129778b904116d0a53) - runtime performance tweaks *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`f6f321a`](https://github.com/rmhubbert/rmhttp/commit/f6f321a0f716a71f55f456649290bf87f405b5e9) - runtime performance tweak *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`74a2f6b`](https://github.com/rmhubbert/rmhttp/commit/74a2f6b707f84b0081e05a23169edf2ea92e542a) - deliberately ignore Write return values *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`7572b1a`](https://github.com/rmhubbert/rmhttp/commit/7572b1a78aaf432431662e9a8a1359828ce9a7cb) - add comprehensive benchmark tests *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.14.0] - 2026-03-14
### :recycle: Refactors
- [`1b51453`](https://github.com/rmhubbert/rmhttp/commit/1b514536e00ed4f96a340aa19d4fe342af2ee5b7) - go fix *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.13.1] - 2026-03-13
### :bug: Bug Fixes
- [`53c4b23`](https://github.com/rmhubbert/rmhttp/commit/53c4b23a9be9bc836e778594fc440178068612da) - httplogger is vulnerable to log injection *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :zap: Performance Improvements
- [`09354f5`](https://github.com/rmhubbert/rmhttp/commit/09354f5f3f7bfcfee118f9535c22aedf0b8cbff2) - use underlying http.ServeMux if no custom error handlers have been added *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`6ac5175`](https://github.com/rmhubbert/rmhttp/commit/6ac517507813de60bd7cf686074c889b24195cab) - linting *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`ea4b5f8`](https://github.com/rmhubbert/rmhttp/commit/ea4b5f87ffa6735fbd73214c20120a4ddbb655de) - add server tests *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :wrench: Chores
- [`2cb287a`](https://github.com/rmhubbert/rmhttp/commit/2cb287aefb436527b3b55ea8c9c2d1de71401d29) - remove commented out code *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.12.0] - 2026-02-15
### :recycle: Refactors
- [`1266901`](https://github.com/rmhubbert/rmhttp/commit/12669011c763f782b506a55a7ecfceec4b93d863) - create separate struct for url validation. Ensure that validation complies to RFC 3986 *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`5b3bb3f`](https://github.com/rmhubbert/rmhttp/commit/5b3bb3f02c33aec362c8b9d0ffd2e13baaf768cc) - add tests for url pattern validator *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.11.0] - 2026-02-15
### :sparkles: New Features
- [`0465577`](https://github.com/rmhubbert/rmhttp/commit/0465577b17fb15783777de74b387d6c1b58ed752) - add basic pattern validation when adding routes *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :bug: Bug Fixes
- [`2aebdff`](https://github.com/rmhubbert/rmhttp/commit/2aebdffea6dd1045bbc9a2a1395327dc987a4ee2) - grouped routes can overwrite each others paths *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`d0e4864`](https://github.com/rmhubbert/rmhttp/commit/d0e486427dee8de9d7c168ec5b0d13bcf098f14d) - possible data race with concurrent requests *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`c06188b`](https://github.com/rmhubbert/rmhttp/commit/c06188b5c418cdb6f0f8d4773176ced615f24669) - add concurrency and wildcard pattern tests *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.10.0] - 2026-02-14
### :bug: Bug Fixes
- [`e4ddddf`](https://github.com/rmhubbert/rmhttp/commit/e4ddddf5fd5015f74fc3d28a24481b19a19d1dfa) - dynamic parameters are not parsed *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`25dcd25`](https://github.com/rmhubbert/rmhttp/commit/25dcd257816e777ffd8e338e5de672342197ab98) - add e2e tests to ensure dynamic paramters are properly parsed and added to the request *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.9.0] - 2025-11-28
### :bug: Bug Fixes
- [`3fac5b2`](https://github.com/rmhubbert/rmhttp/commit/3fac5b24ec08a350cd8da59120a29f480cea2e5b) - sub groups can be overwritten by adding a sibling sub group *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.8.0] - 2025-11-03
### :white_check_mark: Tests
- [`588c288`](https://github.com/rmhubbert/rmhttp/commit/588c288c31c781ffeb829b6781c066759718d0d6) - add compile benchmark *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.7.0] - 2025-11-01
### :white_check_mark: Tests
- [`dd9ed2a`](https://github.com/rmhubbert/rmhttp/commit/dd9ed2aa886b018897333a737c0b4bde78f9f322) - remove debugging statement and fix typo *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.6.0] - 2025-10-27
### :bug: Bug Fixes
- [`1330246`](https://github.com/rmhubbert/rmhttp/commit/1330246df70fbba83b8569a29ca5e053e9cc1686) - group route prefixes not being applied *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.5.1] - 2025-10-27
### :bug: Bug Fixes
- [`21c3bb2`](https://github.com/rmhubbert/rmhttp/commit/21c3bb2aad3dbae2978f4b86531d5472bf98c490) - incorrect go.mod versioning causing v5.0.0 and v5.1.0 to fail *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.4.0] - 2025-10-05
### :sparkles: New Features
- [`a2fc56e`](https://github.com/rmhubbert/rmhttp/commit/a2fc56e04a31eecc310b3542e234dbb5b68b16e1) - add apikey middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.3.1] - 2025-09-24
### :zap: Performance Improvements
- [`ec5a525`](https://github.com/rmhubbert/rmhttp/commit/ec5a525f6a5677158dd350b3fc3ff3f888807362) - short circuit custom error handler loading if no custom error handlers have been registered *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.1.0] - 2025-09-24
### :bug: Bug Fixes
- [`c9f93b5`](https://github.com/rmhubbert/rmhttp/commit/c9f93b562b9f7d0587b35d4b019ae708d74b32f8) - update mod version to 4 *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v5.0.0] - 2025-09-24
### :boom: BREAKING CHANGES
- due to [`245d273`](https://github.com/rmhubbert/rmhttp/commit/245d273f3d1fae43af8aa54f58b94065c81bc04d) - update public Shutdown method to accept a context *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  update public Shutdown method to accept a context


### :sparkles: New Features
- [`45cd3ea`](https://github.com/rmhubbert/rmhttp/commit/45cd3eae9b9c0109a3505cc3e96247d12bf63ff5) - add Unwrap method for http.ResponseController compatibility *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`245d273`](https://github.com/rmhubbert/rmhttp/commit/245d273f3d1fae43af8aa54f58b94065c81bc04d) - update public Shutdown method to accept a context *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`6e1614b`](https://github.com/rmhubbert/rmhttp/commit/6e1614bfd15455135f2bbc068dc390b3818f58fb) - add clientoptions initialisation to sentry middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`c5958be`](https://github.com/rmhubbert/rmhttp/commit/c5958bed0ed6265bffd45d5f5248f2b1cfecd2d1) - remove sentry middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`1d6096d`](https://github.com/rmhubbert/rmhttp/commit/1d6096dda58926ee9f87202ed54bd8949029f61e) - use the default slog.Logger instance *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`743585e`](https://github.com/rmhubbert/rmhttp/commit/743585ed1eb17da95eb031c5d0d1b0354a989c32) - fix Shutdown missing argument *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v4.1.0] - 2025-09-18
### :sparkles: New Features
- [`ccc1b6b`](https://github.com/rmhubbert/rmhttp/commit/ccc1b6bae08001b8a08e99461d2941a23643b74e) - add env variable for MaxHeaderBytes in the ServerConfig *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`f959607`](https://github.com/rmhubbert/rmhttp/commit/f959607a2643955b526c8431b9549c329b6e4dfb) - change default port used for e2e tests to avoid clashing with running applications *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v4.0.0] - 2025-09-18
### :boom: BREAKING CHANGES
- due to [`76ff37b`](https://github.com/rmhubbert/rmhttp/commit/76ff37b717d9dd609b13c12a54d3e24a70ec2af2) - replace timeout config with server config which allows setting every property of the underlying http.Server *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  replace timeout config with server config which allows setting every property of the underlying http.Server


### :sparkles: New Features
- [`fbb3efd`](https://github.com/rmhubbert/rmhttp/commit/fbb3efd1e15acd7ab7f6618e6c8441f495d2816b) - refactor to use httpsnoop & add IP address and user agent logging *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`ed2189c`](https://github.com/rmhubbert/rmhttp/commit/ed2189c8b18d54c2caac80502f65a9bbdfc2c764) - add Apache standard logging fields, plus use httpsnoop to capture status code, etc *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`0e3c53e`](https://github.com/rmhubbert/rmhttp/commit/0e3c53e47dfe9ab5a29249b10f03672326008f52) - move capturewriter back into primary package *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`04aa68f`](https://github.com/rmhubbert/rmhttp/commit/04aa68f785de808a3f24fec2616e55d173cede2d) - remove capturewriter package *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`76ff37b`](https://github.com/rmhubbert/rmhttp/commit/76ff37b717d9dd609b13c12a54d3e24a70ec2af2) - replace timeout config with server config which allows setting every property of the underlying http.Server *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v3.0.0] - 2025-09-16
### :boom: BREAKING CHANGES
- due to [`37cd721`](https://github.com/rmhubbert/rmhttp/commit/37cd721870e8e28c539714020cbedbbe43bcc1f9) - pass through commands to underlying ResponseWriter be default. Remove Persist method. *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  pass through commands to underlying ResponseWriter be default. Remove Persist method.


### :sparkles: New Features
- [`a99e1a5`](https://github.com/rmhubbert/rmhttp/commit/a99e1a535904e218f1206db42881126c06e099b4) - add ability to complile middleware from self, plus any parents *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :bug: Bug Fixes
- [`9476e99`](https://github.com/rmhubbert/rmhttp/commit/9476e9926da60bc662c234da358eca8b57102472) - incorrect path for headers middleware import *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`37cd721`](https://github.com/rmhubbert/rmhttp/commit/37cd721870e8e28c539714020cbedbbe43bcc1f9) - pass through commands to underlying ResponseWriter be default. Remove Persist method. *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`517bc88`](https://github.com/rmhubbert/rmhttp/commit/517bc8801a498baf4057b783a80eeb1da96aefc5) - remove default timeout on root route group *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`456f42c`](https://github.com/rmhubbert/rmhttp/commit/456f42c19010f6ae0cb85ea1c21f5316b9630426) - add e2e test for adding headers to routes *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`af7164c`](https://github.com/rmhubbert/rmhttp/commit/af7164c8193effc8b28c7eaefc2c556da806de72) - fix typo *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v2.1.0] - 2025-09-15
### :bug: Bug Fixes
- [`7692195`](https://github.com/rmhubbert/rmhttp/commit/76921950679a9592f245f2ba67a114c816ba43e2) - wrong paths in go.mod for middleware after moving *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v2.0.0] - 2025-09-15
### :boom: BREAKING CHANGES
- due to [`116929e`](https://github.com/rmhubbert/rmhttp/commit/116929ec77a6805cb1573884eb4a5922e81d64bb) - move middleware directory into pkg *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  move middleware directory into pkg


### :recycle: Refactors
- [`116929e`](https://github.com/rmhubbert/rmhttp/commit/116929ec77a6805cb1573884eb4a5922e81d64bb) - move middleware directory into pkg *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v1.8.0] - 2025-09-12
### :sparkles: New Features
- [`1792a23`](https://github.com/rmhubbert/rmhttp/commit/1792a23ade7a51f1a61b75b66986ffc28fa55077) - add ability to add HTTP headers at the global level *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v1.5.0] - 2025-09-12
### :sparkles: New Features
- [`f8394bd`](https://github.com/rmhubbert/rmhttp/commit/f8394bde85d425df7702a23c32b8c015c78328ef) - add headers middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`f2d28fc`](https://github.com/rmhubbert/rmhttp/commit/f2d28fcf6e8643064a0c26114ca29e5997243eb3) - remove Start method in favour of letting http.Server handle starting directly *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :bug: Bug Fixes
- [`ebe3184`](https://github.com/rmhubbert/rmhttp/commit/ebe3184935a249f2720da6b4cd129e2446a0bc77) - headers not being compiled *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v1.2.1] - 2025-09-12
### :bug: Bug Fixes
- [`eaac717`](https://github.com/rmhubbert/rmhttp/commit/eaac71773279b0b2ee7589b976e108ede29d4b88) - custom error handler not cast to http.HandlerFunc *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v1.0.0] - 2025-09-12
### :boom: BREAKING CHANGES
- due to [`c5e3f86`](https://github.com/rmhubbert/rmhttp/commit/c5e3f86c8b68cb5396a3eac2df19144603546cb4) - use standard library HTTP handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  use standard library HTTP handlers

- due to [`de5e261`](https://github.com/rmhubbert/rmhttp/commit/de5e2612ad8266fa0cea3f1289476bb3d51955d3) - use standard library HTTP handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  use standard library HTTP handlers

- due to [`c464bec`](https://github.com/rmhubbert/rmhttp/commit/c464bece7c12a70d97d06d6abb2046f9c0d62d6c) - simple wrapper around rs/cors *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  simple wrapper around rs/cors

- due to [`bdb2693`](https://github.com/rmhubbert/rmhttp/commit/bdb26930ef0d26dcae125f64c704fad638fd6020) - move httplogger middleware to its own package *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  move httplogger middleware to its own package

- due to [`7abcee1`](https://github.com/rmhubbert/rmhttp/commit/7abcee1e474f6e625b55179686d06e1df2240efb) - move capturewriter into its own package *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  move capturewriter into its own package

- due to [`b294dae`](https://github.com/rmhubbert/rmhttp/commit/b294dae6216b6b736b84307f0aab774750168b35) - remove unneeded functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  remove unneeded functionality

- due to [`e4505f4`](https://github.com/rmhubbert/rmhttp/commit/e4505f454167160277e46fc677a87f01d7c2c260) - remove default global middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  remove default global middleware

- due to [`09f6cbe`](https://github.com/rmhubbert/rmhttp/commit/09f6cbe7f0be720a87ad430a66acdae993dfd04e) - force use of slog for logging *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  force use of slog for logging

- due to [`6eff4fa`](https://github.com/rmhubbert/rmhttp/commit/6eff4faaebcb53faad6f81ea20fe8d1fafc5963a) - remove unneeded middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  remove unneeded middleware

- due to [`dbfc0b5`](https://github.com/rmhubbert/rmhttp/commit/dbfc0b5f8d129b9a727374266ca9aec52d4f16b2) - remove unneeded interface *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  remove unneeded interface

- due to [`19a5d83`](https://github.com/rmhubbert/rmhttp/commit/19a5d83723d55ca1b88c5715ec1466cb5a2828cf) - remove unneeded functions *(commit by [@rmhubbert](https://github.com/rmhubbert))*:

  remove unneeded functions


### :sparkles: New Features
- [`c5e3f86`](https://github.com/rmhubbert/rmhttp/commit/c5e3f86c8b68cb5396a3eac2df19144603546cb4) - use standard library HTTP handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`bdeb614`](https://github.com/rmhubbert/rmhttp/commit/bdeb61438bd0861bfc1997e2003dea506c54c289) - remove rmhttp dependency, in favour of standard library HTTP functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`ecc8b01`](https://github.com/rmhubbert/rmhttp/commit/ecc8b0180403abf47282a12d42407b5c1ba85526) - remove unneeded functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`c464bec`](https://github.com/rmhubbert/rmhttp/commit/c464bece7c12a70d97d06d6abb2046f9c0d62d6c) - simple wrapper around rs/cors *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`e3f03a6`](https://github.com/rmhubbert/rmhttp/commit/e3f03a60990698e39e5e0c2ffc55c3caf9351448) - remove rmhttp dependency *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`bdb2693`](https://github.com/rmhubbert/rmhttp/commit/bdb26930ef0d26dcae125f64c704fad638fd6020) - move httplogger middleware to its own package *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`7abcee1`](https://github.com/rmhubbert/rmhttp/commit/7abcee1e474f6e625b55179686d06e1df2240efb) - move capturewriter into its own package *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`b294dae`](https://github.com/rmhubbert/rmhttp/commit/b294dae6216b6b736b84307f0aab774750168b35) - remove unneeded functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`3386fe0`](https://github.com/rmhubbert/rmhttp/commit/3386fe03740902044e50e12f8edf5d40db7c1948) - use new capturewriter package *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`7d65e27`](https://github.com/rmhubbert/rmhttp/commit/7d65e27c9007e760ed33c35b3cf58d76a2b2c7fe) - remove unneeded loop *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`e4505f4`](https://github.com/rmhubbert/rmhttp/commit/e4505f454167160277e46fc677a87f01d7c2c260) - remove default global middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`09f6cbe`](https://github.com/rmhubbert/rmhttp/commit/09f6cbe7f0be720a87ad430a66acdae993dfd04e) - force use of slog for logging *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`6eff4fa`](https://github.com/rmhubbert/rmhttp/commit/6eff4faaebcb53faad6f81ea20fe8d1fafc5963a) - remove unneeded middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`dbfc0b5`](https://github.com/rmhubbert/rmhttp/commit/dbfc0b5f8d129b9a727374266ca9aec52d4f16b2) - remove unneeded interface *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`4eb7046`](https://github.com/rmhubbert/rmhttp/commit/4eb7046c1a7489e14679725363a4d71d966125e8) - use slog.Logger directly *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`19a5d83`](https://github.com/rmhubbert/rmhttp/commit/19a5d83723d55ca1b88c5715ec1466cb5a2828cf) - remove unneeded functions *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`de5e261`](https://github.com/rmhubbert/rmhttp/commit/de5e2612ad8266fa0cea3f1289476bb3d51955d3) - use standard library HTTP handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`a90241f`](https://github.com/rmhubbert/rmhttp/commit/a90241fcdb2ede56d5a6f1d1e6a44bccfa9cba1d) - linting fixes *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.11.0] - 2025-09-12
### :sparkles: New Features
- [`ce09291`](https://github.com/rmhubbert/rmhttp/commit/ce0929167633ecdbd8405adb783c5b3775abad09) - add capturewriter package *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.10.0] - 2024-11-03
### :sparkles: New Features
- [`30aaec2`](https://github.com/rmhubbert/rmhttp/commit/30aaec2bec02720ddb921f9babcacb4511942544) - add WithTimeout at app level *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.9.0] - 2024-10-29
### :sparkles: New Features
- [`a0b6c15`](https://github.com/rmhubbert/rmhttp2/commit/a0b6c15fad1691579eb688f30fc6624c92889d8c) - add error registering *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`bf8747f`](https://github.com/rmhubbert/rmhttp2/commit/bf8747fe0eecf7f0677c203feaf84acc5943fe67) - add global middleware methods *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.8.1] - 2024-10-02
### :recycle: Refactors
- [`38225ed`](https://github.com/rmhubbert/rmhttp2/commit/38225ed4a85da5b1f5364a04612c8fd8f629a18f) - simplify HTTP error message *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`75c2057`](https://github.com/rmhubbert/rmhttp2/commit/75c205723b6ac67057e39bbdb9f6f1509f30c636) - add e2e tests for route convenience methods *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`0514913`](https://github.com/rmhubbert/rmhttp2/commit/05149131ca1b3f033ebc3f1d32313d024d303202) - add e2e tests for the custom error methods *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.8.0] - 2024-10-01
### :sparkles: New Features
- [`1e2c67f`](https://github.com/rmhubbert/rmhttp2/commit/1e2c67f066989d78d6c8835fbb9e5063a6c32e80) - add static file handler *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`1b3fe4a`](https://github.com/rmhubbert/rmhttp2/commit/1b3fe4ab98d0d034478c8fad2fb4068969186de7) - add handler convenience methods *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`c78f921`](https://github.com/rmhubbert/rmhttp2/commit/c78f9214ee63b8d470fcdbb25f99d88ee3ea12bb) - ensure server timeout is initialised by the request timeout *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`23d279e`](https://github.com/rmhubbert/rmhttp2/commit/23d279e52ea7795058273b284e055496263a1d3f) - add methods for creating a route and adding it to the group *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`eda2134`](https://github.com/rmhubbert/rmhttp2/commit/eda2134f5cc490ba49de8bba0530169810899161) - add Redirect method to create and register redirect handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`dbc407b`](https://github.com/rmhubbert/rmhttp2/commit/dbc407b5a0acd417eb12f59cec22f1f5710f00ff) - add DisableGeneralOptionsHandler config option for Server *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`35c81d0`](https://github.com/rmhubbert/rmhttp2/commit/35c81d0925a3ed0d2c69435134a8cfc0f097e644) - add convenience function for creating simple handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`c5baf7d`](https://github.com/rmhubbert/rmhttp2/commit/c5baf7de6b195f5c00a84711b6d56e6c33843e65) - add custom error handlers for internal 404 & 405 errors *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :bug: Bug Fixes
- [`8735daf`](https://github.com/rmhubbert/rmhttp2/commit/8735daf746aec3738489e7380d3424ce61bd83ac) - duplicate header write *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`1243703`](https://github.com/rmhubbert/rmhttp2/commit/124370363adcebbd684af4910e70381c8eb2b7a5) - incorrect argument type for handler *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`54ecedf`](https://github.com/rmhubbert/rmhttp2/commit/54ecedf21bd62c5c830cce4e35249d4c09763562) - remove unneeded CORS config as we now wrap rs/cors *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`233e5a9`](https://github.com/rmhubbert/rmhttp2/commit/233e5a91e19b3457933bfd281e62e33e8aeece0a) - remove legacy flags for enabling core functionality *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`022b0c4`](https://github.com/rmhubbert/rmhttp2/commit/022b0c4e80940bc0d87cbeb3ff36e1429b991752) - remove unused vairables from config changes *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`9665337`](https://github.com/rmhubbert/rmhttp2/commit/9665337fce0d64008cee30ee2d8269474ee2249e) - rename httperrorlogger to httplogger *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`8fbeb81`](https://github.com/rmhubbert/rmhttp2/commit/8fbeb81c7528b94f4203edea2b2973e7499a3f17) - additional tests on cors middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`3e564d6`](https://github.com/rmhubbert/rmhttp2/commit/3e564d61b85a7408bf391373ba78f4021947dc32) - tests for convenience handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`35c237d`](https://github.com/rmhubbert/rmhttp2/commit/35c237df25be9184b03ab11066041cae846cb3dd) - add tests for static file handler *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`b7a2ce6`](https://github.com/rmhubbert/rmhttp2/commit/b7a2ce66a6cae3285e1e8991061e5abd629e10de) - fix assert args order *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`5440428`](https://github.com/rmhubbert/rmhttp2/commit/5440428ec3095775c00818230a115166e82d9e51) - add tests for group *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`3b9332d`](https://github.com/rmhubbert/rmhttp2/commit/3b9332d59b302e64d76266e0d3f07e97b2e57d2b) - add tests for Redirect *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`b82bc72`](https://github.com/rmhubbert/rmhttp2/commit/b82bc72c53e05d17e66455f5614c255495d8b043) - add tests for custom error handlers *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.7.0] - 2024-09-26
### :sparkles: New Features
- [`ea6c3d3`](https://github.com/rmhubbert/rmhttp2/commit/ea6c3d3b8105746ff763e0493aa9d7df3a44a581) - add cors middleware package *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`51f8b4d`](https://github.com/rmhubbert/rmhttp2/commit/51f8b4df039a2ab18bcbd975d92a8505a4016542) - add basic cors middleware tests *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.6.0] - 2024-09-19
### :sparkles: New Features
- [`a7f3321`](https://github.com/rmhubbert/rmhttp2/commit/a7f332120bc3b08480ead8be1e581ccb7b9af6e9) - recoverer middleware initial commit *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`78b95bf`](https://github.com/rmhubbert/rmhttp2/commit/78b95bf40cb4bdb8270e61c535468ca348332d63) - add recoverer tests *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.5.2] - 2024-09-18
### :bug: Bug Fixes
- [`ff74b23`](https://github.com/rmhubbert/rmhttp2/commit/ff74b238d3a892307d2321371f00ab7f0f8e88ab) - logic errors around when to log error *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`9470333`](https://github.com/rmhubbert/rmhttp2/commit/9470333416e29603fd97e0771a8850d80dfc44b9) - HTTP error logger middleware tests *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.5.1] - 2024-09-16
### :recycle: Refactors
- [`9f3fe63`](https://github.com/rmhubbert/rmhttp2/commit/9f3fe6310cf9303d74226c5ac83f9dea76448cbb) - remove unnecessary casts to MiddlewareFunc *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.5.0] - 2024-09-14
### :sparkles: New Features
- [`e054584`](https://github.com/rmhubbert/rmhttp2/commit/e05458408c9a133620bfeda4cf6a4304b0a7cc32) - add HTTP logger middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :bug: Bug Fixes
- [`b217fcc`](https://github.com/rmhubbert/rmhttp2/commit/b217fccc220a748ad3b6aa7cbb8a53f450f21725) - capture writer not persisting headers to underlying response writer *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`82ea589`](https://github.com/rmhubbert/rmhttp2/commit/82ea5892aeafde110c134f4fb4ac4c9dd5644c8f) - do not modify original route when compiling to maintain idempotency. *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`904febb`](https://github.com/rmhubbert/rmhttp2/commit/904febbab7eb62298219ae93fe02041fe0d14d55) - add missing call to close resopnse body. change assert type for error check. *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.4.1] - 2024-09-12
### :white_check_mark: Tests
- [`e2b9683`](https://github.com/rmhubbert/rmhttp2/commit/e2b9683621240e4487df5a2c9e120c41ae69a8f5) - add test for checking registered errors that have been wrapped *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.4.0] - 2024-09-11
### :sparkles: New Features
- [`5d98a19`](https://github.com/rmhubbert/rmhttp2/commit/5d98a1945ea863e3b9780ba313cc6e56707a465c) - add registered error detection, plus tests *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.3.0] - 2024-09-09
### :sparkles: New Features
- [`c430234`](https://github.com/rmhubbert/rmhttp2/commit/c4302342bedaecbd087319b84d6db77343263e80) - add Umwrap method to HTTPError *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.2.0] - 2024-09-08
### :sparkles: New Features
- [`8601049`](https://github.com/rmhubbert/rmhttp2/commit/86010492cf6187533d9d9952d3deee6a6c2c98a6) - add Group method on App *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`801ecc0`](https://github.com/rmhubbert/rmhttp2/commit/801ecc01a15e885c35445c2b6665b7e390d882d4) - add Persist method to captureWriter *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`4795551`](https://github.com/rmhubbert/rmhttp2/commit/47955514187c8d88a5d4c8c0165650e796832ab9) - add HTTP error handler middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`cd9b3ff`](https://github.com/rmhubbert/rmhttp2/commit/cd9b3ffaa3f92b7ba0ae447794e3113c91a4b613) - add HTTP error handler middleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`4362042`](https://github.com/rmhubbert/rmhttp2/commit/4362042e7672d5f01d2b4970ec1652086dd70b8d) - make Capturewriter publicly accessible *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`fdafd49`](https://github.com/rmhubbert/rmhttp2/commit/fdafd49d505b69897d92f584d986aa02ad82f636) - make TimeoutHandler publicly accessible *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`ad4513d`](https://github.com/rmhubbert/rmhttp2/commit/ad4513d2a86835341507316371bcb2835da7a43e) - wrap error instead of string representation *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`d781fc7`](https://github.com/rmhubbert/rmhttp2/commit/d781fc7d4b8d507855e99c3f07a8d7a2a7387aad) - return MiddlewareFunc from TimeoutMiddleware *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`7de26a2`](https://github.com/rmhubbert/rmhttp2/commit/7de26a2083867ca98fba403952f4385a7ef65568) - add tests for adding Routes to the app *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.1.0] - 2024-09-08
### :sparkles: New Features
- [`1a6de11`](https://github.com/rmhubbert/rmhttp2/commit/1a6de1110b68f944996b61fa5e7223bd421f8b5b) - add ComputedRoutes method to dynamicallu calculate unique Group Routes *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :bug: Bug Fixes
- [`1ace2fa`](https://github.com/rmhubbert/rmhttp2/commit/1ace2faa7a33a8a7a2ed122cbf6b60f5b82868c5) - add import alias for env package *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :recycle: Refactors
- [`04042d4`](https://github.com/rmhubbert/rmhttp2/commit/04042d48e8864dbbe331f25fcf14809f8cdfc5f1) - remove Group parameter from Route constructor *(commit by [@rmhubbert](https://github.com/rmhubbert))*

### :white_check_mark: Tests
- [`88d3da4`](https://github.com/rmhubbert/rmhttp2/commit/88d3da4f98f6b85babf93979699a69face2c239e) - add test for when only group headers are set *(commit by [@rmhubbert](https://github.com/rmhubbert))*
- [`2c152c9`](https://github.com/rmhubbert/rmhttp2/commit/2c152c926f6edd229e078521d5ae669f95101174) - use new method for associating Routes to Groups *(commit by [@rmhubbert](https://github.com/rmhubbert))*


## [v0.0.2] - 2024-09-07
### :bug: Bug Fixes
- [`9fd000d`](https://github.com/rmhubbert/rmhttp2/commit/9fd000d1086a2105c8cb5f80625e69c5264720ad) - correct linting issues *(commit by [@rmhubbert](https://github.com/rmhubbert))*

[v0.0.2]: https://github.com/rmhubbert/rmhttp2/compare/v0.0.1...v0.0.2
[v0.1.0]: https://github.com/rmhubbert/rmhttp2/compare/v0.0.2...v0.1.0
[v0.2.0]: https://github.com/rmhubbert/rmhttp2/compare/v0.1.0...v0.2.0
[v0.3.0]: https://github.com/rmhubbert/rmhttp2/compare/v0.2.0...v0.3.0
[v0.4.0]: https://github.com/rmhubbert/rmhttp2/compare/v0.3.0...v0.4.0
[v0.4.1]: https://github.com/rmhubbert/rmhttp2/compare/v0.4.0...v0.4.1
[v0.5.0]: https://github.com/rmhubbert/rmhttp2/compare/v0.4.1...v0.5.0
[v0.5.1]: https://github.com/rmhubbert/rmhttp2/compare/v0.5.0...v0.5.1
[v0.5.2]: https://github.com/rmhubbert/rmhttp2/compare/v0.5.1...v0.5.2
[v0.6.0]: https://github.com/rmhubbert/rmhttp2/compare/v0.5.2...v0.6.0
[v0.7.0]: https://github.com/rmhubbert/rmhttp2/compare/v0.6.0...v0.7.0
[v0.8.0]: https://github.com/rmhubbert/rmhttp2/compare/v0.7.0...v0.8.0
[v0.8.1]: https://github.com/rmhubbert/rmhttp2/compare/v0.8.0...v0.8.1
[v0.9.0]: https://github.com/rmhubbert/rmhttp2/compare/v0.8.1...v0.9.0
[v0.10.0]: https://github.com/rmhubbert/rmhttp/compare/v0.9.0...v0.10.0
[v0.11.0]: https://github.com/rmhubbert/rmhttp/compare/v0.10.0...v0.11.0
[v1.0.0]: https://github.com/rmhubbert/rmhttp/compare/v0.11.0...v1.0.0
[v1.2.1]: https://github.com/rmhubbert/rmhttp/compare/v1.2.0...v1.2.1
[v1.5.0]: https://github.com/rmhubbert/rmhttp/compare/v1.4.0...v1.5.0
[v1.8.0]: https://github.com/rmhubbert/rmhttp/compare/v1.7.0...v1.8.0
[v2.0.0]: https://github.com/rmhubbert/rmhttp/compare/v1.8.0...v2.0.0
[v2.1.0]: https://github.com/rmhubbert/rmhttp/compare/v2.0.0...v2.1.0
[v3.0.0]: https://github.com/rmhubbert/rmhttp/compare/v2.1.0...v3.0.0
[v4.0.0]: https://github.com/rmhubbert/rmhttp/compare/v3.0.0...v4.0.0
[v4.1.0]: https://github.com/rmhubbert/rmhttp/compare/v4.0.0...v4.1.0
[v5.0.0]: https://github.com/rmhubbert/rmhttp/compare/v4.1.0...v5.0.0
[v5.1.0]: https://github.com/rmhubbert/rmhttp/compare/v5.0.0...v5.1.0
[v5.3.1]: https://github.com/rmhubbert/rmhttp/compare/v5.3.0...v5.3.1
[v5.4.0]: https://github.com/rmhubbert/rmhttp/compare/v5.3.1...v5.4.0
[v5.5.1]: https://github.com/rmhubbert/rmhttp/compare/v5.5.0...v5.5.1
[v5.6.0]: https://github.com/rmhubbert/rmhttp/compare/v5.5.1...v5.6.0
[v5.7.0]: https://github.com/rmhubbert/rmhttp/compare/v5.6.0...v5.7.0
[v5.8.0]: https://github.com/rmhubbert/rmhttp/compare/v5.7.0...v5.8.0
[v5.9.0]: https://github.com/rmhubbert/rmhttp/compare/v5.8.0...v5.9.0
[v5.10.0]: https://github.com/rmhubbert/rmhttp/compare/v5.9.0...v5.10.0
[v5.11.0]: https://github.com/rmhubbert/rmhttp/compare/v5.10.0...v5.11.0
[v5.12.0]: https://github.com/rmhubbert/rmhttp/compare/v5.11.0...v5.12.0
[v5.13.1]: https://github.com/rmhubbert/rmhttp/compare/v5.13.0...v5.13.1
[v5.14.0]: https://github.com/rmhubbert/rmhttp/compare/v5.13.1...v5.14.0
[v5.15.2]: https://github.com/rmhubbert/rmhttp/compare/v5.15.1...v5.15.2
[v5.16.4]: https://github.com/rmhubbert/rmhttp/compare/v5.16.3...v5.16.4
[v5.17.0]: https://github.com/rmhubbert/rmhttp/compare/v5.16.4...v5.17.0
[v5.18.0]: https://github.com/rmhubbert/rmhttp/compare/v5.17.0...v5.18.0
[v5.19.0]: https://github.com/rmhubbert/rmhttp/compare/v5.18.0...v5.19.0
[v5.20.0]: https://github.com/rmhubbert/rmhttp/compare/v5.19.0...v5.20.0
[v5.22.0]: https://github.com/rmhubbert/rmhttp/compare/v5.21.2...v5.22.0
[v5.23.0]: https://github.com/rmhubbert/rmhttp/compare/v5.22.0...v5.23.0
[v5.24.0]: https://github.com/rmhubbert/rmhttp/compare/v5.23.0...v5.24.0
[v5.25.0]: https://github.com/rmhubbert/rmhttp/compare/v5.24.0...v5.25.0
[v5.26.5]: https://github.com/rmhubbert/rmhttp/compare/v5.26.4...v5.26.5
[v5.27.0]: https://github.com/rmhubbert/rmhttp/compare/v5.26.5...v5.27.0
[v5.28.0]: https://github.com/rmhubbert/rmhttp/compare/v5.27.0...v5.28.0
[v5.30.0]: https://github.com/rmhubbert/rmhttp/compare/v5.29.1...v5.30.0
[v5.31.0]: https://github.com/rmhubbert/rmhttp/compare/v5.30.0...v5.31.0
[v5.32.0]: https://github.com/rmhubbert/rmhttp/compare/v5.31.0...v5.32.0
