from __future__ import annotations

import os
import re
from typing import Any

from .models import MODEL_SPECS, ensure_model, model_path, selected_model

LANGUAGES = {"zh": "Chinese", "ja": "Japanese", "en": "English"}
M2M_CODES = {"zh": "__zh__", "ja": "__ja__", "en": "__en__"}
CONTEXT_SIZE = 4096
MAX_INPUT_TOKENS = 1500
MAX_SMALL_INPUT_TOKENS = 256
MAX_OUTPUT_TOKENS = 2200


def detect_language(text: str) -> str:
    # Unicode blocks include punctuation and marks. Count script letters only,
    # otherwise characters such as ・ and ー make Chinese look Japanese.
    if re.search(r"[\u3041-\u3096\u30a1-\u30fa\u31f0-\u31ff\uff66-\uff9d]", text):
        return "ja"
    if re.search(r"[A-Za-zÀ-ÖØ-öø-ÿＡ-Ｚａ-ｚ]", text) and not re.search(r"[\u4e00-\u9fff]", text):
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


class M2MEngine:
    def __init__(self, path: str, threads: int):
        import ctranslate2
        import sentencepiece

        self.translator = ctranslate2.Translator(
            path,
            device="cpu",
            compute_type="int8",
            intra_threads=threads,
            inter_threads=1,
        )
        self.tokenizer = sentencepiece.SentencePieceProcessor(
            model_file=os.path.join(path, "spm.128k.model")
        )

    def tokenize(self, text: bytes, add_bos: bool = False) -> list[str]:
        return self.tokenizer.encode(text.decode("utf-8"), out_type=str)


def create_engine(model: str | None = None) -> Any:
    model = model or selected_model()
    path = model_path(model)
    spec = MODEL_SPECS[model]
    if spec["backend"] == "m2m100":
        if not path.is_dir() or any(not (path / name).is_file() for name in spec["files"]):
            path = ensure_model(model)
        threads = max(1, min(os.cpu_count() or 1, 8))
        return M2MEngine(str(path), threads)

    if not path.is_file():
        path = ensure_model(model)
    try:
        from llama_cpp import Llama
    except ImportError as exc:
        raise RuntimeError("TranslateGemma 需要安装可选依赖：pip install 'trn-cli[gemma]'") from exc

    threads = max(1, min(os.cpu_count() or 1, 8))
    return Llama(
        model_path=str(path),
        n_ctx=CONTEXT_SIZE,
        n_threads=threads,
        n_threads_batch=threads,
        use_mmap=True,
        verbose=False,
    )


def _translate_gemma_chunk(llm: Any, text: str, source: str, target: str) -> tuple[str, bool]:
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


def _translate_m2m(llm: M2MEngine, text: str, source: str, target: str) -> tuple[str, int, int]:
    translated: list[str] = []
    chunks_processed = 0
    target_code = M2M_CODES[target]
    paragraphs = re.split(r"(\n+)", text)
    for paragraph in paragraphs:
        if not paragraph or paragraph.startswith("\n"):
            translated.append(paragraph)
            continue

        # The 418M model repeats or drops details on whole paragraphs. Keep
        # each sentence as a separate input and batch them to retain speed.
        sentences = re.split(r"(?<=[。！？.!?])", paragraph)
        source_chunks: list[str] = []
        for sentence in sentences:
            if not sentence:
                continue
            source_chunks.extend(split_by_token_budget(llm, sentence, MAX_SMALL_INPUT_TOKENS))

        sources = [
            [M2M_CODES[source], *llm.tokenizer.encode(chunk, out_type=str)]
            for chunk in source_chunks
        ]
        results = llm.translator.translate_batch(
            sources,
            target_prefix=[[target_code] for _ in sources],
            beam_size=4,
            max_decoding_length=256,
        )
        outputs: list[str] = []
        for result in results:
            tokens = result.hypotheses[0]
            tokens = [token for token in tokens if token not in (target_code, "</s>")]
            outputs.append(llm.tokenizer.decode(tokens).strip())
        separator = " " if target == "en" else ""
        translated.append(separator.join(outputs))
        chunks_processed += len(source_chunks)
    return "".join(translated), 0, chunks_processed


def translate(llm: Any, text: str, source: str | None, target: str) -> tuple[str, int, int]:
    source = source or detect_language(text)
    if source not in LANGUAGES or target not in LANGUAGES:
        raise ValueError("支持的语言代码：zh、ja、en")
    if source == target:
        raise ValueError("源语言与目标语言相同")
    if isinstance(llm, M2MEngine):
        return _translate_m2m(llm, text, source, target)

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
            output, truncated = _translate_gemma_chunk(llm, chunk, source, target)
            outputs.append(output)
            truncations += int(truncated)
            chunks_processed += 1
        separator = " " if target == "en" else ""
        translated.append(separator.join(outputs))
    return "".join(translated), truncations, chunks_processed
