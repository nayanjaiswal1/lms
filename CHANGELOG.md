# Changelog

## [0.2.0](https://github.com/nayanjaiswal1/lms/compare/v0.1.0...v0.2.0) (2026-10-31)


### Features

* **release:** release-please versioning, build-stamped deploys and pre-upgrade migrations ([#153](https://github.com/nayanjaiswal1/lms/issues/153)) ([048379b](https://github.com/nayanjaiswal1/lms/commit/048379bfb4eb9c1541b73bb9212d41c037744512))


### Bug Fixes

* **deploy:** fresh next build cache mount to drop a poisoned font cache ([85f3525](https://github.com/nayanjaiswal1/lms/commit/85f352557a14a6aa314d6f8e9e6f65aec688e38c))
* **deploy:** repair frontend Dockerfile ENV line and add CAPTCHA_DISABLED for the invite-only box ([3ec58a9](https://github.com/nayanjaiswal1/lms/commit/3ec58a9db9d7098ef3f447c2f040479955ff9a87))
* **release:** fetch tags only for release commits, with the checkout credential ([920f0aa](https://github.com/nayanjaiswal1/lms/commit/920f0aaf30d0537dd55ff61753bbe08c4f0489ba))
* **release:** fetch tags only for release commits, with the checkout credential ([#163](https://github.com/nayanjaiswal1/lms/issues/163)) ([f854b17](https://github.com/nayanjaiswal1/lms/commit/f854b171d7bc03c61f223c4194ab9681e947385f))
* **release:** serve the build version at /api/version so the gateway routes it ([#161](https://github.com/nayanjaiswal1/lms/issues/161)) ([be15b9d](https://github.com/nayanjaiswal1/lms/commit/be15b9d1c79404db74135048d6ca2f335915ef91))
