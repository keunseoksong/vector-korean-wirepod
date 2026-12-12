#!/home/<USER>/.hermes/hermes-agent/venv/bin/python3
"""Vector(chipper) → koboldcpp 요청 캡처 프록시.

8781 로 들어온 OpenAI 호환 요청을 **그대로** 5001 로 중계하고, 요청 본문(JSON)을
파일로 저장한다. 응답은 SSE 포함 바이트 그대로 흘려보내므로 chipper 동작은 변하지 않는다.

용도: chipper 가 LLM 에 보내는 system/user/assistant 구성과 로봇 커맨드 프롬프트 전문 확인.
"""
from __future__ import annotations

import datetime as dt
import json
import os

from aiohttp import web, ClientSession

UPSTREAM = "http://127.0.0.1:5001"
OUT = os.path.expanduser("~/.hermes/cache/scratch/vector_capture")
MAX_SAVED = 40


def _save(body: dict) -> None:
    os.makedirs(OUT, exist_ok=True)
    stamp = dt.datetime.now().strftime("%Y%m%d_%H%M%S_%f")[:-3]
    path = os.path.join(OUT, f"req_{stamp}.json")
    with open(path, "w", encoding="utf-8") as f:
        json.dump(body, f, ensure_ascii=False, indent=1)
    # 오래된 파일 정리
    files = sorted(f for f in os.listdir(OUT) if f.startswith("req_"))
    for old in files[:-MAX_SAVED]:
        try:
            os.remove(os.path.join(OUT, old))
        except OSError:
            pass


async def handle(request: web.Request) -> web.StreamResponse:
    raw = await request.read()
    ctype = request.headers.get("Content-Type", "")
    try:
        body = json.loads(raw.decode("utf-8"))
        if isinstance(body, dict):
            _save(body)
            msgs = body.get("messages") or []
            print(f"CAPTURE path={request.path} stream={body.get('stream')} "
                  f"model={body.get('model')!r} n_msgs={len(msgs)} "
                  f"roles={[m.get('role') for m in msgs if isinstance(m, dict)]}",
                  flush=True)
    except (UnicodeDecodeError, json.JSONDecodeError):
        pass

    headers = {k: v for k, v in request.headers.items()
               if k.lower() not in ("host", "content-length", "connection")}
    url = UPSTREAM + request.path_qs
    async with ClientSession(timeout=None) as cs:
        async with cs.request(request.method, url, headers=headers, data=raw or None) as r:
            out = web.StreamResponse(status=r.status, headers={
                "Content-Type": r.headers.get("Content-Type", "application/json")})
            await out.prepare(request)
            async for chunk in r.content.iter_any():
                await out.write(chunk)
            await out.write_eof()
    return out


async def main() -> None:
    app = web.Application(client_max_size=16 * 1024 * 1024)
    app.router.add_route("*", "/{tail:.*}", handle)
    runner = web.AppRunner(app)
    await runner.setup()
    site = web.TCPSite(runner, "<BC250>", 8781)
    await site.start()
    print("vector-capture proxy on http://<BC250>:8781 -> 127.0.0.1:5001", flush=True)
    while True:
        await __import__("asyncio").sleep(3600)


if __name__ == "__main__":
    import asyncio
    asyncio.run(main())
