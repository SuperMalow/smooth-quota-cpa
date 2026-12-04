(() => {
  'use strict';

  const MGMT_BASE = '/v0/management/smooth-quota';
  const STORAGE_KEY_TOKEN = 'smooth_quota_cpa_mgmt_key';
  const STORAGE_KEY_THEME = 'smooth_quota_cpa_theme';

  /* ------------------------------------------------------------------------
     Lucide Icon Library (24x24, stroke 1.75)
     ------------------------------------------------------------------------ */
  const LUCIDE_PATHS = {
    activity: '<path d="M22 12h-2.48a2 2 0 0 0-1.93 1.46l-2.35 8.36a.25.25 0 0 1-.48 0L9.24 2.18a.25.25 0 0 0-.48 0l-2.35 8.36A2 2 0 0 1 4.49 12H2"/>',
    'alert-triangle': '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    ban: '<circle cx="12" cy="12" r="10"/><path d="m4.9 4.9 14.2 14.2"/>',
    calendar: '<path d="M8 2v4"/><path d="M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/>',
    'check-circle': '<path d="M21.801 10A10 10 0 1 1 17 3.335"/><path d="m9 11 3 3L22 4"/>',
    'chevron-down': '<path d="m6 9 6 6 6-6"/>',
    'chevron-up': '<path d="m18 15-6-6-6 6"/>',
    clock: '<circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>',
    gauge: '<path d="m12 14 4-4"/><path d="M3.34 19a10 10 0 1 1 17.32 0"/>',
    info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
    key: '<circle cx="7.5" cy="15.5" r="5.5"/><path d="m21 2-9.6 9.6"/><path d="m15.5 7.5 3 3L22 7l-3-3"/>',
    'layout-grid': '<rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/>',
    list: '<path d="M3 12h.01"/><path d="M3 18h.01"/><path d="M3 6h.01"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="M8 6h13"/>',
    moon: '<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>',
    pause: '<rect x="14" y="4" width="4" height="16" rx="1"/><rect x="6" y="4" width="4" height="16" rx="1"/>',
    play: '<polygon points="6 3 20 12 6 21 6 3"/>',
    plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
    power: '<path d="M12 2v10"/><path d="M18.4 6.6a9 9 0 1 1-12.77.04"/>',
    'refresh-cw': '<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>',
    'rotate-ccw': '<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/>',
    search: '<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>',
    'shield-check': '<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="m9 12 2 2 4-4"/>',
    'shield-off': '<path d="m2 2 20 20"/><path d="M5 5a1 1 0 0 0-1 1v7c0 5 3.5 7.5 7.67 8.94a1 1 0 0 0 .67.01c2.35-.82 4.48-1.97 5.9-3.71"/><path d="M9.309 3.652A12.252 12.252 0 0 0 11.24 2.28a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1v7a9.784 9.784 0 0 1-.08 1.264"/>',
    sliders: '<line x1="21" x2="14" y1="4" y2="4"/><line x1="10" x2="3" y1="4" y2="4"/><line x1="21" x2="12" y1="12" y2="12"/><line x1="8" x2="3" y1="12" y2="12"/><line x1="21" x2="16" y1="20" y2="20"/><line x1="12" x2="3" y1="20" y2="20"/><line x1="14" x2="14" y1="2" y2="6"/><line x1="8" x2="8" y1="10" y2="14"/><line x1="16" x2="16" y1="18" y2="22"/>',
    sparkles: '<path d="M9.937 15.5A2 2 0 0 0 8.5 14.063l-6.135-1.582a.5.5 0 0 1 0-.962L8.5 9.936A2 2 0 0 0 9.937 8.5l1.582-6.135a.5.5 0 0 1 .963 0L14.063 8.5A2 2 0 0 0 15.5 9.937l6.135 1.581a.5.5 0 0 1 0 .964L15.5 14.063a2 2 0 0 0-1.437 1.437l-1.582 6.135a.5.5 0 0 1-.963 0z"/><path d="M20 3v4"/><path d="M22 5h-4"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>',
    users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
    'x-circle': '<circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/>',
    zap: '<path d="M4 14a1 1 0 0 1-.78-1.63l9.9-10.2a.5.5 0 0 1 .86.46l-1.92 6.02A1 1 0 0 0 13 10h7a1 1 0 0 1 .78 1.63l-9.9 10.2a.5.5 0 0 1-.86-.46l1.92-6.02A1 1 0 0 0 11 14z"/>',
  };

  function icon(name, extraClass) {
    const body = LUCIDE_PATHS[name] || LUCIDE_PATHS.info;
    const cls = extraClass ? 'sq-ico ' + extraClass : 'sq-ico';
    return (
      '<svg class="' +
      cls +
      '" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
      body +
      '</svg>'
    );
  }

  /* ------------------------------------------------------------------------
     Domain Presets & State
     ------------------------------------------------------------------------ */
  const WEEKDAYS = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];
  const WEEKDAYS_SHORT = ['MON', 'TUE', 'WED', 'THU', 'FRI', 'SAT', 'SUN'];

  const MODE_PRESETS = {
    '5d': {
      code: '5D',
      title: '工作日',
      desc: '前 5 槽 · 周末 0.3',
      weights: [1.0, 1.0, 1.0, 1.0, 1.0, 0.3, 0.3],
      targetDays: 5,
    },
    '6d': {
      code: '6D',
      title: '平衡',
      desc: '前 6 槽 · 周末 0.5',
      weights: [1.0, 1.0, 1.0, 1.0, 1.0, 0.5, 0.5],
      targetDays: 6,
    },
    '7d': {
      code: '7D',
      title: '均衡',
      desc: '7 槽等权',
      weights: [1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0],
      targetDays: 7,
    },
    custom: {
      code: 'CUSTOM',
      title: '自定义',
      desc: '曲线拖拽塑形',
      weights: null,
      targetDays: null,
    },
  };

  const STATUS_META = {
    paused_by_plugin: { label: '软暂停', cls: 'paused_by_plugin', ico: 'pause' },
    boosted: { label: '加额', cls: 'boosted', ico: 'zap' },
    active: { label: '启用', cls: 'active', ico: 'activity' },
    excluded: { label: '免控', cls: 'excluded', ico: 'shield-off' },
    disabled_by_admin: { label: '宿主停用', cls: 'disabled_by_admin', ico: 'ban' },
    no_weekly_quota: { label: '无快照', cls: 'no_weekly_quota', ico: 'clock' },
  };

  const uiState = {
    overview: null,
    draftConfig: null,
    loading: true,
    busy: false,
    busyAction: null,
    error: null,
    authRequired: false,
    mgmtKey: '',
    theme: 'light',
    search: '',
    statusFilter: 'all',
    viewMode: 'list',
    configExpanded: false,
    pendingAccountId: null,
    modal: null,
  };

  /* ------------------------------------------------------------------------
     Management Key Discovery & Persistence
     ------------------------------------------------------------------------ */
  function readStoredKey() {
    try {
      const params = new URLSearchParams(window.location.search);
      const fromQuery = params.get('key') || params.get('management_key');
      if (fromQuery && fromQuery.trim()) {
        localStorage.setItem(STORAGE_KEY_TOKEN, fromQuery.trim());
        params.delete('key');
        params.delete('management_key');
        const nextQuery = params.toString();
        const cleanUrl = window.location.pathname + (nextQuery ? '?' + nextQuery : '');
        window.history.replaceState({}, '', cleanUrl);
        return fromQuery.trim();
      }
      const direct = localStorage.getItem(STORAGE_KEY_TOKEN);
      if (direct && direct.trim()) return direct.trim();

      // Best-effort reuse of same-origin CPA Management Center token keys if present.
      const fallbackKeys = ['cpa_management_key', 'management_key', 'managementKey'];
      for (let i = 0; i < fallbackKeys.length; i++) {
        const val = localStorage.getItem(fallbackKeys[i]);
        if (val && val.trim()) return val.trim();
      }
    } catch {
      // ignore storage errors
    }
    return '';
  }

  function saveMgmtKey(key) {
    uiState.mgmtKey = (key || '').trim();
    try {
      if (uiState.mgmtKey) {
        localStorage.setItem(STORAGE_KEY_TOKEN, uiState.mgmtKey);
      } else {
        localStorage.removeItem(STORAGE_KEY_TOKEN);
      }
    } catch {
      // ignore
    }
  }

  /* ------------------------------------------------------------------------
     Theme Initialization
     ------------------------------------------------------------------------ */
  function applyTheme(theme) {
    const resolved = theme === 'dark' ? 'dark' : 'light';
    uiState.theme = resolved;
    document.documentElement.dataset.theme = resolved;
  }

  function initTheme() {
    let initial = 'light';
    try {
      const params = new URLSearchParams(window.location.search);
      const qTheme = params.get('theme');
      const saved = localStorage.getItem(STORAGE_KEY_THEME);
      if (qTheme === 'dark' || qTheme === 'light') {
        initial = qTheme;
      } else if (saved === 'dark' || saved === 'light') {
        initial = saved;
      } else if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
        initial = 'dark';
      }
    } catch {
      // ignore
    }
    applyTheme(initial);
    window.addEventListener('message', (ev) => {
      if (ev && ev.data && (ev.data.theme === 'dark' || ev.data.theme === 'light')) {
        applyTheme(ev.data.theme);
      }
    });
  }

  function toggleTheme() {
    const next = uiState.theme === 'dark' ? 'light' : 'dark';
    applyTheme(next);
    try {
      localStorage.setItem(STORAGE_KEY_THEME, next);
    } catch {
      // ignore
    }
    render();
  }

  /* ------------------------------------------------------------------------
     Interactive Canvas Telemetry Curve Engine
     ------------------------------------------------------------------------ */
  const curveEngine = {
    canvas: null,
    rafId: null,
    currentWeights: [1, 1, 1, 1, 1, 0.5, 0.5],
    targetWeights: [1, 1, 1, 1, 1, 0.5, 0.5],
    hoverIndex: -1,
    dragIndex: -1,
    phase: 0,
    points: [],
  };

  function getTodayWeekdayIndex() {
    const day = new Date().getDay();
    return day === 0 ? 6 : day - 1;
  }

  function getActiveWeights(cfg) {
    if (!cfg) return [1, 1, 1, 1, 1, 0.5, 0.5];
    const preset = MODE_PRESETS[cfg.mode];
    if (preset && preset.weights) return preset.weights.slice();
    return cfg.customWeights.slice();
  }

  function syncCurveTargets() {
    if (!uiState.draftConfig) return;
    curveEngine.targetWeights = getActiveWeights(uiState.draftConfig);
  }

  function readCssVar(name, fallback) {
    const val = getComputedStyle(document.documentElement).getPropertyValue(name);
    return val ? val.trim() : fallback;
  }

  function roundRect(ctx, x, y, w, h, r) {
    ctx.beginPath();
    ctx.moveTo(x + r, y);
    ctx.arcTo(x + w, y, x + w, y + h, r);
    ctx.arcTo(x + w, y + h, x, y + h, r);
    ctx.arcTo(x, y + h, x, y, r);
    ctx.arcTo(x, y, x + w, y, r);
    ctx.closePath();
  }

  function drawCurveFrame() {
    const canvas = curveEngine.canvas;
    if (!canvas || !canvas.isConnected) {
      curveEngine.rafId = null;
      return;
    }

    for (let i = 0; i < 7; i++) {
      const diff = curveEngine.targetWeights[i] - curveEngine.currentWeights[i];
      if (Math.abs(diff) < 0.002) {
        curveEngine.currentWeights[i] = curveEngine.targetWeights[i];
      } else {
        curveEngine.currentWeights[i] += diff * 0.16;
      }
    }
    curveEngine.phase = (curveEngine.phase + 0.0045) % 1;

    const rect = canvas.getBoundingClientRect();
    const width = Math.max(200, rect.width);
    const height = Math.max(120, rect.height);
    const dpr = Math.min(window.devicePixelRatio || 1, 2);

    if (canvas.width !== Math.round(width * dpr) || canvas.height !== Math.round(height * dpr)) {
      canvas.width = Math.round(width * dpr);
      canvas.height = Math.round(height * dpr);
    }

    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    ctx.save();
    ctx.scale(dpr, dpr);
    ctx.clearRect(0, 0, width, height);

    const isDark = document.documentElement.dataset.theme === 'dark';
    const accent = readCssVar('--sq-accent', isDark ? '#38bdf8' : '#0284c7');
    const accentBright = readCssVar('--sq-accent-bright', isDark ? '#7dd3fc' : '#0ea5e9');
    const violet = readCssVar('--sq-violet', isDark ? '#a78bfa' : '#6d28d9');
    const muted = readCssVar('--sq-text-muted', isDark ? '#8b9bb4' : '#64748b');
    const textMain = readCssVar('--sq-text', isDark ? '#f8fafc' : '#090d16');
    const surfaceSolid = readCssVar('--sq-surface-solid', isDark ? '#0d1320' : '#ffffff');

    const padLeft = 24;
    const padRight = 24;
    const padTop = 26;
    const padBottom = 30;
    const plotW = width - padLeft - padRight;
    const plotH = height - padTop - padBottom;

    const maxWeight = Math.max(2.0, ...curveEngine.currentWeights, ...curveEngine.targetWeights);
    const totalW = curveEngine.currentWeights.reduce((acc, v) => acc + Math.max(0, v), 0);
    const weeklyCap = uiState.draftConfig ? uiState.draftConfig.weeklyCapPercent : 95;
    const todayIdx = getTodayWeekdayIndex();
    const isCustom = uiState.draftConfig && uiState.draftConfig.mode === 'custom';

    ctx.strokeStyle = isDark ? 'rgba(148,163,184,0.1)' : 'rgba(15,23,42,0.06)';
    ctx.lineWidth = 1;
    for (let g = 0; g <= 3; g++) {
      const y = Math.round(padTop + (plotH * g) / 3) + 0.5;
      ctx.beginPath();
      ctx.moveTo(padLeft, y);
      ctx.lineTo(width - padRight, y);
      ctx.stroke();
    }

    const pts = [];
    for (let i = 0; i < 7; i++) {
      const x = padLeft + (plotW * i) / 6;
      const norm = Math.max(0, curveEngine.currentWeights[i]) / maxWeight;
      const y = padTop + plotH * (1 - norm);
      pts.push({ x, y, weight: curveEngine.currentWeights[i], index: i });
    }
    curveEngine.points = pts;

    const todayPt = pts[todayIdx];
    const colW = plotW / 6;
    const colGrad = ctx.createLinearGradient(0, padTop - 8, 0, padTop + plotH);
    colGrad.addColorStop(0, isDark ? 'rgba(56,189,248,0.13)' : 'rgba(2,132,199,0.09)');
    colGrad.addColorStop(1, 'rgba(56,189,248,0)');
    ctx.fillStyle = colGrad;
    ctx.fillRect(Math.max(padLeft - 10, todayPt.x - colW * 0.34), padTop - 8, colW * 0.68, plotH + 10);

    function traceSpline(context) {
      context.beginPath();
      context.moveTo(pts[0].x, pts[0].y);
      for (let i = 0; i < pts.length - 1; i++) {
        const p0 = pts[Math.max(0, i - 1)];
        const p1 = pts[i];
        const p2 = pts[i + 1];
        const p3 = pts[Math.min(pts.length - 1, i + 2)];
        const cp1x = p1.x + (p2.x - p0.x) / 6;
        const cp1y = Math.min(padTop + plotH, Math.max(padTop, p1.y + (p2.y - p0.y) / 6));
        const cp2x = p2.x - (p3.x - p1.x) / 6;
        const cp2y = Math.min(padTop + plotH, Math.max(padTop, p2.y - (p3.y - p1.y) / 6));
        context.bezierCurveTo(cp1x, cp1y, cp2x, cp2y, p2.x, p2.y);
      }
    }

    traceSpline(ctx);
    ctx.lineTo(pts[6].x, padTop + plotH);
    ctx.lineTo(pts[0].x, padTop + plotH);
    ctx.closePath();
    const areaGrad = ctx.createLinearGradient(0, padTop, 0, padTop + plotH);
    if (isCustom) {
      areaGrad.addColorStop(0, isDark ? 'rgba(167,139,250,0.28)' : 'rgba(109,40,217,0.18)');
      areaGrad.addColorStop(1, 'rgba(109,40,217,0)');
    } else {
      areaGrad.addColorStop(0, isDark ? 'rgba(56,189,248,0.28)' : 'rgba(2,132,199,0.18)');
      areaGrad.addColorStop(1, 'rgba(2,132,199,0)');
    }
    ctx.fillStyle = areaGrad;
    ctx.fill();

    ctx.save();
    traceSpline(ctx);
    const strokeGrad = ctx.createLinearGradient(padLeft, 0, width - padRight, 0);
    strokeGrad.addColorStop(0, isCustom ? violet : accent);
    strokeGrad.addColorStop(0.5, accentBright);
    strokeGrad.addColorStop(1, isCustom ? violet : accent);
    ctx.strokeStyle = strokeGrad;
    ctx.lineWidth = 2.4;
    ctx.shadowColor = isCustom ? violet : accent;
    ctx.shadowBlur = isDark ? 12 : 6;
    ctx.stroke();
    ctx.restore();

    const segFloat = curveEngine.phase * 6;
    const segIdx = Math.min(5, Math.floor(segFloat));
    const t = segFloat - segIdx;
    const pA = pts[segIdx];
    const pB = pts[segIdx + 1];
    const pulseX = pA.x + (pB.x - pA.x) * t;
    const pulseY = pA.y + (pB.y - pA.y) * t;
    const pulseGrad = ctx.createRadialGradient(pulseX, pulseY, 0, pulseX, pulseY, 12);
    pulseGrad.addColorStop(0, isDark ? 'rgba(125,211,252,0.85)' : 'rgba(2,132,199,0.55)');
    pulseGrad.addColorStop(1, 'rgba(56,189,248,0)');
    ctx.fillStyle = pulseGrad;
    ctx.beginPath();
    ctx.arc(pulseX, pulseY, 12, 0, Math.PI * 2);
    ctx.fill();

    ctx.textAlign = 'center';
    for (let i = 0; i < 7; i++) {
      const pt = pts[i];
      const isHover = curveEngine.hoverIndex === i || curveEngine.dragIndex === i;
      const isToday = i === todayIdx;

      if (isHover || isToday) {
        ctx.save();
        ctx.setLineDash([3, 3]);
        ctx.strokeStyle = isHover
          ? (isCustom ? violet : accent)
          : (isDark ? 'rgba(148,163,184,0.35)' : 'rgba(15,23,42,0.2)');
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.moveTo(pt.x, pt.y + 6);
        ctx.lineTo(pt.x, padTop + plotH);
        ctx.stroke();
        ctx.restore();

        ctx.beginPath();
        ctx.arc(pt.x, pt.y, isHover ? 9 : 7, 0, Math.PI * 2);
        ctx.fillStyle = isCustom
          ? (isDark ? 'rgba(167,139,250,0.22)' : 'rgba(109,40,217,0.16)')
          : (isDark ? 'rgba(56,189,248,0.22)' : 'rgba(2,132,199,0.16)');
        ctx.fill();
      }

      ctx.beginPath();
      ctx.arc(pt.x, pt.y, isHover ? 4.8 : isToday ? 4.2 : 3.4, 0, Math.PI * 2);
      ctx.fillStyle = surfaceSolid;
      ctx.fill();
      ctx.lineWidth = isHover ? 2.4 : 2;
      ctx.strokeStyle = isCustom ? violet : accent;
      ctx.stroke();

      ctx.font = (isToday ? '700 ' : '500 ') + '10.5px -apple-system, BlinkMacSystemFont, sans-serif';
      ctx.fillStyle = isToday ? (isCustom ? violet : accent) : muted;
      ctx.fillText(WEEKDAYS[i], pt.x, height - 10);

      if (isHover || (curveEngine.hoverIndex === -1 && curveEngine.dragIndex === -1 && isToday)) {
        const sharePct = totalW > 0 ? (Math.max(0, pt.weight) / totalW) * weeklyCap : 0;
        const label = WEEKDAYS_SHORT[i] + '  w=' + pt.weight.toFixed(1) + '  ~' + sharePct.toFixed(1) + '%';
        ctx.font = '600 10.5px ui-monospace, SFMono-Regular, Menlo, monospace';
        const tw = ctx.measureText(label).width;
        const bx = Math.min(width - tw - 18, Math.max(8, pt.x - tw / 2 - 7));
        const by = Math.max(3, pt.y - 24);
        ctx.fillStyle = isDark ? 'rgba(15,23,42,0.92)' : 'rgba(255,255,255,0.95)';
        ctx.strokeStyle = isCustom ? violet : accent;
        ctx.lineWidth = 1;
        roundRect(ctx, bx, by, tw + 14, 18, 5);
        ctx.fill();
        ctx.stroke();
        ctx.fillStyle = textMain;
        ctx.fillText(label, bx + (tw + 14) / 2, by + 12.5);
      }
    }

    ctx.restore();
    curveEngine.rafId = window.requestAnimationFrame(drawCurveFrame);
  }

  function mountCurveCanvas() {
    const canvas = document.getElementById('sq-curve-canvas');
    if (!canvas) return;
    curveEngine.canvas = canvas;
    syncCurveTargets();

    const getHitIndex = (ev) => {
      const rect = canvas.getBoundingClientRect();
      const x = ev.clientX - rect.left;
      let nearest = -1;
      let bestDist = 28;
      for (let i = 0; i < curveEngine.points.length; i++) {
        const d = Math.abs(curveEngine.points[i].x - x);
        if (d < bestDist) {
          bestDist = d;
          nearest = i;
        }
      }
      return nearest;
    };

    const updateWeightFromPointer = (ev, idx) => {
      if (!uiState.draftConfig || uiState.draftConfig.mode !== 'custom') return;
      const rect = canvas.getBoundingClientRect();
      const padTop = 26;
      const padBottom = 30;
      const plotH = Math.max(60, rect.height - padTop - padBottom);
      const y = ev.clientY - rect.top;
      const ratio = Math.min(1, Math.max(0, 1 - (y - padTop) / plotH));
      const maxScale = Math.max(2.0, ...uiState.draftConfig.customWeights);
      const nextWeight = Math.round(ratio * maxScale * 10) / 10;
      uiState.draftConfig.customWeights[idx] = nextWeight;
      curveEngine.targetWeights[idx] = nextWeight;
      curveEngine.currentWeights[idx] = nextWeight;

      const tileInput = document.querySelector('[data-weight-idx="' + idx + '"]');
      if (tileInput) tileInput.value = String(nextWeight);
      updateWeightShareLabels();
    };

    canvas.addEventListener('pointermove', (ev) => {
      if (curveEngine.dragIndex >= 0) {
        updateWeightFromPointer(ev, curveEngine.dragIndex);
        return;
      }
      curveEngine.hoverIndex = getHitIndex(ev);
    });

    canvas.addEventListener('pointerleave', () => {
      if (curveEngine.dragIndex < 0) curveEngine.hoverIndex = -1;
    });

    canvas.addEventListener('pointerdown', (ev) => {
      const idx = getHitIndex(ev);
      if (idx < 0) return;
      if (!uiState.draftConfig || uiState.draftConfig.mode !== 'custom') {
        showToast('切换至「自定义权重」模式后可直接拖拽曲线调节每日权重', 'info');
        return;
      }
      curveEngine.dragIndex = idx;
      canvas.setPointerCapture(ev.pointerId);
      updateWeightFromPointer(ev, idx);
    });

    canvas.addEventListener('pointerup', (ev) => {
      if (curveEngine.dragIndex >= 0) {
        curveEngine.dragIndex = -1;
        try {
          canvas.releasePointerCapture(ev.pointerId);
        } catch {
          // ignore
        }
      }
    });

    if (curveEngine.rafId) window.cancelAnimationFrame(curveEngine.rafId);
    curveEngine.rafId = window.requestAnimationFrame(drawCurveFrame);
  }

  function updateWeightShareLabels() {
    if (!uiState.draftConfig) return;
    const weights = getActiveWeights(uiState.draftConfig);
    const total = weights.reduce((a, b) => a + Math.max(0, Number(b || 0)), 0);
    const cap = Number(uiState.draftConfig.weeklyCapPercent || 95);
    for (let i = 0; i < 7; i++) {
      const el = document.querySelector('[data-weight-share="' + i + '"]');
      if (!el) continue;
      const share = total > 0 ? (Math.max(0, weights[i]) / total) * cap : 0;
      el.textContent = share.toFixed(1) + '%';
    }
  }

  /* ------------------------------------------------------------------------
     API Transport (CPA /v0/management/smooth-quota/*)
     ------------------------------------------------------------------------ */
  function showToast(message, variant) {
    const stack = document.getElementById('sq-toast-stack');
    if (!stack) return;
    const kind = variant || 'success';
    const icoName = kind === 'error' ? 'x-circle' : kind === 'info' ? 'info' : 'check-circle';
    const item = document.createElement('div');
    item.className = 'sq-toast-item ' + kind;
    item.innerHTML = icon(icoName) + '<span>' + escapeHtml(message) + '</span>';
    stack.appendChild(item);
    setTimeout(() => {
      item.style.opacity = '0';
      item.style.transform = 'translateY(6px)';
      item.style.transition = 'opacity 0.2s ease, transform 0.2s ease';
      setTimeout(() => item.remove(), 220);
    }, 3200);
  }

  async function apiRequest(method, path, body) {
    const headers = { Accept: 'application/json' };
    if (uiState.mgmtKey) {
      headers['Authorization'] = 'Bearer ' + uiState.mgmtKey;
      headers['X-Management-Key'] = uiState.mgmtKey;
    }
    const opts = { method, headers, credentials: 'same-origin' };
    if (body !== undefined) {
      headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(body);
    }

    const resp = await fetch(MGMT_BASE + path, opts);
    const text = await resp.text();
    let data = null;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = null;
      }
    }

    if (resp.status === 401 || resp.status === 403) {
      uiState.authRequired = true;
      const err = new Error('需要有效的 CPA Management Key（HTTP ' + resp.status + '）');
      err.isAuthError = true;
      throw err;
    }

    if (!resp.ok) {
      const msg =
        (data && data.error && typeof data.error.message === 'string' && data.error.message) ||
        (data && typeof data.error === 'string' && data.error) ||
        '请求失败（HTTP ' + resp.status + '）';
      throw new Error(msg);
    }
    uiState.authRequired = false;
    return data;
  }

  /* ------------------------------------------------------------------------
     Formatting Helpers
     ------------------------------------------------------------------------ */
  function cloneConfig(cfg) {
    return {
      enabled: Boolean(cfg.enabled),
      mode: cfg.mode || '6d',
      weeklyCapPercent: Number(cfg.weeklyCapPercent || 95),
      dailyHardCapPercent: Number(cfg.dailyHardCapPercent || 25),
      customTargetDays: Number(cfg.customTargetDays || 7),
      customWeights:
        Array.isArray(cfg.customWeights) && cfg.customWeights.length === 7
          ? cfg.customWeights.map((w) => Number(w))
          : [1, 1, 1, 1, 1, 0.5, 0.5],
    };
  }

  function escapeHtml(str) {
    return String(str == null ? '' : str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function formatTime(ms) {
    if (!ms) return '--';
    const d = new Date(ms);
    if (Number.isNaN(d.getTime())) return '--';
    const pad = (n) => String(n).padStart(2, '0');
    return pad(d.getMonth() + 1) + '-' + pad(d.getDate()) + ' ' + pad(d.getHours()) + ':' + pad(d.getMinutes());
  }

  function formatCountdown(targetMs, nowMs) {
    if (!targetMs) return '--';
    const diff = targetMs - nowMs;
    if (diff <= 0) return '即将触发';
    const mins = Math.floor(diff / 60000);
    const days = Math.floor(mins / 1440);
    const hours = Math.floor((mins % 1440) / 60);
    const remMins = mins % 60;
    if (days > 0) return days + 'd ' + hours + 'h';
    if (hours > 0) return hours + 'h ' + remMins + 'm';
    return remMins + 'm';
  }

  function formatPct(val) {
    if (val == null || Number.isNaN(Number(val))) return '--';
    return Number(val).toFixed(1) + '%';
  }

  /* ------------------------------------------------------------------------
     API Actions
     ------------------------------------------------------------------------ */
  async function loadOverview(keepDraft) {
    uiState.loading = !uiState.overview && !uiState.authRequired;
    uiState.error = null;
    render();
    try {
      const data = await apiRequest('GET', '/overview');
      uiState.overview = data;
      if (!keepDraft || !uiState.draftConfig) {
        uiState.draftConfig = cloneConfig(data.config);
      }
      syncCurveTargets();
    } catch (err) {
      if (!err || !err.isAuthError) {
        uiState.error = err instanceof Error ? err.message : String(err);
      }
    } finally {
      uiState.loading = false;
      render();
    }
  }

  async function handleReconcileNow() {
    if (uiState.busy) return;
    uiState.busy = true;
    uiState.busyAction = 'reconcile';
    render();
    try {
      const res = await apiRequest('POST', '/reconcile', {});
      const s = (res && res.summary) || {};
      showToast(
        '对账完成：检查 ' +
          (s.checkedAccounts || 0) +
          ' 个，软暂停 ' +
          (s.pausedCount || 0) +
          ' 个，恢复 ' +
          (s.resumedCount || 0) +
          ' 个',
        'success'
      );
      await loadOverview(true);
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err), 'error');
    } finally {
      uiState.busy = false;
      uiState.busyAction = null;
      render();
    }
  }

  async function handleSaveConfig(resetToDefault) {
    if (uiState.busy) return;
    uiState.busy = true;
    uiState.busyAction = 'save-config';
    render();
    try {
      const body = resetToDefault
        ? { resetToDefault: true, reconcileNow: true }
        : { config: uiState.draftConfig, reconcileNow: true };
      await apiRequest('POST', '/config', body);
      showToast(
        resetToDefault ? '已恢复 config.yaml 默认策略并同步对账' : '平滑策略已持久化并同步对账',
        'success'
      );
      await loadOverview(false);
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err), 'error');
    } finally {
      uiState.busy = false;
      uiState.busyAction = null;
      render();
    }
  }

  async function handleForceEnable(accountId) {
    if (uiState.busy) return;
    uiState.busy = true;
    uiState.pendingAccountId = accountId;
    render();
    try {
      const res = await apiRequest('POST', '/accounts/force-enable', { accountId });
      const thresholdText =
        res && res.stopThresholdPercent != null ? '，新阈值 ' + formatPct(res.stopThresholdPercent) : '';
      showToast(
        '已解除软暂停并追加 +1 天平滑额度（累计 +' + res.manualGrants + ' 天' + thresholdText + '）',
        'success'
      );
      await loadOverview(true);
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err), 'error');
    } finally {
      uiState.busy = false;
      uiState.pendingAccountId = null;
      render();
    }
  }

  async function handleToggleExcludeAccount(accountId, excluded) {
    if (uiState.busy) return;
    uiState.busy = true;
    uiState.pendingAccountId = accountId;
    render();
    try {
      await apiRequest('POST', '/accounts/exclude', { accountId, excluded });
      showToast(
        excluded ? '已剔除该账号（若原为插件软暂停已同步恢复）' : '已重新纳入平滑管控',
        'success'
      );
      await loadOverview(true);
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err), 'error');
    } finally {
      uiState.busy = false;
      uiState.pendingAccountId = null;
      render();
    }
  }

  async function handleRefreshQuota(accountId) {
    if (uiState.busy) return;
    uiState.busy = true;
    uiState.pendingAccountId = accountId;
    render();
    try {
      const res = await apiRequest('POST', '/accounts/refresh-quota', { accountId });
      const pct = res && res.weeklyWindow ? formatPct(res.weeklyWindow.usedPercent) : '--';
      showToast('已按需刷新上游 7 天周限快照（当前 ' + pct + '）', 'success');
      await loadOverview(true);
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err), 'error');
    } finally {
      uiState.busy = false;
      uiState.pendingAccountId = null;
      render();
    }
  }

  async function executeRestoreAll(disablePacing) {
    if (uiState.busy) return;
    uiState.modal = null;
    uiState.busy = true;
    uiState.busyAction = 'restore-all';
    renderModal();
    render();
    try {
      const res = await apiRequest('POST', '/accounts/restore-all', { disablePacing });
      showToast(
        '已解除 ' +
          (res.restoredCount || 0) +
          ' 个账号的调度层软暂停' +
          (disablePacing ? '，并关闭自动管控开关' : ''),
        'success'
      );
      await loadOverview(false);
    } catch (err) {
      showToast(err instanceof Error ? err.message : String(err), 'error');
    } finally {
      uiState.busy = false;
      uiState.busyAction = null;
      render();
    }
  }

  /* ------------------------------------------------------------------------
     SVG Micro-Visualizations
     ------------------------------------------------------------------------ */
  function renderMiniRing(ratio, strokeColor) {
    const r = 15;
    const c = 2 * Math.PI * r;
    const clamped = Math.min(1, Math.max(0, ratio || 0));
    const dash = clamped * c;
    return (
      '<svg class="sq-kpi-ring" viewBox="0 0 40 40" aria-hidden="true">' +
      '<circle cx="20" cy="20" r="' + r + '" fill="none" stroke="var(--sq-border-strong)" stroke-width="3.2" opacity="0.55"/>' +
      '<circle cx="20" cy="20" r="' + r + '" fill="none" stroke="' + strokeColor + '" stroke-width="3.2" stroke-linecap="round" stroke-dasharray="' +
      dash.toFixed(1) + ' ' + c.toFixed(1) + '" transform="rotate(-90 20 20)"/>' +
      '</svg>'
    );
  }

  function renderDualGauge(weeklyPct, slotRatio, status) {
    const outerR = 26;
    const innerR = 18.5;
    const outerC = 2 * Math.PI * outerR;
    const innerC = 2 * Math.PI * innerR;
    const wNorm = weeklyPct == null ? 0 : Math.min(1, Math.max(0, weeklyPct / 100));
    const sNorm = slotRatio == null ? 0 : Math.min(1, Math.max(0, slotRatio));

    const outerColor =
      weeklyPct == null
        ? 'var(--sq-border-strong)'
        : weeklyPct >= 90
        ? 'var(--sq-rose)'
        : weeklyPct >= 75
        ? 'var(--sq-amber)'
        : 'var(--sq-accent)';

    const innerColor =
      status === 'paused_by_plugin'
        ? 'var(--sq-amber)'
        : status === 'boosted'
        ? 'var(--sq-violet)'
        : 'var(--sq-emerald)';

    const centerText = weeklyPct == null ? '--' : Math.round(weeklyPct) + '%';

    return (
      '<div class="sq-dual-gauge" title="外环：7天总周限 / 内环：当前24h槽进度">' +
      '<svg viewBox="0 0 64 64" aria-hidden="true">' +
      '<circle cx="32" cy="32" r="' + outerR + '" fill="none" stroke="var(--sq-border)" stroke-width="4.2"/>' +
      '<circle cx="32" cy="32" r="' + outerR + '" fill="none" stroke="' + outerColor + '" stroke-width="4.2" stroke-linecap="round" stroke-dasharray="' +
      (wNorm * outerC).toFixed(1) + ' ' + outerC.toFixed(1) + '"/>' +
      '<circle cx="32" cy="32" r="' + innerR + '" fill="none" stroke="var(--sq-border)" stroke-width="3.4" opacity="0.65"/>' +
      '<circle cx="32" cy="32" r="' + innerR + '" fill="none" stroke="' + innerColor + '" stroke-width="3.4" stroke-linecap="round" stroke-dasharray="' +
      (sNorm * innerC).toFixed(1) + ' ' + innerC.toFixed(1) + '"/>' +
      '</svg>' +
      '<div class="sq-gauge-center">' +
      '<span class="sq-gauge-val">' + centerText + '</span>' +
      '<span class="sq-gauge-sub">7D</span>' +
      '</div>' +
      '</div>'
    );
  }

  /* ------------------------------------------------------------------------
     View Sections
     ------------------------------------------------------------------------ */
  function renderHero(ov) {
    const cfg = uiState.draftConfig || ov.config;
    const activePreset = MODE_PRESETS[cfg.mode] || MODE_PRESETS['6d'];
    const isCustom = cfg.mode === 'custom';
    const pausedCount = (ov.counts && ov.counts.pausedByPlugin) || 0;

    return (
      '<section class="sq-panel sq-hero">' +
      '<div class="sq-hero-inner">' +
      '<div class="sq-hero-left">' +
      '<div>' +
      '<div class="sq-status-row">' +
      '<div class="sq-status-pill" title="' + (ov.config.enabled ? '调度层平滑管控运行中' : '自动软暂停已关闭') + '">' +
      '<span class="sq-live-dot' + (ov.config.enabled ? '' : ' off') + '"></span>' +
      '<span>' + (ov.config.enabled ? 'ACTIVE' : 'PAUSED') + ' · ' + escapeHtml(activePreset.code) + ' · CODEX</span>' +
      '</div>' +
      '<div class="sq-hero-actions">' +
      '<button type="button" class="sq-btn sq-btn-ghost sq-btn-icon" title="设置 CPA Management Key" data-action="open-key-modal">' +
      icon('key', 'sq-ico-sm') +
      '</button>' +
      '<button type="button" class="sq-btn sq-btn-ghost sq-btn-icon" title="切换明暗主题" data-action="toggle-theme">' +
      icon(uiState.theme === 'dark' ? 'sun' : 'moon', 'sq-ico-sm') +
      '</button>' +
      '</div>' +
      '</div>' +
      '<h2 class="sq-hero-headline" style="margin-top:10px">' +
      '<span>Smooth Quota · ' + escapeHtml(activePreset.title) + '</span>' +
      '<span class="sq-hero-cap-pill" title="周目标上限">' + ov.config.weeklyCapPercent + '%</span>' +
      '</h2>' +
      '</div>' +
      '<div>' +
      '<div class="sq-telemetry-meta">' +
      '<span class="sq-meta-item" title="生效方式">' + icon('shield-check', 'sq-ico-sm') + '<strong>调度层软屏蔽</strong></span>' +
      '<span class="sq-meta-item" title="单日硬顶">' + icon('gauge', 'sq-ico-sm') + '<strong>' + ov.config.dailyHardCapPercent + '%</strong></span>' +
      '<span class="sq-meta-item" title="上次对账">' + icon('calendar', 'sq-ico-sm') + '<strong>' + formatTime(ov.lastReconcileAtMs) + '</strong></span>' +
      '</div>' +
      '<div class="sq-hero-actions" style="margin-top:12px">' +
      '<button type="button" class="sq-btn sq-btn-primary" title="立即执行全量对账重算" data-action="reconcile"' + (uiState.busy ? ' disabled' : '') + '>' +
      icon('refresh-cw', uiState.busyAction === 'reconcile' ? 'sq-spin' : '') +
      '<span>对账</span></button>' +
      '<button type="button" class="sq-btn" title="展开或收起策略配置" data-action="toggle-config">' +
      icon('sliders') +
      '<span>策略</span></button>' +
      '<button type="button" class="sq-btn sq-btn-icon" title="刷新视图" data-action="reload"' + (uiState.busy ? ' disabled' : '') + '>' +
      icon('activity') +
      '</button>' +
      '<button type="button" class="sq-btn sq-btn-danger" title="一键恢复全部软暂停账号" data-action="open-restore-modal"' +
      (uiState.busy || pausedCount === 0 ? ' disabled' : '') + '>' +
      icon('rotate-ccw') +
      '<span>' + pausedCount + '</span></button>' +
      '</div>' +
      '</div>' +
      '</div>' +
      '<div class="sq-curve-stage">' +
      '<div class="sq-curve-header">' +
      '<span class="sq-curve-title">' + icon('sparkles', 'sq-ico-sm') + '<span>7D 曲线</span></span>' +
      '<span class="sq-curve-hint">' +
      (isCustom
        ? icon('sliders', 'sq-ico-sm') + '<span>拖拽调权</span>'
        : icon('calendar', 'sq-ico-sm') + '<span>' + WEEKDAYS[getTodayWeekdayIndex()] + '</span>') +
      '</span>' +
      '</div>' +
      '<div class="sq-curve-canvas-wrap">' +
      '<canvas id="sq-curve-canvas" class="sq-curve-canvas' + (isCustom ? ' draggable' : '') + '"></canvas>' +
      '</div>' +
      '<div class="sq-curve-footer">' +
      '<div class="sq-legend">' +
      '<span class="sq-legend-item"><span class="sq-legend-swatch" style="background:' + (isCustom ? 'var(--sq-violet)' : 'var(--sq-accent)') + '"></span><span>权重</span></span>' +
      '<span class="sq-legend-item"><span class="sq-legend-swatch" style="background:var(--sq-emerald)"></span><span>今日</span></span>' +
      '</div>' +
      '<span style="font-family:var(--sq-font-mono)">' + (isCustom ? cfg.customTargetDays : activePreset.targetDays) + ' / 7d</span>' +
      '</div>' +
      '</div>' +
      '</div>' +
      '</section>'
    );
  }

  function renderKpiStrip(ov) {
    const c = ov.counts || {};
    const total = Math.max(1, c.total || 0);
    const cards = [
      { key: 'all', label: 'Codex 凭证', value: c.total || 0, ratio: 1, tone: 'sq-tone-accent', color: 'var(--sq-accent)', ico: 'users' },
      { key: 'active', label: '启用', value: c.active || 0, ratio: (c.active || 0) / total, tone: 'sq-tone-emerald', color: 'var(--sq-emerald)', ico: 'activity' },
      { key: 'paused_by_plugin', label: '软暂停', value: c.pausedByPlugin || 0, ratio: (c.pausedByPlugin || 0) / total, tone: 'sq-tone-amber', color: 'var(--sq-amber)', ico: 'pause' },
      { key: 'boosted', label: '加额', value: c.boosted || 0, ratio: (c.boosted || 0) / total, tone: 'sq-tone-violet', color: 'var(--sq-violet)', ico: 'zap' },
      { key: 'excluded', label: '免控', value: c.excluded || 0, ratio: (c.excluded || 0) / total, tone: 'sq-tone-muted', color: 'var(--sq-text-muted)', ico: 'shield-off' },
    ];

    return (
      '<section class="sq-kpi-strip">' +
      cards
        .map(
          (card) =>
            '<div class="sq-kpi-card' + (uiState.statusFilter === card.key ? ' active-filter' : '') +
            '" data-action="filter-status" data-status="' + card.key + '">' +
            '<div>' +
            '<div class="sq-kpi-label">' + icon(card.ico, 'sq-ico-sm') + '<span>' + card.label + '</span></div>' +
            '<div class="sq-kpi-num ' + card.tone + '">' + card.value + '</div>' +
            '</div>' +
            renderMiniRing(card.ratio, card.color) +
            '</div>'
        )
        .join('') +
      '</section>'
    );
  }

  function renderStrategyPanel(ov) {
    const cfg = uiState.draftConfig;
    const isCustom = cfg.mode === 'custom';
    const weights = getActiveWeights(cfg);
    const totalW = weights.reduce((a, b) => a + Math.max(0, Number(b || 0)), 0);
    const todayIdx = getTodayWeekdayIndex();

    const modeCards = Object.keys(MODE_PRESETS)
      .map((modeKey) => {
        const meta = MODE_PRESETS[modeKey];
        const active = cfg.mode === modeKey;
        return (
          '<button type="button" class="sq-mode-card' + (active ? ' active' : '') +
          '" data-action="select-mode" data-mode="' + modeKey + '">' +
          '<div class="sq-mode-top">' +
          '<span class="sq-mode-code">' + meta.code + '</span>' +
          (active ? icon('check-circle', 'sq-ico-sm sq-tone-accent') : '') +
          '</div>' +
          '<div class="sq-mode-title">' + escapeHtml(meta.title) + '</div>' +
          '<div class="sq-mode-desc">' + escapeHtml(meta.desc) + '</div>' +
          '</button>'
        );
      })
      .join('');

    const weightTiles = WEEKDAYS.map((label, idx) => {
      const val = Number(weights[idx] || 0);
      const share = totalW > 0 ? (Math.max(0, val) / totalW) * cfg.weeklyCapPercent : 0;
      return (
        '<div class="sq-weight-tile' + (idx === todayIdx ? ' today' : '') + '">' +
        '<span class="sq-weight-day">' + label + '</span>' +
        '<input class="sq-input" type="number" step="0.1" min="0" max="10" data-weight-idx="' + idx +
        '" value="' + val + '"' + (isCustom ? '' : ' disabled') + ' />' +
        '<span class="sq-weight-share" data-weight-share="' + idx + '">' + share.toFixed(1) + '%</span>' +
        '</div>'
      );
    }).join('');

    return (
      '<section class="sq-panel">' +
      '<div class="sq-section-head">' +
      '<div class="sq-section-title-group">' +
      '<div class="sq-section-icon">' + icon('sliders') + '</div>' +
      '<h3 class="sq-section-title">策略' + (ov.hasPolicyOverride ? ' · OVERRIDE' : ' · YAML') + '</h3>' +
      '</div>' +
      '<button type="button" class="sq-btn sq-btn-ghost sq-btn-icon" title="' +
      (uiState.configExpanded ? '收起策略面板' : '展开策略面板') + '" data-action="toggle-config">' +
      icon(uiState.configExpanded ? 'chevron-up' : 'chevron-down') +
      '</button>' +
      '</div>' +
      (uiState.configExpanded
        ? '<div class="sq-section-body">' +
          '<div class="sq-toggle-row">' +
          '<div class="sq-toggle-meta">' +
          icon('power', cfg.enabled ? 'sq-tone-emerald' : 'sq-tone-muted') +
          '<div class="sq-toggle-title">自动平滑管控</div>' +
          '</div>' +
          '<label class="sq-switch" title="开启或关闭自动软暂停">' +
          '<input id="sq-cfg-enabled" type="checkbox"' + (cfg.enabled ? ' checked' : '') + ' />' +
          '<span class="sq-switch-track"></span>' +
          '</label>' +
          '</div>' +
          '<div class="sq-mode-grid">' + modeCards + '</div>' +
          '<div class="sq-params-grid">' +
          '<div class="sq-field">' +
          '<label class="sq-field-label" for="sq-cfg-weekly-cap"><span>周目标上限</span><span class="sq-field-unit">%</span></label>' +
          '<input id="sq-cfg-weekly-cap" class="sq-input" type="number" min="10" max="100" step="1" value="' + cfg.weeklyCapPercent + '" />' +
          '</div>' +
          '<div class="sq-field">' +
          '<label class="sq-field-label" for="sq-cfg-daily-cap"><span>单日硬顶</span><span class="sq-field-unit">%</span></label>' +
          '<input id="sq-cfg-daily-cap" class="sq-input" type="number" min="1" max="100" step="1" value="' + cfg.dailyHardCapPercent + '" />' +
          '</div>' +
          '<div class="sq-field">' +
          '<label class="sq-field-label" for="sq-cfg-target-days"><span>目标天数</span><span class="sq-field-unit">D</span></label>' +
          '<input id="sq-cfg-target-days" class="sq-input" type="number" min="1" max="7" step="1" value="' +
          (isCustom ? cfg.customTargetDays : MODE_PRESETS[cfg.mode].targetDays) + '"' + (isCustom ? '' : ' disabled') + ' />' +
          '</div>' +
          '</div>' +
          '<div class="sq-weights-wrap">' +
          '<div class="sq-field-label"><span class="sq-meta-item">' + icon('calendar', 'sq-ico-sm') + '周权重</span><span class="sq-field-unit">0 = REST</span></div>' +
          '<div class="sq-weights-grid">' + weightTiles + '</div>' +
          '</div>' +
          '<div class="sq-config-footer">' +
          '<span class="sq-state-path" title="插件本地持久化状态文件">' + escapeHtml(ov.stateFile || '') + '</span>' +
          '<div class="sq-hero-actions">' +
          (ov.hasPolicyOverride
            ? '<button type="button" class="sq-btn sq-btn-icon" title="重置为 config.yaml 默认策略" data-action="reset-config"' + (uiState.busy ? ' disabled' : '') + '>' +
              icon('rotate-ccw') +
              '</button>'
            : '') +
          '<button type="button" class="sq-btn sq-btn-primary" title="保存策略到本地状态并立即对账" data-action="save-config"' + (uiState.busy ? ' disabled' : '') + '>' +
          icon('check-circle') +
          '<span>保存</span></button>' +
          '</div>' +
          '</div>' +
          '</div>'
        : '') +
      '</section>'
    );
  }

  function renderAccountCard(acc, nowMs, animIndex) {
    const meta = STATUS_META[acc.status] || { label: acc.status, cls: 'excluded', ico: 'info' };
    const badgeLabel =
      acc.status === 'boosted' && acc.slot && acc.slot.manualGrants > 0
        ? '+' + acc.slot.manualGrants + 'd'
        : meta.label;

    const busyRow = uiState.busy && uiState.pendingAccountId === acc.accountId;
    const weeklyPct = acc.weeklyWindow ? acc.weeklyWindow.usedPercent : null;

    let slotRatio = null;
    if (acc.slot && acc.weeklyWindow) {
      const denom = Math.max(0.1, acc.slot.stopThresholdPercent - acc.slot.baselineUsedPercent);
      const consumed = Math.max(0, acc.weeklyWindow.usedPercent - acc.slot.baselineUsedPercent);
      slotRatio =
        acc.slot.stopThresholdPercent <= acc.slot.baselineUsedPercent
          ? 1
          : Math.min(1, consumed / denom);
    }

    let slotStripHtml = '';
    if (acc.slot) {
      const cur = acc.slot.slotNumber;
      const segs = [];
      for (let i = 1; i <= 7; i++) {
        let cls = 'sq-slot-seg';
        if (i < cur) cls += ' past';
        else if (i === cur) {
          cls += ' current';
          if (acc.status === 'paused_by_plugin') cls += ' paused';
          else if (acc.status === 'boosted') cls += ' boosted';
        }
        segs.push('<div class="' + cls + '" title="S' + i + '/7"></div>');
      }
      slotStripHtml = '<div class="sq-slot-strip">' + segs.join('') + '</div>';
    }

    let telemetryHtml =
      '<div class="sq-acc-telemetry"><span class="sq-telemetry-foot"><span>' +
      icon('clock', 'sq-ico-sm') +
      '等待首笔请求响应头或手动刷新</span></span></div>';

    if (acc.weeklyWindow) {
      const w = acc.weeklyWindow;
      const s = acc.slot;
      const fillPct = Math.min(100, Math.max(0, w.usedPercent));
      const pinPct = s ? Math.min(100, Math.max(0, s.stopThresholdPercent)) : null;
      const fillCls =
        acc.status === 'paused_by_plugin' || (s && w.usedPercent >= s.stopThresholdPercent)
          ? ' warn'
          : acc.status === 'boosted'
          ? ' boosted'
          : '';

      telemetryHtml =
        '<div class="sq-acc-telemetry">' +
        slotStripHtml +
        '<div class="sq-meter-row">' +
        '<span>' +
        (s
          ? '<strong>S' + s.slotNumber + '/7</strong> · ' + WEEKDAYS[s.weekdayIndex] + ' · w' + s.weekdayWeight
          : w.cycleExpired
          ? 'RESET'
          : '7D') +
        '</span>' +
        '<span><strong>' + formatPct(w.usedPercent) + '</strong>' + (s ? ' / ' + formatPct(s.stopThresholdPercent) : '') + '</span>' +
        '</div>' +
        '<div class="sq-linear-track">' +
        '<div class="sq-linear-fill' + fillCls + '" style="width:' + fillPct + '%"></div>' +
        (pinPct != null ? '<div class="sq-threshold-pin" style="left:' + pinPct + '%" title="阈值 ' + formatPct(pinPct) + '"></div>' : '') +
        '</div>' +
        '<div class="sq-telemetry-foot">' +
        (s
          ? '<span title="本槽基线与剩余可用额度">' + icon('gauge', 'sq-ico-sm') + formatPct(s.baselineUsedPercent) + ' · +' + formatPct(s.remainingInSlotPercent) + '</span>'
          : '') +
        '<span title="' + (acc.status === 'paused_by_plugin' ? '预计自动解除软暂停倒计时' : '下一 24h 槽倒计时') + '">' +
        icon('clock', 'sq-ico-sm') +
        formatCountdown(
          acc.status === 'paused_by_plugin' ? acc.nextResumeAtMs || (s && s.slotEndMs) : s ? s.slotEndMs : w.resetAtMs,
          nowMs
        ) +
        '</span>' +
        '<span title="7天周限重置时刻">' + icon('calendar', 'sq-ico-sm') + formatTime(w.resetAtMs) + '</span>' +
        '</div>' +
        '</div>';
    }

    const canForceEnable =
      !acc.excluded &&
      acc.status !== 'disabled_by_admin' &&
      (acc.status === 'paused_by_plugin' || acc.status === 'active' || acc.status === 'boosted');

    const metaTags = [];
    if (acc.priority) metaTags.push('<span class="sq-tag">P' + acc.priority + '</span>');
    if (acc.note) metaTags.push('<span class="sq-tag">' + escapeHtml(acc.note) + '</span>');
    if (acc.runtimeOnly) metaTags.push('<span class="sq-tag">memory</span>');

    const delayMs = Math.min(240, animIndex * 24);

    return (
      '<article class="sq-acc-card status-' + acc.status + '" style="animation-delay:' + delayMs + 'ms">' +
      renderDualGauge(weeklyPct, slotRatio, acc.status) +
      '<div class="sq-acc-identity">' +
      '<div class="sq-acc-head">' +
      '<span class="sq-acc-name" title="' + escapeHtml(acc.name || acc.accountId) + '">' + escapeHtml(acc.name || acc.email || acc.accountId) + '</span>' +
      '<span class="sq-badge ' + meta.cls + '"' + (acc.pauseReason ? ' title="' + escapeHtml(acc.pauseReason) + '"' : '') + '>' +
      icon(meta.ico, 'sq-ico-sm') +
      '<span>' + escapeHtml(badgeLabel) + '</span></span>' +
      (acc.pauseReason ? '<span class="sq-info-pin" title="' + escapeHtml(acc.pauseReason) + '">' + icon('info', 'sq-ico-sm') + '</span>' : '') +
      '</div>' +
      '<div class="sq-acc-email">' + escapeHtml(acc.email || acc.accountId) + '</div>' +
      (metaTags.length > 0 ? '<div class="sq-meta-tags">' + metaTags.join('') + '</div>' : '') +
      '</div>' +
      telemetryHtml +
      '<div class="sq-acc-actions">' +
      (canForceEnable
        ? '<button type="button" class="sq-btn sq-btn-sm ' +
          (acc.status === 'paused_by_plugin' ? 'sq-btn-primary' : 'sq-btn-boost') +
          '" title="强制解除软暂停并追加 1 天平滑额度" data-action="force-enable" data-account-id="' + escapeHtml(acc.accountId) + '"' +
          (busyRow || uiState.busy ? ' disabled' : '') + '>' +
          icon(acc.status === 'paused_by_plugin' ? 'play' : 'plus', 'sq-ico-sm') +
          '<span>+1d</span></button>'
        : '') +
      '<button type="button" class="sq-btn sq-btn-sm sq-btn-icon' + (acc.excluded ? ' sq-btn-icon-excluded' : '') +
      '" title="' + (acc.excluded ? '恢复纳入平滑管控' : '剔除出插件管控') +
      '" data-action="toggle-exclude-account" data-account-id="' + escapeHtml(acc.accountId) +
      '" data-excluded="' + (acc.excluded ? '1' : '0') + '"' + (busyRow || uiState.busy ? ' disabled' : '') + '>' +
      icon(acc.excluded ? 'shield-check' : 'shield-off', 'sq-ico-sm') +
      '</button>' +
      '<button type="button" class="sq-btn sq-btn-sm sq-btn-icon" title="' +
      (acc.runtimeOnly ? '内存凭证不支持主动上游刷新' : '手动向 Codex 上游刷新 7 天额度快照') +
      '" data-action="refresh-quota" data-account-id="' + escapeHtml(acc.accountId) + '"' +
      (acc.runtimeOnly || busyRow || uiState.busy ? ' disabled' : '') + '>' +
      icon('refresh-cw', busyRow ? 'sq-ico-sm sq-spin' : 'sq-ico-sm') +
      '</button>' +
      '</div>' +
      '</article>'
    );
  }

  function filterAccounts(accounts) {
    const keyword = uiState.search.trim().toLowerCase();
    return accounts.filter((acc) => {
      if (uiState.statusFilter !== 'all') {
        if (uiState.statusFilter === 'active') {
          if (acc.status !== 'active' && acc.status !== 'boosted') return false;
        } else if (acc.status !== uiState.statusFilter) {
          return false;
        }
      }
      if (!keyword) return true;
      return (
        (acc.name && acc.name.toLowerCase().includes(keyword)) ||
        (acc.email && acc.email.toLowerCase().includes(keyword)) ||
        (acc.note && acc.note.toLowerCase().includes(keyword)) ||
        acc.accountId.toLowerCase().includes(keyword)
      );
    });
  }

  function renderFleetPanel(ov) {
    const filtered = filterAccounts(ov.accounts || []);
    const c = ov.counts || {};
    const pills = [
      { key: 'all', label: '全部', count: c.total || 0 },
      { key: 'paused_by_plugin', label: '软暂停', count: c.pausedByPlugin || 0 },
      { key: 'active', label: '启用', count: c.active || 0 },
      { key: 'boosted', label: '加额', count: c.boosted || 0 },
      { key: 'excluded', label: '免控', count: c.excluded || 0 },
      { key: 'no_weekly_quota', label: '无快照', count: c.noWeeklyQuota || 0 },
    ];

    const pillsHtml = pills
      .map(
        (p) =>
          '<button type="button" class="sq-pill' + (uiState.statusFilter === p.key ? ' active' : '') +
          '" data-action="filter-status" data-status="' + p.key + '">' + p.label + ' ' + p.count + '</button>'
      )
      .join('');

    const cardsHtml =
      filtered.length > 0
        ? filtered.map((acc, idx) => renderAccountCard(acc, ov.nowMs, idx)).join('')
        : '<div class="sq-empty-state"><div class="sq-empty-icon">' + icon('search', 'sq-ico-lg') + '</div><div>暂无匹配的 Codex 凭证</div></div>';

    return (
      '<section class="sq-panel">' +
      '<div class="sq-fleet-toolbar">' +
      '<div class="sq-search-box">' +
      icon('search') +
      '<input id="sq-search-input" class="sq-search-input" type="search" placeholder="搜索账号 / 邮箱 / 备注…" value="' + escapeHtml(uiState.search) + '" />' +
      '</div>' +
      '<div class="sq-filter-pills">' +
      pillsHtml +
      '<div class="sq-view-toggle">' +
      '<button type="button" class="sq-view-btn' + (uiState.viewMode === 'list' ? ' active' : '') + '" data-action="set-view" data-view="list" title="列表视图">' + icon('list', 'sq-ico-sm') + '</button>' +
      '<button type="button" class="sq-view-btn' + (uiState.viewMode === 'grid' ? ' active' : '') + '" data-action="set-view" data-view="grid" title="卡片视图">' + icon('layout-grid', 'sq-ico-sm') + '</button>' +
      '</div>' +
      '</div>' +
      '</div>' +
      '<div class="sq-fleet-list' + (uiState.viewMode === 'grid' ? ' grid-mode' : '') + '">' + cardsHtml + '</div>' +
      '</section>'
    );
  }

  function renderModal() {
    const root = document.getElementById('sq-modal-root');
    if (!root) return;
    if (!uiState.modal) {
      root.innerHTML = '';
      return;
    }

    if (uiState.modal === 'mgmt-key') {
      root.innerHTML =
        '<div class="sq-modal-backdrop" data-action="close-modal">' +
        '<div class="sq-modal" role="dialog" aria-modal="true" data-stop-propagation="1">' +
        '<div class="sq-modal-head">' +
        '<div class="sq-modal-icon accent">' + icon('key', 'sq-ico-lg') + '</div>' +
        '<h3 class="sq-modal-title">设置 CPA Management Key</h3>' +
        '</div>' +
        '<p class="sq-modal-desc">密钥仅保存在当前浏览器 localStorage，用于调用受 CPA 保护的 /v0/management/smooth-quota/* 接口。</p>' +
        '<input id="sq-modal-key-input" class="sq-input" type="password" placeholder="输入 remote-management.secret-key" value="' + escapeHtml(uiState.mgmtKey) + '" />' +
        '<div class="sq-modal-actions">' +
        '<button type="button" class="sq-btn" data-action="close-modal">取消</button>' +
        '<button type="button" class="sq-btn sq-btn-primary" data-action="save-mgmt-key">' + icon('check-circle') + '<span>保存并连接</span></button>' +
        '</div>' +
        '</div>' +
        '</div>';
      return;
    }

    const pausedCount =
      (uiState.overview && uiState.overview.counts && uiState.overview.counts.pausedByPlugin) || 0;
    root.innerHTML =
      '<div class="sq-modal-backdrop" data-action="close-modal">' +
      '<div class="sq-modal" role="dialog" aria-modal="true" data-stop-propagation="1">' +
      '<div class="sq-modal-head">' +
      '<div class="sq-modal-icon">' + icon('alert-triangle', 'sq-ico-lg') + '</div>' +
      '<h3 class="sq-modal-title">恢复全部软暂停账号 (' + pausedCount + ')</h3>' +
      '</div>' +
      '<p class="sq-modal-desc">仅解除本插件在调度层的软屏蔽状态，绝不修改任何物理 Auth JSON 文件。</p>' +
      '<label class="sq-modal-check">' +
      '<input id="sq-modal-disable-pacing" type="checkbox" checked />' +
      '<span>同时关闭自动平滑管控</span>' +
      '</label>' +
      '<div class="sq-modal-actions">' +
      '<button type="button" class="sq-btn" data-action="close-modal">取消</button>' +
      '<button type="button" class="sq-btn sq-btn-danger" data-action="confirm-restore-all">' + icon('rotate-ccw') + '<span>确认恢复</span></button>' +
      '</div>' +
      '</div>' +
      '</div>';
  }

  function render() {
    const root = document.getElementById('app');
    if (!root) return;

    if (uiState.loading) {
      root.innerHTML =
        '<div class="sq-skeleton-stage">' +
        '<div class="sq-skeleton-shimmer sq-sk-hero"></div>' +
        '<div class="sq-skeleton-grid">' +
        '<div class="sq-skeleton-shimmer sq-sk-card"></div>' +
        '<div class="sq-skeleton-shimmer sq-sk-card"></div>' +
        '<div class="sq-skeleton-shimmer sq-sk-card"></div>' +
        '</div>' +
        '</div>';
      return;
    }

    if (uiState.authRequired) {
      root.innerHTML =
        '<div class="sq-auth-panel">' +
        '<div class="sq-auth-icon">' + icon('key', 'sq-ico-lg') + '</div>' +
        '<div><strong>连接 Smooth Quota CPA</strong></div>' +
        '<div class="sq-section-desc">请输入 CLIProxyAPI 配置中的 Management Secret Key 以加载与控制平滑调度状态。</div>' +
        '<form id="sq-auth-form" class="sq-auth-form">' +
        '<input id="sq-auth-key-input" class="sq-input" type="password" placeholder="Management Secret Key" value="' + escapeHtml(uiState.mgmtKey) + '" required />' +
        '<button type="submit" class="sq-btn sq-btn-primary">' + icon('check-circle') + '<span>验证并进入面板</span></button>' +
        '</form>' +
        '</div>';
      return;
    }

    if (uiState.error) {
      root.innerHTML =
        '<div class="sq-error-panel">' +
        '<div class="sq-error-icon">' + icon('alert-triangle', 'sq-ico-lg') + '</div>' +
        '<div><strong>数据加载失败</strong></div>' +
        '<div class="sq-section-desc">' + escapeHtml(uiState.error) + '</div>' +
        '<div class="sq-hero-actions">' +
        '<button type="button" class="sq-btn" data-action="open-key-modal">' + icon('key') + '<span>设置密钥</span></button>' +
        '<button type="button" class="sq-btn sq-btn-primary" data-action="reload">' + icon('refresh-cw') + '<span>重新加载</span></button>' +
        '</div>' +
        '</div>';
      return;
    }

    const ov = uiState.overview;
    if (!ov) return;

    root.innerHTML =
      renderHero(ov) +
      renderKpiStrip(ov) +
      renderStrategyPanel(ov) +
      renderFleetPanel(ov);

    mountCurveCanvas();
  }

  /* ------------------------------------------------------------------------
     Event Delegation
     ------------------------------------------------------------------------ */
  function bindEvents() {
    const root = document.getElementById('app');
    const modalRoot = document.getElementById('sq-modal-root');
    if (!root) return;

    root.addEventListener('pointermove', (ev) => {
      const panel = ev.target.closest('.sq-panel');
      if (!panel) return;
      const rect = panel.getBoundingClientRect();
      panel.style.setProperty('--mx', ev.clientX - rect.left + 'px');
      panel.style.setProperty('--my', ev.clientY - rect.top + 'px');
    });

    root.addEventListener('submit', (ev) => {
      if (ev.target && ev.target.id === 'sq-auth-form') {
        ev.preventDefault();
        const input = document.getElementById('sq-auth-key-input');
        saveMgmtKey(input ? input.value : '');
        uiState.authRequired = false;
        loadOverview(false);
      }
    });

    root.addEventListener('click', (ev) => {
      const target = ev.target.closest('[data-action]');
      if (!target) return;
      const action = target.dataset.action;

      if (action === 'reload') {
        loadOverview(true);
      } else if (action === 'reconcile') {
        handleReconcileNow();
      } else if (action === 'toggle-theme') {
        toggleTheme();
      } else if (action === 'open-key-modal') {
        uiState.modal = 'mgmt-key';
        renderModal();
      } else if (action === 'open-restore-modal') {
        uiState.modal = 'restore-all';
        renderModal();
      } else if (action === 'toggle-config') {
        uiState.configExpanded = !uiState.configExpanded;
        render();
      } else if (action === 'select-mode') {
        const mode = target.dataset.mode;
        if (uiState.draftConfig && MODE_PRESETS[mode]) {
          uiState.draftConfig.mode = mode;
          syncCurveTargets();
          render();
        }
      } else if (action === 'save-config') {
        handleSaveConfig(false);
      } else if (action === 'reset-config') {
        handleSaveConfig(true);
      } else if (action === 'filter-status') {
        uiState.statusFilter = target.dataset.status || 'all';
        render();
      } else if (action === 'set-view') {
        uiState.viewMode = target.dataset.view === 'grid' ? 'grid' : 'list';
        render();
      } else if (action === 'force-enable') {
        handleForceEnable(target.dataset.accountId);
      } else if (action === 'toggle-exclude-account') {
        const currentlyExcluded = target.dataset.excluded === '1';
        handleToggleExcludeAccount(target.dataset.accountId, !currentlyExcluded);
      } else if (action === 'refresh-quota') {
        handleRefreshQuota(target.dataset.accountId);
      }
    });

    root.addEventListener('input', (ev) => {
      const el = ev.target;
      if (el.id === 'sq-search-input') {
        uiState.search = el.value;
        render();
        const nextInput = document.getElementById('sq-search-input');
        if (nextInput) {
          nextInput.focus();
          nextInput.setSelectionRange(nextInput.value.length, nextInput.value.length);
        }
        return;
      }
      if (!uiState.draftConfig) return;
      if (el.id === 'sq-cfg-weekly-cap') {
        uiState.draftConfig.weeklyCapPercent = Number(el.value);
        updateWeightShareLabels();
      } else if (el.id === 'sq-cfg-daily-cap') {
        uiState.draftConfig.dailyHardCapPercent = Number(el.value);
      } else if (el.id === 'sq-cfg-target-days') {
        uiState.draftConfig.customTargetDays = Number(el.value);
      } else if (el.dataset && el.dataset.weightIdx !== undefined) {
        const idx = Number(el.dataset.weightIdx);
        if (idx >= 0 && idx < 7) {
          const val = Math.min(10, Math.max(0, Number(el.value || 0)));
          uiState.draftConfig.customWeights[idx] = val;
          syncCurveTargets();
          updateWeightShareLabels();
        }
      }
    });

    root.addEventListener('change', (ev) => {
      const el = ev.target;
      if (el.id === 'sq-cfg-enabled' && uiState.draftConfig) {
        uiState.draftConfig.enabled = el.checked;
      }
    });

    if (modalRoot) {
      modalRoot.addEventListener('click', (ev) => {
        if (ev.target.closest('[data-stop-propagation]') && !ev.target.closest('[data-action]')) {
          return;
        }
        const actionEl = ev.target.closest('[data-action]');
        if (!actionEl) return;
        const action = actionEl.dataset.action;
        if (action === 'close-modal') {
          uiState.modal = null;
          renderModal();
        } else if (action === 'confirm-restore-all') {
          const check = document.getElementById('sq-modal-disable-pacing');
          executeRestoreAll(check ? Boolean(check.checked) : true);
        } else if (action === 'save-mgmt-key') {
          const input = document.getElementById('sq-modal-key-input');
          saveMgmtKey(input ? input.value : '');
          uiState.modal = null;
          uiState.authRequired = false;
          renderModal();
          loadOverview(false);
        }
      });
    }

    window.addEventListener('keydown', (ev) => {
      if (ev.key === 'Escape' && uiState.modal) {
        uiState.modal = null;
        renderModal();
      }
    });
  }

  uiState.mgmtKey = readStoredKey();
  initTheme();
  bindEvents();
  loadOverview(false);
})();
