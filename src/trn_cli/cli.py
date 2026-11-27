from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

from . import __version__
from .kana import add_kana_readings
from .models import MODEL_SPECS, ensure_model, model_is_present, model_path, remove_model, selected_model

HOST = "127.0.0.1"
PORT = int(os.environ.get("TRN_PORT", "47831"))
BASE_URL = f"http://{HOST}:{PORT}"


def _request(path: str, payload: dict[str, object] | None = None, timeout: float = 3600) -> dict[str, object] | None:
    data = None if payload is None else json.dumps(payload, ensure_ascii=False).encode("utf-8")
    request = urllib.request.Request(
        BASE_URL + path,
        data=data,
        headers={"Content-Type": "application/json"} if data is not None else {},
    )
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            return json.loads(response.read())
    except urllib.error.HTTPError as exc:
        try:
            value = json.loads(exc.read())
            raise RuntimeError(str(value.get("error", exc))) from exc
        except json.JSONDecodeError:
            raise RuntimeError(f"本地翻译服务返回 HTTP {exc.code}") from exc
    except (urllib.error.URLError, TimeoutError, ConnectionResetError, ConnectionAbortedError):
        return None


def _stop_server() -> None:
    if _request("/health", timeout=1) is not None:
        _request("/shutdown", {}, timeout=3)
        for _ in range(40):
            if _request("/health", timeout=0.5) is None:
                return
            time.sleep(0.1)


def _start_server(model: str) -> bool:
    health = _request("/health", timeout=1)
    if health and health.get("model") == model:
        return False
    if health:
        _stop_server()
    ensure_model(model)
    env = os.environ.copy()
    env["TRN_MODEL"] = model
    process = subprocess.Popen(
        [sys.executable, "-m", "trn_cli.server"],
        stdin=subprocess.DEVNULL,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
        env=env,
        start_new_session=(os.name != "nt"),
        creationflags=(
            getattr(subprocess, "CREATE_NEW_PROCESS_GROUP", 0)
            | getattr(subprocess, "DETACHED_PROCESS", 0)
            if os.name == "nt"
            else 0
        ),
    )
    for _ in range(240):
        if process.poll() is not None:
            raise RuntimeError("本地模型服务启动失败；检查 Python 环境和 llama-cpp-python 安装。")
        health = _request("/health", timeout=1)
        if health and health.get("model") == model:
            return True
        time.sleep(0.5)
    process.terminate()
    raise RuntimeError("等待本地模型载入超时。")


def _management(command: str, model: str) -> int:
    if command == "start":
        started = _start_server(model)
        print(f"本地翻译服务已{'启动' if started else '在运行'}（{MODEL_SPECS[model]['name']}）。")
        return 0
    if command == "stop":
        if _request("/health", timeout=1) is None:
            print("本地翻译服务未运行。")
            return 0
        _stop_server()
        print("本地翻译服务已停止，模型已从内存卸载。")
        return 0
    if command == "status":
        health = _request("/health", timeout=1)
        if health:
            print(f"本地翻译服务正在运行（{MODEL_SPECS[health['model']]['name']}）。")
        else:
            print("本地翻译服务未运行。")
        return 0
    if command == "models":
        for key, spec in MODEL_SPECS.items():
            if spec["backend"] == "m2m100":
                size = sum(item["size"] for item in spec["files"].values())
            else:
                size = spec["size"]
            state = "文件已下载；首次载入时会校验" if model_is_present(key) else "尚未下载"
            print(f"{key}: {spec['name']} — {state}")
            print(f"  权重约 {size / 1e9:.2f} GB · {model_path(key)}")
        print("quality/fast 使用 Google Gemma Terms；small 使用 M2M100 的 MIT 许可。")
        return 0
    if command == "download":
        print(f"模型已就绪：{ensure_model(model)}")
        return 0
    if command == "remove":
        _stop_server()
        if remove_model(model):
            print(f"{MODEL_SPECS[model]['name']} 模型文件已删除。")
        else:
            print("所选模型没有已下载的文件。")
        return 0
    return 2


def _parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="trn",
        description="离线中日英翻译。首次运行下载模型；翻译文本只发给本机回环服务。",
    )
    parser.add_argument("-t", "--to", choices=("zh", "ja", "en"), help="目标语言")
    parser.add_argument("--from", dest="source", choices=("zh", "ja", "en"), help="源语言；默认自动判断")
    parser.add_argument("--file", type=Path, help="从文件读取 UTF-8 文本")
    profile = parser.add_mutually_exclusive_group()
    profile.add_argument("--fast", action="store_true", help="使用 TranslateGemma 4B 平衡档（默认）")
    profile.add_argument("--quality", action="store_true", help="使用 TranslateGemma 12B 质量档")
    profile.add_argument("--small", action="store_true", help="使用 M2M100 418M 低内存草译档")
    kana = parser.add_mutually_exclusive_group()
    kana.add_argument("--inline-kana", dest="kana_mode", action="store_const", const="inline",
                      help="日语译文在汉字后用括号标注假名（默认）")
    kana.add_argument("--line-kana", dest="kana_mode", action="store_const", const="line",
                      help="在日语译文下方另起一行标注假名")
    kana.add_argument("--no-kana", dest="kana_mode", action="store_const", const="none",
                      help="翻译成日语时不标注假名")
    parser.set_defaults(kana_mode="inline")
    parser.add_argument("--stats", action="store_true", help="在标准错误输出模型档位与分块数量")
    parser.add_argument("--version", action="version", version=f"trn {__version__}")
    parser.add_argument("text", nargs="*", help="待翻译文本；省略时从标准输入读取")
    return parser


def main() -> int:
    commands = {"start", "stop", "status", "models", "download", "remove"}
    if len(sys.argv) > 1 and sys.argv[1] in commands:
        command = sys.argv[1]
        model = (
            "small" if "--small" in sys.argv[2:]
            else "fast" if "--fast" in sys.argv[2:]
            else "quality" if "--quality" in sys.argv[2:]
            else selected_model()
        )
        try:
            return _management(command, model)
        except Exception as exc:
            print(f"错误：{exc}", file=sys.stderr)
            return 1

    args = _parser().parse_args()
    if args.to is None:
        _parser().error("请用 -t/--to 指定目标语言（zh、ja、en）")
    try:
        if args.file:
            text = args.file.read_text(encoding="utf-8")
        elif args.text:
            text = " ".join(args.text)
        elif not sys.stdin.isatty():
            text = sys.stdin.read()
        else:
            text = input("文本：")
        if not text.strip():
            raise ValueError("输入文本为空")
        model = "small" if args.small else "fast" if args.fast else "quality" if args.quality else selected_model()
        _start_server(model)
        response = _request(
            "/translate",
            {"text": text, "source": args.source, "target": args.to},
        )
        if response is None:
            raise RuntimeError("本地翻译服务未响应")
        translation = response["translation"]
        if args.to == "ja" and args.kana_mode != "none":
            gray = sys.stdout.isatty() and os.environ.get("TERM") != "dumb" and not os.environ.get("NO_COLOR")
            translation = add_kana_readings(translation, gray=gray, inline=args.kana_mode == "inline")
        print(translation)
        if args.stats:
            print(
                f"模型：{MODEL_SPECS[model]['name']}；翻译片段：{response['chunks']}",
                file=sys.stderr,
            )
        if model == "small":
            print("提示：small 是实验性草译档，短句也可能误译语义；重要内容请复核。", file=sys.stderr)
        if response.get("truncations"):
            print("提示：有翻译片段达到输出上限，建议分段提交。", file=sys.stderr)
        return 0
    except (OSError, RuntimeError, ValueError) as exc:
        print(f"错误：{exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
