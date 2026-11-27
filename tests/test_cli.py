import sys

import pytest

from trn_cli import cli
from trn_cli.cli import _request


def test_connection_reset_during_shutdown_is_treated_as_unavailable(monkeypatch) -> None:
    def reset(*args, **kwargs):
        raise ConnectionResetError("peer closed during shutdown")

    monkeypatch.setattr("trn_cli.cli.urllib.request.urlopen", reset)
    assert _request("/health", timeout=0.1) is None


@pytest.mark.parametrize(
    ("target", "flags", "translation", "expected"),
    [
        ("ja", [], "今日の仕事は終わりました。", "今日の仕事は終わりました。\n（きょうのしごとはおわりました。）\n"),
        ("ja", [], "東京タワー。\n\nカフェで会いましょう。", "東京タワー。\n（とうきょうたわー。）\n\nカフェで会いましょう。\n（かふぇであいましょう。）\n"),
        ("ja", [], "8:40の電車。\nABC 123", "8:40の電車。\n（8:40のでんしゃ。）\nABC 123\n"),
        ("ja", [], "ﾒｯｾｰｼﾞ。", "ﾒｯｾｰｼﾞ。\n（めっせーじ。）\n"),
        ("ja", [], "ありがとう。", "ありがとう。\n（ありがとう。）\n"),
        ("ja", ["--no-kana"], "今日の仕事は終わりました。", "今日の仕事は終わりました。\n"),
        ("zh", [], "今天的工作结束了。", "今天的工作结束了。\n"),
        ("en", [], "Today's work is done.", "Today's work is done.\n"),
    ],
)
def test_cli_prints_line_reading_only_for_japanese(target, flags, translation, expected, monkeypatch, capsys):
    if target == "ja" and not flags:
        flags = ["--line-kana"]
    monkeypatch.setattr(sys, "argv", ["trn", "-t", target, *flags, "sample"])
    monkeypatch.setattr(cli, "_start_server", lambda _model: None)
    monkeypatch.setattr(cli, "_request", lambda _path, _payload: {"translation": translation})

    assert cli.main() == 0
    assert capsys.readouterr().out == expected


@pytest.mark.parametrize(
    ("tty", "term", "no_color", "gray"),
    [(True, "xterm-256color", "", True), (False, "xterm-256color", "", False),
     (True, "dumb", "", False), (True, "xterm-256color", "1", False)],
)
def test_cli_colors_only_generated_kana_lines(tty, term, no_color, gray, monkeypatch, capsys):
    monkeypatch.setattr(sys, "argv", ["trn", "-t", "ja", "--line-kana", "sample"])
    monkeypatch.setattr(sys.stdout, "isatty", lambda: tty)
    monkeypatch.setenv("TERM", term)
    monkeypatch.setenv("NO_COLOR", no_color)
    monkeypatch.setattr(cli, "_start_server", lambda _model: None)
    monkeypatch.setattr(cli, "_request", lambda _path, _payload: {"translation": "（今日）\n\n明日。"})

    assert cli.main() == 0
    first, second = "（（きょう））", "（あした。）"
    if gray:
        first, second = f"\x1b[90m{first}\x1b[39m", f"\x1b[90m{second}\x1b[39m"
    assert capsys.readouterr().out == f"（今日）\n{first}\n\n明日。\n{second}\n"


@pytest.mark.parametrize(
    ("target", "translation", "expected"),
    [
        ("ja", "今日の仕事は終わりました。", "今日（きょう）の仕事（しごと）は終（お）わりました。"),
        ("ja", "お茶を飲んで、取り戻します。", "お茶（ちゃ）を飲（の）んで、取（と）り戻（もど）します。"),
        ("ja", "  東京タワー。 \n\nABC 123\nカフェ。", "  東京（とうきょう）タワー。 \n\nABC 123\nカフェ。"),
        ("ja", "大人と時々。", "大人（おとな）と時々（ときどき）。"),
        ("ja", "𠮷。", "𠮷。"),
        ("zh", "今天下雨。", "今天下雨。"),
        ("en", "From 東京.", "From 東京."),
    ],
)
@pytest.mark.parametrize("flags", [[], ["--inline-kana"]], ids=["default", "explicit"])
def test_cli_inline_kana_keeps_original_line_layout(target, translation, expected, flags, monkeypatch, capsys):
    monkeypatch.setattr(sys, "argv", ["trn", "-t", target, *flags, "sample"])
    monkeypatch.setattr(sys.stdout, "isatty", lambda: False)
    monkeypatch.setattr(cli, "_start_server", lambda _model: None)
    monkeypatch.setattr(cli, "_request", lambda _path, _payload: {"translation": translation})

    assert cli.main() == 0
    assert capsys.readouterr().out == expected + "\n"


def test_cli_inline_kana_colors_only_parentheses(monkeypatch, capsys):
    monkeypatch.setattr(sys, "argv", ["trn", "-t", "ja", "sample"])
    monkeypatch.setattr(sys.stdout, "isatty", lambda: True)
    monkeypatch.setenv("TERM", "xterm-256color")
    monkeypatch.delenv("NO_COLOR", raising=False)
    monkeypatch.setattr(cli, "_start_server", lambda _model: None)
    monkeypatch.setattr(cli, "_request", lambda _path, _payload: {"translation": "お茶。"})

    assert cli.main() == 0
    assert capsys.readouterr().out == "お茶\x1b[90m（ちゃ）\x1b[39m。\n"


@pytest.mark.parametrize(
    "flags", [("--inline-kana", "--no-kana"), ("--line-kana", "--no-kana"), ("--inline-kana", "--line-kana")],
)
def test_cli_rejects_conflicting_kana_options(flags, monkeypatch):
    monkeypatch.setattr(sys, "argv", ["trn", "-t", "ja", *flags, "sample"])
    with pytest.raises(SystemExit) as error:
        cli.main()
    assert error.value.code == 2
