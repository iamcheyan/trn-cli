#!/usr/bin/env python3
"""Build the illustrated browser extension guide as three self-contained pages."""

from html import escape
import json
from string import Template
from urllib.parse import quote

from build_report import LOCALES, ROOT, inline, render_header

SCRIPTS = ROOT / 'scripts'
SITE = ROOT / 'site'
ANCHORS = ('install', 'start-service', 'connect', 'translate')
ADDRESS = 'http://127.0.0.1:47831'
VERSION = '0.3.10'
RELEASES = 'https://github.com/iamcheyan/trn-cli/releases'
ASSETS = f'{RELEASES}/download/v{VERSION}'
# The three developer ZIPs in the published release's Linux amd64 checksums.
PACKAGES = (('Google Chrome', 'chrome'), ('Microsoft Edge', 'edge'), ('Firefox', 'firefox'))


def mock(title, content):
    return f'''<div class="guide-mock" aria-hidden="true">
  <div class="mock-bar"><span class="mock-dots">●●●</span>{title}</div>
  <div class="mock-body">{content}</div>
</div>'''


def illustrations(labels):
    terminal, service, inbox, subject, target, target_lang, translation = map(escape, labels)
    return (
        mock(f'trn Local Translate · v{VERSION}', '''
          <p class="mock-label">Chrome / Edge</p>
          <div class="mock-flow"><span class="mock-action" lang="en">Load unpacked</span><span>→</span><code>extension/</code></div>
          <p class="mock-label">Firefox</p>
          <div class="mock-flow"><span class="mock-action" lang="en">Load Temporary Add-on</span><span>→</span><code>extension/manifest.json</code></div>'''),
        mock(terminal, f'''
          <pre class="mock-command"><span>$ </span><code>./trn model</code>
<span>$ </span><code>./trn start</code></pre>
          <p class="mock-label">{service}</p><code class="mock-url">{ADDRESS}</code>'''),
        mock('trn Local Translate', f'''
          <p class="mock-target" lang="en"><span class="mock-label">Source</span><span>Auto-detect</span></p>
          <p class="mock-target" lang="en"><span class="mock-label">Target</span><span lang="{target_lang}">{target}</span></p>
          <p class="mock-label" lang="en">Server URL</p><code class="mock-field">{ADDRESS}</code>
          <p class="mock-label" lang="en">Translation shortcut</p><code class="mock-field">Ctrl+Shift+Y</code>
          <div class="mock-actions"><span class="mock-action" lang="zh-CN">测试连接</span><span class="mock-success" lang="en">Connection successful · model: gemma-4b</span></div>'''),
        mock(inbox, f'''
          <p class="mock-label">{subject}</p>
          <p class="mock-mail" lang="en"><mark>Could we move our meeting to Thursday?</mark></p>
          <div class="mock-context" lang="en"><span>Copy</span><strong>Translate selected text with trn</strong></div>
          <div class="mock-mail-result"><b lang="en">trn translation</b><p lang="{target_lang}">{translation}</p></div>'''),
    )


FIGURE_LABELS = {
    'zh-CN': ('终端', '本地翻译服务', '网页邮箱 · 阅读邮件', '会议改期', '中文', 'zh-CN', '我们能把会议改到周四吗？'),
    'en': ('Terminal', 'Local translation service', 'Webmail · Reading a message', 'Rescheduling a meeting', '中文', 'zh-CN', '我们能把会议改到周四吗？'),
    'ja': ('ターミナル', 'ローカル翻訳サービス', 'ウェブメール · メールを読む', '会議の日程変更', '日本語', 'ja', '会議を木曜日に変更できますか？'),
}


def downloads(copy):
    links = []
    for name, slug in PACKAGES:
        url = f'{ASSETS}/trn-extension-{VERSION}-{slug}-linux-amd64-dev.zip'
        links.append(f'<li><a href="{url}">{escape(copy["download_zip"].format(browser=name))}</a></li>')
    return f'''<ul class="guide-downloads" role="list">{''.join(links)}</ul>
    <p class="guide-release"><a href="{RELEASES}/tag/v{VERSION}">{escape(copy['release_link'])}</a></p>'''


def build(locale, copy, labels):
    directory, _ = LOCALES[locale]
    home = '../../' if directory else '../'
    base = '../' if directory else './'
    paths = {lang: base + path for lang, (path, _) in LOCALES.items()}
    languages = []
    for lang, (_, name) in LOCALES.items():
        current = ' aria-current="page"' if lang == locale else ''
        languages.append(f'<a href="{paths[lang]}" lang="{lang}" hreflang="{lang}"{current}>{name}</a>')
    icon = 'data:image/svg+xml,' + quote((SITE / 'mark.svg').read_text(encoding='utf-8').strip(), safe='')
    figures = illustrations(FIGURE_LABELS[locale])
    steps = []
    jump = []
    for i, (anchor, step, label, figure) in enumerate(zip(ANCHORS, copy['steps'], copy['jump'], figures, strict=True), 1):
        jump.append(f'<a href="#{anchor}"><b aria-hidden="true">{i:02}</b>{escape(label)}</a>')
        paragraphs = [f'<p>{inline(paragraph)}</p>' for paragraph in step['paragraphs']]
        if anchor == 'install':
            paragraphs.insert(1, downloads(copy))
        content = '\n    '.join(paragraphs)
        steps.append(f'''<section class="guide-step" id="{anchor}" aria-labelledby="{anchor}-title">
  <div class="step-copy">
    <p class="eyebrow" aria-hidden="true">{i:02} / 04</p>
    <h2 id="{anchor}-title">{escape(step['title'])}</h2>
    {content}
  </div>
  <figure class="guide-figure">{figure}<figcaption>{inline(step['caption'])}</figcaption></figure>
</section>''')
    faq = '\n'.join(f'<details><summary>{escape(item["title"])}</summary><p>{inline(item["body"])}</p></details>' for item in copy['faq'])
    template = Template((SCRIPTS / 'extension_guide.html').read_text(encoding='utf-8'))
    language_script = Template((SCRIPTS / 'report/language.js').read_text(encoding='utf-8')).substitute(routes=json.dumps(paths))
    return template.substitute(
        {key: escape(labels[key]) for key in ('skip', 'language', 'extensionNav', 'top')},
        locale=locale, directory=directory, home=home, icon=icon,
        title=escape(copy['title']), intro=escape(copy['intro']), note=inline(copy['note']),
        faq_title=escape(copy['faq_title']), faq=faq,
        header=render_header(locale, home, labels, icon, f'{home}report/{directory}', report_current=False).replace('href="./model-tests.html"', f'href="{home}model-tests.html"'),
        alternates='\n'.join(f'<link rel="alternate" hreflang="{lang}" href="https://trn.iamcheyan.com/extension/{path}">' for lang, (path, _) in LOCALES.items()),
        languages=' '.join(languages),
        jump='\n'.join(jump), steps='\n'.join(steps), language_script=language_script,
        theme=(SITE / 'theme.js').read_text(encoding='utf-8'),
        palette=(SITE / 'palette.css').read_text(encoding='utf-8'),
        layout=(SITE / 'layout.css').read_text(encoding='utf-8'),
        guide_style=(SCRIPTS / 'extension_guide.css').read_text(encoding='utf-8'),
    )


if __name__ == '__main__':
    translations = json.loads((SCRIPTS / 'extension_guide.json').read_text(encoding='utf-8'))
    labels = json.loads((SCRIPTS / 'report/labels.json').read_text(encoding='utf-8'))
    for locale, (directory, _) in LOCALES.items():
        output = SITE / 'extension' / directory / 'index.html'
        output.parent.mkdir(parents=True, exist_ok=True)
        output.write_text(build(locale, translations[locale], labels[locale]), encoding='utf-8')
