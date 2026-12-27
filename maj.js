// Écran de mise à jour : orage noir et jaune, chargement et nouveautés.
'use strict';
(() => {
  const css = document.createElement('style');
  css.textContent = `
#bUpdate{border-color:#ffd400;color:#ffd400;font-style:italic;font-weight:900;position:relative}
#bUpdate.new{background:#ffd400;color:#0a0a0a;animation:majPulse 1.4s ease-in-out infinite}
@keyframes majPulse{50%{box-shadow:0 0 24px 2px #ffd400}}
#maj{position:fixed;inset:0;width:100vw;height:100vh;max-width:none;max-height:none;margin:0;padding:0;border:0;background:#050505;color:#fffbe6;overflow:auto}
#maj canvas{position:fixed;inset:0;width:100%;height:100%;pointer-events:none}
#maj .tape{position:sticky;top:0;z-index:2;height:14px;background:repeating-linear-gradient(-55deg,#ffd400 0 22px,#0a0a0a 22px 44px)}
#maj .in{position:relative;z-index:1;max-width:1000px;margin:0 auto;padding:22px 26px 36px}
#maj header{margin:0;justify-content:space-between}
#maj h2{font:italic 900 clamp(30px,5vw,56px)/1 Impact,"Arial Narrow",sans-serif;letter-spacing:3px;text-transform:uppercase;color:#0a0a0a;background:#ffd400;padding:8px 46px 10px 18px;clip-path:polygon(0 0,100% 0,calc(100% - 30px) 100%,0 100%)}
#maj .grid{display:grid;grid-template-columns:300px 1fr;gap:30px;margin-top:26px;align-items:start}
#maj .core{text-align:center}
#maj .bolt{width:210px;height:300px;filter:drop-shadow(0 0 18px #ffd40088);overflow:visible}
#maj .bolt .shell{fill:#141200;stroke:#ffd400;stroke-width:2.5;stroke-linejoin:bevel}
#maj .bolt .fill{fill:#ffd400}
#maj .bolt rect{transition:y .25s linear}
#maj.busy .bolt{animation:majShake .35s steps(3) infinite}
@keyframes majShake{33%{transform:translate(2px,-1px)}66%{transform:translate(-2px,1px)}}
#maj .pct{font:italic 900 46px/1 Impact,"Arial Narrow",sans-serif;color:#ffd400;margin-top:8px;font-variant-numeric:tabular-nums}
#maj .vers{display:flex;justify-content:center;align-items:center;gap:14px;font:italic 900 30px Impact,"Arial Narrow",sans-serif;margin-top:12px}
#maj .vers s{text-decoration:none;color:#77704a}
#maj .vers b{color:#0a0a0a;background:#ffd400;padding:2px 14px;transform:skewX(-10deg)}
#maj .status{font-size:19px;font-weight:800;font-style:italic;min-height:2.9em;margin-bottom:10px}
#maj.fail .status{color:#ff7b6b}
#maj .line{height:8px;background:#1d1a00;overflow:hidden;margin-bottom:14px}
#maj .line i{display:block;height:100%;width:0;background:#ffd400;transition:width .25s}
#maj.scan .line i{width:35%;animation:majScan 1s ease-in-out infinite}
@keyframes majScan{from{transform:translateX(-100%)}to{transform:translateX(290%)}}
#maj ol{list-style:none;padding:0;display:grid;grid-template-columns:repeat(4,1fr);gap:6px;margin-bottom:22px}
#maj ol li{border:1px solid #3a3300;background:#0d0d0dee;padding:8px 6px;font-size:12px;text-transform:uppercase;letter-spacing:1px;text-align:center;color:#77704a}
#maj ol li.now{border-color:#ffd400;color:#ffd400}
#maj ol li.ok{background:#ffd400;border-color:#ffd400;color:#0a0a0a;font-weight:800}
#maj .news{border:2px solid #ffd400;background:#0a0a0aee;padding:16px 18px;box-shadow:0 0 40px -14px #ffd400}
#maj .news h3{color:#ffd400;text-transform:uppercase;font-style:italic;letter-spacing:2px;margin-bottom:10px}
#maj .news ul{list-style:none;display:grid;gap:8px}
#maj .news li{display:flex;gap:10px;user-select:text}
#maj .news li::before{content:"⚡";color:#ffd400}
#maj details{margin-top:14px;color:#b0a878}
#maj summary{cursor:pointer}
#maj details h4{margin:10px 0 6px;color:#fffbe6}
#maj .acts{display:flex;gap:12px;flex-wrap:wrap;margin-top:18px}
#maj .acts button,#maj header button{border-radius:0;border:2px solid #ffd400;background:#0a0a0a;text-transform:uppercase;letter-spacing:2px;font-weight:900;font-style:italic}
#maj .acts .main{background:#ffd400;color:#0a0a0a;font-size:19px;padding:14px 30px}
@media(max-width:760px){#maj .grid{grid-template-columns:1fr}}
@media(prefers-reduced-motion:reduce){#maj *,#bUpdate.new{animation:none!important}}`;
  document.head.append(css);

  const BOLT = 'M128 4 24 168h66L52 296 188 112h-70L164 4Z';
  const dlg = document.createElement('dialog');
  dlg.id = 'maj';
  dlg.setAttribute('aria-labelledby', 'majTitle');
  dlg.innerHTML = `<canvas aria-hidden="true"></canvas><div class="tape"></div><div class="in">
    <header><h2 id="majTitle">Mise à jour</h2><button data-maj="close">✕ Fermer</button></header>
    <div class="grid">
      <div class="core">
        <svg class="bolt" viewBox="0 0 210 300" aria-hidden="true"><defs><clipPath id="majClip"><path d="${BOLT}"/></clipPath></defs>
          <path class="shell" d="${BOLT}"/><g clip-path="url(#majClip)"><rect class="fill" x="0" y="300" width="210" height="300"/></g></svg>
        <div class="pct" id="majPct"></div><div class="vers" id="majVers"></div>
      </div>
      <div>
        <p class="status" id="majStatus" role="status"></p>
        <div class="line" role="progressbar" aria-label="Avancement" aria-valuemin="0" aria-valuemax="100"><i></i></div>
        <ol id="majSteps"></ol>
        <div class="news" id="majNews"></div>
        <div class="acts" id="majActs"></div>
      </div>
    </div></div>`;
  document.body.append(dlg);

  const q = s => dlg.querySelector(s);
  const button = document.querySelector('#bUpdate');
  const STEPS = [['check', 'Recherche'], ['download', 'Téléchargement'], ['verify', 'Vérification'], ['install', 'Installation']];
  const pause = ms => new Promise(r => setTimeout(r, ms));
  // phase : idle, checking, current, available, installing, done, error
  let info = null, phase = 'idle', step = 0, percent = 0, problem = '', checked = false;

  function draw() {
    const next = info?.version, busy = phase === 'checking' || phase === 'installing';
    dlg.className = [busy ? 'busy' : '', phase === 'checking' ? 'scan' : '', phase === 'error' ? 'fail' : ''].join(' ');
    q('#majStatus').textContent = {
      idle: '', checking: 'Recherche d’une nouvelle version…',
      current: info?.configured ? '✓ Xenkiz est à jour.' : 'Aucune adresse de mise à jour n’est réglée.',
      available: `⚡ La version ${next} est disponible !`,
      installing: ['Contrôle de la signature…', `Téléchargement de la version ${next}…`, 'Vérification du fichier…', 'Installation…'][step],
      done: `✓ Version ${next} installée. Relance Xenkiz pour l’utiliser.`,
      error: '⚠ ' + problem,
    }[phase];
    const fill = phase === 'done' || phase === 'current' ? 100 : phase === 'installing' ? percent : 0;
    q('.bolt rect').setAttribute('y', 300 - fill * 3);
    q('.line i').style.width = phase === 'checking' ? '' : fill + '%';
    q('.line').setAttribute('aria-valuenow', Math.round(fill));
    q('#majPct').textContent = phase === 'installing' || phase === 'done' ? Math.round(fill) + ' %' : '';
    q('#majVers').innerHTML = !info ? '' : next ? `<s>${esc(info.current)}</s><span>➜</span><b>${esc(next)}</b>` : `<b>v${esc(info.current)}</b>`;
    q('#majSteps').innerHTML = STEPS.map(([, label], i) => {
      const ok = phase === 'done' || (phase === 'installing' && i < step) || ((phase === 'current' || phase === 'available') && i === 0);
      const now = (phase === 'installing' && i === step) || (phase === 'checking' && i === 0);
      return `<li class="${ok ? 'ok' : now ? 'now' : ''}">${label}</li>`;
    }).join('');

    const list = items => `<ul>${items.map(t => `<li>${esc(t)}</li>`).join('')}</ul>`;
    const log = info?.changelog || [];
    const own = log.find(r => r.version === info?.current);
    const items = next ? info.notes || [] : own?.items || [];
    const older = next ? log : log.filter(r => r !== own);
    const open = q('#majNews details')?.open;
    q('#majNews').hidden = !info;
    q('#majNews').innerHTML = info ? `<h3>Nouveautés de la version ${esc(next || info.current)}</h3>
      ${items.length ? list(items) : '<p>Le détail de cette version n’a pas été publié.</p>'}
      ${older.length ? `<details ${open ? 'open' : ''}><summary>Versions précédentes</summary>${older.map(r => `<h4>Version ${esc(r.version)}</h4>${list(r.items || [])}`).join('')}</details>` : ''}` : '';

    const acts = phase === 'available' ? '<button class="main" data-maj="apply">⬇ Installer maintenant</button><button data-maj="close">Plus tard</button>'
      : phase === 'done' ? '<button class="main" data-maj="restart">⚡ Relancer Xenkiz</button>'
      : phase === 'current' || phase === 'error' ? '<button data-maj="check">↻ Vérifier à nouveau</button>' : '';
    if (q('#majActs').dataset.html !== acts) q('#majActs').innerHTML = q('#majActs').dataset.html = acts;
    q('header button').disabled = phase === 'installing';

    button.classList.toggle('new', !!next && phase !== 'done');
    button.textContent = phase === 'done' ? '⚡ Relancer' : next ? `⚡ Mise à jour ${next}` : `⚡ Mise à jour · v${st?.version || ''}`;
  }

  async function check() {
    if (phase === 'checking' || phase === 'installing' || phase === 'done') return;
    phase = 'checking';
    draw();
    try {
      const [r] = await Promise.all([post('update-check'), pause(dlg.open ? 1200 : 0)]);
      info = r;
      phase = r.ready ? 'done' : r.error ? 'error' : r.version ? 'available' : 'current';
      problem = r.error || '';
    } catch { phase = 'error'; problem = 'Xenkiz ne répond plus.'; }
    draw();
  }

  async function apply() {
    phase = 'installing'; step = 0; percent = 0;
    draw();
    const timer = setInterval(async () => {
      try {
        const p = await post('update-progress');
        const i = STEPS.findIndex(s => s[0] === p.step);
        if (phase !== 'installing' || i < 0) return;
        step = Math.max(step, i);
        // Le téléchargement occupe l'essentiel de la barre.
        const part = step === 1 && p.total ? p.done / p.total : 0;
        percent = Math.max(percent, [3, 5 + part * 85, 93, 97][step]);
        draw();
      } catch {}
    }, 200);
    try {
      const r = await post('update-apply');
      st = r;
      const ready = await post('update-check');
      phase = ready.ready ? 'done' : 'error';
      problem = r.error || r.message || 'Installation impossible.';
    } catch { phase = 'error'; problem = 'Xenkiz ne répond plus.'; }
    clearInterval(timer);
    draw();
    if (phase === 'done' && st?.ambiance?.level !== 0) flash = 1;
  }

  async function restart() {
    try {
      const r = await post('update-restart');
      if (r.error) return toast(r.error, true);
      q('#majStatus').textContent = 'Redémarrage… tu peux fermer cette fenêtre si elle reste ouverte.';
      q('#majActs').innerHTML = '';
      setTimeout(() => window.close(), 300);
    } catch { toast('Ferme Xenkiz puis relance-le.', true); }
  }

  // Éclairs dessinés en continu : chaque trait se ramifie puis s'éteint.
  const canvas = q('canvas'), ctx = canvas.getContext('2d');
  const calm = matchMedia('(prefers-reduced-motion: reduce)');
  let bolts = [], flash = 0, frame = 0;
  function branch(x, y, angle, length, width) {
    const pts = [[x, y]], out = [];
    for (let i = 0; i < length; i++) {
      x += Math.sin(angle) * 26 + (Math.random() - .5) * 38;
      y += Math.cos(angle) * 26;
      pts.push([x, y]);
      if (width > 2 && Math.random() < .14) out.push(...branch(x, y, angle + (Math.random() - .5) * 2.2, length / 3, width / 2.4));
    }
    return [{pts, width, life: 1}, ...out];
  }
  function storm() {
    if (!dlg.open) return;
    const w = canvas.width = innerWidth, h = canvas.height = innerHeight;
    const level = st?.ambiance?.level ?? 1;
    if (!calm.matches && level && Math.random() < level * level * (phase === 'installing' ? .09 : .025)) {
      const side = Math.random() < .5 ? Math.random() * .2 : .8 + Math.random() * .2;
      bolts.push(...branch(w * side, -20, (.5 - side) * .6, h / 24, 6));
      flash = Math.max(flash, .35);
    }
    if (flash > .02) { ctx.fillStyle = `rgba(255,212,0,${flash * .16})`; ctx.fillRect(0, 0, w, h); flash *= .85; }
    ctx.lineJoin = 'bevel';
    ctx.shadowColor = '#ffd400';
    for (const b of bolts) {
      ctx.beginPath();
      b.pts.forEach(([x, y], i) => i ? ctx.lineTo(x, y) : ctx.moveTo(x, y));
      ctx.shadowBlur = 22; ctx.strokeStyle = `rgba(255,212,0,${b.life * .8})`; ctx.lineWidth = b.width; ctx.stroke();
      ctx.shadowBlur = 0; ctx.strokeStyle = `rgba(255,251,230,${b.life})`; ctx.lineWidth = b.width / 3; ctx.stroke();
      b.life -= .055;
    }
    bolts = bolts.filter(b => b.life > 0);
    frame = requestAnimationFrame(storm);
  }

  button.onclick = () => {
    dlg.showModal();
    cancelAnimationFrame(frame);
    bolts = []; flash = calm.matches || st?.ambiance?.level === 0 ? 0 : 1;
    storm();
    draw();
    check();
  };
  dlg.addEventListener('cancel', e => { if (phase === 'installing') e.preventDefault(); });
  dlg.addEventListener('close', () => {
    // Le navigateur peut forcer la fermeture : on rouvre pendant l'installation.
    if (phase === 'installing' && st?.user) { dlg.showModal(); storm(); }
  });
  dlg.addEventListener('click', e => {
    const what = e.target.closest('[data-maj]')?.dataset.maj;
    if (what === 'close') dlg.close();
    else if (what === 'check') check();
    else if (what === 'apply') apply();
    else if (what === 'restart') restart();
  });

  window.majCheck = check;
  const before = window.renderProfile;
  window.renderProfile = () => {
    before?.();
    button.hidden = !st.user;
    if (!st.user) { checked = false; if (dlg.open && phase !== 'installing') dlg.close(); return; }
    draw();
    if (!checked) { checked = true; check(); }
  };
})();
