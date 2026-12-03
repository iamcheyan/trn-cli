"""Embedded CPU translation worker. Input and output are UTF-8 byte streams."""
import re
import sys
from pathlib import Path

import ctranslate2
import sentencepiece

EOS = "</s>"
MAX_INPUT_PIECES = 254  # Leave space for the source language and EOS.
SENTENCE_BOUNDARY = re.compile(r"(?<=[。！？])(?![。！？])|(?<=[.!?])(?=\s)")


def segments(text, tokenizer):
    """Yield (original span, pieces), with None for whitespace-only spans."""
    if not text.strip():
        yield text, None
        return
    pieces = tokenizer.encode(text, out_type=str)
    if len(pieces) <= MAX_INPUT_PIECES:
        yield text, pieces
        return

    # Recursively split the original text, preferably at a word boundary.
    middle = len(text) // 2
    start = len(text) // 4
    stop = len(text) - start
    left = text.rfind(" ", start, middle)
    right = text.find(" ", middle, stop)
    candidates = [index for index in (left, right) if 0 < index < len(text)]
    split = min(candidates, key=lambda index: abs(index - middle), default=middle)
    yield from segments(text[:split], tokenizer)
    yield from segments(text[split:], tokenizer)


def translate(text, tokenizer, translator, source, target):
    output = []
    pending = []

    def flush():
        if not pending:
            return
        # The current HF NLLB tokenizer emits [language, ...pieces, EOS].
        # CT2 does not append EOS for these pinned models. Language codes are
        # CT2 vocabulary entries, outside the SentencePiece vocabulary.
        inputs = [[source, *pieces, EOS] for _, pieces in pending]
        results = translator.translate_batch(
            inputs, target_prefix=[[target]] * len(inputs), beam_size=4,
            max_input_length=0, max_decoding_length=512, return_end_token=True,
        )
        if len(results) != len(pending):
            raise ValueError("NLLB returned an unexpected number of translation segments")
        for (index, _), result in zip(pending, results):
            tokens = result.hypotheses[0]
            if not tokens or tokens[0] != target:
                raise ValueError("NLLB result is missing its target language prefix")
            if tokens[-1] != EOS:
                raise ValueError("NLLB reached its decoding limit before EOS")
            translated = tokenizer.decode(tokens[1:-1]).strip()
            if not translated:
                raise ValueError("NLLB returned an empty translation segment")
            output[index] = translated
        pending.clear()

    for line in re.split(r"(\r\n|\r|\n)", text):
        previous_segment = False
        for sentence in SENTENCE_BOUNDARY.split(line):
            for span, pieces in segments(sentence, tokenizer):
                if not pieces:
                    output.append(span)
                    continue
                if previous_segment and target == "eng_Latn":
                    output.append(" ")
                previous_segment = True
                pending.append((len(output), pieces))
                output.append("")
                if len(pending) == 8:
                    flush()
    flush()
    return "".join(output)


def main():
    model_path, source, target, threads = sys.argv[1:]
    text = sys.stdin.buffer.read().decode("utf-8")
    tokenizer = sentencepiece.SentencePieceProcessor(
        model_file=str(Path(model_path) / "sentencepiece.bpe.model"),
    )
    translator = ctranslate2.Translator(
        model_path, device="cpu", compute_type="int8",
        intra_threads=int(threads), inter_threads=1,
    )
    output = translate(text, tokenizer, translator, source, target)
    if not output.strip():
        raise ValueError("NLLB returned an empty translation")
    sys.stdout.buffer.write(output.encode("utf-8"))


if __name__ == "__main__":
    main()
