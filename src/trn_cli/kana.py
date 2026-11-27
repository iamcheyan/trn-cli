"""Add dictionary-based readings without changing the translated text."""
from __future__ import annotations

import re
import unicodedata

_JAPANESE = re.compile(r"[々〇ぁ-ゖゝゞァ-ヺヽヾｦ-ﾟ㐀-䶿一-鿿豈-﫿\U00020000-\U000323AF]")
_HALFWIDTH_KANA = re.compile(r"[ｦ-ﾟ]+")
_HIRAGANA = str.maketrans({
    code: code - 0x60 for code in (*range(0x30A1, 0x30F7), 0x30FD, 0x30FE)
})


def add_kana_readings(text: str, *, gray: bool = False) -> str:
    if not _JAPANESE.search(text):
        return text

    from janome.tokenizer import Tokenizer

    tokenizer = Tokenizer()
    output = []
    for line in text.split("\n"):
        output.append(line)
        if not _JAPANESE.search(line):
            continue
        normalized = _HALFWIDTH_KANA.sub(lambda match: unicodedata.normalize("NFKC", match[0]), line)
        reading = "".join(
            token.reading if token.reading != "*" and _JAPANESE.search(token.surface) else token.surface
            for token in tokenizer.tokenize(normalized)
        )
        hiragana = unicodedata.normalize("NFC", unicodedata.normalize("NFD", reading).translate(_HIRAGANA))
        annotation = f"（{hiragana}）"
        output.append(f"\x1b[90m{annotation}\x1b[39m" if gray else annotation)
    return "\n".join(output)
