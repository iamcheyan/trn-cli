#!/usr/bin/env python3
"""Run the fixed four-model CPU translation comparison and save raw evidence."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import time

MODELS = ("gemma-4b", "gemma-12b", "nllb-600m", "nllb-1.3b")

def linux_processes():
    result = []
    for entry in Path("/proc").iterdir():
        if not entry.name.isdigit():
            continue
        try:
            raw = (entry / "stat").read_text()
            tail = raw[raw.rfind(")") + 2:].split()
            ppid, pgrp, rss_pages = int(tail[1]), int(tail[2]), int(tail[21])
            cmdline = (entry / "cmdline").read_bytes().replace(b"\0", b" ").decode(errors="replace")
            environ = (entry / "environ").read_bytes()
            result.append((int(entry.name), ppid, pgrp, rss_pages * os.sysconf("SC_PAGE_SIZE"), cmdline, environ))
        except (OSError, ValueError, IndexError):
            continue
    return result

def sample_rss(rows, cli_pgid, binary_name, model, port):
    included = {pid for pid, _, group, _, _, _ in rows if group == cli_pgid}
    model_paths = {"gemma-4b": "fast/translategemma-4b-it-Q4_K_M.gguf", "gemma-12b": "quality/translategemma-12b-it-Q4_K_M.gguf"}
    for pid, _, group, _, cmd, _ in rows:
        if "llama-server" in cmd and model_paths.get(model, "\0") in cmd:
            included.add(pid)
    services = [pid for pid, _, _, _, cmd, env in rows
                if f"{binary_name} serve --model {model}" in cmd and
                (f"TRN_PORT={port}".encode() in env or (port == 47831 and b"TRN_PORT=" not in env))]
    by_parent = {}
    for pid, parent, _, _, _, _ in rows:
        by_parent.setdefault(parent, []).append(pid)
    pending = list(services)
    included.update(services)
    while pending:
        parent = pending.pop()
        for child in by_parent.get(parent, []):
            if child not in included:
                included.add(child)
                pending.append(child)
    return sum(rss for pid, _, _, rss, _, _ in rows if pid in included)

def running_llama_port(model):
    paths = {"gemma-4b": "fast/translategemma-4b-it-Q4_K_M.gguf", "gemma-12b": "quality/translategemma-12b-it-Q4_K_M.gguf"}
    for _, _, _, _, command, _ in linux_processes():
        args = command.split()
        if "llama-server" in command and paths.get(model, "\0") in command and "--port" in args:
            return args[args.index("--port") + 1]
    return None

def run_case(binary, binary_name, root, model, case, port):
    config = root / "config" / "trn" / "config.json"
    config.parent.mkdir(parents=True, exist_ok=True)
    config.write_text(json.dumps({"model": model}))
    source = root / "inputs" / f"{case['id']}.txt"
    output = root / "outputs" / model / f"{case['id']}.txt"
    output.parent.mkdir(parents=True, exist_ok=True)
    source.parent.mkdir(parents=True, exist_ok=True)
    source.write_text(case["text"])
    env = os.environ.copy()
    paths = {"gemma-4b": "fast/translategemma-4b-it-Q4_K_M.gguf", "gemma-12b": "quality/translategemma-12b-it-Q4_K_M.gguf", "nllb-600m": "nllb-600m", "nllb-1.3b": "nllb-1.3b"}
    env.update({"XDG_CONFIG_HOME": str(root / "config"), "TRN_PORT": str(port)})
    if model.startswith("gemma-"):
        llama_port = running_llama_port(model)
        if llama_port:
            env["TRN_LLAMA_PORT"] = llama_port
    if model.startswith("nllb-"):
        env["TRN_MODEL_PATH"] = str(Path.home() / ".cache/trn/models" / paths[model])
    command = [binary, "--from", case["source_lang"], "-t", case["target_lang"], "--no-kana", "--file", str(source)]
    output_stream = output.open("w")
    proc = subprocess.Popen(command, env=env, stdout=output_stream, stderr=subprocess.PIPE, text=True, start_new_session=True)
    pgid = os.getpgid(proc.pid)
    peak = 0
    started = time.monotonic()
    errors = []
    while proc.poll() is None:
        rows = linux_processes()
        peak = max(peak, sample_rss(rows, pgid, binary_name, model, port))
        time.sleep(0.25)
    stderr = proc.stderr.read()
    output_stream.close()
    elapsed = time.monotonic() - started
    if proc.returncode:
        errors.append(stderr)
    result = {"model": model, "case": case["id"], "seconds": round(elapsed, 3),
              "peak_group_rss_bytes": peak, "exit": proc.returncode,
              "output_file": str(output.relative_to(root)), "stderr": stderr}
    with (root / "results.jsonl").open("a") as stream:
        stream.write(json.dumps(result, ensure_ascii=False) + "\n")
    print(f"{model} / {case['id']}: {elapsed:.2f}s, peak process-group RSS {peak / 2**30:.2f} GiB, exit {proc.returncode}", flush=True)
    if errors:
        raise RuntimeError(errors[0])
    return result

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", default="/tmp/trn-bench")
    parser.add_argument("--root", type=Path, default=Path("/tmp/trn-model-bench"))
    parser.add_argument("--inputs", type=Path, default=Path(__file__).with_name("four-model-inputs.json"))
    parser.add_argument("--models", nargs="*", choices=MODELS, default=list(MODELS))
    parser.add_argument("--port", type=int, default=47832)
    args = parser.parse_args()
    cases = json.loads(args.inputs.read_text())["cases"]
    for model in args.models:
        port = 47831 if model == "gemma-4b" else args.port
        for case in cases:
            run_case(args.binary, Path(args.binary).name, args.root, model, case, port)

if __name__ == "__main__":
    main()
