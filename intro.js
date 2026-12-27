// Intro du lanceur et intro de chaque jeu.
'use strict';
(() => {
  const css = document.createElement('style');
  css.textContent = `
#intro{position:fixed;inset:0;z-index:50;overflow:hidden;background:#0b0b0d;color:#f4efe4;font-family:Bahnschrift,"Arial Narrow",sans-serif;transition:opacity .35s}
#intro.out{opacity:0;pointer-events:none}
#intro .big{font-family:Impact,"Haettenschweiler","Arial Narrow",sans-serif;font-weight:400;text-transform:uppercase;line-height:.92}
#intro .skip{position:absolute;left:24px;bottom:22px;z-index:3;background:#0b0b0d;color:#f4efe4;border:2px solid #f4efe4;border-radius:0;padding:10px 24px;letter-spacing:3px;text-transform:uppercase}
#intro .skip:hover{background:#f4efe4;color:#0b0b0d}
#intro .credit{position:absolute;right:20px;bottom:16px;z-index:3;font-size:12px;color:#f4efe4;background:#0b0b0dcc;padding:4px 8px}
/* Ouverture : terrain tracé à la craie puis bandeau titre */
#intro .pitch{position:absolute;inset:0;width:100%;height:100%;fill:none;stroke:#f4efe4;stroke-width:3;opacity:.28}
#intro .pitch *{stroke-dasharray:1;stroke-dashoffset:1;animation:draw 2.2s cubic-bezier(.6,0,.2,1) forwards}
#intro .band{position:absolute;left:-5%;right:-5%;top:50%;padding:28px 0 24px;background:#d8361f;transform:translateY(-50%) rotate(-4deg) translateX(-110%);animation:slide .55s 2s cubic-bezier(.8,0,.15,1) forwards;text-align:center}
#intro .band .big{font-size:clamp(56px,13vw,170px)}
#intro .by{display:inline-block;margin-top:18px;background:#f4efe4;color:#0b0b0d;padding:6px 22px;letter-spacing:6px;text-transform:uppercase;white-space:nowrap}
/* Intro d'un jeu : son image en grand */
#intro .noart{position:absolute;inset:0;display:grid;place-content:center;text-align:center;padding:20px}
#intro .art{position:absolute;inset:0;width:100%;height:100%;object-fit:cover;animation:zoom 6s ease-out both}
/* Fenêtre étroite : on garde l'image entière pour ne pas couper les logos */
@media(max-aspect-ratio:8/5){#intro .art{object-fit:contain}}
#intro .cutin{position:absolute;inset:0;z-index:1;background:var(--c);animation:wipe .5s cubic-bezier(.8,0,.2,1) forwards;pointer-events:none}
@keyframes draw{to{stroke-dashoffset:0}}
@keyframes slide{to{transform:translateY(-50%) rotate(-4deg)}}
@keyframes zoom{from{transform:scale(1.05)}to{transform:scale(1)}}
@keyframes wipe{to{transform:translateX(130%) skewX(-12deg)}}
@media(prefers-reduced-motion:reduce){#intro *{animation-duration:.01s!important;animation-delay:0s!important}}`;
  document.head.append(css);

  const games = {
    s1: {title: 'Inazuma Eleven Strikers', color: '#f0761c'},
    s13: {title: 'Inazuma Eleven GO Strikers', color: '#f2c21b'},
  };
  let current = null;
  let prefs = {start: true, games: 'always', volume: 80}, last = null;
  const volume = () => prefs.volume / 100;

  function stop() {
    const c = current;
    if (!c) return;
    current = null;
    clearTimeout(c.timer);
    c.box.classList.add('out');
    setTimeout(() => c.box.remove(), 350);
    const a = c.audio;
    if (!a) return;
    const fade = setInterval(() => {
      a.volume = Math.max(0, a.volume - 0.1);
      if (!a.volume) { clearInterval(fade); a.pause(); }
    }, 40);
  }

  function screen(html, color) {
    stop();
    document.querySelectorAll('#intro').forEach(e => e.remove());
    const box = document.createElement('div');
    box.id = 'intro';
    box.style.setProperty('--c', color);
    box.innerHTML = html + '<button type="button" class="skip">Passer</button>';
    box.querySelector('.skip').onclick = stop;
    document.body.append(box);
    return current = {box};
  }

  // Son de secours si le fichier ne peut pas être lu.
  let ctx = null;
  function fallback() {
    ctx ||= new AudioContext();
    const t = ctx.currentTime, o = ctx.createOscillator(), g = ctx.createGain();
    o.type = 'triangle';
    o.frequency.setValueAtTime(70, t);
    o.frequency.exponentialRampToValueAtTime(520, t + 1);
    g.gain.setValueAtTime(0.001, t);
    g.gain.exponentialRampToValueAtTime(0.25, t + 1);
    g.gain.setValueAtTime(0.001, t + 1.01);
    o.connect(g).connect(ctx.destination);
    o.start(t); o.stop(t + 1.05);
    const noise = ctx.createBuffer(1, ctx.sampleRate * 0.08, ctx.sampleRate), d = noise.getChannelData(0);
    for (let i = 0; i < d.length; i++) d[i] = (Math.random() * 2 - 1) * (1 - i / d.length) ** 3;
    const snap = ctx.createBufferSource();
    snap.buffer = noise;
    snap.connect(ctx.destination);
    snap.start(t + 1.05);
  }

  function opening() {
    const c = screen(
      '<svg class="pitch" viewBox="0 0 1000 600" preserveAspectRatio="xMidYMid slice" aria-hidden="true">' +
      '<rect pathLength="1" x="30" y="30" width="940" height="540"/><path pathLength="1" d="M500 30V570"/>' +
      '<circle pathLength="1" cx="500" cy="300" r="95"/><path pathLength="1" d="M30 160H180V440H30"/><path pathLength="1" d="M970 160H820V440H970"/></svg>' +
      '<div class="band"><div class="big">Xenkiz</div><div class="by">Propriété HYLONG</div></div>' +
      '<div class="credit">Musique : « Airship Thunderchild », Otto Halmen (CC BY 3.0), via auboutdufil.com</div>', '#d8361f');
    c.audio = new Audio('/media/musique');
    c.audio.volume = volume();
    c.timer = setTimeout(stop, 15000);
    return c.audio.play();
  }

  function gameIntro(key) {
    const g = games[key];
    const c = screen(
      `<img class="art" src="/media/img-${key}?v=${Date.now()}" alt="${g.title}">` +
      '<div class="cutin"></div>', g.color);
    const end = ms => { clearTimeout(c.timer); c.timer = setTimeout(() => current === c && stop(), ms); };
    end(3500);
    c.audio = new Audio(`/media/son-${key}?v=${Date.now()}`);
    c.audio.onloadedmetadata = () => end(Math.min(Math.max(c.audio.duration * 1000 + 300, 3000), 8000));
    c.audio.volume = volume();
    c.audio.play().catch(() => { if (current === c) fallback(); });
  }

  // Le navigateur peut bloquer le son au démarrage : on demande alors un clic.
  async function start() {
    try {
      const s = await (await fetch('/api/state', {headers: {'X-Token': token}})).json();
      prefs = s.intro;
    } catch {}
    last = game;
    if (!prefs.start) return;
    opening().catch(e => {
      if (e.name !== 'NotAllowedError') return;
      const c = screen('<div class="noart"><div class="big" style="font-size:64px">Clique pour commencer</div></div>', '#d8361f');
      c.box.querySelector('.noart').onclick = () => opening().catch(() => {});
    });
  }

  document.addEventListener('click', e => {
    const tab = e.target.closest('[data-tab]');
    if (!tab) return;
    prefs = st?.intro || prefs;
    const key = tab.dataset.tab, changed = key !== last;
    last = key;
    if (prefs.games === 'always' || (prefs.games === 'change' && changed)) gameIntro(key);
  }, true);
  addEventListener('keydown', e => { if (e.key === 'Escape') stop(); });
  start();
})();
