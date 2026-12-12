> 🤖 **AI 작성 문서 / AI-generated documentation**
> 이 문서는 **AI 에이전트**가 코드·로그·실측값을 근거로 작성했습니다. 내용이 실제 동작과 다르면 코드를 우선하세요.
> This README was written by an **AI agent** from the actual code and measured logs. When in doubt, trust the code.

---

# vector-korean-wirepod

---

# 🇰🇷 한국어

## 개요
클라우드가 죽은 **Anki Vector**(2019년 하드웨어)를 로컬 스택으로 되살려 한국어 컴패니언으로 쓰는 프로젝트다.

| 계층 | 내용 | 언어 |
|---|---|---|
| `tray/` | `VectorPod` — 트레이 런처. 로봇용 자체 HTTPS :443, mDNS 광고, 인증서 처리, 설정 창(:8099), chipper 감독 | Go |
| `chipper/chipper-src.zip` | [wire-pod](https://github.com/kercre123/wire-pod) **chipper** 패치 소스(v1.2.18 / `11e7b22`) | Go |

`bridge/vector_capture_proxy.py`는 로봇 오디오 스트림을 잡아 STT 경로를 디버깅할 때 쓰는 보조 스크립트다.

## 들어간 한국어 패치 4가지
1. **intent 언어** — 의도 그래프가 en-US만 보던 것을 `ko-KR` 키프레이즈(2자 이상)까지 매칭.
2. **외부 STT 언어 강제** — `preqs/server.go`에서 외부 STT 요청 언어를 `en-US`로 고정(로컬 STT가 자동 감지하므로).
3. **`kgsim.go` 무응답 수정** — 한국어 응답이 마침표로 끝나지 않으면 upstream이 `.`로 잘라 `no response`가 되던 문제.
4. **`apiConfig.pastinitialsetup` 인증 유지** — 없으면 재부팅 후 로봇이 온보딩을 다시 탄다.

## 설정
```
VectorPod.exe            # 더블클릭 → UAC 예 (관리자 매니페스트: :443 사용)
  트레이 → 설정(접속 경로) → http://127.0.0.1:8099
      TTS     http://<GPU2080>:8791/v1/audio/speech
      TTS-스  http://<GPU2080>:8791/v1/audio/speech_stream
      STT     http://<GPU2080>:8792/transcribe
      LLM     http://<BC250>:8778/vector/v1
  트레이 → 웹 UI(http://localhost:8080) → Knowledge Graph   # 인격은 여기(로컬)
```
설정 형식은 `config/settings.example.json` 참고. 실제 `settings.json`은 첫 실행 때 생성된다.

## 인증은 정식 wire-pod으로 (권장)

패치 빌드로 처음부터 온보딩을 밀어붙이면 인증 단계(로봇 승인·인증서 발급)에서 꼬이기 쉽다.
**인증만 정식 wire-pod으로 끝내고, 그 결과물(로봇 신원)을 이 패치 빌드로 복사**하는 편이 가장 원만하다.

1. **정식 wire-pod 설치** — [wire-pod 릴리스](https://github.com/kercre123/wire-pod)를 다른 폴더에 두고 실행한다
   (chipper + 웹 UI). 이 단계에서는 이 저장소의 패치 빌드를 쓰지 않는다.
2. **로봇 인증 완료** — 웹 UI(`http://localhost:8080`)에서 Vector 온보딩을 끝까지 진행한다.
   이때 로봇 ESN 기준으로 `certs/`(로봇별 인증서)와 `jdocs/`(인증·설정 데이터)가 생성된다.
3. **인증 산출물 복사** — 두 폴더를 이 패치 빌드의 같은 위치로 그대로 복사한다.
   chipper는 CWD 기준 `./jdocs`, `../certs`를 보므로, 실행 폴더 구조를 정식 빌드와 같게 맞추면 된다.
   ```
   <정식 wire-pod>\chipper\jdocs\   ->   <패치 빌드>\chipper\jdocs\
   <정식 wire-pod>\certs\           ->   <패치 빌드>\certs\
   ```
4. **정식 wire-pod 언인스톨** — 복사가 끝나면 정식 빌드는 서비스 중지 후 **언인스톨(폴더 제거)하는 것이 가장 깔끔하다**.
   :443과 mDNS를 두 빌드가 동시에 잡으면 충돌하고, 어차피 이 패치 빌드가 같은 역할을 대신한다.
5. **패치 빌드 실행·확인** — `VectorPod.exe` 실행 → 로봇이 재온보딩 없이 접속하면 성공이다.
   `apiConfig.pastinitialsetup`이 유지되므로 재부팅 후에도 온보딩을 다시 타지 않는다.

> `certs/`·`jdocs/`는 **로봇 개체의 신원**이다. 백업은 하되 공유·배포하지 말 것.
> 인증을 다시 해야 할 때는 위 1~2단계부터 그대로 반복하면 된다.

## 포함하지 않는 것
- `certs/`, `jdocs/`, `vosk/` — 로봇별 신원·인증 데이터라 로컬 생성/다운로드.
- 페르소나(Knowledge Graph 프롬프트) — 사용자 로컬 설정.
- 빌드 산출물(`VectorPod.exe`, `chipper.exe`), venv, Go 모듈 캐시.

## 빌드
`docs/BUILD_DEPS.txt` 참고 — Go 1.27.4 + MSYS2 mingw64 GCC(CGO 필수) + `rsrc`(매니페스트).
`chipper-src.zip` 안에서 `wire-pod/chipper`로 들어가 빌드한다.

## 함정
- **인증을 패치 빌드로 시도하지 말 것** — 위 "인증은 정식 wire-pod으로" 절차를 따른다.
  정식 wire-pod으로 온보딩을 끝낸 뒤 `certs/`·`jdocs/`만 복사하고 정식 빌드는 언인스톨한다.
  패치 빌드로 온보딩을 밀면 로봇 승인·인증서 발급 단계에서 꼬이기 쉽다.
- chipper는 **자기 폴더를 CWD**로 해야 한다(`./jdocs`, `../certs`, `./vosk` 상대경로).
- 설치 폴더를 옮기면 인증서 경로·방화벽/VPN 예외를 다시 잡아야 한다.
- 같은 네트워크에서 pod 두 개를 동시에 띄우면 mDNS·:443이 충돌한다.

---

# 🇬🇧 English

Reviving an **Anki Vector** (2019 hardware, dead cloud) as a Korean-speaking desktop companion.

Two layers:

| Layer | What | Language |
|---|---|---|
| `tray/` | `VectorPod` — tray launcher: own HTTPS :443 for the robot, mDNS advertising, certificate handling, settings window (:8099), supervises chipper | Go |
| `chipper/chipper-src.zip` | patched [wire-pod](https://github.com/kercre123/wire-pod) **chipper** server (fork of v1.2.18 / `11e7b22`) with the Korean fixes below | Go |

`bridge/vector_capture_proxy.py` is an optional Python helper that captures Vector's audio stream
for debugging the STT path.

### Korean patches carried in `chipper-src.zip`

1. **Intent language** — intent graph matches `ko-KR` keyphrases (2+ characters) instead of en-US only.
2. **External STT language** — `preqs/server.go` forces the wire-pod "external STT" request language to
   `en-US` because the local STT service auto-detects anyway; without this the robot sends `ko-KR`
   and the third-party path rejects it.
3. **`kgsim.go` — no-response fix** — when a Korean reply does not end with a period, chipper answered
   `no response` (upstream splits on `.`). The patch falls back to the last line / EOF.
4. **Auth check on `apiConfig.pastinitialsetup`** — required or the robot re-runs onboarding after reboot.

> Only the patch matters: the zip is a full source tree so it can be rebuilt standalone.

### Setup

```
VectorPod.exe            # double-click, accept UAC (admin manifest: needs :443)
  tray -> 설정 (접속 경로)  -> http://127.0.0.1:8099
      TTS    http://<GPU2080>:8791/v1/audio/speech
      TTS-스 http://<GPU2080>:8791/v1/audio/speech_stream
      STT    http://<GPU2080>:8792/transcribe
      LLM    http://<BC250>:8778/vector/v1
  tray -> 웹 UI (http://localhost:8080) -> Knowledge Graph   # persona lives HERE, locally
```

`config/settings.example.json` shows the shape. The live `settings.json` is created on first run.

### Authentication: use the official wire-pod first (recommended)

Driving onboarding through the patched build tends to snag on the auth step (robot approval +
certificate issuance). The path of least resistance is: **authenticate with the official wire-pod,
then copy the resulting identity into this patched build.**

1. **Install the official wire-pod** — run a [wire-pod release](https://github.com/kercre123/wire-pod)
   (chipper + web UI) from a separate folder. Do not use this repository's patched build yet.
2. **Finish robot authentication** — complete Vector onboarding in the web UI (`http://localhost:8080`).
   This creates `certs/` (per-robot certificates) and `jdocs/` (authorization/config data) keyed to the robot ESN.
3. **Copy the auth artifacts** into the patched build at the same relative positions
   (chipper resolves `./jdocs` and `../certs` relative to its CWD):
   ```
   <official wire-pod>\chipper\jdocs\   ->   <patched build>\chipper\jdocs\
   <official wire-pod>\certs\           ->   <patched build>\certs\
   ```
4. **Uninstall the official wire-pod** — stop its service and remove the folder; that is the cleanest end state.
   Two builds competing for :443 and mDNS will collide, and the patched build replaces it anyway.
5. **Run the patched build** — start `VectorPod.exe`; if the robot connects without re-onboarding, it worked.
   `apiConfig.pastinitialsetup` keeps it from re-running onboarding after a reboot.

> `certs/` and `jdocs/` are **the robot's identity**. Back them up, never publish or share them.
> To re-authenticate later, just repeat steps 1–2.

### Not included (deliberately)

- `certs/`, `jdocs/`, `vosk/` models — generated/downloaded locally; they carry per-robot identity.
- Persona / knowledge-graph prompt — user-local configuration.
- Built binaries (`VectorPod.exe`, `wire-pod/chipper/chipper.exe`), venvs, Go module cache.

### Build

See [`docs/BUILD_DEPS.txt`](docs/BUILD_DEPS.txt): Go 1.27.4 + MSYS2 mingw64 GCC (CGO on) +
`rsrc` for the manifest. `chipper-src.zip` contains its own `go.mod`; build inside `wire-pod/chipper`.

### Pitfalls

- **Never authenticate with the patched build** — follow the *Authentication* section above: finish
  onboarding on the official wire-pod, copy `certs/` and `jdocs/`, then uninstall it. Pushing onboarding
  through the patched build tends to fail at the robot-approval / certificate step.
- chipper must run with its own directory as CWD (`./jdocs`, `../certs`, `./vosk` are relative paths).
- Moving the install folder invalidates the certificate paths and the VPN/firewall exceptions.
- Two pods on the same network collide on :443 and mDNS.

### Related repositories
- [`local-voice-server`](https://github.com/keunseoksong/local-voice-server) — TTS `:8791` / STT `:8792`
- [`local-voice-assistant`](https://github.com/keunseoksong/local-voice-assistant) — LLM bridge `:8778` (`/vector/v1`)

Models/links: [`docs/MODELS.md`](docs/MODELS.md) · Agent guide: [`docs/AGENT.md`](docs/AGENT.md)

---

# License / 라이선스

- **Our code**: MIT — see [`LICENSE`](LICENSE).
- **Third-party components** (bundled source, runtime deps, fonts, models): see
  [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md). Each part keeps its own license; nothing here is
  GPL/AGPL, so MIT + Apache-2.0 + OFL components combine without copyleft conflict.
- **Models are not distributed** — download links only (`docs/MODELS.md`). Model licenses (Apache-2.0 for
  Qwen3-TTS, MIT for Whisper weights) apply to whoever downloads them.

자체 코드는 MIT, 서드파티는 각자의 라이선스를 따릅니다(고지는 `THIRD_PARTY_NOTICES.md`).
모델 가중치는 저장소에 포함하지 않고 링크만 제공합니다 — 가중치 라이선스는 내려받는 사람에게 적용됩니다.
