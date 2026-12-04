#!/usr/bin/env python3
"""Run the canonical 13 model samples on macOS without touching the user's active trn configuration."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import time

MODELS = ("gemma-4b", "gemma-12b", "nllb-600m", "nllb-1.3b")
MODEL_PATHS = {
    "gemma-4b": "fast/translategemma-4b-it-Q4_K_M.gguf",
    "gemma-12b": "quality/translategemma-12b-it-Q4_K_M.gguf",
    "nllb-600m": "nllb-600m",
    "nllb-1.3b": "nllb-1.3b",
}


def process_snapshot():
    text = subprocess.run(["ps", "-axo", "pid=,ppid=,rss=,comm="], check=True,
                         capture_output=True, text=True).stdout
    rows = {}
    for line in text.splitlines():
        parts = line.strip().split(None, 3)
        if len(parts) >= 3:
            try:
                rows[int(parts[0])] = {"ppid": int(parts[1]), "rss": int(parts[2]) * 1024,
                                       "comm": parts[3] if len(parts) == 4 else ""}
            except ValueError:
                continue
    return rows


def descendant_pids(rows, root):
    found = {root}
    pending = [root]
    while pending:
        parent = pending.pop()
        for pid, row in rows.items():
            if row["ppid"] == parent and pid not in found:
                found.add(pid)
                pending.append(pid)
    return found


def llama_pids(state_file):
    try:
        state = json.loads(state_file.read_text())
        port = int(state.get("llamaPort", 0))
    except (OSError, ValueError, json.JSONDecodeError):
        return set()
    if not port:
        return set()
    result = subprocess.run(["lsof", "-nP", f"-iTCP:{port}", "-sTCP:LISTEN", "-t"],
                            capture_output=True, text=True)
    return {int(p) for p in result.stdout.split() if p.isdigit()}


def run_case(args, model, case, model_path, python_path):
    root = args.root
    config = root / "config"
    cache = root / "cache"
    config_dir = config / "trn"
    config_dir.mkdir(parents=True, exist_ok=True)
    cache.mkdir(parents=True, exist_ok=True)
    (config_dir / "config.json").write_text(json.dumps({"model": model}))
    source = root / "inputs" / f"{case['id']}.txt"
    output = root / "outputs" / model / f"{case['id']}.txt"
    source.parent.mkdir(parents=True, exist_ok=True)
    output.parent.mkdir(parents=True, exist_ok=True)
    source.write_text(case["text"])
    env = os.environ.copy()
    env.update({"XDG_CONFIG_HOME": str(config), "XDG_CACHE_HOME": str(cache),
                "TRN_PORT": str(args.port), "TRN_MODEL_PATH": str(model_path)})
    if model.startswith("gemma-"):
        env["TRN_LLAMA_SERVER"] = str(args.llama_server)
    else:
        env["TRN_PYTHON"] = str(python_path)
    command = [str(args.binary), "--from", case["source_lang"], "-t", case["target_lang"],
               "--no-kana", "--file", str(source)]
    with output.open("w") as out:
        proc = subprocess.Popen(command, env=env, stdout=out, stderr=subprocess.PIPE,
                                text=True, start_new_session=True)
        peak = 0
        started = time.monotonic()
        while proc.poll() is None:
            rows = process_snapshot()
            pids = descendant_pids(rows, proc.pid)
            if model.startswith("gemma-"):
                try:
                    state = json.loads((cache / "trn" / "server.json").read_text())
                    api_pid = int(state.get("pid", 0))
                    if api_pid:
                        pids.update(descendant_pids(rows, api_pid))
                    pids.update(llama_pids(cache / "trn" / "server.json"))
                except (OSError, ValueError, json.JSONDecodeError):
                    pass
            peak = max(peak, sum(rows[pid]["rss"] for pid in pids if pid in rows))
            time.sleep(0.25)
        stderr = proc.stderr.read()
    elapsed = time.monotonic() - started
    translated = "\n".join(line for line in output.read_text().splitlines()
                           if not line.startswith("本地翻译服务："))
    result = {"model": model, "case": case["id"], "seconds": round(elapsed, 3),
              "peakRSSGiB": round(peak / 2**30, 3), "exit": proc.returncode,
              "stderr": stderr, "output": translated.strip()}
    with (root / "results.jsonl").open("a") as f:
        f.write(json.dumps(result, ensure_ascii=False) + "\n")
    print(f"{model} {case['id']}: {elapsed:.2f}s, peak RSS {peak / 2**30:.2f} GiB, exit {proc.returncode}", flush=True)
    if proc.returncode:
        raise RuntimeError(stderr)
    return result


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--binary", type=Path, default=Path.home() / ".local/bin/trn")
    p.add_argument("--models-root", type=Path, default=Path.home() / ".cache/trn/models")
    p.add_argument("--python", type=Path, default=Path.home() / ".cache/trn/runtime/nllb-python-3.12.16-20261201/darwin-arm64/python/bin/python3.12")
    p.add_argument("--llama-server", type=Path, default=Path.home() / ".cache/trn/runtime/b12855/darwin-arm64/llama-b12855/llama-server")
    p.add_argument("--inputs", type=Path, default=Path(__file__).with_name("four-model-inputs.json"))
    p.add_argument("--root", type=Path, default=Path("/tmp/trn-macos-model-test"))
    p.add_argument("--models", nargs="*", choices=MODELS, default=list(MODELS))
    p.add_argument("--port", type=int, default=47832)
    args = p.parse_args()
    cases = json.loads(args.inputs.read_text())["cases"]
    for model in args.models:
        model_path = args.models_root / MODEL_PATHS[model]
        if not model_path.exists():
            raise SystemExit(f"cached model missing: {model}")
        for case in cases:
            run_case(args, model, case, model_path, args.python)
        if model.startswith("gemma-"):
            env = os.environ.copy()
            env.update({"XDG_CONFIG_HOME": str(args.root / "config"), "XDG_CACHE_HOME": str(args.root / "cache"), "TRN_PORT": str(args.port)})
            subprocess.run([str(args.binary), "stop"], env=env, capture_output=True, text=True)

if __name__ == "__main__":
    main()
