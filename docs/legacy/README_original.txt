Vector wire-pod — 포터블 패키지
========================================
만든 날짜 2026-12-05 · 3540 (Windows 11) · Vector ESN <ESN>

1. 실행
----------------------------------------
   VectorPod.exe 더블클릭 → UAC 창에서 "예"
   (exe 에 관리자 매니페스트가 들어 있어 443 포트를 바로 씁니다. 배치 파일 없음)
   → 트레이에 아이콘이 생기고 chipper 가 함께 뜹니다.

2. 설정 (접속 경로) — 트레이에서
----------------------------------------
   트레이 아이콘 우클릭 → 설정 (접속 경로)... → 브라우저 설정 페이지(127.0.0.1:8099)가 열립니다.
     - TTS 주소            (기본 http://<GPU2080>:8791/v1/audio/speech)
     - TTS 스트리밍 주소   (기본 .../v1/audio/speech_stream)
     - STT 주소            (기본 http://<GPU2080>:8792/transcribe)
     - LLM 엔드포인트      (기본 http://<BC250>:5001/v1)
     - LLM 모델 / API 키
   저장하면 settings.json 에 기록되고 chipper 가 자동 재시작됩니다.

3. 페르소나 — 웹 UI 에서
----------------------------------------
   트레이 → 웹 UI 열기 (http://localhost:8080) → Knowledge Graph
   여기서 성격·말투·이름을 넣습니다. 저장 위치는
   wire-pod\chipper\apiConfig.json 의 knowledge.openai_prompt 이고,
   트레이는 이 값을 건드리지 않습니다(접속 경로만 씀).

4. VPN 예외 등록 (프로그램 단위) — 1개
----------------------------------------
     <이 폴더>\VectorPod.exe
     (chipper 도 같은 이름 VectorPod.exe 로 뜹니다 — 경로는 wire-pod\chipper\)

   예: D:\Ai_Model\Vector_Wire_pod_Portable\VectorPod.exe

   ※ 폴더를 옮기면 경로가 바뀌므로 예외를 다시 등록해야 합니다.

5. 폴더 구조
----------------------------------------
   VectorPod.exe         트레이 앱 (관리자 매니페스트 · chipper 실행 · mDNS · 인증서 · 설정 GUI)
   settings.json         접속 경로 설정 (첫 실행 시 자동 생성)
   escapepod_ip.txt      (선택) mDNS 광고 IP 고정
   logs\chipper.log      chipper 로그
   wire-pod\chipper\     VectorPod.exe + DLL + webroot + intent-data + jdocs + apiConfig.json
   wire-pod\certs\       cert.crt / cert.key / server_config.json (로봇 인증)
   source\tray\          트레이 소스 (build_tray.bat 으로 재빌드)

6. 자주 쓰는 것
----------------------------------------
   웹 UI          : 트레이 → 웹 UI 열기  (http://localhost:8080)
   로그            : 트레이 → 로그 폴더 열기
   IP 바뀌면       : 트레이 → 인증서 재생성 (IP 변경 시) → Vector 재인증
   chipper 재시작  : 트레이 → chipper 재시작

7. 참고
----------------------------------------
   · STT 는 외부 faster-whisper(2080ti)를 쓰므로 vosk 모델은 넣지 않았습니다.
   · 인증서는 wire-pod\certs 에 저장됩니다(백업 시 함께 복사).
   · 같은 폴더를 다른 PC에 통째로 복사해도 동작합니다(경로 상대).
