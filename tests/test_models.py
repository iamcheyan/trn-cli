import hashlib
import io
import ssl

from trn_cli import models


def test_download_relaxes_only_x509_strict(tmp_path, monkeypatch):
    content = b"model fixture"
    destination = tmp_path / "model.gguf"
    default_flags = ssl.create_default_context().verify_flags

    def urlopen(request, *, timeout, context):
        assert request.full_url == "https://example.com/model.gguf"
        assert context.verify_flags == default_flags & ~ssl.VERIFY_X509_STRICT
        assert context.verify_mode == ssl.CERT_REQUIRED
        assert context.check_hostname
        return io.BytesIO(content)

    monkeypatch.setattr(models.urllib.request, "urlopen", urlopen)
    models._download_file(
        "https://example.com/model.gguf", destination, len(content), hashlib.sha256(content).hexdigest()
    )
    assert destination.read_bytes() == content
    assert ssl.create_default_context().verify_flags == default_flags
