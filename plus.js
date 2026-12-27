// Tournoi, outils, chat, succès, carte de joueur et ambiance.
'use strict';
(() => {
  const q = s => document.querySelector(s);
  const css = document.createElement('style');
  css.textContent = `
#cup .bracket{display:flex;gap:18px;overflow-x:auto;padding:8px 2px 16px}
#cup .round{display:flex;flex-direction:column;justify-content:space-around;gap:12px;min-width:190px}
#cup .round h4{color:var(--a);text-transform:uppercase;font-style:italic;text-align:center}
#cup .duel{border:2px solid var(--line);background:var(--card);padding:6px;display:grid;gap:4px;position:relative}
#cup .duel.now{border-color:var(--a);box-shadow:0 0 22px -6px var(--a)}
#cup .duel.now::after{content:"⚡";position:absolute;right:-14px;top:50%;transform:translateY(-50%);font-size:22px}
#cup .duel button{border-radius:0;text-align:left}
#cup .duel button.win{background:var(--a);color:#0a0a0a;opacity:1}
#cup textarea{width:100%;min-height:170px;background:#111;color:#fff;border:2px solid var(--line);padding:10px;font:inherit}
#cup .champion{font:italic 900 34px Impact,"Arial Narrow",sans-serif;text-align:center;background:var(--a);color:#0a0a0a;padding:14px;margin-bottom:12px}
#oChat{border:1px solid var(--line);border-radius:12px;padding:10px;margin-top:10px}
#oChat ul{list-style:none;max-height:150px;overflow:auto;margin-bottom:8px;user-select:text;word-break:break-word}
#oChat form{display:flex;gap:8px;margin-top:8px}
#oChat input{flex:1;min-width:0;background:#111;color:#fff;border:1px solid var(--line);border-radius:8px;padding:8px;font:inherit}
.ach{display:flex;gap:10px;align-items:center;margin-top:8px;opacity:.55}.ach.done{opacity:1}
.ach i{font-style:normal;font-size:24px;filter:grayscale(1)}.ach.done i{filter:none}
.ach div{flex:1}.ach small{display:block;color:var(--mute)}
.wide{grid-column:1/-1}
.chk{display:flex;gap:10px;margin-top:8px}.chk small{display:block;color:var(--mute)}
#storm{position:fixed;inset:0;width:100%;height:100%;pointer-events:none;z-index:-1}`;
  document.head.append(css);

  // ---------- Tournoi ----------
  let cupDrawn = '';
  function drawCup() {
    const t = st.tournament;
    const key = JSON.stringify(t);
    if (key === cupDrawn) return;
    cupDrawn = key;
    if (!t) {
      q('#cup').innerHTML = `<article class="mod on"><h4>⚡ Nouveau tournoi</h4><p class="note">Un nom par ligne, de 2 à 16 joueurs. Le tirage est au hasard.</p>
        <textarea id="cupNames" aria-label="Joueurs du tournoi"></textarea><p><button id="cupStart">Créer le tableau</button></p></article>`;
      return;
    }
    const last = t.rounds.length - 1, champion = t.rounds[last][0].winner;
    const title = r => r === last ? 'Finale' : r === last - 1 ? 'Demi-finales' : `Tour ${r + 1}`;
    const side = (m, r, i, name) => `<button data-duel="${r},${i}" data-who="${esc(name)}" class="${m.winner && m.winner === name ? 'win' : ''}"
      ${m.winner || !m.a || !m.b ? 'disabled' : ''}>${esc(name || '…')}</button>`;
    q('#cup').innerHTML = `${champion ? `<div class="champion">🏆 ${esc(champion)} remporte le tournoi !</div>` : '<p class="note">Clique sur le vainqueur de chaque match.</p>'}
      <div class="bracket">${t.rounds.map((round, r) => `<div class="round"><h4>${title(r)}</h4>${round.map((m, i) =>
        `<div class="duel ${!m.winner && m.a && m.b ? 'now' : ''}">${side(m, r, i, m.a)}${side(m, r, i, m.b)}</div>`).join('')}</div>`).join('')}</div>
      <button id="cupEnd">${champion ? 'Nouveau tournoi' : 'Abandonner le tournoi'}</button>`;
  }

  // ---------- Outils ----------
  let tools = null, updates = null, toolsFor = '', checking = false;
  const when = n => `${n.slice(6, 8)}/${n.slice(4, 6)}/${n.slice(0, 4)} à ${n.slice(9, 11)}:${n.slice(11, 13)}:${n.slice(13, 15)}`;
  async function loadTools() {
    const g = toolsFor = game;
    try {
      const r = await post('tools', {game: g});
      if (g !== game) return;
      tools = r;
    } catch { return toast('Xenkiz ne répond plus.', true); }
    drawTools();
  }
  function drawTools() {
    if (!tools) return;
    const backups = tools.backups.map(n => `<div class="row"><div>Partie du ${when(n)}</div><button data-restore="${esc(n)}">↺ Restaurer</button></div>`).join('');
    q('#tools').innerHTML = `
      <article class="mod on"><h4>💾 Sauvegarde de secours</h4><p class="note">Une copie est faite avant chaque partie avec mods (15 dernières gardées).</p>${backups || '<p class="note">Aucune copie pour le moment.</p>'}</article>
      <article class="mod on"><h4>⚠ Conflits entre mods</h4>${tools.conflicts.map(c => `<div class="chk"><span>⚡</span><div>${esc(c.a)} et ${esc(c.b)}<small>${c.count} fichier(s) en commun, par exemple ${esc(c.file)}</small></div></div>`).join('') || '<p class="note">✓ Aucun conflit entre les mods activés.</p>'}</article>
      <article class="mod on"><h4>⬆ Nouvelles versions des mods</h4><p class="note">Concerne les mods activés, installés depuis la boutique GameBanana à partir de la 2.3.</p>
        ${updates ? updates.updates.map((u, i) => `<div class="row"><div>${esc(u.name)}<small>${esc(u.file)}</small></div><button data-upgrade="${i}">Mettre à jour</button></div>`).join('')
          || `<p class="note">${updates.checked} mod(s) vérifié(s), rien de nouveau.</p>` : ''}
        ${updates?.failed ? `<p class="note">⚠ ${updates.failed} mod(s) non vérifié(s) : GameBanana ne répond pas.</p>` : ''}
        <button id="modCheck" ${checking ? 'disabled' : ''}>${checking ? '⚡ Recherche…' : 'Vérifier'}</button></article>
      <article class="mod on"><h4>🧰 Ça ne marche pas ?</h4>${tools.checks.map(c => `<div class="chk"><span>${c.ok ? '✅' : '❌'}</span><div>${esc(c.label)}<small>${esc(c.advice || '')}</small></div></div>`).join('')}
        <div class="chk"><span>${[...navigator.getGamepads()].some(Boolean) ? '✅' : 'ℹ️'}</span><div>Manette détectée<small>${[...navigator.getGamepads()].some(Boolean) ? '' : 'Appuie sur un bouton de la manette. Inutile si tu joues au clavier.'}</small></div></div>
        <p><button id="diag">↻ Revérifier</button></p></article>`;
  }

  // ---------- Chat ----------
  const REACTIONS = ['⚡', '⚽', '🔥', '😂', '👏', '😱'];
  let send = null;
  const chat = q('#oChat');
  chat.innerHTML = `<ul aria-live="polite"></ul><div>${REACTIONS.map(r => `<button type="button" data-react="${r}">${r}</button>`).join(' ')}</div>
    <form><input maxlength="200" placeholder="Message à ton ami" aria-label="Message"><button>Envoyer</button></form>`;
  function line(who, text) {
    const li = document.createElement('li');
    li.textContent = `${who} : ${text}`;
    const ul = chat.querySelector('ul');
    ul.append(li);
    while (ul.children.length > 50) ul.firstChild.remove();
    ul.scrollTop = ul.scrollHeight;
  }
  window.chatOpen = f => { send = f; chat.hidden = false; };
  window.chatClose = () => { send = null; chat.hidden = true; chat.querySelector('ul').textContent = ''; };
  window.chatReceive = p => {
    if (typeof p.react === 'string' && REACTIONS.includes(p.react)) { line('Ami', p.react); toast(`${p.react} de ton ami`); }
    else if (typeof p.chat === 'string') line('Ami', p.chat.slice(0, 200));
  };
  chat.addEventListener('click', e => {
    const r = e.target.closest('[data-react]')?.dataset.react;
    if (r && send) { send({react: r}); line('Toi', r); }
  });
  chat.addEventListener('submit', e => {
    e.preventDefault();
    const input = chat.querySelector('input'), text = input.value.trim();
    if (!text || !send) return;
    send({chat: text});
    line('Toi', text);
    input.value = '';
  });

  // ---------- Succès, historique, carte ----------
  const extra = document.createElement('div');
  extra.className = 'mods wide';
  let extraDrawn = '';
  function drawExtraProfile() {
    const box = q('#profile');
    if (box.hidden) return;
    if (extra.parentNode !== box) box.append(extra);
    const key = JSON.stringify([st.achievements, st.matches, st.streak, st.best]);
    if (key === extraDrawn) return;
    extraDrawn = key;
    extra.innerHTML = `<article class="mod on"><h4>⚡ Succès (${st.achievements.filter(a => a.done >= a.goal).length}/${st.achievements.length})</h4>
        ${st.achievements.map(a => `<div class="ach ${a.done >= a.goal ? 'done' : ''}"><i>⚡</i><div>${esc(a.name)}<small>${esc(a.text)}</small></div><small>${a.done}/${a.goal}</small></div>`).join('')}</article>
      <article class="mod on"><h4>📜 Historique des matchs</h4><p class="note">Série en cours : ${st.streak} · record : ${st.best}</p>
        ${st.matches.slice(0, 15).map(m => `<div class="chk"><span>${m.won ? '🏆' : '✖'}</span><div>${m.won ? 'Victoire' : 'Défaite'}${m.opponent ? ' contre ' + esc(m.opponent) : ''}<small>${esc(m.at)}</small></div></div>`).join('') || '<p class="note">Aucun match noté.</p>'}</article>
      <article class="mod on wide"><h4>🎴 Carte de joueur</h4><p class="note">Une image noire et jaune avec ton avatar et tes statistiques.</p><button id="card">⬇ Créer ma carte</button></article>`;
  }

  async function card() {
    const me = st.players.find(p => p.name.toLowerCase() === st.user.toLowerCase()) || {name: st.user, seconds: 0, wins: 0, losses: 0};
    const c = document.createElement('canvas'), x = c.getContext('2d');
    c.width = 1000; c.height = 560;
    x.fillStyle = '#070707'; x.fillRect(0, 0, 1000, 560);
    x.fillStyle = '#ffd400';
    x.fill(new Path2D('M880 0 720 300h90L700 560 990 220H880L960 0Z'));
    x.fillRect(0, 0, 1000, 18); x.fillRect(0, 542, 1000, 18);
    x.font = 'italic 900 44px Impact, sans-serif';
    x.fillText('XENKIZ', 50, 90);
    if (me.avatar) {
      const img = new Image();
      img.src = me.avatar;
      try { await img.decode(); x.drawImage(img, 50, 130, 170, 170); } catch {}
    } else {
      x.textAlign = 'center';
      x.font = 'italic 900 110px Impact, sans-serif';
      x.fillText(me.name[0].toUpperCase(), 135, 255);
      x.textAlign = 'left';
    }
    x.strokeStyle = '#ffd400'; x.lineWidth = 6; x.strokeRect(50, 130, 170, 170);
    x.fillStyle = '#fffbe6';
    x.font = 'italic 900 64px Impact, sans-serif';
    x.fillText(me.name, 250, 210, 450);
    x.font = '700 28px Segoe UI, sans-serif';
    x.fillText(`Temps de jeu : ${Math.floor(me.seconds / 3600)} h ${String(Math.floor(me.seconds / 60) % 60).padStart(2, '0')}`, 250, 265);
    [['VICTOIRES', me.wins], ['DÉFAITES', me.losses], ['RECORD', st.best], ['SUCCÈS', st.achievements.filter(a => a.done >= a.goal).length]].forEach(([label, n], i) => {
      x.fillStyle = '#ffd400'; x.fillRect(50 + i * 175, 360, 155, 130);
      x.fillStyle = '#070707'; x.textAlign = 'center';
      x.font = 'italic 900 60px Impact, sans-serif'; x.fillText(n, 127 + i * 175, 430);
      x.font = '700 18px Segoe UI, sans-serif'; x.fillText(label, 127 + i * 175, 470);
      x.textAlign = 'left';
    });
    const a = document.createElement('a');
    a.href = c.toDataURL('image/png');
    a.download = 'carte-xenkiz.png';
    a.click();
    toast('Carte enregistrée dans Téléchargements.');
    return c;
  }

  // ---------- Ambiance ----------
  let ambianceDrawn = '';
  function drawAmbiance() {
    const a = st.ambiance, key = JSON.stringify(a);
    if (key === ambianceDrawn) return;
    ambianceDrawn = key;
    q('#ambianceSettings').innerHTML = `<h3>Ambiance</h3>
      <label class="opt"><span>Éclairs</span><select id="aLevel">${['Mode calme', 'Normal', 'Orage'].map((l, i) => `<option value="${i}" ${a.level === i ? 'selected' : ''}>${l}</option>`).join('')}</select></label>
      <label class="opt"><span>Son du tonnerre</span><input type="checkbox" id="aThunder" ${a.thunder ? 'checked' : ''}></label><p>&nbsp;</p>`;
  }

  // En mode « Orage », des éclairs passent aussi derrière le lanceur.
  const sky = document.createElement('canvas');
  sky.id = 'storm';
  sky.setAttribute('aria-hidden', 'true');
  document.body.append(sky);
  document.body.style.isolation = 'isolate';
  const calm = matchMedia('(prefers-reduced-motion: reduce)');
  setInterval(() => {
    const x = sky.getContext('2d');
    x.clearRect(0, 0, sky.width, sky.height);
    if (st?.ambiance?.level !== 2 || calm.matches || document.hidden || Math.random() > .12) return;
    sky.width = innerWidth; sky.height = innerHeight;
    let px = Math.random() * sky.width, py = 0;
    x.strokeStyle = '#ffd400'; x.lineWidth = 3; x.globalAlpha = .5; x.shadowColor = '#ffd400'; x.shadowBlur = 16;
    x.beginPath(); x.moveTo(px, py);
    while (py < sky.height) x.lineTo(px += (Math.random() - .5) * 90, py += 40);
    x.stroke();
  }, 180);

  // ---------- Branchement ----------
  const before = window.renderProfile;
  window.renderProfile = () => {
    before?.();
    q('#cup').hidden = view !== 'cup' || !st.user;
    q('#tools').hidden = view !== 'tools' || !st.user;
    if (!st.user) { tools = updates = null; toolsFor = extraDrawn = ''; return; }
    drawAmbiance();
    drawCup();
    drawExtraProfile();
    if (view !== 'tools') toolsFor = '';
    else if (toolsFor !== game) { tools = updates = null; q('#tools').innerHTML = '<p class="note">⚡ Analyse…</p>'; loadTools(); }
  };

  document.addEventListener('click', async e => {
    const b = e.target.closest('button');
    if (!b) return;
    const d = b.dataset;
    if (b.id === 'cupStart') act('tournament-new', {names: q('#cupNames').value.split('\n')});
    else if (b.id === 'cupEnd') { if (st.tournament.rounds.at(-1)[0].winner || confirm('Abandonner ce tournoi ?')) act('tournament-end'); }
    else if (d.duel) { const [round, index] = d.duel.split(',').map(Number); act('tournament-win', {round, index, name: d.who}); }
    else if (d.restore) { if (confirm('Remplacer la partie actuelle par cette copie ?')) { await act('restore', {game, file: d.restore}); loadTools(); } }
    else if (b.id === 'diag') loadTools();
    else if (b.id === 'modCheck') {
      const g = game;
      checking = true; drawTools();
      try { const r = await post('mod-updates', {game: g}); if (g === game) updates = r; } catch { toast('Xenkiz ne répond plus.', true); }
      checking = false; drawTools();
    } else if (d.upgrade) {
      const u = updates.updates.splice(+d.upgrade, 1)[0];
      drawTools();
      await act('get-mod', {game, url: u.url, title: u.name, id: u.id, replace: u.name});
      toast('Téléchargement de la nouvelle version… L’ancienne sera désactivée.');
    } else if (b.id === 'card') card();
  });
  document.addEventListener('change', e => {
    if (e.target.id === 'aLevel' || e.target.id === 'aThunder') act('ambiance', {level: +q('#aLevel').value, thunder: q('#aThunder').checked});
  });
})();
