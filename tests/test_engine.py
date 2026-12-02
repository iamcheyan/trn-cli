from trn_cli.engine import M2MEngine, detect_language, split_by_token_budget, translate
from trn_cli.models import selected_model


class CharacterTokenizer:
    def tokenize(self, text: bytes, add_bos: bool = False) -> list[bytes]:
        return list(text.decode("utf-8"))


def test_detects_japanese_from_kana() -> None:
    assert detect_language("お先に失礼します") == "ja"


def test_detects_english() -> None:
    assert detect_language("The meeting starts at noon.") == "en"


def test_defaults_han_only_text_to_chinese() -> None:
    assert detect_language("今日工作") == "zh"


def test_punctuation_does_not_look_like_japanese_kana() -> None:
    for text in ("北京・上海", "你好ー！", "客户名单（A・B）。"):
        assert detect_language(text) == "zh"


def test_real_kana_still_detects_japanese() -> None:
    for text in ("会議は明日です。", "ｺｰﾋｰをください！", "ㇰ"):
        assert detect_language(text) == "ja"


def test_latin_letters_with_punctuation_still_detect_english() -> None:
    for text in ("Hello・world!", "Ｈｅｌｌｏ！", "Été"):
        assert detect_language(text) == "en"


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


def test_fast_gemma_is_the_balanced_default(monkeypatch) -> None:
    monkeypatch.delenv("TRN_MODEL", raising=False)
    assert selected_model() == "fast"


def test_environment_can_select_the_small_model(monkeypatch) -> None:
    monkeypatch.setenv("TRN_MODEL", "small")
    assert selected_model() == "small"


def test_m2m_translates_sentences_in_batches_and_keeps_paragraphs() -> None:
    class FakeTokenizer:
        def encode(self, text: str, out_type: type) -> list[str]:
            return list(text)

        def decode(self, tokens: list[str]) -> str:
            return "translation"

    class FakeResult:
        def __init__(self, prefix: list[str]):
            self.hypotheses = [[prefix[0], "fixture", "</s>"]]

    class FakeTranslator:
        def translate_batch(self, sources, target_prefix, **kwargs):
            return [FakeResult(prefix) for prefix in target_prefix]

    engine = object.__new__(M2MEngine)
    engine.tokenizer = FakeTokenizer()
    engine.translator = FakeTranslator()
    output, truncations, chunks = translate(engine, "句一。句二。\n\n句三。", "zh", "en")
    assert output == "translation translation\n\ntranslation"
    assert truncations == 0
    assert chunks == 3
