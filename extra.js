// Manettes, graphismes, profils, réglages d'intro et navigation à la manette.
'use strict';
(() => {
  const q = s => document.querySelector(s);
  const all = s => [...document.querySelectorAll(s)];
  let capture = null, drawn = '';

  const PAD = ['A / Croix', 'B / Rond', 'X / Carré', 'Y / Triangle', 'LB / L1', 'RB / R1', 'LT / L2', 'RT / R2',
    'Retour / Share', 'Start / Options', 'Clic stick G', 'Clic stick D', 'Croix haut', 'Croix bas', 'Croix gauche', 'Croix droite', 'Guide / PS'];
  const AXES = {'lx-': 'Stick G ←', 'lx+': 'Stick G →', 'ly+': 'Stick G ↑', 'ly-': 'Stick G ↓',
    'rx-': 'Stick D ←', 'rx+': 'Stick D →', 'ry+': 'Stick D ↑', 'ry-': 'Stick D ↓'};
  const KINDS = {classic: 'Manette classique', nunchuk: 'Wiimote + Nunchuk', wiimote: 'Wiimote seule'};

  // Touche du navigateur (position physique) vers nom Dolphin.
  function keyName(code) {
    let m;
    if ((m = code.match(/^Key([A-Z])$/)) || (m = code.match(/^Digit(\d)$/))) return m[1];
    if ((m = code.match(/^Numpad(\d)$/))) return 'NUMPAD' + m[1];
    return {Enter: 'RETURN', Space: 'SPACE', Backspace: 'BACK', Tab: 'TAB', ShiftLeft: 'LSHIFT', ShiftRight: 'RSHIFT',
      ControlLeft: 'LCONTROL', ControlRight: 'RCONTROL', AltLeft: 'LMENU', ArrowUp: 'UP', ArrowDown: 'DOWN',
      ArrowLeft: 'LEFT', ArrowRight: 'RIGHT', Comma: 'COMMA', Period: 'PERIOD', Semicolon: 'SEMICOLON', Slash: 'SLASH'}[code];
  }
  // Affiche la lettre réellement imprimée sur le clavier (AZERTY compris).
  let layout = null;
  navigator.keyboard?.getLayoutMap().then(m => { layout = m; drawn = ''; });
  const keyLabel = n => (/^[A-Z]$/.test(n) && layout?.get('Key' + n)?.toUpperCase()) || n;

  const select = (id, value, options) => `<select id="${id}">${options.map(([v, l]) =>
    `<option value="${v}" ${String(v) === String(value) ? 'selected' : ''}>${l}</option>`).join('')}</select>`;
  const row = (label, control) => `<label class="opt"><span>${label}</span>${control}</label>`;
  const check = (id, on) => `<input type="checkbox" id="${id}" ${on ? 'checked' : ''}>`;

  const controls = () => ({type: '', index: 0, device: '', kinds: {}, binds: {}, ...st.controls});
  const kindOf = c => c.kinds?.[game] || (game === 's13' ? 'classic' : 'nunchuk');
  const save = body => { drawn = ''; return act('prefs', body); };

  function drawPads() {
    const c = controls(), kind = kindOf(c), mode = c.type === 'keyboard' ? 'key' : 'pad';
    const binds = c.binds?.[mode]?.[kind] || {};
    const found = [...navigator.getGamepads()].filter(Boolean).map(g => esc(g.id)).join('<br>');
    q('#pads').innerHTML = `<article class="mod on"><h4>Joueur 1 · ${esc(st.games[game].title)}</h4>
      ${row('Appareil', select('cType', c.type, [['', 'Ne rien changer (réglages du moteur)'], ['xbox', 'Xbox 360 / One / Series X|S'],
        ['ps5', 'PlayStation 5'], ['ps4', 'PlayStation 4'], ['ps3', 'PlayStation 3 (pilote requis)'], ['keyboard', 'Clavier']]))}
      ${c.type ? row('Manette dans le jeu', select('cKind', kind, Object.entries(KINDS))) : ''}
      ${c.type && c.type !== 'keyboard' ? row('Numéro de manette', select('cIndex', c.index, [[0, '1'], [1, '2'], [2, '3'], [3, '4']])) +
        row('Nom Dolphin (avancé)', `<input id="cDevice" type="search" value="${esc(c.device)}" placeholder="automatique">`) : ''}
      <p class="note">Manettes vues par Xenkiz (appuie sur un bouton) :<br>${found || 'aucune'}</p></article>
      ${c.type ? `<article class="mod"><h4>Touches</h4><p class="note">Clique sur une touche, puis appuie sur ${mode === 'key' ? 'le clavier' : 'la manette'}. Échap annule.</p>
      ${layouts()[kind].map(b => { const v = binds[b.ini] || b[mode]; return row(esc(b.label),
        `<button type="button" data-bind="${esc(b.ini)}">${esc(mode === 'key' ? keyLabel(v) : PAD[v] || AXES[v] || v)}</button>`); }).join('')}
      <p><button type="button" id="cReset">Touches par défaut</button></p></article>` : ''}`;
  }
  const layouts = () => st.layouts;

  function setBind(value) {
    const c = controls(), {ini, mode, kind} = capture;
    capture = null;
    if (value !== null) {
      c.binds ||= {}; c.binds[mode] ||= {}; c.binds[mode][kind] ||= {};
      c.binds[mode][kind][ini] = value;
      save({controls: c});
    } else { drawn = ''; window.renderExtra(); }
  }

  function drawGraphics() {
    const g = st.graphics || {custom: false, resolution: 2, fullscreen: true, vsync: false, fps: false, aspect: 0, msaa: 1, aniso: 2, backend: ''};
    q('#gfx').innerHTML = `<article class="mod on"><h4>Graphismes</h4>
      ${row('Utiliser ces réglages', check('gCustom', g.custom))}
      ${row('Résolution', select('gResolution', g.resolution, [[1, 'Native (Wii)'], [2, '720p'], [3, '1080p'], [4, '1440p'], [6, '4K']]))}
      ${row('Plein écran', check('gFullscreen', g.fullscreen))}
      ${row('Format', select('gAspect', g.aspect, [[0, 'Automatique'], [1, '16:9'], [2, '4:3'], [3, 'Étiré']]))}
      ${row('Synchro verticale', check('gVsync', g.vsync))}
      ${row('Anticrénelage', select('gMsaa', g.msaa, [[1, 'Aucun'], [2, '2x'], [4, '4x'], [8, '8x']]))}
      ${row('Filtrage des textures', select('gAniso', g.aniso, [[0, '1x'], [1, '2x'], [2, '4x'], [3, '8x'], [4, '16x']]))}
      ${row('Moteur graphique', select('gBackend', g.backend, [['', 'Par défaut'], ['D3D', 'Direct3D 11'], ['D3D12', 'Direct3D 12'], ['Vulkan', 'Vulkan'], ['OGL', 'OpenGL']]))}
      ${row('Afficher les images par seconde', check('gFps', g.fps))}
      <p class="note">Appliqués au prochain lancement. Si le jeu rame, baisse la résolution.</p></article>`;
  }

  function drawProfiles() {
    const list = (st.profiles || []).filter(p => p.game === game);
    q('#profiles').innerHTML = `<b>Profils</b>` + list.map(p => `<span><button type="button" data-profile="${esc(p.name)}" title="${esc(p.mods.join(', ') || 'aucun mod')}">${esc(p.name)}</button><button type="button" data-unprofile="${esc(p.name)}" aria-label="Supprimer le profil ${esc(p.name)}">✕</button></span>`).join('') +
      `<input id="pName" type="search" maxlength="60" placeholder="Nom du profil" aria-label="Nom du profil"><button type="button" id="pSave">Enregistrer les mods activés</button>`;
  }

  function drawIntro() {
    const i = st.intro;
    q('#introSettings').innerHTML = `<h3>Intro</h3>
      ${row('Intro au démarrage', check('iStart', i.start))}
      ${row('Intro des jeux', select('iGames', i.games, [['always', 'À chaque clic'], ['change', 'Quand je change de jeu'], ['never', 'Jamais']]))}
      ${row('Volume', `<input type="range" id="iVolume" min="0" max="100" value="${i.volume}">`)}`;
  }

  function engine() {
    const e = st.engine;
    q('#engine').hidden = st.dolphinOk && !e.busy;
    q('#engine').innerHTML = `<h4>Moteur de jeu</h4><p class="note">${e.busy ? esc(e.step) : e.error ? '⚠ ' + esc(e.error)
      : 'Xenkiz peut installer tout seul le moteur (basé sur Dolphin). Tu n’auras jamais à l’ouvrir.'}</p>
      <p><button type="button" class="go" id="eInstall" ${e.busy ? 'disabled' : ''}>Installer automatiquement</button></p>`;
  }
  setInterval(() => (st?.engine.busy || st?.running) && call('state'), 1500);

  window.renderExtra = () => {
    if (!st) return;
    q('#pads').hidden = view !== 'pads';
    q('#gfx').hidden = view !== 'gfx';
    const s = st.stats?.[game];
    q('#stats').textContent = s ? `Temps de jeu : ${Math.floor(s.seconds / 3600)} h ${String(Math.floor(s.seconds / 60) % 60).padStart(2, '0')} · dernière partie le ${s.last}` : '';
    engine();
    // On ne redessine que si quelque chose a changé, pour ne pas gêner la saisie.
    const key = JSON.stringify([game, view, st.controls, st.graphics, st.intro, st.profiles, st.games[game].title]);
    if (key === drawn) return;
    drawn = key;
    drawProfiles(); drawIntro();
    if (view === 'pads') drawPads();
    if (view === 'gfx') drawGraphics();
  };

  document.addEventListener('click', e => {
    const b = e.target.closest('button');
    if (!b) return;
    const d = b.dataset;
    if (d.bind) {
      const c = controls();
      capture = {ini: d.bind, mode: c.type === 'keyboard' ? 'key' : 'pad', kind: kindOf(c), ready: false};
      b.textContent = 'Appuie…';
    } else if (b.id === 'cReset') {
      const c = controls(), mode = c.type === 'keyboard' ? 'key' : 'pad';
      delete c.binds?.[mode]?.[kindOf(c)];
      save({controls: c});
    } else if (b.id === 'eInstall') act('engine');
    else if (b.id === 'pSave') act('profile-save', {game, name: q('#pName').value});
    else if (d.profile) act('profile-apply', {game, name: d.profile});
    else if (d.unprofile) act('profile-delete', {game, name: d.unprofile});
  });

  document.addEventListener('change', e => {
    const id = e.target.id, v = e.target.value;
    if (/^c(Type|Kind|Index|Device)$/.test(id)) {
      const c = controls();
      if (id === 'cType') { c.type = v; c.device = ''; }
      if (id === 'cKind') c.kinds = {...c.kinds, [game]: v};
      if (id === 'cIndex') c.index = +v;
      if (id === 'cDevice') c.device = v.trim();
      save({controls: c});
    } else if (/^g[A-Z]/.test(id)) {
      save({graphics: {custom: q('#gCustom').checked || id !== 'gCustom', resolution: +q('#gResolution').value,
        fullscreen: q('#gFullscreen').checked, vsync: q('#gVsync').checked, fps: q('#gFps').checked, aspect: +q('#gAspect').value,
        msaa: +q('#gMsaa').value, aniso: +q('#gAniso').value, backend: q('#gBackend').value}});
    } else if (/^i(Start|Games|Volume)$/.test(id)) {
      save({intro: {start: q('#iStart').checked, games: q('#iGames').value, volume: +q('#iVolume').value}});
    }
  });

  addEventListener('keydown', e => {
    if (!capture) return;
    e.preventDefault(); e.stopImmediatePropagation();
    if (e.code === 'Escape') return setBind(null);
    const name = capture.mode === 'key' && keyName(e.code);
    if (name) setBind(name);
  }, true);

  // ---------- Manette dans les menus ----------
  const focusable = () => {
    const root = q('#intro') || all('dialog[open]')[0] || document;
    return [...root.querySelectorAll('button,select,input:not([type=file])')]
      .filter(e => !e.disabled && e.getClientRects().length);
  };
  function move(dx, dy) {
    const list = focusable(), from = document.activeElement;
    if (!list.includes(from)) return list[0]?.focus();
    const c = e => { const r = e.getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; };
    const [x, y] = c(from);
    let best = null, score = Infinity;
    for (const e of list) {
      const [a, b] = c(e), along = (a - x) * dx + (b - y) * dy, aside = Math.abs((a - x) * dy) + Math.abs((b - y) * dx);
      if (e !== from && along > 4 && along + aside * 2 < score) { best = e; score = along + aside * 2; }
    }
    best?.focus();
    best?.scrollIntoView({block: 'nearest'});
  }
  function press(n) {
    const el = document.activeElement;
    if (q('#intro')) { if (n === 0 || n === 1 || n === 9) q('#intro .skip').click(); return; }
    const dir = {12: [0, -1], 13: [0, 1], 14: [-1, 0], 15: [1, 0]}[n];
    if (el?.matches('select,input[type=range]') && (n === 14 || n === 15)) {
      if (el.tagName === 'SELECT') el.selectedIndex = Math.max(0, Math.min(el.length - 1, el.selectedIndex + (n === 15 ? 1 : -1)));
      else el.stepUp(n === 15 ? 10 : -10);
      el.dispatchEvent(new Event('change', {bubbles: true}));
    } else if (dir) move(...dir);
    else if (n === 0) el?.click();
    else if (n === 1) all('dialog[open]')[0]?.close();
    else if (n === 4 || n === 5) q(`[data-tab="${n === 4 ? 's1' : 's13'}"]`)?.click();
  }

  let before = [], count = 0;
  setInterval(() => {
    const g = [...navigator.getGamepads()].find(p => p?.mapping === 'standard');
    const connected = [...navigator.getGamepads()].filter(Boolean).length;
    if (connected !== count) { count = connected; drawn = ''; window.renderExtra(); }
    if (!g || !document.hasFocus() || !q('#oRoom').hidden) { before = []; return; }
    const now = g.buttons.map(b => b.pressed || b.value > 0.5);
    const [lx = 0, ly = 0, rx = 0, ry = 0] = g.axes;
    if (capture?.mode === 'pad') {
      // On attend que tout soit relâché avant de lire la nouvelle touche.
      const values = [...now.map((on, i) => on && i <= 16 ? String(i) : null).filter(Boolean),
        ...[['lx', lx], ['ly', -ly], ['rx', rx], ['ry', -ry]].filter(([, v]) => Math.abs(v) > 0.7).map(([n, v]) => n + (v > 0 ? '+' : '-'))];
      if (!values.length) capture.ready = true;
      else if (capture.ready) setBind(values[0]);
      before = now;
      return;
    }
    now[12] ||= ly < -0.6; now[13] ||= ly > 0.6; now[14] ||= lx < -0.6; now[15] ||= lx > 0.6;
    now.forEach((on, i) => on && before.length && !before[i] && press(i));
    before = now;
  }, 60);
})();
