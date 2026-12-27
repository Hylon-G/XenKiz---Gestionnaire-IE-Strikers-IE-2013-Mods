// 1v1 en ligne. L'hôte envoie image et son en direct (WebRTC) ; l'invité renvoie sa manette.
// Le code à 5 chiffres sert uniquement à mettre les deux PC en contact.
'use strict';
(() => {
  const PREFIX = 'smm-strikers-1v1-';
  let room = null; // partie en cours

  const q = s => document.querySelector(s);
  const status = text => { q('#oStatus').textContent = text; };
  const random = () => crypto.getRandomValues(new Uint32Array(1))[0];

  // ---------- Mise en relation (protocole PeerJS) ----------
  function signal(id, onMessage, onClose) {
    const url = `${st.signal}?key=peerjs&id=${id}&token=${random().toString(36)}&version=1.5.4`;
    const ws = new WebSocket(url);
    const beat = setInterval(() => ws.readyState === 1 && ws.send('{"type":"HEARTBEAT"}'), 5000);
    ws.onmessage = e => { try { onMessage(JSON.parse(e.data)); } catch (err) { console.error(err); } };
    ws.onclose = () => { clearInterval(beat); onClose(); };
    return {
      send: (type, dst, payload) => ws.readyState === 1 && ws.send(JSON.stringify({type, dst, payload})),
      close: () => { ws.onclose = ws.onmessage = null; clearInterval(beat); ws.close(); },
    };
  }

  function peer(r, other) {
    const pc = new RTCPeerConnection({iceServers: st.stun ? [{urls: st.stun}] : []});
    pc.onicecandidate = e => e.candidate && r.sig.send('CANDIDATE', other, {candidate: e.candidate});
    pc.onconnectionstatechange = () => {
      if (room !== r || r.pc !== pc) return;
      if (pc.connectionState === 'failed') {
        lost(r, 'Connexion impossible ou coupée. Certains réseaux (4G, école, travail) bloquent le direct.');
      }
    };
    r.pc = pc;
    // Les adresses réseau reçues avant la description sont mises de côté.
    r.early = [];
    return pc;
  }
  const candidate = (r, c) => r.pc?.remoteDescription ? r.pc.addIceCandidate(c).catch(() => {}) : r.early?.push(c);
  async function describe(r, sdp) {
    await r.pc.setRemoteDescription(sdp);
    for (const c of r.early.splice(0)) candidate(r, c);
  }

  function open(isHost) {
    leave();
    room = {host: isHost, queue: [], sending: false};
    q('#onlineHome').hidden = true;
    q('#oRoom').hidden = false;
    q('#oBig').textContent = '';
    renderOnline();
    return room;
  }

  function leave(message) {
    const r = room;
    if (!r) return;
    room = null;
    clearInterval(r.timer);
    clearInterval(r.pinger);
    q('#oCheck').textContent = '';
    window.chatClose();
    if (r.other) r.sig?.send('LEAVE', r.other, {});
    r.sig?.close();
    r.channel?.close();
    r.pc?.close();
    r.stream?.getTracks().forEach(t => t.stop());
    q('#oVideo').srcObject = null;
    for (const id of ['#oVideo', '#oKeys', '#oAccept', '#oFull', '#oRoom']) q(id).hidden = true;
    q('#onlineHome').hidden = false;
    if (r.host) post('online-stop').catch(() => {});
    if (message) toast(message, true);
  }

  function lost(r, message) {
    if (room !== r) return;
    if (!r.host) return leave(message);
    // L'hôte garde son code : un joueur peut revenir.
    toast(message, true);
    release(r);
  }

  // ---------- Hôte ----------
  async function host() {
    let stream;
    try {
      // Demandé tout de suite : le navigateur exige un clic pour partager l'écran.
      stream = await navigator.mediaDevices.getDisplayMedia({
        video: {frameRate: {ideal: 60, max: 60}, width: {max: 1920}, height: {max: 1080}},
        audio: {echoCancellation: false, noiseSuppression: false, autoGainControl: false},
        systemAudio: 'include',
      });
    } catch { return toast('Partage d’écran annulé.', true); }
    const r = open(true);
    r.stream = stream;
    for (const t of stream.getTracks()) t.onended = () => room === r && leave('Partage d’écran arrêté : partie fermée.');
    if (!stream.getAudioTracks().length) toast('Aucun son partagé : pour le son, choisis « Écran entier » et coche « Partager l’audio ».', true);
    register(r, 0);
  }

  function register(r, tries) {
    const code = String(random() % 100000).padStart(5, '0');
    status('Création du code…');
    r.sig = signal(PREFIX + code, async m => {
      if (room !== r) return;
      if (m.type === 'OPEN') {
        q('#oBig').textContent = code;
        status('Donne ce code à ton ami. Attends qu’il rejoigne…');
      } else if (m.type === 'ID-TAKEN') {
        r.sig.close();
        if (tries < 5) register(r, tries + 1); else leave('Impossible d’obtenir un code.');
      } else if (m.type === 'OFFER' && m.payload?.join) {
        if (r.other && r.other !== m.src) return r.sig.send('LEAVE', m.src, {full: true});
        r.other = m.src;
        q('#oAccept').hidden = false;
        status('Un joueur demande à rejoindre. Accepte seulement si c’est bien ton ami : il verra ton écran.');
      } else if (m.src !== r.other) {
        return;
      } else if (m.type === 'ANSWER' && r.pc) {
        await describe(r, m.payload.sdp);
      } else if (m.type === 'CANDIDATE') {
        candidate(r, m.payload.candidate);
      } else if (m.type === 'LEAVE') {
        release(r);
      }
    }, () => room === r && !r.other && leave('Service de mise en relation injoignable. Vérifie ta connexion.'));
  }

  // release libère la place du joueur 2.
  function release(r) {
    clearInterval(r.timer);
    r.channel?.close();
    r.pc?.close();
    r.pc = r.channel = r.other = null;
    r.queue = [];
    window.chatClose();
    q('#oAccept').hidden = true;
    post('online-stop').catch(() => {});
    status('Ton ami est parti. Il peut revenir avec le même code.');
  }

  async function accept() {
    const r = room;
    if (!r?.other) return;
    q('#oAccept').hidden = true;
    status('Connexion au joueur…');
    const other = r.other, pc = peer(r, other);
    r.channel = pc.createDataChannel('pad');
    // L'invité parle en continu : après 6 s de silence, sa place est libérée.
    let heard = 0;
    clearInterval(r.timer);
    r.timer = setInterval(() => heard && performance.now() - heard > 6000 && release(r), 1000);
    r.channel.onopen = () => {
      status('Joueur 2 connecté ! Lance le jeu, puis faites entrer le joueur 2 dans les menus.');
      r.channel.send(JSON.stringify({hello: st.version}));
      q('#oCheck').textContent = '';
      window.chatOpen(m => r.channel?.readyState === 'open' && r.channel.send(JSON.stringify(m)));
    };
    r.channel.onclose = () => room === r && r.other === other && release(r);
    r.channel.onmessage = e => {
      heard = performance.now();
      try {
        const p = JSON.parse(e.data);
        if (p.ping !== undefined) return r.channel.send(JSON.stringify({pong: p.ping}));
        if (p.hello !== undefined) return versions(p.hello);
        if (p.chat !== undefined || p.react !== undefined) return window.chatReceive(p);
        r.queue.push({b: p.b >>> 0, lx: +p.lx || 0, ly: +p.ly || 0, rx: +p.rx || 0, ry: +p.ry || 0});
      } catch { return; }
      if (r.queue.length > 30) r.queue.splice(0, r.queue.length - 30);
      forward(r);
    };
    for (const track of r.stream.getTracks()) {
      if (track.kind === 'video') track.contentHint = 'motion';
      const sender = pc.addTrack(track, r.stream);
      if (track.kind !== 'video') continue;
      // H.264 d'abord : souvent encodé par la carte graphique, donc moins lourd pour le jeu.
      const codecs = RTCRtpSender.getCapabilities('video')?.codecs || [];
      const h264 = c => c.mimeType === 'video/H264' ? 0 : 1;
      try { pc.getTransceivers().find(t => t.sender === sender).setCodecPreferences([...codecs].sort((a, b) => h264(a) - h264(b))); } catch {}
    }
    await pc.setLocalDescription();
    r.sig.send('OFFER', other, {sdp: pc.localDescription});
    const video = pc.getSenders().find(s => s.track?.kind === 'video');
    const p = video.getParameters();
    if (p.encodings?.length) {
      p.encodings[0].maxBitrate = 8e6;
      p.degradationPreference = 'maintain-framerate';
      video.setParameters(p).catch(() => {});
    }
  }

  // Les états de manette sont transmis au lanceur un par un, dans l'ordre.
  async function forward(r) {
    if (r.sending) return;
    r.sending = true;
    while (r.queue.length && room === r) {
      try {
        await fetch('/api/pad', {method: 'POST', headers: {'X-Token': token}, body: JSON.stringify(r.queue.shift())});
      } catch { break; }
    }
    r.sending = false;
  }

  // Les deux lanceurs doivent avoir la même version.
  function versions(other) {
    q('#oCheck').textContent = other === st.version ? `✓ Même version des deux côtés (${st.version})`
      : `⚠ Versions différentes : toi ${st.version}, ton ami ${String(other).slice(0, 12)}. Mettez-vous à jour.`;
  }

  // ---------- Invité ----------
  function join(code) {
    const r = open(false);
    const hostID = PREFIX + code;
    q('#oBig').textContent = code;
    status('Recherche de la partie…');
    r.other = hostID;
    r.sig = signal(`${PREFIX}guest-${random().toString(36)}`, async m => {
      if (room !== r) return;
      if (m.type === 'OPEN') {
        r.sig.send('OFFER', hostID, {join: true});
        status('En attente que l’hôte t’accepte…');
      } else if (m.type === 'EXPIRE') {
        leave('Aucune partie avec ce code. Vérifie les 5 chiffres.');
      } else if (m.src !== hostID) {
        return;
      } else if (m.type === 'OFFER' && m.payload?.sdp && !r.pc) {
        const pc = peer(r, hostID), media = new MediaStream();
        pc.ontrack = e => {
          media.addTrack(e.track);
          try { e.receiver.jitterBufferTarget = 0; } catch {}
          const v = q('#oVideo');
          v.hidden = q('#oFull').hidden = q('#oKeys').hidden = false;
          if (v.srcObject !== media) v.srcObject = media;
          v.play().catch(() => status('Clique sur l’image pour démarrer le son.'));
        };
        pc.ondatachannel = e => {
          r.channel = e.channel;
          r.channel.onopen = () => {
            status('Connecté : tu es le joueur 2.');
            window.chatOpen(m => r.channel?.readyState === 'open' && r.channel.send(JSON.stringify(m)));
            play(r);
          };
          r.channel.onclose = () => room === r && leave('L’hôte a quitté la partie.');
          r.channel.onmessage = m => {
            let p;
            try { p = JSON.parse(m.data); } catch { return; }
            if (p.chat !== undefined || p.react !== undefined) return window.chatReceive(p);
            if (p.hello !== undefined) {
              versions(p.hello);
              r.channel.send(JSON.stringify({hello: st.version}));
              clearInterval(r.pinger);
              r.pinger = setInterval(() => r.channel?.readyState === 'open' && r.channel.send(JSON.stringify({ping: performance.now()})), 2000);
            } else if (typeof p.pong === 'number') {
              const ms = Math.round(performance.now() - p.pong);
              status(`Connecté : tu es le joueur 2 · ping ${ms} ms${ms > 120 ? ' (élevé : préférez le câble au Wi-Fi)' : ''}`);
            }
          };
        };
        await describe(r, m.payload.sdp);
        await pc.setLocalDescription();
        r.sig.send('ANSWER', hostID, {sdp: pc.localDescription});
      } else if (m.type === 'CANDIDATE') {
        candidate(r, m.payload.candidate);
      } else if (m.type === 'LEAVE') {
        leave(m.payload?.full ? 'Cette partie a déjà deux joueurs.' : 'L’hôte a quitté la partie.');
      }
    }, () => room === r && !r.channel && leave('Service de mise en relation injoignable. Vérifie ta connexion.'));
  }

  // ---------- Commandes de l'invité ----------
  // Numéros de boutons de la manette standard.
  const KEYS = {KeyJ: 0, KeyK: 1, KeyU: 2, KeyI: 3, KeyO: 4, KeyP: 5, KeyN: 6, KeyM: 7, Backspace: 8,
    Enter: 9, ArrowUp: 12, ArrowDown: 13, ArrowLeft: 14, ArrowRight: 15, Home: 16};
  const STICK = {KeyW: ['ly', -1], KeyS: ['ly', 1], KeyA: ['lx', -1], KeyD: ['lx', 1]};
  const held = new Set();

  function read() {
    const p = {b: 0, lx: 0, ly: 0, rx: 0, ry: 0};
    if (!document.hasFocus()) return p;
    const dead = v => Math.abs(v) < 0.15 ? 0 : Math.round(v * 100) / 100;
    for (const g of navigator.getGamepads()) {
      if (!g || g.mapping !== 'standard') continue;
      g.buttons.forEach((b, i) => { if (i <= 16 && (b.pressed || b.value > 0.4)) p.b |= 1 << i; });
      [p.lx, p.ly, p.rx, p.ry] = [0, 1, 2, 3].map(i => dead(g.axes[i] || 0));
      break;
    }
    // event.code désigne la place de la touche : WASD ici = ZQSD sur un clavier français.
    for (const code of held) {
      if (code in KEYS) p.b |= 1 << KEYS[code];
      else if (code in STICK) p[STICK[code][0]] = STICK[code][1];
    }
    return p;
  }

  function play(r) {
    let last = '', at = 0;
    r.timer = setInterval(() => {
      if (r.channel?.readyState !== 'open') return;
      const now = performance.now(), data = JSON.stringify(read());
      // Envoi à chaque changement, et régulièrement pour signaler qu'on est toujours là.
      if (data === last && now - at < 100) return;
      r.channel.send(data);
      last = data; at = now;
    }, 8);
  }

  const gameKey = e => room && !room.host && !e.target.matches?.('input') && (e.code in KEYS || e.code in STICK);
  addEventListener('keydown', e => { if (gameKey(e) && !e.ctrlKey && !e.altKey) { e.preventDefault(); held.add(e.code); } });
  addEventListener('keyup', e => { if (gameKey(e)) e.preventDefault(); held.delete(e.code); });
  addEventListener('blur', () => held.clear());
  // Fenêtre fermée : prévenir l'autre tout de suite.
  addEventListener('pagehide', () => leave());

  // ---------- Interface ----------
  let kindFor = '';
  window.renderOnline = function () {
    if (!st) return;
    q('#onlineTitle').textContent = '1v1 en ligne · ' + st.games[game].title;
    // Manette conseillée selon le jeu.
    if (kindFor !== game) {
      kindFor = game;
      let saved = '';
      try { saved = localStorage.getItem('pad-' + game) || ''; } catch {}
      q('#oKind').value = saved || (game === 's13' ? 'classic' : 'nunchuk');
    }
    const hosting = !!room?.host, ready = st.dolphinOk && st.games[game].ok && !st.online;
    q('#oModded').hidden = q('#oVanilla').hidden = !hosting;
    q('#oVanilla').disabled = !ready;
    q('#oModded').disabled = !ready || !st.mods.some(m => m.game === game && m.enabled);
  };

  q('#oHost').onclick = host;
  q('#oAccept').onclick = accept;
  q('#oQuit').onclick = () => leave();
  q('#oFull').onclick = () => q('#oVideo').requestFullscreen();
  q('#oVideo').onclick = () => q('#oVideo').play();
  q('#oJoin').onsubmit = e => { e.preventDefault(); join(q('#oCode').value); };
  q('#oCode').oninput = e => { e.target.value = e.target.value.replace(/\D/g, ''); };
  q('#oKind').onchange = e => { try { localStorage.setItem('pad-' + game, e.target.value); } catch {} };
  const launch = mods => {
    q('#oModded').disabled = q('#oVanilla').disabled = true;
    act('online-play', {game, mods, kind: q('#oKind').value});
  };
  q('#oModded').onclick = () => launch(true);
  q('#oVanilla').onclick = () => launch(false);
  // Le bouton de lancement se réactive quand Dolphin est refermé.
  setInterval(() => { if (room?.host && st.online) call('state'); }, 3000);
  renderOnline();
})();
