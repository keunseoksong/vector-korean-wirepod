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

## 들어간 패치 5가지
1. **intent 언어** — 의도 그래프가 en-US만 보던 것을 `ko-KR` 키프레이즈(2자 이상)까지 매칭.
2. **외부 STT 언어 강제** — `preqs/server.go`에서 외부 STT 요청 언어를 `en-US`로 고정(로컬 STT가 자동 감지하므로).
3. **`kgsim.go` 무응답 수정** — 한국어 응답이 마침표로 끝나지 않으면 upstream이 `.`로 잘라 `no response`가 되던 문제.
4. **`apiConfig.pastinitialsetup` 인증 유지** — 없으면 재부팅 후 로봇이 온보딩을 다시 탄다.
5. **음악 명령 + 스트리밍** — `kgsim_cmds.go`에 `HandleMusicCommand`/`DoPlayMusic`/`StopMusic` 추가,
   `intent_graph.go`에서 LLM보다 먼저 가로챈다. bc-250 브리지에서 고른 곡을 로봇 스피커로 PCM 스트리밍한다
   (아래 [기능 상세 4](#4-음악-재생-bc-250-브리지-연동)).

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

## 기능 상세

### 1) 음성 대화 (자유 대화)

로봇이 말을 듣고 텍스트로 바꾸면 chipper가 두 갈래로 처리한다.

1. **내장 인텐트 매칭** — 54개의 ko-KR 인텐트 중 하나에 걸리면 로봇이 즉시 자기 동작으로 반응한다(아래 표).
2. **지식/잡담 경로** — 인텐트에 안 걸리면 `kgsim`이 OpenAI 호환 요청을 만들어 **로컬 브리지**
   (`/vector/v1`, `:8778`)로 보내고, 돌아온 문장을 **외부 TTS**(`:8791`)로 합성해 로봇 스피커로 재생한다.
   대화 기록은 **로봇 ESN 단위**로 유지돼서(`Remember`) 같은 로봇과 이어서 말할 수 있다.

음성 인식은 외부 STT(`:8792`, PCM16 16 kHz)를 쓴다. 인터넷 없이 로컬 GPU 박스만으로 한 바퀴가 돈다
(로봇 인증만 로컬에서 끝나면 이후 클라우드가 필요 없다).

> 답변은 **2~3문장**이 적당하다. 로봇 TTS는 문장 단위로 끊어 재생하므로 길면 체감 지연이 커진다.

### 2) 내장 인텐트 54종 (ko-KR)

| 분류 | 예시(발화) |
|---|---|
| 인사·기념일 | "안녕", "좋은 아침", "잘 자", "잘 가", "새해 복 많이 받아" |
| 정보 | 날씨, 현재 시각, **타이머 설정/남은 시간**, 지식 질문("…가 뭐야?") |
| 사진 | "사진 찍어" (`intent_photo_take_extend`) |
| 메시지 | 녹음하기 / 녹음 재생 (`intent_message_recordmessage/playmessage`) |
| 놀이 | 큐브 굴리기·집기·가져오기·찾기, 아무 트릭, 부딪히기(fist bump), 윌리, 숨바꼭질(keep away), **블랙잭(hit/stand)** |
| 표현 | 춤춰, 사랑해, 칭찬, 욕, 사과, "나 봐", 이리 와, 조용히, 닥쳐 |
| 제어 | 볼륨 올리기/내리기/레벨, 앞으로·뒤로·좌회전·우회전·돌아, 잠자기, 충전기, 무음, **눈 색 바꾸기**, 전역 정지, 긍정/부정 |
| 이름 | "내 이름 뭐야", 이름 등록/변경 |

인텐트 데이터는 `chipper/intent-data/ko-KR.json`이고, 영어(en-US, 55개) 대비 **한국어 발화 문형만** 남긴 형태다.

### 3) 사람 얼굴 등록

chipper의 SDK 앱 경로가 로봇의 얼굴 등록 API를 그대로 노출한다 —
`RequestEnrolledNames`(등록된 이름 조회), `UpdateEnrolledFaceByID`(이름 지정·변경), `EraseEnrolledFaceByID`(삭제).
등록해 두면 로봇이 사람을 알아보고 이름으로 반응한다.

### 4) 음악 재생 (bc-250 브리지 연동)

"음악 틀어줘", "노래 틀어줘" 처럼 말하면 **한 곡**이 로봇 스피커로 나온다. 곡 선택은 **bc-250 브리지**가 한다.
내장 인텐트 목록에는 없는 기능이고, `chipper/pkg/wirepod/ttr/kgsim_cmds.go`의 `HandleMusicCommand`가 처리한다.

1. STT 텍스트에 `음악·노래·뮤직·music`이 있고 `그만·꺼줘·중지·정지·멈춰` · `다음`이 없으면 음악 명령으로 판정한다
   (`preqs/intent_graph.go`에서 **LLM보다 먼저** 처리해서 대화 경로로 새지 않게 한다).
2. 요청어(`음악, 노래, 뮤직, 틀어줘, 틀어, 재생, 해줘, 좀`)를 걷어낸 나머지가 검색어가 된다.
   예: "비 오는 날 노래 틀어줘" → `비 오는 날`
3. 이전 스트림을 정리하고(`StopMusic()` + 브리지 `/music/stop`) "잠깐만, 곡 골라볼게."를 먼저 말한다
   (TTS와 음악 스트림이 겹치지 않게).
4. `POST {MUSIC_SERVER}/music/play` `{"query": …}` → 브리지가 후보를 추리고 **LLM이 한 곡**을 고른다
   (`id / title / artist`).
5. `GET /music/stream_pcm/{id}` 를 받아 Vector의 **ExternalAudioStreamPlayback**으로 흘려보낸다 —
   16 kHz · 볼륨 100 · 1024바이트 청크를 32 ms 간격.

- `MUSIC_SERVER` 환경변수로 주소를 바꿀 수 있고, 기본값이 bc-250 브리지다.
- **다음 곡·중단은 음성으로 받지 않는다** — 트레이 메뉴의 `음악 중단`과 브리지 API로만 제어한다(의도적).
- 한 번에 **한 곡**이고, 새 요청이 오면 이전 스트림을 끊고 다시 시작한다.


### 5) 연동 포트

| 포트 | 위치 | 용도 |
|---|---|---|
| 443 | 이 PC | 로봇이 접속하는 pod HTTPS(자체 인증서) |
| 8099 | 이 PC | 트레이 설정 GUI |
| 8080 | 이 PC | chipper 웹 UI(지식 그래프·인격 설정) |
| 8791 / 8792 | GPU 박스 | TTS / STT |
| 8778 | bc-250 | LLM 브리지(`/vector/v1`) |

디버깅: `bridge/vector_capture_proxy.py`로 로봇 오디오 스트림을 잡아 STT 경로를 확인할 수 있다.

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

### Patches carried in `chipper-src.zip`

1. **Intent language** — intent graph matches `ko-KR` keyphrases (2+ characters) instead of en-US only.
2. **External STT language** — `preqs/server.go` forces the wire-pod "external STT" request language to
   `en-US` because the local STT service auto-detects anyway; without this the robot sends `ko-KR`
   and the third-party path rejects it.
3. **`kgsim.go` — no-response fix** — when a Korean reply does not end with a period, chipper answered
   `no response` (upstream splits on `.`). The patch falls back to the last line / EOF.
4. **Auth check on `apiConfig.pastinitialsetup`** — required or the robot re-runs onboarding after reboot.
5. **Music command + streaming** — `HandleMusicCommand` / `DoPlayMusic` / `StopMusic` in `kgsim_cmds.go`, hooked in
   `intent_graph.go` before the LLM; the track chosen by the bc-250 bridge is streamed to the robot speaker
   (see [feature 4](#4-music-playback-bc-250-bridge)).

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

### Feature details

#### 1) Voice conversation (free-form)

When the robot hears speech and chipper has text, it takes one of two paths:

1. **Built-in intent match** — one of 54 ko-KR intents fires and the robot reacts with its own behaviour (table below).
2. **Knowledge / small-talk path** — if no intent matches, `kgsim` builds an OpenAI-compatible request and sends it
   to the **local bridge** (`/vector/v1`, `:8778`); the reply text is synthesised by the **external TTS** (`:8791`)
   and played on the robot speaker. Chat history is kept **per robot ESN** (`Remember`), so you can continue a
   conversation with the same robot.

Speech recognition uses the external STT (`:8792`, PCM16 16 kHz). The whole loop runs on a local GPU box —
no cloud is needed once the robot is authenticated locally.

> Keep replies to **2–3 sentences**: the robot speaks sentence by sentence, so long answers feel slow.

#### 2) 54 built-in intents (ko-KR)

| Group | Examples |
|---|---|
| Greetings / holidays | hello, good morning, good night, goodbye, happy new year |
| Information | weather, current time, **set a timer / time left**, knowledge question ("what is …?") |
| Photo | "take a photo" (`intent_photo_take_extend`) |
| Messages | record a message / play it back (`intent_message_recordmessage/playmessage`) |
| Play | roll / pick up / fetch / find the cube, any trick, fist bump, pop a wheelie, keep away, **blackjack (hit/stand)** |
| Expression | dance, love you, praise, abuse, apologize, look at me, come here, be quiet, shut up |
| Control | volume up/down/level, forward, back up, turn left/right, turn around, sleep, charger, mute, **eye colour**, global stop, yes/no |
| Identity | "what's my name", name enrolment |

The data lives in `chipper/intent-data/ko-KR.json` — the Korean phrasing of the same 55-intent set as en-US.

#### 3) Face enrolment

chipper's SDK-app path exposes the robot's face-enrolment API directly: `RequestEnrolledNames`,
`UpdateEnrolledFaceByID` (assign/rename), `EraseEnrolledFaceByID` (delete). Once enrolled, the robot recognises
people and reacts by name.

#### 4) Music playback (bc-250 bridge)

Say "play some music" and **one song** plays on the robot speaker; the **bc-250 bridge** picks the track.
This is not in the built-in intent list — it is part of the chipper patch (`HandleMusicCommand` in
`chipper/pkg/wirepod/ttr/kgsim_cmds.go`).

1. If the transcript contains `음악 / 노래 / 뮤직 / music` and neither `그만 · 꺼줘 · 중지 · 정지 · 멈춰` nor `다음`,
   it is treated as a music command — checked in `preqs/intent_graph.go` **before the LLM** so it never falls
   through to the chat path.
2. Request words (`음악, 노래, 뮤직, 틀어줘, 틀어, 재생, 해줘, 좀`) are stripped; the remainder becomes the query
   (e.g. "비 오는 날 노래 틀어줘" -> `비 오는 날`).
3. The previous stream is stopped (`StopMusic()` + bridge `/music/stop`) and the robot first says
   "잠깐만, 곡 골라볼게." so speech and music never overlap.
4. `POST {MUSIC_SERVER}/music/play` `{"query": …}` -> the bridge narrows the candidates and the **LLM picks one**
   track (`id / title / artist`).
5. `GET /music/stream_pcm/{id}` is streamed into the robot through **ExternalAudioStreamPlayback** —
   16 kHz, volume 100, 1024-byte chunks every 32 ms.

- `MUSIC_SERVER` overrides the address; the default is the bc-250 bridge.
- **Next / stop are deliberately not voice commands** — they live in the tray menu (`음악 중단`) and the bridge API.
- One song per request; a new request cuts the previous stream.


#### 5) Ports

| Port | Where | Purpose |
|---|---|---|
| 443 | this PC | pod HTTPS the robot connects to (own certificates) |
| 8099 | this PC | tray settings GUI |
| 8080 | this PC | chipper web UI (knowledge graph / persona) |
| 8791 / 8792 | GPU box | TTS / STT |
| 8778 | bc-250 | LLM bridge (`/vector/v1`) |

Debugging: `bridge/vector_capture_proxy.py` captures the robot audio stream so you can inspect the STT path.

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
