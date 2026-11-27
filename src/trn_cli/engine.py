from __future__ import annotations

import os
import re
from typing import Any

from .models import ensure_model, model_path, selected_model

LANGUAGES = {"zh": "Chinese", "ja": "Japanese", "en": "English"}
CONTEXT_SIZE = 4096
MAX_INPUT_TOKENS = 1500
MAX_OUTPUT_TOKENS = 2200


def detect_language(text: str) -> str:
    if re.search(r"[\u3040-\u30ff]", text):
        return "ja"
    if re.search(r"[A-Za-z]", text) and not re.search(r"[\u4e00-\u9fff]", text):
        return "en"
    return "zh"


def split_by_token_budget(llm: Any, text: str, budget: int = MAX_INPUT_TOKENS) -> list[str]:
    """Split at readable boundaries while keeping every source character once."""
    if not text:
        return [text]
    if len(llm.tokenize(text.encode("utf-8"), add_bos=False)) <= budget:
        return [text]

    chunks: list[str] = []
    start = 0
    while start < len(text):
        low, high = start + 1, len(text)
        best = start + 1
        while low <= high:
            mid = (low + high) // 2
            count = len(llm.tokenize(text[start:mid].encode("utf-8"), add_bos=False))
            if count <= budget:
                best = mid
                low = mid + 1
            else:
                high = mid - 1
        if best == len(text):
            chunks.append(text[start:best])
            break

        # Prefer ending a chunk after a sentence or paragraph boundary.
        floor = start + max(1, int((best - start) * 0.72))
        boundary = max(
            (text.rfind(mark, floor, best) + len(mark) for mark in ("。", "！", "？", ".", "!", "?", "\n")),
            default=0,
        )
        if boundary <= floor:
            boundary = max(text.rfind(" ", floor, best), text.rfind("\t", floor, best))
        if boundary > start:
            best = boundary
        chunks.append(text[start:best])
        start = best
    return chunks


def create_engine(model: str | None = None) -> Any:
    from llama_cpp import Llama

    model = model or selected_model()
    path = model_path(model)
    if not path.is_file():
        path = ensure_model(model)
    threads = max(1, min(os.cpu_count() or 1, 8))
    return Llama(
        model_path=str(path),
        n_ctx=CONTEXT_SIZE,
        n_threads=threads,
        n_threads_batch=threads,
        use_mmap=True,
        verbose=False,
    )


def _translate_chunk(llm: Any, text: str, source: str, target: str) -> tuple[str, bool]:
    message = {
        "role": "user",
        "content": [
            {
                "type": "text",
                "source_lang_code": source,
                "target_lang_code": target,
                "text": text,
            }
        ],
    }
    result = llm.create_chat_completion(
        messages=[message],
        temperature=0.3,
        top_p=0.95,
        top_k=64,
        max_tokens=MAX_OUTPUT_TOKENS,
    )
    choice = result["choices"][0]
    return choice["message"]["content"].strip(), choice.get("finish_reason") == "length"


def translate(llm: Any, text: str, source: str | None, target: str) -> tuple[str, int, int]:
    source = source or detect_language(text)
    if source not in LANGUAGES or target not in LANGUAGES:
        raise ValueError("支持的语言代码：zh、ja、en")
    if source == target:
        raise ValueError("源语言与目标语言相同")

    # Keep blank lines and paragraph structure outside the model so trimming
    # generated text cannot collapse the user's formatting.
    parts = re.split(r"(\n+)", text)
    translated: list[str] = []
    truncations = 0
    chunks_processed = 0
    for part in parts:
        if not part or part.startswith("\n"):
            translated.append(part)
            continue
        chunks = split_by_token_budget(llm, part)
        outputs: list[str] = []
        for chunk in chunks:
            output, truncated = _translate_chunk(llm, chunk, source, target)
            outputs.append(output)
            truncations += int(truncated)
            chunks_processed += 1
        separator = " " if target == "en" else ""
        translated.append(separator.join(outputs))
    return "".join(translated), truncations, chunks_processed
