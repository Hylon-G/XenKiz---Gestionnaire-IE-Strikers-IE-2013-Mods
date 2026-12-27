// Profil, classement, victoires, mises à jour et tonnerre.
'use strict';
(() => {
  const q = s => document.querySelector(s);
  const box = q('#profile');
  let drawn = '', wasOut = true, checked = false;
  const titles = {s1: 'Strikers', s13: 'GO Strikers 2013'};
  const time = s => `${Math.floor(s / 3600)} h ${String(Math.floor(s / 60) % 60).padStart(2, '0')}`;
  const face = p => p.avatar ? `<img class="av" src="${esc(p.avatar)}" alt="">` : `<span class="av">${esc(p.name[0].toUpperCase())}</span>`;

  // Tonnerre fabriqué par le navigateur : un craquement puis un grondement.
  function thunder() {
    try {
      const ctx = new AudioContext(), len = 2.2, buf = ctx.createBuffer(1, ctx.sampleRate * len, ctx.sampleRate), d = buf.getChannelData(0);
      let low = 0;
      for (let i = 0; i < d.length; i++) {
        const t = i / ctx.sampleRate, white = Math.random() * 2 - 1;
        low = (low + 0.02 * white) / 1.02;
        d[i] = white * Math.exp(-t * 22) * 0.7 + low * 6 * Math.exp(-t * 1.6) * (1 + 0.5 * Math.sin(t * 17));
      }
      const src = ctx.createBufferSource(), gain = ctx.createGain();
      src.buffer = buf;
      gain.gain.value = (st.intro?.volume ?? 80) / 160;
      src.connect(gain).connect(ctx.destination);
      src.onended = () => ctx.close();
      src.start();
    } catch {}
  }

  async function update() {
    try {
      const r = await post('update-check');
      q('#bUpdate').hidden = !r.version;
      q('#bUpdate').textContent = `⬇ Mise à jour ${r.version}`;
    } catch {}
  }
  q('#bUpdate').onclick = () => { toast('Téléchargement de la mise à jour…'); act('update-apply'); };

  window.renderProfile = () => {
    if (!st.user) { wasOut = true; checked = false; q('#bUpdate').hidden = true; box.hidden = true; return; }
    if (wasOut && drawnOnce) thunder();
    wasOut = false;
    if (!checked) { checked = true; update(); }
    box.hidden = view !== 'profile';
    const me = st.players.find(p => p.name.toLowerCase() === st.user.toLowerCase()) || {name: st.user, seconds: 0, wins: 0, losses: 0};
    const result = (label, what) => `<button data-result="${what}">${label}</button>`;
    const html = `<article class="mod on"><div class="who">${face(me)}<div><h4>${esc(me.name)}</h4><p class="note">Temps de jeu : ${time(me.seconds)}<br>
        Dernière partie : ${me.last ? esc(me.last) + ' · ' + titles[me.game] : 'aucune'}</p></div></div>
        <label class="opt"><span>Changer d’avatar</span><input type="file" id="avatar" accept="image/*"></label></article>
      <article class="mod on"><h4>1v1 : ${me.wins} victoire${me.wins > 1 ? 's' : ''} · ${me.losses} défaite${me.losses > 1 ? 's' : ''}</h4>
        <p>${result('⚡ J’ai gagné', 'win')} ${result('J’ai perdu', 'loss')}</p>
        <p>${result('Retirer une victoire', 'undo-win')} ${result('Retirer une défaite', 'undo-loss')}</p></article>
      <article class="mod on" style="grid-column:1/-1"><h4>🏆 Classement du PC (temps de jeu)</h4>
        ${st.players.map((p, i) => `<div class="who rank"><b>${i + 1}</b>${face(p)}<span>${esc(p.name)}</span><small>${time(p.seconds)} · ${p.wins} V / ${p.losses} D</small></div>`).join('') || '<p class="note">Personne n’a encore joué.</p>'}</article>
      ${st.admin.open ? `<article class="mod on" style="grid-column:1/-1"><h4>Mises à jour (version ${esc(st.version)})</h4>
        <form id="upForm" class="opt"><input id="upURL" type="url" placeholder="https://…/update.json" value="${esc(st.updateURL)}" aria-label="Adresse de update.json" style="flex:1"><button>Enregistrer</button></form></article>` : ''}`;
    if (html !== drawn) box.innerHTML = drawn = html;
  };
  // Pas de tonnerre si la session était déjà ouverte au chargement de la page.
  let drawnOnce = false;
  addEventListener('submit', () => { drawnOnce = true; }, true);

  box.addEventListener('click', e => {
    const what = e.target.closest('[data-result]')?.dataset.result;
    if (what) act('result', {what});
  });
  box.addEventListener('submit', async e => {
    e.preventDefault();
    await act('update-url', {url: q('#upURL').value.trim()});
    update();
  });
  box.addEventListener('change', async e => {
    const file = e.target.id === 'avatar' && e.target.files[0];
    if (!file) return;
    try {
      const img = await createImageBitmap(file), c = document.createElement('canvas'), side = Math.min(img.width, img.height);
      c.width = c.height = 96;
      c.getContext('2d').drawImage(img, (img.width - side) / 2, (img.height - side) / 2, side, side, 0, 0, 96, 96);
      act('avatar', {file: c.toDataURL('image/jpeg', 0.85)});
    } catch { toast('image illisible', true); }
  });
})();
