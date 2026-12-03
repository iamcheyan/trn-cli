#!/usr/bin/env python3
"""Render the v0.3.2-go report from its canonical Markdown, not a second copy."""

import argparse
from dataclasses import dataclass
from html import escape
import json
from pathlib import Path
import re
from string import Template
from urllib.parse import quote, urljoin, urlsplit

ROOT = Path(__file__).resolve().parents[1]
REPORT = 'docs/translation-report-0.3.2.md'
LONG_TEXT = 'benchmarks/long_zh.txt'
REPO = 'https://github.com/iamcheyan/trn-cli/blob/main/'
REPORT_VERSION = 'v0.3.2-go'
LONG_SOURCE = REPO.replace('/blob/main/', f'/blob/{REPORT_VERSION}/') + LONG_TEXT
ASSETS = ROOT / 'scripts/report'
LOCALES = {'zh-CN': ('', '中文'), 'en': ('en/', 'English'), 'ja': ('ja/', '日本語')}
GROUPS = {'S': ('短句', 'short'), 'L': ('长句', 'sentence'), 'P': ('单段', 'paragraph'), 'D': ('四段长文', 'long')}
LANGUAGES = {'中': 'zh-CN', '日': 'ja', '英': 'en'}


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
            if url == REPO + LONG_TEXT:
                url = LONG_SOURCE
            if urlsplit(url).scheme != 'https':
                raise ValueError(f'Unsupported link in report: {target}')
            chunks.append(f'<a href="{escape(url)}">{inline(label)}</a>')
    return ''.join(chunks)


def highlight_command(command):
    parts = re.split(r'(?<!\S)(--?[a-z][a-z0-9-]*)(?=\s|$)', command)
    return ''.join(escape(part) if i % 2 == 0 else f'<span class="code-option">{escape(part)}</span>'
                   for i, part in enumerate(parts))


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


def render_sample(sample, long_original, labels, review):
    source, target = (labels['languages'][key] for key in (sample.source, sample.target))
    source_lang, target_lang = (LANGUAGES[key] for key in (sample.source, sample.target))
    sid = sample.code.lower()
    def pair(original, translation, label=''):
        return f'''<div class="pair">
  <div class="pane"><h4>{label}{escape(labels['original'])}</h4><div lang="{source_lang}">{prose(original)}</div></div>
  <div class="pane output"><h4>{label}{escape(labels['output'])}</h4><div lang="{target_lang}">{prose(translation)}</div></div>
</div>'''

    if sample.code == 'D1':
        originals, translations = paragraphs(long_original), paragraphs(sample.translation)
        if sample.original != f'{LONG_TEXT} (4 paragraphs)' or len(originals) != 4 or len(translations) != 4:
            raise ValueError('Long sample does not match the four-paragraph fixture')
        body = (f'<p class="raw-link"><a href="{LONG_SOURCE}" hreflang="zh-CN">'
                f'{escape(labels["raw"])}</a></p>\n')
        body += '\n'.join(pair(original, translation, escape(labels['paragraph'].format(n=i)))
                          for i, (original, translation) in enumerate(zip(originals, translations), 1))
    else:
        body = pair(sample.original, sample.translation)
    return f'''<article class="sample" id="{sid}" tabindex="-1" aria-labelledby="title-{sid}">
  <header class="sample-head">
    <h3 id="title-{sid}"><span class="sample-id">{sample.code}</span> {escape(source)} → {escape(target)}</h3>
    <div class="sample-meta"><span>{escape(labels['seconds'].format(time=sample.time))}</span><a href="#{sid}" aria-label="{escape(labels['sample_link'].format(code=sample.code))}">#</a></div>
  </header>
  {body}
  <p class="review"><strong>{escape(labels['review'])}</strong> {inline(review)}</p>
</article>'''


def format_timing(value, labels):
    match = re.fullmatch(r'(\d+\.\d+)–(\d+\.\d+) 秒；中位数 (\d+\.\d+) 秒', value)
    if match:
        return labels['range'].format(**dict(zip(('low', 'high', 'median'), match.groups())))
    match = re.fullmatch(r'(\d+\.\d+) 秒（(\d+) 分 (\d+\.\d+) 秒）', value)
    if not match:
        raise ValueError(f'Unexpected timing: {value}')
    return labels['duration'].format(**dict(zip(('total', 'minutes', 'seconds'), match.groups())))


def render_header(locale, homepage, labels, icon, report_href='./', report_current=True, language_nav=None):
    # Reuse the homepage header so its markup and controls stay in sync.
    index = (ROOT / 'site/index.html').read_text(encoding='utf-8')
    header = re.search(r'<header class="wrap site-header">.*?</header>', index, re.S)
    if header is None:
        raise ValueError('Homepage header is missing')
    header = header[0]
    header = header.replace('href="#top"', f'href="{homepage}"', 1)
    header = re.sub(r'src="\./mark\.svg(?:\?[^\"]*)?"', lambda _: f'src="{icon}"', header, count=1)
    header = re.sub(r'href="#(download|browser-extension|start)"', rf'href="{homepage}#\1"', header)
    current = ' aria-current="page"' if report_current else ''
    header = header.replace('href="./report/" data-report hreflang="zh-CN"',
                            f'href="{report_href}" hreflang="{locale}"{current}')
    for key in ('download', 'extensionNav', 'start', 'report', 'language'):
        header = re.sub(rf'(data-copy="{key}">)[^<]+',
                        lambda match: match[1] + escape(labels[key]), header)
    header = header.replace('aria-label="主导航"', f'aria-label="{escape(labels["nav"])}"')
    header = header.replace('aria-label="深色主题"', f'aria-label="{escape(labels["theme"])}"')
    if language_nav is not None:
        header = re.sub(r'<div class="locale" hidden>.*?</div>', lambda _: language_nav, header, count=1, flags=re.S)
        header = header.replace('<span aria-hidden="true">↗</span>', '', 1)
    return header


def build(locale='zh-CN'):
    path, _ = LOCALES[locale]
    labels = json.loads((ASSETS / 'labels.json').read_text(encoding='utf-8'))[locale]
    text = (ROOT / REPORT).read_text(encoding='utf-8')
    _, *named_sections = re.split(r'^## (.+)\n\n', text, flags=re.M)
    sections = dict(zip(named_sections[::2], named_sections[1::2], strict=True))
    samples = parse_samples(sections['逐条样本'])
    long_text = (ROOT / LONG_TEXT).read_text(encoding='utf-8')
    findings = paragraphs(sections['结论'])
    environment, times = sections['环境与计时'].strip().split('\n\n', 1)
    environment = [line.removeprefix('- ') for line in environment.splitlines()]
    _, _, *rows = [[cell.strip() for cell in row.strip('|').split('|')] for row in times.splitlines()]
    timing_heading = ''.join(f'<th scope="col">{escape(cell)}</th>' for cell in labels['table_headings'])
    timing_rows = []
    for key, (kind, n, value) in zip(GROUPS, rows, strict=True):
        expected_name = '短句，六方向' if key == 'S' else GROUPS[key][0]
        if kind != expected_name or n != str(sum(s.code.startswith(key) for s in samples)):
            raise ValueError(f'Unexpected timing group or sample count: {kind}, {n}')
        name = labels['short_timing'] if key == 'S' else labels['groups'][key]
        timing_rows.append(f'<tr><th scope="row">{escape(name)}</th><td>{escape(n)}</td>'
                           f'<td>{escape(format_timing(value, labels))}</td></tr>')
    note, example, usage = paragraphs(sections['使用提示'])
    command = example.removeprefix('```sh\n').removesuffix('\n```')
    content = dict(summary=findings[1], technical=findings[0], environment=environment,
                   regression=sections['回归检查'], command_note=note, usage=usage,
                   reviews={sample.code: sample.review for sample in samples})
    if locale != 'zh-CN':
        translated = json.loads((ASSETS / f'{locale}.json').read_text(encoding='utf-8'))
        if (translated.keys() != content.keys() or translated['reviews'].keys() != content['reviews'].keys()
                or len(translated['environment']) != len(environment)):
            raise ValueError(f'Incomplete report translation: {locale}')
        content = translated
    environment_list = '\n'.join(f'<li>{inline(line)}</li>' for line in content['environment'])
    toc, groups = [], []
    for key, (_, anchor) in GROUPS.items():
        name = escape(labels['groups'][key])
        members = [s for s in samples if s.code.startswith(key)]
        toc.append(f'<a href="#{anchor}">{name}</a>')
        directions = dict.fromkeys((s.source, s.target) for s in members)
        coverage = ' · '.join(f'{labels["languages"][source]} → {labels["languages"][target]}'
                              for source, target in directions)
        rendered = '\n'.join(render_sample(sample, long_text, labels, content['reviews'][sample.code])
                             for sample in members)
        count = escape(labels['count'].format(n=len(members)))
        groups.append(f'<section class="sample-group" id="{anchor}" tabindex="-1" aria-labelledby="title-{anchor}">\n'
                      f'<h2 id="title-{anchor}">{name} <span>{count}</span></h2>\n'
                      f'<p class="coverage">{escape(coverage)}</p>\n{rendered}\n</section>')
    template = Template((ASSETS / 'template.html').read_text(encoding='utf-8'))
    base = '../' if path else './'
    language_links, alternate_links = [], []
    for lang, (directory, name) in LOCALES.items():
        current = ' aria-current="page"' if lang == locale else ''
        language_links.append(f'<a href="{base}{directory}" lang="{lang}" hreflang="{lang}"{current}>{name}</a>')
        alternate_links.append(f'<link rel="alternate" hreflang="{lang}" href="https://trn.iamcheyan.com/report/{directory}">')
    language_nav = f'<nav class="report-languages" aria-label="{escape(labels["language"])}">'
    language_nav += '\n' + '\n'.join(language_links) + '\n</nav>'
    homepage = '../../' if path else '../'
    icon = 'data:image/svg+xml,' + quote((ROOT / 'site/mark.svg').read_text(encoding='utf-8').strip(), safe='')
    return template.substitute(
        {key: escape(value) for key, value in labels.items() if isinstance(value, str)},
        locale=locale, locale_path=path, homepage=homepage,
        header=render_header(locale, homepage, labels, icon, language_nav=language_nav),
        version=REPORT_VERSION, sample_count=len(samples),
        direction_count=len({(s.source, s.target) for s in samples if s.code.startswith('S')}),
        alternate_links='\n'.join(alternate_links),
        language_script=Template((ASSETS / 'language.js').read_text(encoding='utf-8').strip()).substitute(
            routes=json.dumps({lang: base + directory for lang, (directory, _) in LOCALES.items()}),
        ),
        css=(ROOT / 'scripts/report/style.css').read_text(encoding='utf-8').strip(),
        palette=(ROOT / 'site/palette.css').read_text(encoding='utf-8').strip(),
        layout=(ROOT / 'site/layout.css').read_text(encoding='utf-8').strip(),
        theme=(ROOT / 'site/theme.js').read_text(encoding='utf-8').strip(),
        icon=icon,
        report_url=REPO + REPORT, summary=inline(content['summary']), technical=inline(content['technical']),
        environment=environment_list, timing_heading=timing_heading, timing_rows='\n'.join(timing_rows),
        groups='\n'.join(groups), toc='\n'.join(toc), regression=prose(content['regression']),
        command_note=inline(content['command_note']), command=highlight_command(command), usage=inline(content['usage']),
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, default=ROOT / 'site/report/index.html')
    args = parser.parse_args()
    pages = {locale: build(locale) for locale in LOCALES}
    for locale, page in pages.items():
        directory, _ = LOCALES[locale]
        output = args.output.parent / directory / args.output.name
        output.parent.mkdir(parents=True, exist_ok=True)
        output.write_text(page, encoding='utf-8')


if __name__ == '__main__':
    main()
