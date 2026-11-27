from trn_cli.cli import _request


def test_connection_reset_during_shutdown_is_treated_as_unavailable(monkeypatch) -> None:
    def reset(*args, **kwargs):
        raise ConnectionResetError("peer closed during shutdown")

    monkeypatch.setattr("trn_cli.cli.urllib.request.urlopen", reset)
    assert _request("/health", timeout=0.1) is None
