from __future__ import annotations

import hashlib
import os
import shutil
import ssl
import sys
import urllib.request
from pathlib import Path

MODEL_SPECS = {
    "quality": {
        "name": "TranslateGemma 12B Q4_K_M",
        "backend": "gemma",
        "repo": "bullerwins/translategemma-12b-it-GGUF",
        "revision": "d7d1d8cc4ff53d4bc883ef33eae3894f07833b63",
        "file": "translategemma-12b-it-Q4_K_M.gguf",
        "size": 7_300_793_664,
        "sha256": "9196d728812afbf5efc10b539298585725edc3a4ecc092c22fdde5bbaf41879e",
    },
    "fast": {
        "name": "TranslateGemma 4B Q4_K_M",
        "backend": "gemma",
        "repo": "bullerwins/translategemma-4b-it-GGUF",
        "revision": "7c938465a870d8624bcfa98a8e4a3510053c19a8",
        "file": "translategemma-4b-it-Q4_K_M.gguf",
        "size": 2_489_909_312,
        "sha256": "7f7357c14abd9da4eb200b38b05da502cd6e10d7e1d403fbc9f78c19f3209b72",
    },
    "small": {
        "name": "M2M100 418M CTranslate2 INT8",
        "backend": "m2m100",
        "repo": "JustFrederik/m2m_100_418m_ct2_int8",
        "revision": "1aeed44db4dd61a486bba44acf54c76507082a2c",
        "files": {
            "config.json": {
                "size": 158,
                "sha256": "531f7f8d8bf8b73a1580b73c04b58bf134ac490284f4f7af6c20ad238499ae37",
            },
            "model.bin": {
                "size": 490_667_638,
                "sha256": "6c8ef4e814a02d5947ab80710f93f3d4e776bf4b668ab3bb7996ff050b69d111",
            },
            "shared_vocabulary.txt": {
                "size": 1_159_930,
                "sha256": "bd440aa21b8ca3453fc792a0018a1f3fe68b3464aadddd4d16a4b72f73c86d8c",
            },
            "spm.128k.model": {
                "size": 2_423_393,
                "sha256": "d8f7c76ed2a5e0822be39f0a4f95a55eb19c78f4593ce609e2edbc2aea4d380a",
            },
        },
        "license": "MIT",
    },
}
DEFAULT_MODEL = "fast"


def selected_model() -> str:
    model = os.environ.get("TRN_MODEL") or DEFAULT_MODEL
    if model not in MODEL_SPECS:
        raise ValueError("TRN_MODEL must be 'quality', 'fast', or 'small'")
    return model


def model_path(model: str | None = None) -> Path:
    override = os.environ.get("TRN_MODEL_PATH")
    if override:
        return Path(override).expanduser()
    model = model or selected_model()
    cache = Path(os.environ.get("XDG_CACHE_HOME", Path.home() / ".cache"))
    root = cache / "trn" / "models" / model
    spec = MODEL_SPECS[model]
    return root if spec["backend"] == "m2m100" else root / spec["file"]


def _digest(path: Path) -> str:
    sha = hashlib.sha256()
    with path.open("rb") as file:
        for block in iter(lambda: file.read(1024 * 1024), b""):
            sha.update(block)
    return sha.hexdigest()


def _download_file(url: str, destination: Path, size: int, sha256: str) -> None:
    if destination.is_file() and destination.stat().st_size == size:
        if _digest(destination) == sha256:
            return
        destination.unlink()

    partial = destination.with_suffix(destination.suffix + ".part")
    offset = partial.stat().st_size if partial.exists() else 0
    if offset >= size:
        partial.unlink()
        offset = 0
    headers = {"User-Agent": "trn-cli/0.2.0"}
    if offset:
        headers["Range"] = f"bytes={offset}-"
    try:
        context = ssl.create_default_context()
        # Allow legacy enterprise proxy chains, but still verify trust and hostname.
        context.verify_flags &= ~ssl.VERIFY_X509_STRICT
        response = urllib.request.urlopen(
            urllib.request.Request(url, headers=headers), timeout=60, context=context
        )
    except Exception as exc:
        raise RuntimeError(f"模型下载失败：{exc}") from exc

    status = getattr(response, "status", 200)
    append = offset > 0 and status == 206
    if not append:
        offset = 0
    done = offset
    with response, partial.open("ab" if append else "wb") as file:
        while block := response.read(1024 * 1024):
            file.write(block)
            done += len(block)
            percent = min(100, done * 100 // size)
            print(f"\r下载 {destination.name}：{percent:3d}%", end="", file=sys.stderr, flush=True)
    print(file=sys.stderr)
    if partial.stat().st_size != size:
        raise RuntimeError(
            f"{destination.name} 大小校验失败（{partial.stat().st_size} / {size} bytes）；"
            f"保留进度于 {partial}，再次运行可续传。"
        )
    if _digest(partial) != sha256:
        partial.unlink()
        raise RuntimeError(f"{destination.name} SHA-256 校验失败，已删除错误文件。")
    partial.replace(destination)


def ensure_model(model: str | None = None) -> Path:
    model = model or selected_model()
    if model not in MODEL_SPECS:
        raise ValueError("model must be 'quality', 'fast', or 'small'")
    spec = MODEL_SPECS[model]
    path = model_path(model)
    if spec["backend"] == "m2m100":
        path.mkdir(parents=True, exist_ok=True)
        for filename, metadata in spec["files"].items():
            url = f"https://huggingface.co/{spec['repo']}/resolve/{spec['revision']}/{filename}"
            _download_file(url, path / filename, metadata["size"], metadata["sha256"])
        return path

    path.parent.mkdir(parents=True, exist_ok=True)
    url = (
        f"https://huggingface.co/{spec['repo']}/resolve/{spec['revision']}/"
        f"{spec['file']}?download=true"
    )
    if not path.is_file() or path.stat().st_size != spec["size"] or _digest(path) != spec["sha256"]:
        print(
            f"首次使用需下载 {spec['name']}（约 {spec['size'] / 1e9:.1f} GB）；之后可完全离线运行。",
            file=sys.stderr,
        )
        _download_file(url, path, spec["size"], spec["sha256"])
    return path


def model_is_present(model: str) -> bool:
    spec = MODEL_SPECS[model]
    path = model_path(model)
    if spec["backend"] == "m2m100":
        return path.is_dir() and all(
            (path / filename).is_file() and (path / filename).stat().st_size == metadata["size"]
            for filename, metadata in spec["files"].items()
        )
    return path.is_file() and path.stat().st_size == spec["size"]


def remove_model(model: str) -> bool:
    path = model_path(model)
    if not path.exists():
        return False
    if path.is_dir():
        shutil.rmtree(path)
    else:
        path.unlink()
    return True
