# vector-korean-wirepod (한글 요약)

클라우드가 죽은 **Anki Vector**를 로컬 스택으로 되살려 한국어 컴패니언으로 쓰는 프로젝트다.

- `tray/` = **VectorPod**(Go): 로봇용 자체 HTTPS 443, mDNS 광고, 인증서 처리, 설정 GUI(8099), chipper 감독
- `chipper/chipper-src.zip` = 한국어 패치를 넣은 **wire-pod chipper** 포크(v1.2.18 / `11e7b22`)

패치 4가지: ① intent `ko-KR` ② 외부 STT 언어 `en-US` 강제 ③ 마침표 없는 한국어 응답이
`no response`가 되던 `kgsim.go` 처리 ④ `apiConfig.pastinitialsetup` 인증 유지.

**포함하지 않는 것**: `certs/`·`jdocs/`·vosk 모델(로봇별 신원), 페르소나(Knowledge Graph 프롬프트, 사용자 로컬),
빌드 산출물(exe·venv·Go 캐시).

빌드 의존성은 [docs/BUILD_DEPS.txt](docs/BUILD_DEPS.txt) (Go 1.27.4 + MSYS2 mingw64 GCC + rsrc).
