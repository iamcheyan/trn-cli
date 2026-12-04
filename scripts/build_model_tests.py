#!/usr/bin/env python3
"""Build the self-contained bilingual-device-independent model comparison page."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DATA = ROOT / "benchmarks/four-model-results.json"
TEMPLATE = ROOT / "scripts/model-tests.template.html"
OUTPUT = ROOT / "site/model-tests.html"


def main():
    data = json.loads(DATA.read_text(encoding="utf-8"))
    cases = data["cases"]
    ids = [case["id"] for case in cases]
    if ids != ["S1", "S2", "S3", "S4", "S5", "S6", "L1", "L2", "L3", "P1", "P2", "P3", "D1"]:
        raise SystemExit(f"unexpected sample IDs/order: {ids}")
    if len(data["machines"]) != 2:
        raise SystemExit("expected exactly two tested devices")
    for machine in data["machines"]:
        if len(machine["models"]) != 4:
            raise SystemExit(f"{machine['name']}: expected four models")
        for model in machine["models"]:
            results = model["results"]
            if [result["id"] for result in results] != ids:
                raise SystemExit(f"{machine['name']} / {model['key']}: incomplete or reordered results")
            if any(result["exit"] != 0 or not result["output"].strip() for result in results):
                raise SystemExit(f"{machine['name']} / {model['key']}: failed or empty translation")
    html = TEMPLATE.read_text(encoding="utf-8")
    css = "\n".join((ROOT / path).read_text(encoding="utf-8").strip()
                    for path in ("site/palette.css", "site/layout.css", "site/style.css")) + r"""
.brand-glyph{display:grid;place-items:center;width:32px;height:32px;border:1px solid var(--accent);border-radius:50%;color:var(--accent);font:700 1.15rem var(--display)}
.hero{grid-template-columns:minmax(0,1.4fr) minmax(260px,.6fr);gap:30px;padding-block:clamp(42px,7vw,92px)}
h1{font-size:clamp(2.6rem,5.8vw,5.2rem)}
.rank-box,.machine-card,.case,.translation{border:1px solid var(--rule);background:var(--panel);border-radius:4px}
.rank-box{padding:20px}.rank-box h2{margin-block:8px;font-size:1.35rem}.rank-box p{color:var(--muted);margin-top:8px}
.machine-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px;margin-block:20px}.machine-card{padding:16px;min-width:0}.machine-card h3{margin-block:6px}.machine-card>p{color:var(--muted)}.machine-specs{display:grid;grid-template-columns:auto 1fr;gap:5px 12px;margin-block:14px;font-size:.86rem}.machine-specs span,.machine-card .note{color:var(--muted)}.machine-specs b{overflow-wrap:anywhere}
.machine-card .note{margin-top:10px}.recommendation{margin-block:12px 22px;padding:14px;border-left:3px solid var(--accent);background:var(--panel);color:var(--ink)}
.table-scroll{overflow-x:auto;margin-block:16px}table{width:100%;border-collapse:collapse;font-size:.88rem}caption{text-align:left;padding:0 10px 10px;font-weight:700}th,td{text-align:left;vertical-align:top;padding:11px 9px;border-bottom:1px solid var(--rule)}thead th{font-size:.77rem;color:var(--muted);font-weight:650}tbody th small{display:block;color:var(--muted);font-weight:400;margin-top:3px}
.sample-nav{display:flex;gap:7px;flex-wrap:wrap;margin-block:18px}.sample-nav a{display:grid;place-items:center;min-width:42px;min-height:40px;border:1px solid var(--rule);border-radius:3px;text-decoration:none;font:700 .8rem var(--mono)}.sample-nav a:hover{border-color:var(--accent)}
.case{margin-block:10px;scroll-margin-top:12px}.case>summary{display:grid;grid-template-columns:54px minmax(0,1fr) auto;align-items:center;gap:9px;padding:13px 15px;cursor:pointer;list-style:none}.case>summary::-webkit-details-marker{display:none}.case>summary span{color:var(--accent);font:700 .86rem var(--mono)}.case>summary small{color:var(--muted)}.case-body{padding:0 15px 16px}.source{padding:14px;margin-block:0 14px;border-left:3px solid var(--accent);background:var(--paper)}.source>span{font:650 .75rem var(--mono);color:var(--muted)}.source p{margin-top:8px;white-space:pre-wrap;overflow-wrap:anywhere}
.device-case{margin-block:18px}.device-case>h3{padding-bottom:8px;border-bottom:1px solid var(--rule)}.device-case>h3 small{display:block;color:var(--muted);font-size:.76rem;font-weight:400}
.translations{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:9px;margin-top:10px}.translation{padding:12px;min-width:0;background:var(--paper)}.translation header{display:flex;justify-content:space-between;gap:8px;align-items:baseline;border-bottom:1px solid var(--rule);padding-bottom:8px}.translation header strong{font-size:.86rem}.translation header span{font:.72rem var(--mono);color:var(--muted);text-align:right}.translation p{margin-top:10px;white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.65}
#machine-conclusions{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}.conclusion{padding:14px;border:1px solid var(--rule);background:var(--panel)}.conclusion h3{margin-bottom:8px}.conclusion p,.conclusion li{color:var(--muted)}.conclusion ul{padding-left:1.25em}.conclusion li{margin-block:5px}
@media(max-width:820px){.hero{grid-template-columns:minmax(0,1fr)}.machine-grid,#machine-conclusions{grid-template-columns:minmax(0,1fr)}.translations{grid-template-columns:minmax(0,1fr)}}
@media(max-width:520px){.case>summary{grid-template-columns:45px minmax(0,1fr)}.case>summary small{grid-column:2}.sample-nav{gap:5px}.sample-nav a{min-width:38px}}
"""
    data_json = json.dumps(data, ensure_ascii=False, separators=(",", ":"))
    # Prevent embedded strings from terminating the inline script element.
    data_json = data_json.replace("</", "<\\/")
    replacements = {
        "CSS_PLACEHOLDER": css,
        "THEME_PLACEHOLDER": (ROOT / "site/theme.js").read_text(encoding="utf-8").strip(),
        "DATA_PLACEHOLDER": data_json,
    }
    for marker, value in replacements.items():
        if html.count(marker) != 1:
            raise SystemExit(f"template must contain exactly one {marker}")
        html = html.replace(marker, value)
    OUTPUT.write_text(html, encoding="utf-8")
    print(f"wrote {OUTPUT.relative_to(ROOT)}: {len(data['machines'])} devices, {len(ids)} samples, {sum(len(d['models']) for d in data['machines'])} model records")


if __name__ == "__main__":
    main()
