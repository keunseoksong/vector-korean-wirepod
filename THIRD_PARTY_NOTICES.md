# Third-party notices / 서드파티 고지

This repository is released under the MIT license (see `LICENSE`) for the code we wrote.
It also contains or depends on the third-party components listed below. Their licenses apply to
their own parts, and the notices here are kept so redistributors can comply with them.

이 저장소의 **자체 작성 코드**는 MIT(아래 `LICENSE`)다. 함께 들어 있거나 의존하는 서드파티 구성요소는
아래 목록의 라이선스를 따르며, 재배포 시 고지 의무를 지킬 수 있도록 이 파일을 함께 둔다.

| Component | License | How it is used here |
|---|---|---|
| wire-pod / chipper (`chipper/chipper-src.zip`) | MIT | **bundled source** (modified fork, Korean patches) |
| Go standard library | BSD-3-Clause | compiled into the tray/pod binaries (not shipped) |
| `rsrc` (build tool) | MIT | build-time only |
| Vosk (`vosk-model-small-en-us-0.15`) | Apache-2.0 | **not included** — download link only (`docs/MODELS.md`) |
| Vector firmware / DDL assets | proprietary | not present in this repository |

Notes
- The chipper source in `chipper/chipper-src.zip` keeps its upstream MIT headers; our modifications are
  released under the same MIT terms. If you redistribute the zip, keep the MIT notice.
- `certs/` and `jdocs/` are per-robot identity data, not third-party software, and are never included.
