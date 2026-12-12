# AGENT.md — orientation for an AI agent

## Shape
```
VectorPod.exe  (tray, Go, admin manifest)
  |- serves HTTPS :443 for the robot (cert from ../certs, jdocs auth)
  |- mDNS advertises the pod
  |- spawns  wire-pod/chipper/chipper.exe  (Go, patched)
  |     - AGI/behavior/intent -> intent graph (ko-KR keyphrases)
  |     - speech           -> STT  http://<GPU2080>:8792/transcribe
  |     - replies          -> LLM  http://<BC250>:8778/vector/v1
  |     - voice out        -> TTS  http://<GPU2080>:8791/v1/audio/speech[_stream]
  |- settings GUI :8099 writes settings.json, restarts chipper
  '- web UI :8080 (knowledge graph / persona) — user-local
```

## Files
```
tray/main.go            all tray logic: manifest boot, cert copy, mDNS, chipper spawn, settings page
tray/rsrc.syso          compiled manifest+icon (regenerate with rsrc)
chipper/chipper-src.zip full patched chipper source (build inside: wire-pod/chipper)
bridge/vector_capture_proxy.py  debug capture of the robot audio stream
config/settings.example.json    endpoint shape
docs/BUILD_DEPS.txt             toolchain + Go module list (measured)
docs/legacy/README_original.txt original Korean package notes
```

## CWD contract (breaks easily)
chipper must run with its own directory as CWD and expects `./jdocs`, `../certs`, `./vosk`.
Moving the install folder invalidates the VPN/permission exception and the certificate paths.

## Verification without touching the robot
- `curl -s http://<GPU2080>:8791/health` and `:8792/health` before blaming chipper.
- chipper log: `logs/chipper.log`; tray log: `logs/tray.log`.
- If the robot answers "no response", check: reply ends with `.` (patch ③), intent language (patch ①),
  and external STT language (patch ②).

## Do not
- Do not commit `certs/`, `jdocs/`, `vosk/`, `settings.json`, `escapepod_ip.txt`.
- Do not run two pods on one network (mDNS + :443 conflict).
