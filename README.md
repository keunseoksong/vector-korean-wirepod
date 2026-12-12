# vector-korean-wirepod

Reviving an **Anki Vector** (2019 hardware, dead cloud) as a Korean-speaking desktop companion.

Two layers:

| Layer | What | Language |
|---|---|---|
| `tray/` | `VectorPod` — tray launcher: own HTTPS :443 for the robot, mDNS advertising, certificate handling, settings window (:8099), supervises chipper | Go |
| `chipper/chipper-src.zip` | patched [wire-pod](https://github.com/kercre123/wire-pod) **chipper** server (fork of v1.2.18 / `11e7b22`) with the Korean fixes below | Go |

`bridge/vector_capture_proxy.py` is an optional Python helper that captures Vector's audio stream
for debugging the STT path.

## Korean patches carried in `chipper-src.zip`

1. **Intent language** — intent graph matches `ko-KR` keyphrases (2+ characters) instead of en-US only.
2. **External STT language** — `preqs/server.go` forces the wire-pod "external STT" request language to
   `en-US` because the local STT service auto-detects anyway; without this the robot sends `ko-KR`
   and the third-party path rejects it.
3. **`kgsim.go` — no-response fix** — when a Korean reply does not end with a period, chipper answered
   `no response` (upstream splits on `.`). The patch falls back to the last line / EOF.
4. **Auth check on `apiConfig.pastinitialsetup`** — required or the robot re-runs onboarding after reboot.

> Only the patch matters: the zip is a full source tree so it can be rebuilt standalone.

## Setup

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

## Not included (deliberately)

- `certs/`, `jdocs/`, `vosk/` models — generated/downloaded locally; they carry per-robot identity.
- Persona / knowledge-graph prompt — user-local configuration.
- Built binaries (`VectorPod.exe`, `wire-pod/chipper/chipper.exe`), venvs, Go module cache.

## Build

See [`docs/BUILD_DEPS.txt`](docs/BUILD_DEPS.txt): Go 1.27.4 + MSYS2 mingw64 GCC (CGO on) +
`rsrc` for the manifest. `chipper-src.zip` contains its own `go.mod`; build inside `wire-pod/chipper`.

## Related repositories
- [`local-voice-server`](https://github.com/keunseoksong/local-voice-server) — TTS `:8791` / STT `:8792`
- [`local-voice-assistant`](https://github.com/keunseoksong/local-voice-assistant) — LLM bridge `:8778` (`/vector/v1`)

Models/links: [`docs/MODELS.md`](docs/MODELS.md) · Agent guide: [`docs/AGENT.md`](docs/AGENT.md)
