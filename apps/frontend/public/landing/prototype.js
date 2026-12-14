(function () {
  const WELCOME_SLIDES = [
    {
      image: '/onboarding/welcome-abarrotes.jpg',
      tag: '0% COMISIÓN · CODI® BANXICO',
      title: 'Cobra en segundos.<br>Sin comisiones.',
      sub: 'Olvídate de terminales bancarias y rentas mensuales en tu negocio.',
    },
    {
      image: '/onboarding/welcome-carpintero.jpg',
      tag: 'EN PERSONA O A DISTANCIA',
      title: 'QR al instante o<br>directo al celular.',
      sub: 'Tu cliente escanea con su app bancaria o aprueba el cobro en segundos.',
    },
    {
      image: '/onboarding/welcome-instructor.jpg',
      tag: 'DIRECTO A TU BANCO',
      title: 'El dinero cae directo<br>a tu CUENTA.',
      sub: 'Sin intermediarios ni saldos retenidos. Disponible al momento.',
    },
  ];

  const JOURNEY = [
    { id: 'welcome', num: '1', title: 'Bienvenida (Intro 3 vistas)', desc: 'Carrusel educativo que desbloquea Comenzar.' },
    { id: 'onboarding', num: '2', title: 'Onboarding CLABE', desc: 'Detección automática de banco + activación CoDi®.' },
    { id: 'home', num: '3', title: 'Home · Cobro rápido', desc: 'Cristal esmerilado, menú superior derecho y 2 métodos CoDi®.' },
    { id: 'flow', num: '4', title: 'Cobro en 4 pasos', desc: 'Monto → Concepto → Cliente → Resumen con intercambio QR/Push.' },
    { id: 'active', num: '5', title: 'QR / Push & Confirmación', desc: 'Simula el pago del cliente y ve el comprobante en tiempo real.' },
    { id: 'movimientos', num: '6', title: 'Movimientos y balance', desc: 'Balance del periodo, buscador y botón Filtros desplegable.' },
    { id: 'poster', num: '7', title: 'Imprimir Cartel QR (PDF)', desc: 'QR fijo de monto abierto personalizable en tamaño Carta.' },
  ];

  const BANKS = { '002': 'Citibanamex', '012': 'BBVA México', '014': 'Santander', '021': 'HSBC', '072': 'Banorte', '127': 'Banco Azteca', '638': 'Nu México', '646': 'STP' };

  function initialState() {
    return {
      screen: 'welcome',
      welcomeIdx: 0,
      clabe: '012180001183597198',
      clabeSaved: false,
      menuOpen: false,
      clientModal: false,
      newClientMode: false,
      method: 'CODI_QR',
      flowStep: 'amount',
      amount: '450',
      concept: '',
      payerId: '',
      walkInPhone: '',
      phoneError: false,
      newClientName: '',
      newClientPhone: '',
      activeCharge: null,
      paidCharge: null,
      posterBiz: 'Instalaciones García',
      search: '',
      filter: 'all',
      filtersOpen: false,
      customers: [
        { id: 'c1', name: 'Carlos Mendoza', phone: '5512345678' },
        { id: 'c2', name: 'María López', phone: '5598765432' },
        { id: 'c3', name: 'Luis Torres', phone: '5544332211' },
      ],
      charges: [
        { id: 'ch1', customer: 'Carlos Mendoza', concept: 'Instalación de contacto', amount: 850, status: 'paid', time: 'Hoy · 10:15' },
        { id: 'ch2', customer: 'María López', concept: 'Revisión de tablero', amount: 400, status: 'pending', time: 'Ayer · 18:40' },
      ],
    };
  }

  let state = initialState();
  let welcomeTimer = null;

  const screenEl = document.getElementById('proto-screen');
  const journeyEl = document.getElementById('journey-list');
  const resetBtn = document.getElementById('proto-reset');

  function fmtMoney(n) {
    const val = Number(n) || 0;
    return '$' + val.toLocaleString('es-MX', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  }

  function fmtPhone(raw) {
    const d = String(raw || '').replace(/\D/g, '').slice(0, 10);
    if (d.length <= 2) return d;
    if (d.length <= 6) return d.slice(0, 2) + ' ' + d.slice(2);
    return d.slice(0, 2) + ' ' + d.slice(2, 6) + ' ' + d.slice(6);
  }

  function initials(name) {
    return (name || 'C').trim().split(/\s+/).slice(0, 2).map((p) => p[0] || '').join('').toUpperCase() || 'C';
  }

  function esc(str) {
    return String(str || '').replace(/[&<>"']/g, (m) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[m]));
  }

  function qrSvg(size) {
    return `<svg width="${size}" height="${size}" viewBox="0 0 120 120" aria-label="Código QR CoDi">
      <rect width="120" height="120" fill="#fff"/>
      <rect x="8" y="8" width="32" height="32" rx="4" fill="none" stroke="#003d40" stroke-width="6"/>
      <rect x="18" y="18" width="12" height="12" rx="1" fill="#003d40"/>
      <rect x="80" y="8" width="32" height="32" rx="4" fill="none" stroke="#003d40" stroke-width="6"/>
      <rect x="90" y="18" width="12" height="12" rx="1" fill="#003d40"/>
      <rect x="8" y="80" width="32" height="32" rx="4" fill="none" stroke="#003d40" stroke-width="6"/>
      <rect x="18" y="90" width="12" height="12" rx="1" fill="#003d40"/>
      <rect x="52" y="10" width="8" height="8" fill="#003d40"/><rect x="64" y="10" width="8" height="8" fill="#003d40"/>
      <rect x="52" y="24" width="14" height="8" fill="#003d40"/><rect x="10" y="50" width="8" height="16" fill="#003d40"/>
      <rect x="24" y="54" width="16" height="8" fill="#003d40"/>
      <rect x="48" y="48" width="24" height="24" rx="4" fill="#00666a"/>
      <path d="M55 60l4 4 7-8" fill="none" stroke="#74feff" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>
      <rect x="80" y="52" width="12" height="8" fill="#003d40"/><rect x="98" y="52" width="14" height="8" fill="#003d40"/>
      <rect x="80" y="66" width="22" height="8" fill="#003d40"/><rect x="52" y="82" width="10" height="10" fill="#003d40"/>
      <rect x="68" y="82" width="12" height="20" fill="#003d40"/><rect x="50" y="100" width="14" height="10" fill="#003d40"/>
      <rect x="88" y="88" width="24" height="10" fill="#003d40"/><rect x="88" y="104" width="12" height="8" fill="#003d40"/>
    </svg>`;
  }

  function selectedCustomer() {
    return state.customers.find((c) => c.id === state.payerId) || null;
  }

  function effectivePhone() {
    const cust = selectedCustomer();
    if (cust && cust.phone.length === 10) return cust.phone;
    return state.walkInPhone.replace(/\D/g, '').slice(0, 10);
  }

  function activeJourneyId() {
    if (state.screen === 'paid') return 'active';
    if (state.screen === 'clients') return 'home';
    return state.screen;
  }

  function clearWelcomeTimer() {
    if (welcomeTimer) {
      window.clearTimeout(welcomeTimer);
      welcomeTimer = null;
    }
  }

  function scheduleWelcome() {
    clearWelcomeTimer();
    if (state.screen !== 'welcome') return;
    if (state.welcomeIdx < WELCOME_SLIDES.length - 1) {
      welcomeTimer = window.setTimeout(() => {
        state.welcomeIdx += 1;
        render();
      }, 2600);
    }
  }

  function renderJourney() {
    const current = activeJourneyId();
    journeyEl.innerHTML = JOURNEY.map(
      (j) => `
      <button type="button" class="journey-step${current === j.id ? ' is-active' : ''}" data-jump="${j.id}">
        <span class="journey-num">${j.num}</span>
        <div>
          <strong>${j.title}</strong>
          <span>${j.desc}</span>
        </div>
      </button>`
    ).join('');
  }

  function topbarHtml() {
    return `
      <div class="p-topbar">
        <button type="button" class="p-brand-light" data-go="home">
          <img src="/brand/logo-mark-dark.png" alt="" width="24" height="24" />
          <span>Kobra<span>.la</span></span>
        </button>
        <button type="button" class="p-user-pill" data-action="toggle-menu">
          <span class="p-user-pill-copy">
            <strong>Ana García</strong>
            <small>● •••• 7771 ▾</small>
          </span>
          <span class="p-user-av">AG</span>
        </button>
      </div>`;
  }

  function bottomNavHtml(active) {
    return `
      <nav class="p-bottom-nav" aria-label="Navegación del prototipo">
        <button type="button" class="p-nav-btn${active === 'home' ? ' is-active' : ''}" data-go="home">
          <span>⌂</span><span>Inicio</span>
        </button>
        <button type="button" class="p-nav-btn${active === 'movimientos' ? ' is-active' : ''}" data-go="movimientos">
          <span>⇅</span><span>Movimientos</span>
        </button>
        <button type="button" class="p-nav-btn${active === 'clients' ? ' is-active' : ''}" data-go="clients">
          <span>👥</span><span>Clientes</span>
        </button>
      </nav>`;
  }

  function menuOverlayHtml() {
    if (!state.menuOpen) return '';
    return `
      <div class="p-overlay is-top-right" data-action="close-menu">
        <div class="p-popover" data-stop="1">
          <div style="display:flex;justify-content:space-between;align-items:center;padding:4px 6px 8px;border-bottom:1px solid var(--k-border)">
            <div>
              <strong style="display:block;font-size:0.84rem">Ana García</strong>
              <small style="font-size:0.68rem;color:var(--k-ok);font-weight:700">● CLABE •••• 7771 · CoDi® Activa</small>
            </div>
            <button type="button" class="p-ico-btn" data-action="close-menu" aria-label="Cerrar">✕</button>
          </div>
          <button type="button" class="p-menu-item" data-go="onboarding"><span>Perfil y CLABE</span><span>›</span></button>
          <button type="button" class="p-menu-item" data-go="clients"><span>Clientes (${state.customers.length})</span><span>›</span></button>
          <button type="button" class="p-menu-item" data-go="poster"><span>Imprimir cartel QR</span><span>›</span></button>
          <button type="button" class="p-menu-item" data-go="movimientos"><span>Movimientos</span><span>›</span></button>
          <button type="button" class="p-menu-item" style="color:#9f1239" data-go="welcome"><span>Cerrar sesión</span><span>↪</span></button>
        </div>
      </div>`;
  }

  function clientModalHtml() {
    if (!state.clientModal) return '';
    if (state.newClientMode) {
      return `
        <div class="p-overlay is-center" data-action="close-modal">
          <div class="p-modal" data-stop="1">
            <div style="display:flex;justify-content:space-between;align-items:center">
              <strong style="font-size:0.94rem">Nuevo cliente</strong>
              <button type="button" class="p-ico-btn" data-action="close-modal">✕</button>
            </div>
            <div class="p-field">
              <label>Nombre completo</label>
              <div class="p-input-box"><input id="p-nc-name" type="text" placeholder="Ej. Sofía Ramírez" value="${esc(state.newClientName)}" /></div>
            </div>
            <div class="p-field">
              <label>Celular (10 dígitos)</label>
              <div class="p-input-box"><span class="p-prefix">+52</span><input id="p-nc-phone" type="tel" maxlength="12" placeholder="55 1122 3344" value="${esc(fmtPhone(state.newClientPhone))}" /></div>
            </div>
            <button type="button" class="p-btn-petrol" data-action="save-new-client">Guardar cliente</button>
          </div>
        </div>`;
    }
    return `
      <div class="p-overlay is-center" data-action="close-modal">
        <div class="p-modal" data-stop="1">
          <div style="display:flex;justify-content:space-between;align-items:center">
            <strong style="font-size:0.94rem">Clientes</strong>
            <button type="button" class="p-ico-btn" data-action="close-modal">✕</button>
          </div>
          <button type="button" class="p-menu-item" style="border:1.5px dashed rgba(0,102,106,0.35);background:rgba(237,250,250,0.8)" data-action="open-new-client">
            <span>+ Nuevo cliente</span><span>›</span>
          </button>
          <button type="button" class="p-menu-item" data-pick-client="">
            <span>Cliente general (sin registrar)</span><small style="color:var(--k-muted)">QR o teléfono</small>
          </button>
          ${state.customers
            .map(
              (c) => `
            <button type="button" class="p-menu-item" data-pick-client="${c.id}">
              <span>${esc(c.name)}</span><small style="color:var(--k-muted)">+52 ${fmtPhone(c.phone)}</small>
            </button>`
            )
            .join('')}
        </div>
      </div>`;
  }

  function renderWelcome() {
    const s = WELCOME_SLIDES[state.welcomeIdx];
    const done = state.welcomeIdx === WELCOME_SLIDES.length - 1;
    return `
      <div class="p-screen p-welcome">
        ${WELCOME_SLIDES.map((sl, i) => `<div class="p-welcome-bg${i === state.welcomeIdx ? ' is-on' : ''}" style="background-image:url('${sl.image}')"></div>`).join('')}
        <div class="p-welcome-scrim"></div>
        <div class="p-welcome-top">
          <div class="p-bars">
            ${WELCOME_SLIDES.map((_, i) => `<button type="button" class="p-bar${i < state.welcomeIdx ? ' is-done' : i === state.welcomeIdx ? ' is-active' : ''}" data-slide="${i}" aria-label="Slide ${i + 1}"><i></i></button>`).join('')}
          </div>
          <div class="p-brand-dark">
            <img src="/brand/logo-mark-light.png" alt="" width="28" height="28" />
            <span>Kobra<span>.la</span></span>
          </div>
        </div>
        <div class="p-welcome-copy" data-action="next-slide">
          <span class="p-welcome-tag">${s.tag}</span>
          <h4>${s.title}</h4>
          <p>${s.sub}</p>
        </div>
        <div class="p-welcome-foot">
          <button type="button" class="p-btn-aqua" data-go="onboarding">
            ${done ? 'Comenzar' : `Comenzar (${state.welcomeIdx + 1}/3)`}
          </button>
          <button type="button" class="p-btn-text-white" data-go="home">Ya tengo cuenta</button>
        </div>
      </div>`;
  }

  function renderOnboarding() {
    const digits = state.clabe.replace(/\D/g, '').slice(0, 18);
    const bank = BANKS[digits.slice(0, 3)] || (digits.length >= 3 ? 'Banco en México' : '');
    return `
      <div class="p-screen">
        ${topbarHtml()}
        <div class="p-scroll">
          <div class="p-card">
            <span class="p-zero-pill">PASO ÚNICO · ACTIVACIÓN CODI®</span>
            <h4 style="margin:0;font-size:1.15rem">¿Dónde quieres recibir tu dinero?</h4>
            <p style="margin:0;font-size:0.78rem;color:var(--k-muted);line-height:1.45">
              Ingresa tu CLABE de 18 dígitos. Kobra.la nunca retiene fondos: cada cobro cae directo a tu cuenta bancaria.
            </p>
            <div class="p-field">
              <label>CLABE interbancaria (18 dígitos)</label>
              <div class="p-input-box">
                <input id="p-clabe-input" type="text" inputmode="numeric" maxlength="18" value="${esc(digits)}" placeholder="012180001183597198" />
              </div>
              ${bank ? `<small style="font-size:0.72rem;font-weight:700;color:var(--k-ok)">✓ Banco detectado: ${bank}</small>` : ''}
            </div>
            <button type="button" class="p-btn-petrol" data-action="save-clabe" ${digits.length < 18 ? 'disabled' : ''}>
              ${state.clabeSaved ? '✓ CLABE guardada · ¡Ya casi terminamos!' : 'Guardar y continuar'}
            </button>
          </div>
          <div class="p-card" style="padding:10px">
            <img src="/onboarding/ready-celebration.jpg" alt="Listo para cobrar en Kobra.la" style="border-radius:14px;height:150px;width:100%;object-fit:cover" />
            <small style="font-size:0.74rem;color:var(--k-muted);text-align:center">Activación automatizada vía <strong>pey®</strong> y Banxico CoDi®.</small>
          </div>
        </div>
        ${menuOverlayHtml()}
      </div>`;
  }

  function renderHome() {
    return `
      <div class="p-screen">
        ${topbarHtml()}
        <div class="p-scroll">
          <section class="p-hero-glass">
            <span class="p-zero-pill">0% COMISIÓN · CODI®</span>
            <h4>Cobro rápido</h4>
            <p>Elige la forma de cobro</p>
            <div class="p-method-grid">
              <button type="button" class="p-mcard is-qr" data-start-flow="CODI_QR">
                <span class="p-mcard-ico">⊞</span>
                <div><strong>Generar QR</strong><span>Presencial · escanea</span></div>
              </button>
              <button type="button" class="p-mcard is-push" data-start-flow="CODI_PUSH">
                <span class="p-mcard-ico">📱</span>
                <div><strong>Push al celular</strong><span>Presencial o A Distancia</span></div>
              </button>
            </div>
          </section>

          <div>
            <div class="p-sec-head" style="margin-bottom:8px">
              <strong>Cobrar de nuevo</strong>
              <button type="button" data-go="clients">Ver todos ›</button>
            </div>
            <div class="p-avatars">
              ${state.customers
                .map(
                  (c) => `
                <button type="button" class="p-av-btn" data-quick-client="${c.id}">
                  <span class="p-av-circle">${initials(c.name)}</span>
                  <span>${esc(c.name.split(' ')[0])}</span>
                </button>`
                )
                .join('')}
              <button type="button" class="p-av-btn" data-action="open-new-client-home">
                <span class="p-av-circle is-dark">+</span>
                <span>Nuevo</span>
              </button>
            </div>
          </div>

          <div>
            <div class="p-sec-head" style="margin-bottom:8px"><strong>Más formas de cobrar</strong></div>
            <div class="p-shortcuts">
              <button type="button" class="p-shortcut" data-go="clients"><span class="p-shortcut-ico">👥</span><span>Grupos</span></button>
              <button type="button" class="p-shortcut" data-go="movimientos"><span class="p-shortcut-ico">📅</span><span>Programados</span></button>
              <button type="button" class="p-shortcut" data-go="poster"><span class="p-shortcut-ico">🖨</span><span>Cartel QR</span></button>
            </div>
          </div>
        </div>
        ${bottomNavHtml('home')}
        ${menuOverlayHtml()}
        ${clientModalHtml()}
      </div>`;
  }

  function renderFlow() {
    const steps = ['amount', 'concept', 'client', 'summary'];
    const idx = steps.indexOf(state.flowStep);
    const numAmt = parseFloat(state.amount);
    const validAmt = !Number.isNaN(numAmt) && numAmt > 0;
    const cust = selectedCustomer();
    const phone = effectivePhone();
    const needsPhone = state.method === 'CODI_PUSH' && (!cust || cust.phone.length < 10);
    const canContinueClient = state.method === 'CODI_QR' || phone.length === 10;
    const canSubmit = validAmt && (state.method === 'CODI_QR' || phone.length === 10);

    let body = '';
    let cta = '';

    if (state.flowStep === 'amount') {
      body = `
        <div style="margin:auto 0;display:flex;flex-direction:column;gap:8px">
          <label style="font-size:0.78rem;font-weight:700;color:var(--k-muted)">Monto a cobrar</label>
          <div class="p-amount-row">
            <span style="font-size:1.7rem;font-weight:800;color:var(--k-muted)">$</span>
            <input id="p-amount-input" type="text" inputmode="decimal" placeholder="0.00" value="${esc(state.amount)}" />
            <span style="padding:4px 10px;border-radius:999px;border:1px solid var(--k-border);font-size:0.72rem;font-weight:800;background:#fff">MXN</span>
          </div>
          <small style="font-size:0.72rem;color:var(--k-muted);font-weight:600">0% comisión con CoDi® · directo a tu CLABE •••• 7771</small>
        </div>`;
      cta = `<button type="button" class="p-btn-petrol" data-action="step-concept" ${validAmt ? '' : 'disabled'}>Siguiente</button>`;
    } else if (state.flowStep === 'concept') {
      body = `
        <div class="p-recap"><span>${fmtMoney(numAmt)} MXN</span></div>
        <div style="margin:auto 0" class="p-field">
          <label>Concepto (opcional)</label>
          <div class="p-input-box"><input id="p-concept-input" type="text" maxlength="40" placeholder="Ej. Revisión eléctrica" value="${esc(state.concept)}" /></div>
          <small style="font-size:0.72rem;color:var(--k-muted)">Puedes dejarlo vacío y continuar.</small>
        </div>`;
      cta = `<button type="button" class="p-btn-petrol" data-action="step-client">Siguiente</button>`;
    } else if (state.flowStep === 'client') {
      body = `
        <div class="p-recap">
          <span>${fmtMoney(numAmt)} MXN</span>
          ${state.concept.trim() ? `<span>${esc(state.concept.trim())}</span>` : ''}
        </div>
        <div style="margin:auto 0;display:flex;flex-direction:column;gap:12px">
          <div>
            <div class="p-sec-head" style="margin-bottom:5px">
              <strong>${cust ? esc(cust.name) : 'Cliente general'}</strong>
              ${cust ? '<button type="button" data-action="clear-payer">Quitar</button>' : ''}
            </div>
            <button type="button" class="p-menu-item" style="width:100%;border:1px solid var(--k-border);background:rgba(237,250,250,0.85)" data-action="open-picker">
              <span>${cust ? esc(cust.name) : '+ Guardar cliente (opcional)'}</span><span>›</span>
            </button>
          </div>
          ${
            needsPhone
              ? `<div class="p-field">
                  <label>Celular del cliente (10 dígitos)</label>
                  <div class="p-input-box${state.phoneError && phone.length < 10 ? ' is-error' : ''}">
                    <span class="p-prefix">+52</span>
                    <input id="p-phone-input" type="tel" inputmode="numeric" maxlength="12" placeholder="55 1234 5678" value="${esc(fmtPhone(state.walkInPhone))}" />
                  </div>
                </div>`
              : ''
          }
          ${state.phoneError && phone.length < 10 ? '<p class="p-error-box">Ingresa el celular de 10 dígitos de tu cliente para enviar el Push CoDi®.</p>' : ''}
        </div>`;
      cta = `<button type="button" class="p-btn-petrol${canContinueClient ? '' : ' is-disabled'}" data-action="step-summary">Continuar</button>`;
    } else {
      body = `
        <div class="p-summary-hero">
          <small>Resumen del cobro</small>
          <strong>${fmtMoney(numAmt)} <span>MXN</span></strong>
          <small style="text-transform:none">0% comisión · directo a CLABE •••• 7771</small>
        </div>
        <div>
          <div class="p-kv"><span>Método</span><strong>${state.method === 'CODI_QR' ? 'QR CoDi® presencial' : 'Push CoDi® al celular'}</strong></div>
          ${state.concept.trim() ? `<div class="p-kv"><span>Concepto</span><strong>${esc(state.concept.trim())}</strong></div>` : ''}
          <div class="p-kv"><span>Cliente</span><strong>${cust ? esc(cust.name) : 'Cliente general'}</strong></div>
          ${state.method === 'CODI_PUSH' && phone.length === 10 ? `<div class="p-kv"><span>Celular</span><strong>+52 ${fmtPhone(phone)}</strong></div>` : ''}
        </div>
        ${
          needsPhone
            ? `<div class="p-field">
                <label>Celular del cliente (10 dígitos)</label>
                <div class="p-input-box${state.phoneError && phone.length < 10 ? ' is-error' : ''}">
                  <span class="p-prefix">+52</span>
                  <input id="p-phone-input" type="tel" inputmode="numeric" maxlength="12" placeholder="55 1234 5678" value="${esc(fmtPhone(state.walkInPhone))}" />
                </div>
              </div>`
            : ''
        }
        ${
          state.method === 'CODI_PUSH'
            ? `<p style="margin:0;padding:9px 11px;border-radius:12px;background:rgba(237,250,250,0.9);border:1px solid var(--k-border);font-size:0.72rem;color:var(--k-muted);line-height:1.4">
                Al tocar <b>Enviar Push CoDi®</b>, tu cliente recibe una notificación en su app bancaria para autorizar el pago. <b>Espera la confirmación aquí</b>.
              </p>`
            : ''
        }
        ${state.phoneError && phone.length < 10 ? '<p class="p-error-box">Ingresa el celular de 10 dígitos para enviar el Push CoDi®.</p>' : ''}`;
      cta = `<button type="button" class="p-btn-petrol${canSubmit ? '' : ' is-disabled'}" data-action="generate-charge">${state.method === 'CODI_QR' ? 'Generar QR' : 'Enviar Push CoDi®'}</button>`;
    }

    return `
      <div class="p-screen">
        <div class="p-scroll" style="padding-top:46px">
          <div class="p-card" style="flex:1;justify-content:space-between">
            <div style="display:flex;flex-direction:column;gap:10px">
              <div class="p-subbar">
                <button type="button" class="p-ico-btn" data-action="flow-back" aria-label="Atrás">←</button>
                <div class="p-switch">
                  <button type="button" class="${state.method === 'CODI_QR' ? 'is-on' : ''}" data-switch="CODI_QR">QR CoDi®</button>
                  <button type="button" class="${state.method === 'CODI_PUSH' ? 'is-on' : ''}" data-switch="CODI_PUSH">Push celular</button>
                </div>
                <button type="button" class="p-ico-btn" data-go="home" aria-label="Cerrar">✕</button>
              </div>
              <div class="p-steps">${steps.map((_, i) => `<span class="p-step-seg${i <= idx ? ' is-on' : ''}"></span>`).join('')}</div>
            </div>
            <div style="flex:1;display:flex;flex-direction:column;gap:10px;padding:8px 0">${body}</div>
            <div>${cta}</div>
          </div>
        </div>
        ${clientModalHtml()}
      </div>`;
  }

  function renderActive() {
    const ch = state.activeCharge || {
      amount: 450,
      concept: 'Cobro QR CoDi',
      customer: 'Cliente general',
      method: 'CODI_QR',
      phone: '',
    };
    return `
      <div class="p-screen">
        ${topbarHtml()}
        <div class="p-scroll">
          <div class="p-card" style="align-items:center;text-align:center">
            <span class="p-zero-pill">● ESPERANDO CONFIRMACIÓN EN TIEMPO REAL</span>
            <strong style="font-size:1.85rem;font-weight:800">${fmtMoney(ch.amount)} <small style="font-size:0.86rem;color:var(--k-teal-link)">MXN</small></strong>
            <span style="font-size:0.78rem;color:var(--k-muted)">${esc(ch.customer)} · ${esc(ch.concept)}</span>
            ${
              ch.method === 'CODI_QR'
                ? `<div style="padding:10px;border-radius:16px;border:2px solid var(--k-petrol);background:#fff">${qrSvg(172)}</div>
                   <small style="font-size:0.74rem;color:var(--k-muted)">Tu cliente escanea este código desde la cámara o su app bancaria.</small>`
                : `<div style="padding:18px 14px;border-radius:16px;background:rgba(116,254,255,0.16);border:1px solid rgba(57,186,192,0.4);width:100%">
                     <strong style="display:block;font-size:0.86rem">📱 Push enviado a +52 ${fmtPhone(ch.phone || '5512345678')}</strong>
                     <small style="font-size:0.74rem;color:var(--k-muted)">Tu cliente solo debe autorizar el cobro en su app bancaria.</small>
                   </div>`
            }
            <button type="button" class="p-btn-petrol" data-action="simulate-paid">⚡ Simular pago del cliente</button>
            <button type="button" class="p-btn-ghost" data-go="home">Cancelar y volver</button>
          </div>
        </div>
        ${menuOverlayHtml()}
      </div>`;
  }

  function renderPaid() {
    const ch = state.paidCharge || { amount: 450, customer: 'Cliente general', concept: 'Cobro CoDi®' };
    return `
      <div class="p-screen">
        ${topbarHtml()}
        <div class="p-scroll">
          <div class="p-card" style="align-items:center;text-align:center;padding:24px 16px">
            <div style="width:56px;height:56px;border-radius:999px;background:#ecfdf5;border:2px solid #065f46;color:#065f46;font-size:1.6rem;font-weight:800;display:flex;align-items:center;justify-content:center">✓</div>
            <h4 style="margin:4px 0 0;font-size:1.3rem;color:#065f46">¡Pago recibido!</h4>
            <strong style="font-size:1.95rem;font-weight:800">${fmtMoney(ch.amount)} MXN</strong>
            <p style="margin:0;font-size:0.8rem;color:var(--k-muted)">${esc(ch.customer)} · ${esc(ch.concept)}<br>Depositado directo a tu CLABE •••• 7771 (0% comisión).</p>
            <button type="button" class="p-btn-petrol" data-go="movimientos">Ver en Movimientos</button>
            <button type="button" class="p-btn-ghost" data-go="home">Hacer otro cobro</button>
          </div>
        </div>
        ${menuOverlayHtml()}
      </div>`;
  }

  function renderMovimientos() {
    const paidSum = state.charges.filter((c) => c.status === 'paid').reduce((a, b) => a + b.amount, 0);
    const paidCount = state.charges.filter((c) => c.status === 'paid').length;
    const pendSum = state.charges.filter((c) => c.status === 'pending').reduce((a, b) => a + b.amount, 0);
    const pendCount = state.charges.filter((c) => c.status === 'pending').length;

    const filtered = state.charges.filter((c) => {
      if (state.filter !== 'all' && c.status !== state.filter) return false;
      if (state.search.trim()) {
        const q = state.search.toLowerCase();
        return c.customer.toLowerCase().includes(q) || c.concept.toLowerCase().includes(q);
      }
      return true;
    });

    return `
      <div class="p-screen">
        ${topbarHtml()}
        <div class="p-scroll">
          <h4 style="margin:0;font-size:1.15rem">Movimientos y balance</h4>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:8px">
            <div class="p-card" style="padding:12px">
              <small style="font-size:0.7rem;color:var(--k-muted);font-weight:700">Cobrado en el periodo</small>
              <strong style="font-size:1.15rem">${fmtMoney(paidSum)}</strong>
              <small style="font-size:0.68rem;color:var(--k-muted)">${paidCount} pagos</small>
            </div>
            <div class="p-card" style="padding:12px">
              <small style="font-size:0.7rem;color:var(--k-muted);font-weight:700">Por cobrar</small>
              <strong style="font-size:1.15rem;color:var(--k-warn)">${fmtMoney(pendSum)}</strong>
              <small style="font-size:0.68rem;color:var(--k-muted)">${pendCount} pendientes</small>
            </div>
          </div>

          <div class="p-card">
            <strong style="font-size:0.92rem">Movimientos recientes</strong>
            <div style="display:flex;gap:6px">
              <div class="p-input-box" style="flex:1;min-height:38px"><input id="p-search-input" type="search" placeholder="Buscar cliente o concepto..." value="${esc(state.search)}" /></div>
              <button type="button" class="proto-reset-btn" data-action="toggle-filters">${state.filtersOpen ? 'Filtros ▴' : 'Filtros ▾'}</button>
            </div>
            ${
              state.filtersOpen
                ? `<div style="display:flex;gap:6px;flex-wrap:wrap">
                    ${[
                      ['all', 'Todos'],
                      ['paid', 'Pagados'],
                      ['pending', 'Pendientes'],
                    ]
                      .map(
                        ([id, lbl]) =>
                          `<button type="button" class="proto-reset-btn" style="${state.filter === id ? 'background:var(--k-petrol);color:#fff;border-color:var(--k-petrol)' : ''}" data-set-filter="${id}">${lbl}</button>`
                      )
                      .join('')}
                  </div>`
                : ''
            }
            <div style="display:flex;flex-direction:column;gap:8px">
              ${filtered
                .map(
                  (c) => `
                <div style="padding:10px;border-radius:14px;background:rgba(255,255,255,0.88);border:1px solid var(--k-border);display:flex;justify-content:space-between;align-items:center;gap:8px">
                  <div>
                    <strong style="display:block;font-size:0.82rem">${esc(c.customer)}</strong>
                    <small style="font-size:0.7rem;color:var(--k-muted)">${esc(c.concept)} · ${c.time}</small>
                  </div>
                  <div style="text-align:right">
                    <strong style="display:block;font-size:0.84rem">${fmtMoney(c.amount)}</strong>
                    <span style="font-size:0.64rem;font-weight:800;padding:2px 7px;border-radius:999px;background:${c.status === 'paid' ? '#ecfdf5' : '#fffbeb'};color:${c.status === 'paid' ? '#065f46' : '#92400e'}">${c.status === 'paid' ? 'Pagado' : 'Pendiente'}</span>
                  </div>
                </div>`
                )
                .join('')}
            </div>
          </div>
        </div>
        ${bottomNavHtml('movimientos')}
        ${menuOverlayHtml()}
      </div>`;
  }

  function renderPoster() {
    return `
      <div class="p-screen">
        ${topbarHtml()}
        <div class="p-scroll">
          <div class="p-field">
            <label>Nombre de tu negocio (opcional)</label>
            <div class="p-input-box"><input id="p-poster-biz" type="text" maxlength="40" value="${esc(state.posterBiz)}" placeholder="Ej. Abarrotes Don Pepe" /></div>
          </div>
          <div style="border-radius:18px;overflow:hidden;border:1px solid var(--k-border);background:#fff;box-shadow:0 10px 24px rgba(0,102,106,0.1)">
            <div style="padding:10px;background:linear-gradient(120deg,rgba(173,215,214,0.58),rgba(255,255,255,0.95));border-bottom:3px solid #39bac0;display:flex;align-items:center;justify-content:center;gap:7px;font-weight:800;font-size:0.94rem">
              <img src="/brand/logo-mark-dark.png" alt="" width="20" height="20" />
              <span>Kobra<span style="color:#008c92">.la</span></span>
            </div>
            <div style="padding:14px;text-align:center;display:flex;flex-direction:column;align-items:center;gap:8px">
              ${state.posterBiz.trim() ? `<small style="font-weight:700;color:var(--k-muted)">${esc(state.posterBiz.trim())}</small>` : ''}
              <strong style="font-size:1.05rem">Paga aquí con CoDi®</strong>
              <div style="padding:10px;border:2px solid var(--k-petrol);border-radius:14px">${qrSvg(124)}</div>
              <ol style="margin:0;padding:8px 10px 8px 24px;background:#f0fbfb;border-radius:10px;text-align:left;font-size:0.68rem;line-height:1.45;color:var(--k-ink);width:100%">
                <li><b>Abre tu cámara y escanea el QR</b> o entra a tu app bancaria en Pagar con QR CoDi®.</li>
                <li>Ingresa el <b>monto que te indique el negocio</b> y autoriza.</li>
                <li><b>Espera la confirmación</b> en tu pantalla.</li>
              </ol>
            </div>
          </div>
          <button type="button" class="p-btn-petrol is-disabled" disabled>Generar PDF · Próximamente en app</button>
        </div>
        ${bottomNavHtml('home')}
        ${menuOverlayHtml()}
      </div>`;
  }

  function renderClients() {
    return `
      <div class="p-screen">
        ${topbarHtml()}
        <div class="p-scroll">
          <div class="p-sec-head">
            <strong style="font-size:1.05rem">Clientes (${state.customers.length})</strong>
            <button type="button" data-action="open-new-client-home">+ Nuevo cliente</button>
          </div>
          <div class="p-card">
            ${state.customers
              .map(
                (c) => `
              <div style="display:flex;align-items:center;justify-content:space-between;padding:8px 0;border-bottom:1px solid var(--k-border)">
                <div>
                  <strong style="display:block;font-size:0.84rem">${esc(c.name)}</strong>
                  <small style="font-size:0.72rem;color:var(--k-muted)">+52 ${fmtPhone(c.phone)}</small>
                </div>
                <button type="button" class="proto-reset-btn" data-quick-client="${c.id}">Cobrar ›</button>
              </div>`
              )
              .join('')}
          </div>
        </div>
        ${bottomNavHtml('clients')}
        ${menuOverlayHtml()}
        ${clientModalHtml()}
      </div>`;
  }

  function render() {
    renderJourney();
    clearWelcomeTimer();
    if (state.screen === 'welcome') {
      screenEl.innerHTML = renderWelcome();
      scheduleWelcome();
    } else if (state.screen === 'onboarding') {
      screenEl.innerHTML = renderOnboarding();
    } else if (state.screen === 'home') {
      screenEl.innerHTML = renderHome();
    } else if (state.screen === 'flow') {
      screenEl.innerHTML = renderFlow();
    } else if (state.screen === 'active') {
      screenEl.innerHTML = renderActive();
    } else if (state.screen === 'paid') {
      screenEl.innerHTML = renderPaid();
    } else if (state.screen === 'movimientos') {
      screenEl.innerHTML = renderMovimientos();
    } else if (state.screen === 'poster') {
      screenEl.innerHTML = renderPoster();
    } else if (state.screen === 'clients') {
      screenEl.innerHTML = renderClients();
    }
    bindInputs();
  }

  function bindInputs() {
    const amt = document.getElementById('p-amount-input');
    if (amt) {
      amt.addEventListener('input', (e) => {
        state.amount = e.target.value.replace(/[^\d.]/g, '');
        const btn = screenEl.querySelector('[data-action="step-concept"]');
        if (btn) btn.disabled = !(parseFloat(state.amount) > 0);
      });
    }
    const con = document.getElementById('p-concept-input');
    if (con) con.addEventListener('input', (e) => (state.concept = e.target.value));

    const ph = document.getElementById('p-phone-input');
    if (ph) {
      ph.addEventListener('input', (e) => {
        state.walkInPhone = e.target.value.replace(/\D/g, '').slice(0, 10);
        if (state.walkInPhone.length === 10) {
          state.phoneError = false;
          render();
        }
      });
    }

    const cl = document.getElementById('p-clabe-input');
    if (cl) {
      cl.addEventListener('input', (e) => {
        state.clabe = e.target.value.replace(/\D/g, '').slice(0, 18);
        state.clabeSaved = false;
        render();
      });
    }

    const srch = document.getElementById('p-search-input');
    if (srch) {
      srch.addEventListener('input', (e) => {
        state.search = e.target.value;
        render();
        const again = document.getElementById('p-search-input');
        if (again) { again.focus(); again.setSelectionRange(state.search.length, state.search.length); }
      });
    }

    const pb = document.getElementById('p-poster-biz');
    if (pb) {
      pb.addEventListener('input', (e) => {
        state.posterBiz = e.target.value;
        render();
        const again = document.getElementById('p-poster-biz');
        if (again) { again.focus(); again.setSelectionRange(state.posterBiz.length, state.posterBiz.length); }
      });
    }

    const ncName = document.getElementById('p-nc-name');
    if (ncName) ncName.addEventListener('input', (e) => (state.newClientName = e.target.value));
    const ncPhone = document.getElementById('p-nc-phone');
    if (ncPhone) ncPhone.addEventListener('input', (e) => (state.newClientPhone = e.target.value.replace(/\D/g, '').slice(0, 10)));
  }

  journeyEl.addEventListener('click', (e) => {
    const btn = e.target.closest('[data-jump]');
    if (!btn) return;
    const id = btn.getAttribute('data-jump');
    state.menuOpen = false;
    state.clientModal = false;
    state.screen = id;
    if (id === 'welcome') state.welcomeIdx = 0;
    if (id === 'flow') { state.flowStep = 'amount'; state.phoneError = false; }
    if (id === 'active' && !state.activeCharge) {
      state.activeCharge = { amount: parseFloat(state.amount) || 450, concept: state.concept.trim() || 'Cobro QR CoDi', customer: selectedCustomer()?.name || 'Cliente general', method: state.method, phone: effectivePhone() };
    }
    render();
  });

  screenEl.addEventListener('click', (e) => {
    if (e.target.closest('[data-stop]') && !e.target.closest('button')) return;

    const slideBtn = e.target.closest('[data-slide]');
    if (slideBtn) {
      state.welcomeIdx = Number(slideBtn.getAttribute('data-slide'));
      render();
      return;
    }

    const goBtn = e.target.closest('[data-go]');
    if (goBtn) {
      state.menuOpen = false;
      state.clientModal = false;
      state.screen = goBtn.getAttribute('data-go');
      if (state.screen === 'welcome') state.welcomeIdx = 0;
      render();
      return;
    }

    const startFlow = e.target.closest('[data-start-flow]');
    if (startFlow) {
      state.method = startFlow.getAttribute('data-start-flow');
      state.flowStep = 'amount';
      state.phoneError = false;
      state.screen = 'flow';
      render();
      return;
    }

    const quickClient = e.target.closest('[data-quick-client]');
    if (quickClient) {
      state.payerId = quickClient.getAttribute('data-quick-client');
      state.method = 'CODI_PUSH';
      state.flowStep = 'amount';
      state.phoneError = false;
      state.screen = 'flow';
      render();
      return;
    }

    const switchBtn = e.target.closest('[data-switch]');
    if (switchBtn) {
      state.method = switchBtn.getAttribute('data-switch');
      state.phoneError = false;
      render();
      return;
    }

    const pickClient = e.target.closest('[data-pick-client]');
    if (pickClient) {
      state.payerId = pickClient.getAttribute('data-pick-client');
      state.phoneError = false;
      state.clientModal = false;
      render();
      return;
    }

    const setFilter = e.target.closest('[data-set-filter]');
    if (setFilter) {
      state.filter = setFilter.getAttribute('data-set-filter');
      render();
      return;
    }

    const actBtn = e.target.closest('[data-action]');
    if (!actBtn) return;
    const action = actBtn.getAttribute('data-action');

    if (action === 'next-slide') {
      state.welcomeIdx = Math.min(state.welcomeIdx + 1, WELCOME_SLIDES.length - 1);
      render();
    } else if (action === 'save-clabe') {
      state.clabeSaved = true;
      render();
      window.setTimeout(() => {
        state.screen = 'home';
        render();
      }, 900);
    } else if (action === 'toggle-menu') {
      state.menuOpen = !state.menuOpen;
      render();
    } else if (action === 'close-menu') {
      state.menuOpen = false;
      render();
    } else if (action === 'open-picker') {
      state.clientModal = true;
      state.newClientMode = false;
      render();
    } else if (action === 'open-new-client' || action === 'open-new-client-home') {
      state.clientModal = true;
      state.newClientMode = true;
      render();
    } else if (action === 'close-modal') {
      state.clientModal = false;
      state.newClientMode = false;
      render();
    } else if (action === 'save-new-client') {
      const name = state.newClientName.trim() || 'Sofía Ramírez';
      const phone = state.newClientPhone.replace(/\D/g, '').length === 10 ? state.newClientPhone.replace(/\D/g, '') : '5511223344';
      const id = 'c' + Date.now();
      state.customers.unshift({ id, name, phone });
      state.payerId = id;
      state.newClientName = '';
      state.newClientPhone = '';
      state.clientModal = false;
      state.newClientMode = false;
      state.phoneError = false;
      render();
    } else if (action === 'clear-payer') {
      state.payerId = '';
      render();
    } else if (action === 'flow-back') {
      const steps = ['amount', 'concept', 'client', 'summary'];
      const idx = steps.indexOf(state.flowStep);
      if (idx <= 0) state.screen = 'home';
      else state.flowStep = steps[idx - 1];
      state.phoneError = false;
      render();
    } else if (action === 'step-concept') {
      if (parseFloat(state.amount) > 0) { state.flowStep = 'concept'; render(); }
    } else if (action === 'step-client') {
      state.flowStep = 'client';
      render();
    } else if (action === 'step-summary') {
      if (state.method === 'CODI_PUSH' && effectivePhone().length < 10) {
        state.phoneError = true;
        render();
        return;
      }
      state.phoneError = false;
      state.flowStep = 'summary';
      render();
    } else if (action === 'generate-charge') {
      if (state.method === 'CODI_PUSH' && effectivePhone().length < 10) {
        state.phoneError = true;
        render();
        return;
      }
      state.activeCharge = {
        amount: parseFloat(state.amount) || 450,
        concept: state.concept.trim() || (state.method === 'CODI_QR' ? 'Cobro QR CoDi' : 'Cobro Push CoDi'),
        customer: selectedCustomer()?.name || 'Cliente general',
        method: state.method,
        phone: effectivePhone(),
      };
      state.screen = 'active';
      render();
    } else if (action === 'simulate-paid') {
      const ch = state.activeCharge || { amount: 450, concept: 'Cobro QR CoDi', customer: 'Cliente general' };
      state.paidCharge = ch;
      state.charges.unshift({
        id: 'ch-' + Date.now(),
        customer: ch.customer,
        concept: ch.concept,
        amount: ch.amount,
        status: 'paid',
        time: 'Ahora mismo',
      });
      state.screen = 'paid';
      render();
    } else if (action === 'toggle-filters') {
      state.filtersOpen = !state.filtersOpen;
      render();
    }
  });

  resetBtn.addEventListener('click', () => {
    state = initialState();
    render();
  });

  // Mobile top navbar drawer toggle (accessible: Escape, outside click, link click)
  const navToggle = document.getElementById('mobile-nav-toggle');
  const navDrawer = document.getElementById('mobile-nav-drawer');
  if (navToggle && navDrawer) {
    function setNavOpen(open) {
      navToggle.setAttribute('aria-expanded', open ? 'true' : 'false');
      navToggle.setAttribute('aria-label', open ? 'Cerrar menú de navegación' : 'Abrir menú de navegación');
      navDrawer.hidden = !open;
    }

    navToggle.addEventListener('click', () => {
      const isOpen = navToggle.getAttribute('aria-expanded') === 'true';
      setNavOpen(!isOpen);
    });

    navDrawer.addEventListener('click', (e) => {
      if (e.target.closest('a')) setNavOpen(false);
    });

    document.addEventListener('click', (e) => {
      if (navDrawer.hidden) return;
      if (!e.target.closest('.nav-wrap')) setNavOpen(false);
    });

    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && !navDrawer.hidden) {
        setNavOpen(false);
        navToggle.focus();
      }
    });
  }

  render();
})();
