"""Add dictionary-based readings without changing the translated text."""
from __future__ import annotations

import re
import unicodedata

_KANJI_CHARS = r"々〇㐀-䶿一-鿿豈-﫿\U00020000-\U000323AF"
_KANJI_RUN = re.compile(f"([{_KANJI_CHARS}]+)")
_JAPANESE = re.compile(f"[{_KANJI_CHARS}ぁ-ゖゝゞァ-ヺヽヾｦ-ﾟ]")
_READING_CHARS = r"[ぁ-ゖゝゞー\u3099\u309a]"
_HALFWIDTH_KANA = re.compile(r"[ｦ-ﾟ]+")
_HIRAGANA = str.maketrans({
    code: code - 0x60 for code in (*range(0x30A1, 0x30F7), 0x30FD, 0x30FE)
})


def _to_hiragana(text: str) -> str:
    return unicodedata.normalize("NFC", unicodedata.normalize("NFD", text).translate(_HIRAGANA))


def _annotation(reading: str, gray: bool) -> str:
    text = f"（{reading}）"
    return f"\x1b[90m{text}\x1b[39m" if gray else text


def _annotate_word(surface: str, reading: str, gray: bool) -> str:
    parts = _KANJI_RUN.split(surface)
    if len(parts) == 1 or reading == "*":
        return surface

    # Match the kana already present in the word (e.g. 取り戻し → と/り/もど/し).
    # Keep contiguous kanji together, since compounds like 今日 cannot be split reliably.
    literals = [re.escape(_to_hiragana(unicodedata.normalize("NFKC", part))) for part in parts[::2]]
    hiragana = _to_hiragana(reading)
    match = re.fullmatch(f"({_READING_CHARS}+)".join(literals), hiragana)
    if not match:
        return surface
    if len(literals) > 2:
        # The greedy and lazy searches select opposite ends of the possible alignments.
        # If they differ, leave the word untouched rather than attaching a wrong reading.
        lazy = re.fullmatch(f"({_READING_CHARS}+?)".join(literals), hiragana)
        if lazy is None or match.groups() != lazy.groups():
            return surface

    for index, kana in enumerate(match.groups()):
        parts[2 * index + 1] += _annotation(kana, gray)
    return "".join(parts)


def _inline_readings(line: str, tokens, gray: bool) -> str:
    output = []
    cursor = 0
    for token in tokens:
        start = line.find(token.surface, cursor)
        if start == -1:
            return line
        output.append(line[cursor:start])
        output.append(_annotate_word(token.surface, token.reading, gray))
        cursor = start + len(token.surface)
    output.append(line[cursor:])
    return "".join(output)


def add_kana_readings(text: str, *, gray: bool = False, inline: bool = False) -> str:
    if not _JAPANESE.search(text):
        return text

    from janome.tokenizer import Tokenizer

    tokenizer = Tokenizer()
    output = []
    for line in text.split("\n"):
        if not _JAPANESE.search(line):
            output.append(line)
            continue
        if inline:
            output.append(_inline_readings(line, tokenizer.tokenize(line), gray))
            continue
        output.append(line)
        normalized = _HALFWIDTH_KANA.sub(lambda match: unicodedata.normalize("NFKC", match[0]), line)
        reading = "".join(
            token.reading if token.reading != "*" and _JAPANESE.search(token.surface) else token.surface
            for token in tokenizer.tokenize(normalized)
        )
        output.append(_annotation(_to_hiragana(reading), gray))
    return "\n".join(output)
