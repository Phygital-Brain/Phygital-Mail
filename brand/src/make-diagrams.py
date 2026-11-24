#!/usr/bin/env python3
"""Writes the docs images as HTML (brand/src/out/*.html); render.sh turns
them into PNGs in docs/images/. Phygital family: night ground, flat colour
fields, no gradients, glows, pills or small-caps labels; Anybody for display,
Hanken Grotesk for text. One huge statement per image, a few words, a drawn
shape. Every claim is in docs/privacy.md, docs/where-your-data-lives.md or
docs/benchmarks.md."""
import os

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, "out")
os.makedirs(OUT, exist_ok=True)

HEAD = """<!doctype html><html><head><meta charset="utf-8">
<link href="https://fonts.googleapis.com/css2?family=Anybody:wdth,wght@100..150,500..900&family=Hanken+Grotesk:wght@400;500;600;700;800&display=block" rel="stylesheet">
<style>
*{box-sizing:border-box;margin:0;padding:0}
html,body{width:1600px;height:HPX;background:#0B0D12;color:#F1EDE4;font-family:"Hanken Grotesk",sans-serif;overflow:hidden}
body{padding:64px}
.d{font-family:Anybody,sans-serif;font-stretch:150%;font-weight:900;text-transform:uppercase;letter-spacing:-.02em;line-height:.92}
.t{font-size:30px;line-height:1.3;font-weight:600}
.blue{background:#2D7CFF;color:#fff}.paper{background:#F1EDE4;color:#0B0D12}.card{background:#161A22}
.f{border-radius:28px;padding:48px;position:relative;overflow:hidden}
svg{display:block}
</style></head><body>"""

# Drawn shapes, flat, in the palette.
def ENVELOPE(c, s):
    return f'<svg width="{s}" height="{s*0.72:.0f}" viewBox="0 0 100 72"><rect x="3" y="3" width="94" height="66" rx="8" fill="none" stroke="{c}" stroke-width="6"/><path d="M6 8 L50 42 L94 8" fill="none" stroke="{c}" stroke-width="6" stroke-linejoin="round"/></svg>'
def LOCK(c, s, hole="#2D7CFF"):
    return f'<svg width="{s}" height="{s*1.2:.0f}" viewBox="0 0 100 120"><path d="M25 52 V34 a25 25 0 0 1 50 0 V52" fill="none" stroke="{c}" stroke-width="12" stroke-linecap="round"/><rect x="8" y="50" width="84" height="66" rx="14" fill="{c}"/><circle cx="50" cy="80" r="9" fill="{hole}"/><rect x="46" y="84" width="8" height="18" rx="4" fill="{hole}"/></svg>'
def SCREEN(c, s):
    return f'<svg width="{s}" height="{s*0.8:.0f}" viewBox="0 0 100 80"><rect x="4" y="4" width="92" height="58" rx="8" fill="none" stroke="{c}" stroke-width="6"/><rect x="36" y="64" width="28" height="8" fill="{c}"/><rect x="24" y="72" width="52" height="6" rx="3" fill="{c}"/></svg>'
def SERVER(c, s):
    r = "".join(f'<rect x="10" y="{y}" width="80" height="26" rx="7" fill="none" stroke="{c}" stroke-width="6"/><circle cx="74" cy="{y+13}" r="5" fill="{c}"/>' for y in (6, 38, 70))
    return f'<svg width="{s}" height="{s}" viewBox="0 0 100 100">{r}</svg>'

SIZES = {}

def page(name, h, body):
    SIZES[name] = h
    with open(os.path.join(OUT, name + ".html"), "w") as f:
        f.write(HEAD.replace("HPX", f"{h}px") + f"<!--size 1600,{h}-->" + body + "</body></html>")

# 1. Promises: a bento of words.
page("promises", 900, f"""
<style>.g{{display:grid;grid-template-columns:1.3fr 1fr 1fr;grid-template-rows:1fr 1fr;gap:20px;height:100%}}
.g .f{{display:flex;flex-direction:column;justify-content:space-between}}.w{{font-size:40px}}.s{{font-size:28px;font-weight:600;line-height:1.25;max-width:420px}}</style>
<div class="g">
 <div class="f blue" style="grid-row:span 2">{LOCK('#fff',150)}<div><div class="d" style="font-size:78px">Private<br>by design</div><div class="s" style="margin-top:22px">No account with us. No tracking.</div></div></div>
 <div class="f paper"><div class="d w">Encrypted</div><div class="s">AES-256 on Mac.</div></div>
 <div class="f card"><div class="d w" style="color:#7FA9FF">Open</div><div class="s">Open source, AGPL-3.0.</div></div>
 <div class="f card"><div class="d w" style="color:#7FA9FF">Local</div><div class="s">Your mail stays on your computer.</div></div>
 <div class="f paper"><div class="d w">Direct</div><div class="s">No middle man.</div></div>
</div>""")

# 2. Direct: two drawn ends and one thick line.
page("direct", 760, f"""
<style>.row{{display:flex;align-items:center;margin-top:80px}}.end{{display:flex;flex-direction:column;align-items:center;gap:22px;width:320px}}.lbl{{font-size:32px;font-weight:700}}
.wire{{flex:1;height:18px;border-radius:9px;background:#2D7CFF;margin:0 0 60px}}.x{{margin-top:64px;font-size:30px;font-weight:600;color:#A7A39A}}
.x s{{text-decoration-thickness:5px;text-decoration-color:#2D7CFF;color:#F1EDE4}}</style>
<div class="d" style="font-size:124px">No middle<br>man</div>
<div class="row"><div class="end">{SCREEN('#F1EDE4',190)}<div class="lbl">Your computer</div></div><div class="wire"></div><div class="end">{SERVER('#F1EDE4',150)}<div class="lbl">Your mail server</div></div></div>
<div class="x">Many apps pass your mail through <s>their cloud</s>. This one does not.</div>""")

# 3. Encryption: one number on a field.
page("encryption", 900, f"""
<style>.g{{display:grid;grid-template-columns:1fr 560px;gap:20px;height:100%}}.g .f{{display:flex;flex-direction:column;justify-content:space-between}}</style>
<div class="g">
 <div class="f blue"><div class="d" style="font-size:210px">AES<br>256</div><div class="t" style="font-size:38px">Your mail, locked in an encrypted disk on Mac.</div></div>
 <div class="f paper" style="align-items:flex-start">{LOCK('#0B0D12',200)}<div class="t" style="font-size:34px">Key in the Keychain. Closed when you quit.</div></div>
</div>""")

# 4. Speed: one giant number.
page("speed", 900, """
<style>.g{display:grid;grid-template-columns:1.6fr 1fr;grid-template-rows:1fr 1fr 1fr;gap:20px;height:100%}.n{font-size:72px}.s{font-size:26px;font-weight:600;margin-top:10px}</style>
<div class="g">
 <div class="f blue" style="grid-row:span 3;display:flex;flex-direction:column;justify-content:space-between"><div class="d" style="font-size:72px">Starts in</div><div class="d" style="font-size:220px;line-height:.8">0.31<span style="font-size:100px">s</span></div></div>
 <div class="f card"><div class="d n" style="color:#7FA9FF">25 ms</div><div class="s">to reopen</div></div>
 <div class="f paper"><div class="d n">300 MB</div><div class="s">of memory</div></div>
 <div class="f card"><div class="d n" style="color:#7FA9FF">57 MB</div><div class="s">the whole app</div></div>
</div>""")

# 5. Local: the envelope stays home.
page("local", 900, f"""
<style>.g{{display:grid;grid-template-columns:1fr 1fr;gap:20px;height:100%}}.g .f{{display:flex;flex-direction:column}}.li{{font-size:38px;font-weight:700;padding:14px 0}}.li span{{color:#2D7CFF;margin-right:18px}}</style>
<div class="g">
 <div class="f paper" style="justify-content:space-between">{ENVELOPE('#0B0D12',220)}<div class="d" style="font-size:110px">Stays<br>with you</div></div>
 <div class="f card" style="justify-content:center">
  <div class="t" style="color:#A7A39A;margin-bottom:24px">It only leaves for</div>
  <div class="li"><span>&#9679;</span>your mail server</div>
  <div class="li"><span>&#9679;</span>an AI you add</div>
  <div class="li"><span>&#9679;</span>images you allow</div>
  <div class="t" style="color:#A7A39A;margin-top:30px">No analytics. No cloud copy.</div>
 </div>
</div>""")

# 6. How it works: three fields, few words.
page("how-it-works", 900, f"""
<style>.g{{display:grid;grid-template-columns:1fr 1fr 1fr;gap:20px;height:610px;margin-top:46px}}.g .f{{display:flex;flex-direction:column;justify-content:space-between}}.h{{font-size:50px}}.s{{font-size:26px;font-weight:600;line-height:1.35;margin-top:14px}}</style>
<div class="d" style="font-size:100px">How it works</div>
<div class="g">
 <div class="f card">{SCREEN('#F1EDE4',140)}<div><div class="d h">The app</div><div class="s">Window and engine, on your computer.</div></div></div>
 <div class="f blue">{LOCK('#fff',110)}<div><div class="d h">Your data</div><div class="s">Encrypted disk on Mac. Keys in the Keychain.</div></div></div>
 <div class="f paper">{SERVER('#0B0D12',120)}<div><div class="d h">Outside</div><div class="s">Your mail server. An AI only if you add one.</div></div></div>
</div>""")

if __name__ == "__main__":
    print("ok", len(SIZES))

# 7. Feature walls: one image per group, names only. Source: the docs.
import re, math
FEATURES = os.path.join(HERE, "features.md")
def walls():
    groups, cur = [], None
    for line in open(FEATURES):
        if line.startswith("## "):
            cur = [line[3:].strip(), []]; groups.append(cur)
        m = re.match(r"- \*\*(.+?)\*\*", line)
        if m and cur:
            cur[1].append(m.group(1))
    looks = [("blue", "#fff", "#fff"), ("paper", "#0B0D12", "#0B0D12"), ("card", "#F1EDE4", "#7FA9FF")]
    for i, (g, names) in enumerate(groups):
        cls, fg, dot = looks[i % 3]
        rows = math.ceil(len(names) / 2)
        h = max(760, 200 + rows * 58)
        items = "".join(f'<div class="it"><span style="color:#2D7CFF">&#9679;</span>{n.replace("Beta: ", "")}{" <em>beta</em>" if n.startswith("Beta: ") else ""}</div>' for n in names)
        slug = re.sub(r"[^a-z]+", "-", g.lower()).strip("-")
        page("features-" + slug, h, f"""
<style>.g{{display:grid;grid-template-columns:500px 1fr;gap:20px;height:100%}}.l{{display:flex;flex-direction:column;justify-content:space-between}}
.n{{font-size:150px;line-height:.85}}.list{{display:grid;grid-template-columns:1fr 1fr;column-gap:36px;align-content:center;padding:36px 48px}}
.it{{font-size:25px;font-weight:700;line-height:1.2;padding:13px 0;display:flex;gap:14px}}.it em{{font-style:normal;font-weight:600;color:#A7A39A;margin-left:8px}}</style>
<div class="g">
 <div class="f {cls} l"><div class="d" style="font-size:46px;line-height:1">{g}</div><div><div class="d n">{len(names)}</div><div class="t" style="margin-top:12px">things it can do</div></div></div>
 <div class="f card list">{items}</div>
</div>""")
    return groups

if __name__ == "__main__":
    print("walls", len(walls()))

# 8. Privacy masking: what you see, and what the AI sees. Fake data only;
# the placeholder shape is core/ai/mask/mask.go's {{KIND_hash}}.
def m(kind):
    return f'<span class="ph">{kind}</span>'
page("masking", 760, f"""
<style>.g{{display:grid;grid-template-columns:1fr 1fr;gap:20px;height:430px;margin-top:40px}}.g .f{{display:flex;flex-direction:column}}.k{{margin-top:34px;font-size:28px;font-weight:700;color:#A7A39A}}.k b{{color:#F1EDE4}}
.lab{{font-size:30px;font-weight:800;margin-bottom:30px}}.mail{{font-size:32px;line-height:1.65;font-weight:600}}
.ph{{display:inline-block;background:#0B0D12;color:#7FA9FF;border-radius:10px;padding:0 14px;line-height:1.45;font-weight:800;font-size:26px;letter-spacing:.02em}}
.hl{{background:#F7D774;border-radius:6px;padding:0 6px}}</style>
<div class="d" style="font-size:84px">Hidden from the AI</div>
<div class="g">
 <div class="f paper"><div class="lab">What you see</div><div class="mail">Hi Sam, call me on <span class="hl">+44 20 7946 0000</span>. Card <span class="hl">4242 4242 4242 4242</span>. Code <span class="hl">381920</span>. Write to <span class="hl">alex</span>@example.com.</div></div>
 <div class="f blue"><div class="lab">What the AI sees</div><div class="mail">Hi Sam, call me on {m('PHONE')}. Card {m('BANK_CARD')}. Code {m('CODE')}. Write to {m('EMAIL')}@example.com.</div></div>
</div>
<div class="k">Each kind can be <b>masked</b>, <b>warned</b> or <b>blocked</b>: keys, ID and card numbers, codes, phones, emails, names, addresses, accounts.</div>""")

# 9. Hero (README top) and social preview (GitHub settings). Same picture.
MARK = ('<svg width="{s}" height="{s}" viewBox="4 8 56 46"><path d="M12 30 L32 14 L52 30 V48 H12 Z M12 30 L32 42 L52 30" '
        'fill="none" stroke="{c}" stroke-width="3.6" stroke-linecap="round" stroke-linejoin="round"/>'
        '<circle cx="12" cy="30" r="4" fill="{dot}"/><circle cx="52" cy="30" r="4" fill="{dot}"/></svg>')
def hero(name):
    page(name, 800 if name == "header" else 800, f"""
<style>body{{padding:0}}.g{{display:grid;grid-template-columns:62% 38%;width:100%;height:100vh}}
.l{{padding:80px 72px;display:flex;flex-direction:column;justify-content:space-between}}
.r{{background:#2D7CFF;display:flex;align-items:center;justify-content:center}}
.w{{display:flex;gap:16px;flex-wrap:wrap}}.w span{{font-size:30px;font-weight:800}}.w i{{font-style:normal;color:#2D7CFF;font-size:30px}}</style>
<div class="g">
 <div class="l">
  <div class="d" style="font-size:112px">Phygital<br>Mail</div>
  <div><div style="font-size:44px;font-weight:700;line-height:1.2;max-width:820px">Private mail, straight to your server.</div>
  <div class="w" style="margin-top:34px"><span>Encrypted</span><i>&#9679;</i><span>Local</span><i>&#9679;</i><span>Open source</span><i>&#9679;</i><span>Fast</span></div></div>
 </div>
 <div class="r">{MARK.format(s=340, c="#F1EDE4", dot="#0B0D12")}</div>
</div>""")
hero("header")
hero("social-preview")
