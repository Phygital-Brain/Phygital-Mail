import os
OUT=os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'html')
ICON={
'mail':'<path d="M4 7l8-4 8 4v10l-8 4-8-4z" opacity="0"/><rect x="3.5" y="5.5" width="17" height="13" rx="3"/><path d="M4 8l8 5.5L20 8"/>',
'send':'<path d="M20 4L10 14M20 4l-6 16-4-6-6-4z"/>',
'star':'<path d="M12 4l2.4 5 5.4.7-4 3.8 1 5.4L12 16.3 7.2 18.9l1-5.4-4-3.8 5.4-.7z"/>',
'cal':'<rect x="4" y="5.5" width="16" height="14" rx="3"/><path d="M4 10h16M9 3.5v4M15 3.5v4"/>',
'spark':'<path d="M12 3c.6 4.6 2.4 6.4 7 7-4.6.6-6.4 2.4-7 7-.6-4.6-2.4-6.4-7-7 4.6-.6 6.4-2.4 7-7z"/>',
'gear':'<path d="M5 8h9M18 8h1M5 16h1M10 16h9"/><circle cx="16" cy="8" r="2"/><circle cx="8" cy="16" r="2"/>',
'moon':'<path d="M19 14.5A7.5 7.5 0 0 1 9.5 5 7.5 7.5 0 1 0 19 14.5z"/>',
'sun':'<circle cx="12" cy="12" r="4"/><path d="M12 3v2M12 19v2M3 12h2M19 12h2M5.6 5.6L7 7M17 17l1.4 1.4M18.4 5.6L17 7M7 17l-1.4 1.4"/>',
'menu':'<path d="M5 8h14M5 12h14M5 16h14"/>',
'chev':'<path d="M7 10l5 5 5-5"/>',
'search':'<circle cx="11" cy="11" r="6"/><path d="M20 20l-4.2-4.2"/>',
'pen':'<path d="M4 20l1-4L16.5 4.5a2 2 0 0 1 3 3L8 19z"/>',
'back':'<path d="M15 5l-7 7 7 7"/>',
'arch':'<rect x="3.5" y="4.5" width="17" height="4.5" rx="1.5"/><path d="M5.5 9v8.5a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V9M10 13h4"/>',
'trash':'<path d="M5 7h14M10 7V4.5h4V7M7 7l1 12.5h8L17 7"/>',
'reply':'<path d="M10 6L4 12l6 6M4 12h10a6 6 0 0 1 6 6"/>',
'clip':'<path d="M19 11l-7 7a4.5 4.5 0 0 1-6.4-6.4l7.5-7.5a3 3 0 0 1 4.2 4.2L9.5 15.6a1.5 1.5 0 0 1-2.1-2.1L14 7"/>',
'x':'<path d="M6 6l12 12M18 6L6 18"/>',
'clock':'<circle cx="12" cy="12" r="8"/><path d="M12 7.5V12l3 2"/>',
}
def ic(n,s=20,sw=1.6): return f'<svg width="{s}" height="{s}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="{sw}" stroke-linecap="round" stroke-linejoin="round">{ICON[n]}</svg>'
LOGO='<svg width="30" height="30" viewBox="8 10 48 40" fill="none"><path d="M12 30 L32 14 L52 30 V48 H12 Z M12 30 L32 42 L52 30" stroke="currentColor" stroke-width="3.6" stroke-linecap="round" stroke-linejoin="round"/><circle cx="12" cy="30" r="4.2" fill="#2D7CFF"/><circle cx="52" cy="30" r="4.2" fill="#2D7CFF"/></svg>'
MAILS=[
('Marta Linhares','Proofs for the autumn zine are ready','Hi Noor, the printer sent the last round of proofs this morning and the cyan finally holds on the matte stock.','9:41',1),
('Joel Okafor','Re: Studio visit on Thursday','Thursday works. I can show you the new kiln room first, then we walk to lunch. Bring the sketches if you can.','8:15',1),
('Northlight Print','Your order 4471 has shipped','Good news. Your 40 risograph posters left our workshop today. Tracking details are below.','7:02',0),
('Ines Barbosa','Notes from the gallery call','Thank you for the time yesterday. I wrote down the three points we agreed on and the open question about insurance.','Yesterday',0),
('Tomás Reyes','Invoice for October','Attached is the invoice for the October sessions. Payment terms are the same as before, thirty days.','Yesterday',0),
('Hanna Voss','Quick idea for the opening night','What if the projection runs on the back wall only, and we keep the front window dark until nine?','Nov 19',0),
('Kite Hosting','Renewal reminder for phygital.example','Your domain renews in 14 days. Nothing to do if auto renew is on. You can review the plan any time.','Nov 18',0),
('Ravi Mehta','Lens test results','All three lenses passed on the older phones. The third one drops a few frames on the oldest model.','Nov 17',0),
('Studio Calma','Welcome to the weekly digest','Here is your quiet round up of what moved in the studio this week. Nine new posts, two replies.','Nov 15',0),
]
D={}
def T(**k): return k
# directions: tokens dark/light + css
D['aurora']=dict(name='Aurora',font='-apple-system,"SF Pro Text","Helvetica Neue",sans-serif',
 dark=T(page='radial-gradient(900px 600px at 8% 95%,#2a3f86 0,transparent 60%),radial-gradient(800px 500px at 95% 5%,#4a2f80 0,transparent 60%),#0B0D12',win='rgba(16,19,28,.86)',rail='rgba(255,255,255,.04)',tx='#E4EEF7',mu='#9BA7BB',fa='#7C889C',ln='rgba(228,238,247,.07)',hov='rgba(228,238,247,.05)',sel='rgba(45,124,255,.14)',ac='#2D7CFF',acx='#fff',field='rgba(255,255,255,.05)'),
 light=T(page='radial-gradient(900px 600px at 8% 95%,#bcd6ff 0,transparent 60%),radial-gradient(800px 500px at 95% 5%,#f0c9ee 0,transparent 60%),#eef2fb',win='rgba(255,255,255,.82)',rail='rgba(11,13,18,.035)',tx='#141824',mu='#5C657C',fa='#68718A',ln='rgba(20,24,36,.07)',hov='rgba(45,124,255,.06)',sel='rgba(45,124,255,.10)',ac='#2D7CFF',acx='#fff',field='rgba(20,24,36,.04)'),
 v=dict(wr=26,r=14,rowh=60,rail=72,railstyle='float',fw=500,sz=14,subj=500,glass=1))
D['slate']=dict(name='Slate',font='-apple-system,"SF Pro Text","Helvetica Neue",sans-serif',
 dark=T(page='#07080b',win='#14161b',rail='#0f1115',tx='#E6E8EC',mu='#8A8F9A',fa='#555a65',ln='rgba(255,255,255,.06)',hov='rgba(255,255,255,.04)',sel='rgba(255,255,255,.07)',ac='#2D7CFF',acx='#fff',field='rgba(255,255,255,.05)'),
 light=T(page='#d9dbe0',win='#f6f6f7',rail='#ececee',tx='#1a1c21',mu='#6c7078',fa='#a5a8b0',ln='rgba(0,0,0,.07)',hov='rgba(0,0,0,.035)',sel='rgba(0,0,0,.06)',ac='#2D7CFF',acx='#fff',field='rgba(0,0,0,.04)'),
 v=dict(wr=12,r=8,rowh=48,rail=64,railstyle='flat',fw=500,sz=13.5,subj=500,glass=0))
D['paper']=dict(name='Paper',font='"New York",ui-serif,Georgia,serif',sans='-apple-system,"SF Pro Text",sans-serif',
 dark=T(page='#1b1916',win='#1f1d1a',rail='transparent',tx='#EDE8DF',mu='#9a9386',fa='#645e54',ln='rgba(237,232,223,.08)',hov='rgba(237,232,223,.04)',sel='rgba(237,232,223,.07)',ac='#2D7CFF',acx='#fff',field='rgba(237,232,223,.05)'),
 light=T(page='#e9e3d8',win='#faf7f1',rail='transparent',tx='#26231e',mu='#7a7468',fa='#b3ab9c',ln='rgba(38,35,30,.09)',hov='rgba(38,35,30,.035)',sel='rgba(38,35,30,.06)',ac='#2D7CFF',acx='#fff',field='rgba(38,35,30,.045)'),
 v=dict(wr=18,r=12,rowh=68,rail=68,railstyle='min',fw=500,sz=15,subj=500,glass=0))
D['orb']=dict(name='Orb',font='ui-rounded,"SF Pro Rounded",-apple-system,sans-serif',
 dark=T(page='radial-gradient(700px 500px at 20% 100%,#1c3a73 0,transparent 65%),radial-gradient(600px 400px at 90% 0,#1a5666 0,transparent 60%),#090c12',win='rgba(14,18,27,.9)',rail='rgba(255,255,255,.035)',tx='#E4EEF7',mu='#8FA0B8',fa='#566379',ln='rgba(228,238,247,.06)',hov='rgba(137,180,255,.07)',sel='rgba(45,124,255,.18)',ac='#2D7CFF',acx='#fff',field='rgba(255,255,255,.055)',card='rgba(255,255,255,.045)'),
 light=T(page='radial-gradient(700px 500px at 20% 100%,#cfe3ff 0,transparent 65%),radial-gradient(600px 400px at 90% 0,#d4f1ef 0,transparent 60%),#e6eefa',win='rgba(238,244,253,.9)',rail='rgba(45,124,255,.06)',tx='#16202e',mu='#66758c',fa='#a6b2c4',ln='rgba(22,32,46,.06)',hov='rgba(45,124,255,.07)',sel='rgba(45,124,255,.12)',ac='#2D7CFF',acx='#fff',field='rgba(22,32,46,.045)',card='rgba(255,255,255,.95)'),
 v=dict(wr=34,r=22,rowh=64,rail=76,railstyle='orb',fw=500,sz=14.5,subj=600,glass=1))

def css(d,th):
    t=d[th]; v=d['v']; sans=d.get('sans',d['font'])
    card=t.get('card')
    rowcard = card is not None
    return f"""
*{{box-sizing:border-box;margin:0;padding:0}}
html,body{{width:1280px;height:820px;overflow:hidden}}
body{{font-family:{d['font']};font-size:{v['sz']}px;color:{t['tx']};background:{t['page']};-webkit-font-smoothing:antialiased;padding:28px}}
.win{{width:1224px;height:764px;border-radius:{v['wr']}px;background:{t['win']};display:flex;overflow:hidden;position:relative;
 box-shadow:0 30px 80px rgba(0,0,0,{.45 if th=='dark' else .14}),0 0 0 1px {t['ln']};{'backdrop-filter:blur(30px);' if v['glass'] else ''}}}
.rail{{width:{v['rail']}px;flex:none;display:flex;flex-direction:column;align-items:center;padding:22px 0 18px;gap:6px;color:{t['mu']};
 {'background:'+t['rail']+';margin:14px 0 14px 14px;height:calc(100% - 28px);border-radius:'+str(v['r']+8)+'px;' if v['railstyle'] in('float','orb') else ''}
 {'background:'+t['rail']+';border-right:1px solid '+t['ln']+';' if v['railstyle']=='flat' else ''}
 {'padding-top:26px;' if v['railstyle']=='min' else ''}}}
.rail .logo{{color:{t['tx']};margin-bottom:18px;height:34px;display:grid;place-items:center}}
.rb{{width:{40 if v['railstyle']!='orb' else 46}px;height:{40 if v['railstyle']!='orb' else 46}px;display:grid;place-items:center;border-radius:{ {'float':12,'flat':8,'min':20,'orb':999}[v['railstyle']] }px;position:relative}}
.rb.on{{background:{t['sel']};color:{t['tx']}}}
{'.rb.on::before{content:"";position:absolute;left:-12px;top:12px;width:3px;height:16px;border-radius:3px;background:'+t['ac']+'}' if v['railstyle']=='flat' else ''}
{'.rb.on{background:transparent}.rb.on::after{content:"";position:absolute;bottom:3px;width:4px;height:4px;border-radius:9px;background:'+t['ac']+'}' if v['railstyle']=='min' else ''}
.rb .badge{{position:absolute;top:7px;right:7px;width:7px;height:7px;border-radius:9px;background:{t['ac']}}}
.sp{{flex:1}}
.main{{flex:1;display:flex;flex-direction:column;min-width:0;padding:0 {28 if v['wr']>20 else 24}px 0 {18 if v['railstyle'] in('float','orb') else 28}px}}
.top{{height:76px;display:flex;align-items:center;gap:14px;flex:none}}
.title{{display:flex;align-items:center;gap:8px;font-size:{22 if d['name']!='Paper' else 26}px;font-weight:{600 if d['name']!='Slate' else 600};letter-spacing:-.02em;padding:6px 10px 6px 4px;border-radius:{v['r']}px;margin-left:-4px}}
.title .mi{{color:{t['mu']}}}
.title .ch{{color:{t['fa']};margin-left:-2px}}
.count{{font-size:12.5px;color:{t['mu']};font-weight:500;margin-left:4px;font-family:{sans}}}
.tsp{{flex:1}}
.search{{display:flex;align-items:center;gap:9px;height:38px;width:250px;padding:0 14px;border-radius:{min(v['r'],19)+ (6 if v['r']>=22 else 0)}px;background:{t['field']};color:{t['fa']};font-size:13.5px;font-family:{sans}}}
.btn{{height:38px;padding:0 18px;border-radius:{min(v['r'],19) + (6 if v['r']>=22 else 0)}px;background:{t['ac']};color:{t['acx']};display:flex;align-items:center;gap:8px;font-weight:600;font-size:13.5px;font-family:{sans}}}
.btn{{{'box-shadow:0 6px 16px rgba(45,124,255,.28);' if d['name']=='Aurora' and th=='light' else ''}}}
.ghost{{background:{t['field']};color:{t['tx']}}}
.list{{flex:1;overflow:hidden;display:flex;flex-direction:column;{'gap:10px;padding:4px 2px;' if rowcard else ''}}}
.row{{height:{v['rowh']}px;flex:none;display:grid;grid-template-columns:20px 190px 1fr 92px;align-items:center;padding:0 16px 0 8px;border-radius:{v['r']}px;position:relative;
 {'background:'+card+';box-shadow:0 0 0 1px '+t['ln']+(',0 6px 16px rgba(30,60,120,.07)' if th=='light' else '')+';' if rowcard else ('' if d['name']=='Aurora' else 'border-bottom:1px solid '+t['ln']+';')+'border-radius:'+str(v['r'] if d['name']!='Slate' else 0)+'px;'}}}
.row .dot{{width:8px;height:8px;border-radius:9px;background:transparent;justify-self:center}}
.row.un .dot{{background:{t['ac']}}}
.row .who{{font-weight:{ 600 if d['name']!='Paper' else 500};white-space:nowrap;overflow:hidden;text-overflow:ellipsis;padding-right:16px;font-family:{sans if d['name']=='Paper' else d['font']}}}
.row:not(.un) .who{{font-weight:500;color:{t['tx']}}}
.row .mid{{white-space:nowrap;overflow:hidden;text-overflow:ellipsis;color:{t['mu']};padding-right:20px}}
.row .mid b{{color:{t['tx']};font-weight:{v['subj']};margin-right:12px}}
.row:not(.un) .mid b{{font-weight:400}}
.row .dt{{text-align:right;color:{t['fa']};font-size:12.5px;font-family:{sans}}}
.row.hv{{background:{t['hov']}}}
.acts{{position:absolute;right:14px;top:50%;transform:translateY(-50%);display:none;gap:4px;color:{t['mu']};padding-left:30px;background:linear-gradient(90deg,transparent,{t['win'] if not rowcard else 'transparent'} 30%)}}
.row.hv .acts{{display:flex;background:none;align-items:center}}
.row.hv .dt{{opacity:0}}
.acts i{{width:34px;height:34px;border-radius:{min(v['r'],17)}px;display:grid;place-items:center;background:{t['field']}}}
.acts i:hover{{color:{t['tx']}}}
.menu{{position:absolute;left:{v['rail']+ (30 if v['railstyle'] in('float','orb') else 22)}px;top:68px;width:250px;border-radius:{v['r']}px;background:{'#ffffff' if th=='light' else '#1b1f2a'};padding:8px;box-shadow:0 20px 50px rgba(0,0,0,.28),0 0 0 1px {t['ln']};z-index:5;font-family:{sans};font-size:13.5px}}
.menu div{{display:flex;align-items:center;gap:10px;padding:9px 12px;border-radius:{max(v['r']-4,6)}px;color:{t['mu']}}}
.menu div.on{{background:{t['sel']};color:{t['tx']}}}
.menu small{{margin-left:auto;font-size:12px;color:{t['fa']}}}
.menu hr{{border:0;height:1px;background:{t['ln']};margin:6px 8px}}
.menu .h{{font-size:11px;letter-spacing:.08em;text-transform:uppercase;color:{t['fa']};padding:8px 12px 4px}}
.av{{width:9px;height:9px;border-radius:9px}}
/* read */
.bar{{height:76px;display:flex;align-items:center;gap:6px;flex:none;color:{t['mu']}}}
.bar .rb2{{width:40px;height:40px;border-radius:{min(v['r'],20)}px;display:grid;place-items:center}}
.bar .rb2.bk{{background:{t['field']};color:{t['tx']};margin-right:10px}}
.read{{flex:1;overflow:hidden;padding:0 8px 0 {8 if d['name']!='Paper' else 8}px;max-width:860px;width:100%;margin:0 auto}}
.read h1{{font-size:{28 if d['name']!='Paper' else 34}px;font-weight:{600 if d['name']!='Paper' else 500};letter-spacing:-.025em;line-height:1.2;margin:6px 0 22px}}
.meta{{display:flex;align-items:center;gap:14px;margin-bottom:26px;font-family:{sans}}}
.avatar{{width:44px;height:44px;border-radius:999px;display:grid;place-items:center;font-weight:600;font-size:15px;color:#fff;background:linear-gradient(140deg,#2D7CFF,#7aa8ff)}}
.meta .n{{font-weight:600;font-size:14.5px}} .meta .e{{color:{t['mu']};font-size:13px;margin-top:2px}} .meta .d{{margin-left:auto;color:{t['fa']};font-size:13px}}
.body{{font-size:{15.5 if d['name']!='Paper' else 17.5}px;line-height:1.65;color:{t['tx']};opacity:.92}}
.body p{{margin-bottom:16px}}
.quick{{display:flex;gap:10px;margin-top:26px;font-family:{sans}}}
.chip{{height:36px;padding:0 16px;border-radius:999px;background:{t['field']};display:flex;align-items:center;gap:8px;color:{t['mu']};font-size:13px}}
.chip.ai{{color:{t['ac']};background:rgba(45,124,255,.12)}}
/* compose */
.comp{{flex:1;max-width:860px;width:100%;margin:0 auto;display:flex;flex-direction:column;padding-bottom:26px}}
.fld{{display:flex;align-items:center;gap:14px;height:{50 if d['name']!='Slate' else 44}px;border-bottom:1px solid {t['ln']};font-family:{sans};font-size:14px}}
.fld label{{width:56px;color:{t['fa']};font-size:13px}}
.pill{{display:inline-flex;align-items:center;gap:8px;height:28px;padding:0 12px;border-radius:999px;background:{t['field']};font-size:13px}}
.fld.subj{{font-size:{19 if d['name']!='Paper' else 22}px;font-weight:600;font-family:{d['font']};letter-spacing:-.015em}}
.cbody{{flex:1;padding-top:22px;font-size:{15.5 if d['name']!='Paper' else 17.5}px;line-height:1.65}}
.cbody p{{margin-bottom:14px}}
.caret{{display:inline-block;width:2px;height:1.1em;background:{t['ac']};vertical-align:text-bottom;margin-left:1px}}
.sugg{{margin:0 0 16px;padding:14px 16px;border-radius:{v['r']}px;background:rgba(45,124,255,.10);display:flex;gap:12px;align-items:flex-start;font-family:{sans};font-size:13.5px;color:{t['tx']};line-height:1.5}}
.sugg svg{{color:{t['ac']};flex:none;margin-top:1px}} .sugg b{{color:{t['ac']};font-weight:600}}
.ctool{{display:flex;align-items:center;gap:8px;color:{t['mu']};padding-top:6px}}
.ctool .rb2{{width:38px;height:38px;border-radius:{min(v['r'],19)}px;display:grid;place-items:center;background:{t['field']}}}
"""

def rail(active='mail',th='dark'):
    items=[('mail',1),('send',0),('star',0),('cal',0),('spark',0)]
    h='<div class="rail"><div class="logo">'+LOGO+'</div>'
    for n,b in items:
        h+=f'<div class="rb{" on" if n==active else ""}">{ic(n,21)}{"<span class=badge></span>" if (n=="mail" and False) else ""}</div>'
    h+='<div class="sp"></div>'
    h+=f'<div class="rb">{ic("sun" if th=="dark" else "moon",20)}</div><div class="rb">{ic("gear",20)}</div></div>'
    return h

def top(extra=''):
    return f'''<div class="top"><div class="title"><span class="mi">{ic('menu',20)}</span>Inbox<span class="ch">{ic('chev',18)}</span><span class="count">3 unread</span></div><div class="tsp"></div><div class="search">{ic('search',17)}Search mail</div><div class="btn">{ic('pen',17)}New mail</div></div>'''

def listscreen(d,th,menu=False):
    rows=''
    for i,(w,s,p,dt,un) in enumerate(MAILS):
        hv=' hv' if i==2 else ''
        un_=' un' if un or i==2 and False else ''
        if i==2: un_=''
        rows+=f'<div class="row{" un" if un else ""}{hv}"><div class="dot"></div><div class="who">{w}</div><div class="mid"><b>{s}</b>{p}</div><div class="dt">{dt}</div><div class="acts"><i>{ic("arch",18)}</i><i>{ic("trash",18)}</i><i>{ic("clock",18)}</i></div></div>'
    mn=''
    if menu: mn=''
    return rail('mail',th)+f'<div class="main">{top()}<div class="list">{rows}</div></div>'+mn

def readscreen(d,th):
    return rail('mail',th)+f'''<div class="main"><div class="bar"><div class="rb2 bk">{ic('back',20)}</div><div class="tsp" style="flex:1"></div><div class="rb2">{ic('arch',20)}</div><div class="rb2">{ic('trash',20)}</div><div class="rb2">{ic('clock',20)}</div></div>
<div class="read"><h1>Proofs for the autumn zine are ready</h1>
<div class="meta"><div class="avatar">ML</div><div><div class="n">Marta Linhares</div><div class="e">marta@linhares-studio.example  to me</div></div><div class="d">Today, 9:41</div></div>
<div class="body"><p>Hi Noor,</p><p>The printer sent the last round of proofs this morning and the cyan finally holds on the matte stock. The grey pages are softer than we feared, which I think suits the essay about the harbour.</p><p>Two small things before we approve. The page numbers sit a little close to the fold on spread six, and the back cover needs your final line. Can you look at the PDF today?</p><p>If it all looks right to you, we send it to press on Monday and the zines arrive in time for the opening.</p><p>Thank you,<br>Marta</p></div>
<div class="quick"><div class="chip">{ic('reply',16)}Reply</div><div class="chip ai">{ic('spark',16)}Assistant: draft a reply</div><div class="chip">{ic('clip',16)}proofs-v3.pdf  4.2 MB</div></div></div></div>'''

def compscreen(d,th):
    return rail('send',th)+f'''<div class="main"><div class="bar"><div class="rb2 bk">{ic('back',20)}</div><div style="margin-left:4px;font-size:15px;font-weight:600">Reply</div><div style="flex:1"></div><div class="chip" style="color:{d[th]['mu']}">Saved to drafts</div><div class="rb2">{ic('x',20)}</div></div>
<div class="comp"><div class="fld"><label>To</label><span class="pill"><span class="av" style="background:#2D7CFF"></span>Marta Linhares</span></div>
<div class="fld subj"><label style="font-size:13px;font-weight:400;font-family:-apple-system,sans-serif">Subject</label>Re: Proofs for the autumn zine are ready</div>
<div class="cbody"><div class="sugg">{ic('spark',18)}<div><b>Assistant</b> wrote a first draft from the proofs and your last mail to Marta. Edit anything you like before you send.</div></div>
<p>Hi Marta,</p><p>Thank you, the proofs look lovely. I agree about the grey pages, they feel calm next to the harbour essay.</p><p>I will check spread six today and send you the final back cover line by this evening. If nothing else comes up, Monday works for press.<span class="caret"></span></p></div>
<div class="ctool"><div class="btn">Send {ic('send',16)}</div><div class="rb2">{ic('clip',19)}</div><div class="rb2">{ic('clock',19)}</div><div style="flex:1"></div><div class="chip ai">{ic('spark',16)}Assistant</div></div></div></div>'''

def build(key,th,scr):
    d=D[key]
    body={'list':listscreen,'read':readscreen,'compose':compscreen}[scr](d,th)
    return f'<!doctype html><html><head><meta charset=utf-8><title>{d["name"]} {th} {scr}</title><style>{css(d,th)}</style></head><body><div class="win">{body}</div></body></html>'

def menuhtml():
    return f'''<div class="menu"><div class="h">Accounts</div><div class="on"><span class="av" style="background:#2D7CFF"></span>All accounts<small>3</small></div><div><span class="av" style="background:#7aa8ff"></span>Studio<small>2</small></div><div><span class="av" style="background:#c9a7ff"></span>Personal<small>1</small></div><hr><div class="h">Folders</div><div class="on">{ic('mail',18)}Inbox<small>3</small></div><div>{ic('star',18)}Starred</div><div>{ic('send',18)}Sent</div><div>{ic('pen',18)}Drafts<small>1</small></div><div>{ic('arch',18)}Archive</div><div>{ic('trash',18)}Trash</div></div>'''
def menuscreen(d,th): return listscreen(d,th)+menuhtml()
def emptyscreen(d,th):
    return rail('mail',th)+f'''<div class="main">{top().replace('3 unread','all read')}<div style="flex:1;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:14px;padding-bottom:70px;font-family:-apple-system,sans-serif"><div style="width:84px;height:84px;border-radius:999px;background:rgba(45,124,255,.10);display:grid;place-items:center;color:#2D7CFF">{ic('mail',34,1.5)}</div><div style="font-size:20px;font-weight:600;letter-spacing:-.015em">Inbox zero</div><div style="color:{d[th]['mu']};font-size:14px">Nothing new. Enjoy the quiet.</div></div></div>'''
def loadscreen(d,th):
    rows=''.join(f'<div class="row"><div class="dot"></div><div class="who"><span class="sk" style="width:{110+(i*37)%60}px"></span></div><div class="mid"><span class="sk" style="width:{220+(i*53)%100}px;margin-right:14px"></span><span class="sk" style="width:{160+(i*71)%120}px;opacity:.6"></span></div><div class="dt"><span class="sk" style="width:44px"></span></div></div>' for i in range(9))
    return rail('mail',th)+f'<div class="main">{top()}<div class="list">{rows}</div></div>'
SK=lambda th,d:f".sk{{display:inline-block;height:12px;border-radius:999px;background:linear-gradient(90deg,rgba(128,140,170,.14),rgba(128,140,170,.26),rgba(128,140,170,.14));vertical-align:middle}}.search{{box-shadow:0 0 0 2px rgba(45,124,255,.4)}}"
SCR={'list':listscreen,'read':readscreen,'compose':compscreen,'menu':menuscreen,'empty':emptyscreen,'loading':loadscreen}
def build(key,th,scr):
    d=D[key]; body=SCR[scr](d,th); extra=SK(th,d) if scr in('empty','loading') else ''
    return f'<!doctype html><html><head><meta charset=utf-8><title>{d["name"]} {th} {scr}</title><style>{css(d,th)}{extra}</style></head><body><div class="win">{body}</div></body></html>'
for th in('dark','light'):
    for sc in('menu','empty','loading'):
        open(f'{OUT}/aurora-{th}-{sc}.html','w').write(build('aurora',th,sc))
for k in D:
    for th in('dark','light'):
        for s in('list','read','compose'):
            open(f'{OUT}/{k}-{th}-{s}.html','w').write(build(k,th,s))
print('ok')
