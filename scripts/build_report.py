#!/usr/bin/env python3
"""Render the v0.3.2-go report from its canonical Markdown, not a second copy."""

import argparse
from dataclasses import dataclass
from html import escape
from pathlib import Path
import re
from string import Template
from urllib.parse import quote, urljoin, urlsplit

ROOT = Path(__file__).resolve().parents[1]
REPORT = 'docs/go-translation-report-0.3.2.md'
LONG_TEXT = 'benchmarks/long_zh.txt'
REPO = 'https://github.com/iamcheyan/trn-cli/blob/main/'
GROUPS = {'S': ('短句', 'short'), 'L': ('长句', 'sentence'), 'P': ('单段', 'paragraph'), 'D': ('四段长文', 'long')}
LANGUAGES = {'中': ('中文', 'zh-CN'), '日': ('日语', 'ja'), '英': ('英语', 'en')}


def paragraphs(text):
    return re.split(r'\n\s*\n', text.strip())


def inline(text):
    """Render only the inline constructs used by this report."""
    pattern = r'(`[^`]+`|\*\*[^*]+\*\*|\[[^\]]+\]\([^)]+\))'
    chunks = []
    for i, part in enumerate(re.split(pattern, text)):
        if i % 2 == 0:
            chunks.append(escape(part))
        elif part.startswith('`'):
            chunks.append(f'<code>{escape(part[1:-1])}</code>')
        elif part.startswith('**'):
            chunks.append(f'<strong>{escape(part[2:-2])}</strong>')
        else:
            label, target = part[1:-1].split('](', 1)
            url = urljoin(REPO + REPORT, target)
            if urlsplit(url).scheme != 'https':
                raise ValueError(f'Unsupported link in report: {target}')
            chunks.append(f'<a href="{escape(url)}">{inline(label)}</a>')
    return ''.join(chunks)


def prose(text):
    return '\n'.join(f'<p>{inline(p)}</p>' for p in paragraphs(text))


@dataclass(frozen=True)
class Sample:
    code: str
    kind: str
    source: str
    target: str
    time: str
    original: str
    translation: str
    review: str


def parse_samples(text):
    samples = []
    pattern = (r'([SLPD]\d+) · (.+?) · ([中日英])→([中日英]) · (\d+\.\d{2}) 秒\n\n'
               r'\*\*原文：\*\*\n\n(.+?)\n\n\*\*译文：\*\*\n\n(.+?)\n\n\*\*复核：\*\* (.+)')
    if not text.startswith('### '):
        raise ValueError('Missing sample headings')
    for block in re.split(r'^### ', text, flags=re.M)[1:]:
        match = re.fullmatch(pattern, block.strip(), re.S)
        if not match:
            raise ValueError(f'Cannot parse sample: {block.splitlines()[0]}')
        sample = Sample(*match.groups())
        if sample.kind != GROUPS[sample.code[0]][0] or sample.source == sample.target:
            raise ValueError(f'Invalid type or direction: {sample.code}')
        samples.append(sample)
    if [sample.code for sample in samples] != 'S1 S2 S3 S4 S5 S6 L1 L2 L3 P1 P2 P3 D1'.split():
        raise ValueError('The versioned report must retain its 13 sample IDs in order')
    if len({(s.source, s.target) for s in samples if s.kind == '短句'}) != 6:
        raise ValueError('The short samples must cover six directions')
    return samples


def render_sample(sample, long_original):
    source, source_lang = LANGUAGES[sample.source]
    target, target_lang = LANGUAGES[sample.target]
    sid = sample.code.lower()
    def pair(original, translation, label=''):
        return f'''<div class="pair">
  <div class="pane"><h4>{label}原文</h4><div lang="{source_lang}">{prose(original)}</div></div>
  <div class="pane output"><h4>{label}模型译文</h4><div lang="{target_lang}">{prose(translation)}</div></div>
</div>'''

    if sample.code == 'D1':
        originals, translations = paragraphs(long_original), paragraphs(sample.translation)
        if sample.original != f'{LONG_TEXT} (4 paragraphs)' or len(originals) != 4 or len(translations) != 4:
            raise ValueError('Long sample does not match the four-paragraph fixture')
        body = f'<p class="raw-link"><a href="{REPO + LONG_TEXT}">查看原文文件 ↗</a></p>\n'
        body += '\n'.join(pair(original, translation, f'第 {i} 段 · ')
                          for i, (original, translation) in enumerate(zip(originals, translations), 1))
    else:
        body = pair(sample.original, sample.translation)
    return f'''<article class="sample" id="{sid}" aria-labelledby="title-{sid}">
  <header class="sample-head">
    <h3 id="title-{sid}"><span class="sample-id">{sample.code}</span> {source} → {target}</h3>
    <div class="sample-meta"><span>{sample.time} 秒</span><a href="#{sid}" aria-label="{sample.code} 样本链接">#</a></div>
  </header>
  {body}
  <p class="review"><strong>复核</strong> {inline(sample.review)}</p>
</article>'''


def build():
    text = (ROOT / REPORT).read_text(encoding='utf-8')
    _, *named_sections = re.split(r'^## (.+)\n\n', text, flags=re.M)
    sections = dict(zip(named_sections[::2], named_sections[1::2], strict=True))
    samples = parse_samples(sections['逐条样本'])
    long_text = (ROOT / LONG_TEXT).read_text(encoding='utf-8')
    findings = paragraphs(sections['结论'])
    environment, times = sections['环境与计时'].strip().split('\n\n', 1)
    environment_list = '\n'.join(f'<li>{inline(line.removeprefix("- "))}</li>' for line in environment.splitlines())
    headings, _, *rows = [[cell.strip() for cell in row.strip('|').split('|')] for row in times.splitlines()]
    timing_heading = ''.join(f'<th scope="col">{escape(cell)}</th>' for cell in headings)
    timing_rows = '\n'.join(f'<tr><th scope="row">{escape(kind)}</th><td>{escape(n)}</td><td>{escape(value)}</td></tr>' for kind, n, value in rows)
    note, example, usage = paragraphs(sections['使用提示'])
    command = example.removeprefix('```sh\n').removesuffix('\n```')
    toc, groups = [], []
    for key, (name, anchor) in GROUPS.items():
        members = [s for s in samples if s.code.startswith(key)]
        toc.append(f'<a href="#{anchor}">{name}<span>{len(members):02d}</span></a>')
        rendered = '\n'.join(render_sample(sample, long_text) for sample in members)
        groups.append(f'<section class="sample-group" id="{anchor}" aria-labelledby="title-{anchor}">\n'
                      f'<h2 id="title-{anchor}">{name} <span>{len(members)} 条</span></h2>\n{rendered}\n</section>')
    template = Template((ROOT / 'scripts/report/template.html').read_text(encoding='utf-8'))
    return template.substitute(
        css=(ROOT / 'scripts/report/style.css').read_text(encoding='utf-8').strip(),
        palette=(ROOT / 'site/palette.css').read_text(encoding='utf-8').strip(),
        theme=(ROOT / 'site/theme.js').read_text(encoding='utf-8').strip(),
        icon='data:image/svg+xml,' + quote((ROOT / 'site/mark.svg').read_text(encoding='utf-8').strip(), safe=''),
        report_url=REPO + REPORT, summary=inline(findings[1]), technical=inline(findings[0]),
        environment=environment_list, timing_heading=timing_heading, timing_rows=timing_rows,
        groups='\n'.join(groups), toc='\n'.join(toc), regression=prose(sections['回归检查']),
        command_note=inline(note), command=escape(command), usage=inline(usage),
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, default=ROOT / 'site/report/index.html')
    args = parser.parse_args()
    result = build()
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(result, encoding='utf-8')


if __name__ == '__main__':
    main()
