from __future__ import annotations

import ctypes
import hashlib
import os
import sys
import urllib.request
from pathlib import Path

MODEL_SPECS = {
    "quality": {
        "name": "TranslateGemma 12B Q4_K_M",
        "repo": "bullerwins/translategemma-12b-it-GGUF",
        "revision": "d7d1d8cc4ff53d4bc883ef33eae3894f07833b63",
        "file": "translategemma-12b-it-Q4_K_M.gguf",
        "size": 7_300_793_664,
        "sha256": "9196d728812afbf5efc10b539298585725edc3a4ecc092c22fdde5bbaf41879e",
    },
    "fast": {
        "name": "TranslateGemma 4B Q4_K_M",
        "repo": "bullerwins/translategemma-4b-it-GGUF",
        "revision": "7c938465a870d8624bcfa98a8e4a3510053c19a8",
        "file": "translategemma-4b-it-Q4_K_M.gguf",
        "size": 2_489_909_312,
        "sha256": "7f7357c14abd9da4eb200b38b05da502cd6e10d7e1d403fbc9f78c19f3209b72",
    },
}
QUALITY_MEMORY_THRESHOLD = 24 * 1024**3


def total_memory_bytes() -> int:
    if os.name == "nt":
        class MemoryStatus(ctypes.Structure):
            _fields_ = [
                ("dwLength", ctypes.c_ulong),
                ("dwMemoryLoad", ctypes.c_ulong),
                ("ullTotalPhys", ctypes.c_ulonglong),
                ("ullAvailPhys", ctypes.c_ulonglong),
                ("ullTotalPageFile", ctypes.c_ulonglong),
                ("ullAvailPageFile", ctypes.c_ulonglong),
                ("ullTotalVirtual", ctypes.c_ulonglong),
                ("ullAvailVirtual", ctypes.c_ulonglong),
                ("ullAvailExtendedVirtual", ctypes.c_ulonglong),
            ]

        status = MemoryStatus()
        status.dwLength = ctypes.sizeof(status)
        if ctypes.windll.kernel32.GlobalMemoryStatusEx(ctypes.byref(status)):
            return int(status.ullTotalPhys)
        return 0
    try:
        return int(os.sysconf("SC_PAGE_SIZE") * os.sysconf("SC_PHYS_PAGES"))
    except (AttributeError, OSError, ValueError):
        return 0


def recommended_model() -> str:
    return "quality" if total_memory_bytes() >= QUALITY_MEMORY_THRESHOLD else "fast"


def selected_model() -> str:
    model = os.environ.get("TRN_MODEL") or recommended_model()
    if model not in MODEL_SPECS:
        raise ValueError("TRN_MODEL must be 'quality' or 'fast'")
    return model


def model_path(model: str | None = None) -> Path:
    override = os.environ.get("TRN_MODEL_PATH")
    if override:
        return Path(override).expanduser()
    model = model or selected_model()
    cache = Path(os.environ.get("XDG_CACHE_HOME", Path.home() / ".cache"))
    return cache / "trn" / "models" / MODEL_SPECS[model]["file"]


def _digest(path: Path) -> str:
    sha = hashlib.sha256()
    with path.open("rb") as file:
        for block in iter(lambda: file.read(1024 * 1024), b""):
            sha.update(block)
    return sha.hexdigest()


def ensure_model(model: str | None = None) -> Path:
    model = model or selected_model()
    if model not in MODEL_SPECS:
        raise ValueError("model must be 'quality' or 'fast'")
    spec = MODEL_SPECS[model]
    path = model_path(model)
    if path.is_file() and path.stat().st_size == spec["size"]:
        if _digest(path) == spec["sha256"]:
            return path
        path.unlink()
    path.parent.mkdir(parents=True, exist_ok=True)
    partial = path.with_suffix(path.suffix + ".part")
    offset = partial.stat().st_size if partial.exists() else 0
    if offset >= spec["size"]:
        partial.unlink()
        offset = 0

    url = (
        f"https://huggingface.co/{spec['repo']}/resolve/{spec['revision']}/"
        f"{spec['file']}?download=true"
    )
    headers = {"User-Agent": "trn-cli/0.1.0"}
    if offset:
        headers["Range"] = f"bytes={offset}-"
    request = urllib.request.Request(url, headers=headers)
    try:
        response = urllib.request.urlopen(request, timeout=60)
    except Exception as exc:
        raise RuntimeError(f"模型下载失败：{exc}") from exc

    status = getattr(response, "status", 200)
    append = offset > 0 and status == 206
    if not append:
        offset = 0
    mode = "ab" if append else "wb"
    done = offset
    print(
        f"首次使用需下载 {spec['name']}（约 {spec['size'] / 1e9:.1f} GB）；之后可完全离线运行。",
        file=sys.stderr,
    )
    with response, partial.open(mode) as file:
        while block := response.read(1024 * 1024):
            file.write(block)
            done += len(block)
            percent = min(100, done * 100 // spec["size"])
            print(f"\r下载模型：{percent:3d}%", end="", file=sys.stderr, flush=True)
    print(file=sys.stderr)
    if partial.stat().st_size != spec["size"]:
        raise RuntimeError(
            f"模型文件大小校验失败（{partial.stat().st_size} / {spec['size']} bytes）；"
            f"保留下载进度于 {partial}，再次运行可续传。"
        )
    actual = _digest(partial)
    if actual != spec["sha256"]:
        partial.unlink()
        raise RuntimeError("模型 SHA-256 校验失败，已删除错误文件。")
    partial.replace(path)
    return path
