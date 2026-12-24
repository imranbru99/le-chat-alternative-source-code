(() => {
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  $$('[data-toggle]').forEach(b => b.onclick = () => document.getElementById(b.dataset.toggle).classList.toggle('open'));
  $$('[data-submit]').forEach(s => s.onchange = () => s.form.submit());
  $$('[data-print]').forEach(b => b.onclick = () => print());
  document.addEventListener('submit', e => { const b = e.submitter; if (b && b.dataset.confirm && !confirm(b.dataset.confirm)) e.preventDefault(); });
  const links = $$('aside nav a').filter(a => location.pathname === a.pathname || (!['/app', '/admin'].includes(a.pathname) && location.pathname.startsWith(a.pathname + '/')));
  if (links.length) links.at(-1).classList.add('on');
  if (document.body.classList.contains('app')) {
    const es = new EventSource('/app/live'); window.live = es;
    addEventListener('pagehide', () => es.close()); addEventListener('pageshow', e => { if (e.persisted) location.reload(); });
    es.addEventListener('notification', e => {
      const d = JSON.parse(e.data), u = $('#unread'); u.hidden = false; u.textContent = +(u.textContent || 0) + 1;
      const t = document.createElement('a'); t.className = 'toast'; t.textContent = d.title; t.href = d.href || '/app/notifications'; document.body.append(t); setTimeout(() => t.remove(), 6000);
    });
  }
})();
(() => {
  document.addEventListener('click', e => {
    const c = e.target.closest('.cite');
    if (c) { const li = document.getElementById(c.hash.slice(1)); if (li) { e.preventDefault(); document.querySelectorAll('.margin .lit').forEach(x => x.classList.remove('lit')); li.classList.add('lit'); li.querySelector('details').open = true; li.scrollIntoView({ block: 'nearest' }); } return; }
    const b = e.target.closest('[data-copy]'); if (b) navigator.clipboard?.writeText(b.closest('.a').querySelector('.md').innerText).then(() => { b.textContent = 'Copied'; setTimeout(() => { b.textContent = 'Copy'; }, 1500); });
  });
  const fold = () => { if (innerWidth < 860) document.querySelectorAll('.margin details[open]').forEach(d => { d.open = false; }); }; fold();
  const form = document.getElementById('ask'); if (!form) return;
  const $ = id => document.getElementById(id), box = form.elements.text, log = $('log'), go = $('go'), file = form.elements.file, clip = $('clip');
  const fit = () => { box.style.height = 'auto'; box.style.height = Math.min(240, box.scrollHeight) + 'px'; }, down = () => scrollTo(0, document.body.scrollHeight);
  let busy = null, again = false; if (form.dataset.chat && !location.hash) down();
  box.addEventListener('input', fit); box.addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); if (!busy) form.requestSubmit(); } });
  const named = () => { clip.textContent = file.files.length > 1 ? file.files.length + ' files' : file.files[0]?.name || 'Attach'; }; file.onchange = named;
  const pr = $('prompt'); if (pr) pr.onchange = () => { if (pr.value) { box.value = pr.value + (box.value ? '\n\n' + box.value : '\n\n'); pr.value = ''; fit(); box.focus(); } };
  document.querySelectorAll('[data-fill]').forEach(b => { b.onclick = () => { box.value = b.textContent; fit(); if (!b.textContent.endsWith(':')) form.requestSubmit(); else box.focus(); }; });
  const change = $('again'); if (change) change.onclick = () => { const q = [...log.querySelectorAll('.q')].at(-1); if (!q || busy) return; again = true; box.value = q.textContent; fit(); box.focus(); };
  const add = (tag, cls, text) => { const e = document.createElement(tag); e.className = cls; e.textContent = text; log.append(e); return e; };
  form.addEventListener('submit', async e => {
    e.preventDefault(); if (busy) { busy.abort(); return; }
    const text = box.value.trim(); if (!text) return; const body = new FormData(form); if (form.dataset.chat) body.set('chat', form.dataset.chat); body.set('text', text);
    if (again) { body.set('again', '1'); const q = [...log.querySelectorAll('.q')].at(-1); while (q.nextSibling) q.nextSibling.remove(); q.remove(); again = false; }
    $('front')?.remove(); $('shelf')?.remove(); document.querySelector('.starters')?.remove(); log.hidden = false; box.value = ''; box.rows = 1; fit(); file.value = ''; named();
    add('div', 'q', text); const a = add('article', 'a wait raw', ''), md = document.createElement('div'); md.className = 'md'; a.append(md); down(); busy = new AbortController(); go.textContent = 'Stop'; let got = '', id = form.dataset.chat;
    const on = { chat: d => { id = form.dataset.chat = d.id; history.replaceState(null, '', '/app?chat=' + d.id); }, text: t => { const low = innerHeight + scrollY > document.body.scrollHeight - 120; got += t; md.textContent = got; if (low) down(); }, problem: t => { md.classList.add('problem'); md.textContent = t; box.value = text; fit(); }, done: d => { a.classList.remove('raw'); a.dataset.line = d.line; a.innerHTML = d.html + '<div class="acts"><form method="post" action="/app/lines/' + Number(d.line) + '/page"><button class="btn small ghost">Make a page</button></form><button class="btn small ghost" data-copy>Copy</button></div>'; fold(); } };
    try {
      const r = await fetch('/app/ask', { method: 'POST', headers: { accept: 'text/event-stream' }, body, signal: busy.signal }); if (r.redirected) { location.reload(); return; }
      if (!(r.headers.get('content-type') || '').includes('event-stream')) throw new Error(r.status === 413 ? 'large' : 'bad');
      const rd = r.body.pipeThrough(new TextDecoderStream()).getReader(); let buf = '';
      for (;;) { const { done, value } = await rd.read(); if (done) break; buf += value; let i; while ((i = buf.indexOf('\n\n')) >= 0) { const [n, d] = buf.slice(0, i).split('\ndata: '); buf = buf.slice(i + 2); on[n.replace('event: ', '')]?.(JSON.parse(d)); } }
    } catch (x) { if (x.name === 'AbortError') { if (id) setTimeout(() => { location.href = '/app?chat=' + id; }, 400); } else on.problem('The question could not be sent. Files may have up to 5 MB together.'); }
    a.classList.remove('wait'); busy = null; go.textContent = 'Ask'; box.focus();
  });
})();
