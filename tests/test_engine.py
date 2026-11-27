from trn_cli.engine import detect_language, split_by_token_budget
from trn_cli.models import recommended_model


class CharacterTokenizer:
    def tokenize(self, text: bytes, add_bos: bool = False) -> list[bytes]:
        return list(text.decode("utf-8"))


def test_detects_japanese_from_kana() -> None:
    assert detect_language("お先に失礼します") == "ja"


def test_detects_english() -> None:
    assert detect_language("The meeting starts at noon.") == "en"


def test_defaults_han_only_text_to_chinese() -> None:
    assert detect_language("今日工作") == "zh"


def test_splits_long_text_without_losing_characters() -> None:
    text = "第一句。" * 20 + "\n\n" + "Second sentence. " * 20
    chunks = split_by_token_budget(CharacterTokenizer(), text, budget=32)
    assert "".join(chunks) == text
    assert all(len(chunk) <= 32 for chunk in chunks)


def test_keeps_sentence_boundaries_when_possible() -> None:
    text = "短句。" * 20
    chunks = split_by_token_budget(CharacterTokenizer(), text, budget=20)
    assert all(chunk.endswith("。") for chunk in chunks[:-1])


def test_empty_text_is_one_empty_chunk() -> None:
    assert split_by_token_budget(CharacterTokenizer(), "", budget=4) == [""]


def test_recommends_quality_model_for_32gb_memory(monkeypatch) -> None:
    monkeypatch.setattr("trn_cli.models.total_memory_bytes", lambda: 32 * 1024**3)
    assert recommended_model() == "quality"


def test_recommends_fast_model_for_16gb_memory(monkeypatch) -> None:
    monkeypatch.setattr("trn_cli.models.total_memory_bytes", lambda: 16 * 1024**3)
    assert recommended_model() == "fast"
