# Changelog

## 1.0.0 (2026-12-15)


### Features

* add increment shasums recipe + github actions workflows ([1a9529e](https://github.com/tulilirockz/oras-proxy/commit/1a9529ea228e6576c52eed4b86eca19d28ff498c))
* add release-please workflow for static binaries ([33f6ad4](https://github.com/tulilirockz/oras-proxy/commit/33f6ad44cf19b2d844dad01c3e3604d871ad1aab))
* add UKI support ([518d72d](https://github.com/tulilirockz/oras-proxy/commit/518d72dc3c0d198f68bbe62ab5e63866a03a590e))
* add UKI/arbitrary component support + E2E tests for that! ([7e8a071](https://github.com/tulilirockz/oras-proxy/commit/7e8a071f76f60c7094ec07c12ff0c0827671bff4))
* add VM E2E tests :) ([d9d1a71](https://github.com/tulilirockz/oras-proxy/commit/d9d1a718ec66f5eef08c715185296bb9c24e293e))
* implement SHA256SUMS endpoint for sysupdate update checking ([17605dd](https://github.com/tulilirockz/oras-proxy/commit/17605dd0f7671e7508a13fbbe7285786522c9d8f))
* implement SHA256SUMS.gpg + signing on the tests ([68f6bbb](https://github.com/tulilirockz/oras-proxy/commit/68f6bbb8ed3600d0d5947851c2a28a66fce4c6ba))
* OCI image for running oras proxy + quadlet definition ([98123a6](https://github.com/tulilirockz/oras-proxy/commit/98123a66fc3b4a7efde5c1a9848919a484bff192))
* properly implement base SHA256SUM + raw-to-container-image pattern ([1c84bc6](https://github.com/tulilirockz/oras-proxy/commit/1c84bc68ce513d750e2bd722b045aacc3536ae64))
* reimplement oras-proxy in golang + update vars ([d6112da](https://github.com/tulilirockz/oras-proxy/commit/d6112daaa2d9a119a80bbc294ab9ae2187ef1205))


### Bug Fixes

* allow SHA256SUMS-prefixed files to be fetched ([528c232](https://github.com/tulilirockz/oras-proxy/commit/528c232ee2e1f1edb798439ad386dee907a4d748))
* **container:** directly run via uvicorn so we can set the port via env var ([4c9fdc3](https://github.com/tulilirockz/oras-proxy/commit/4c9fdc3c5e5c43961526fe3ae6a9173747ee41f7))
* restructure code, add logging, add proper error handling. ([8c21dd7](https://github.com/tulilirockz/oras-proxy/commit/8c21dd714c5424eb2132f08eb5b839e7f59e5446))
* **test, oras-proxy-test-image:** verity/verity-sig partitions not conforming to max characters ([c8a2d3b](https://github.com/tulilirockz/oras-proxy/commit/c8a2d3bf686e37ccda4d862b2fcb81ff81918649))
* **test:** sign pubring by default so we can use updatectl ([054bbb7](https://github.com/tulilirockz/oras-proxy/commit/054bbb79f799157448d373ab859638f36ebffda0))
* use image-name as the prefix for registry so we can fetch SHA256SUMS off of prefix ([ad0274e](https://github.com/tulilirockz/oras-proxy/commit/ad0274ef7a30430e47e0d57aae9d445602cb92e5))
* use image-name for defining name to be published instead of raw file name ([04b573e](https://github.com/tulilirockz/oras-proxy/commit/04b573eea01b5cf71457c488d7bc9c9e0b648d64))
