/* 歌词插件：companion 聚合优先，否则纯前端 LRCLIB；本地 LRC 永远优先。
 *
 * 数据来源策略参考 AF Media Bar（MIT）的多源链路与统一评分设计，JS 实现独立完成。
 * 不缓存歌词正文到磁盘；仅在内存里保留最近若干首，刷新周期内复用。
 */
const LRCLIB_SEARCH = 'https://lrclib.net/api/search';
const ITUNES_LOOKUP = 'https://itunes.apple.com/search';
const CACHE_LIMIT = 24;
const memoryCache = new Map();
let showTrans = true;

const CREDIT_RE = /^(?:作词|作曲|编曲|制作人|监制|混音|母带|录音|和声|吉他|贝斯|鼓|键盘|弦乐|OP|SP|出品|发行|统筹|企划|封面|人声|制作助理|艺人统筹|宣传|文案|导演|剪辑|摄影|美术|造型|化妆|发型|舞蹈|编舞|乐队队长|词|曲)\s*[:：]/;
const BRACKET_RE = /[\(（\[【][^\)）\]】]*[\)）\]】]/g;

export default {
  id: 'lyrics',
  name: '歌词',

  settings: [
    { key: 'title', label: '歌名', type: 'text', hint: '留空时由壁纸媒体条自动填入' },
    { key: 'artist', label: '歌手', type: 'text' },
    { key: 'album', label: '专辑', type: 'text' },
    { key: 'duration', label: '时长（秒）', type: 'number', default: 0 },
    { key: 'companionUrl', label: 'companion 地址', type: 'text', placeholder: 'http://127.0.0.1:17321', hint: '填写后优先走多源聚合' },
    { key: 'companionToken', label: 'companion token', type: 'text', secret: true },
    { key: 'providers', label: 'companion 来源', type: 'select', default: '',
      options: [
        { value: '', label: '全部' },
        { value: 'qqmusic,lrclib', label: 'QQ 音乐 + LRCLIB' },
        { value: 'netease,lrclib', label: '网易云 + LRCLIB' },
        { value: 'lrclib', label: '仅 LRCLIB' },
      ] },
    { key: 'showTranslation', label: '显示译文', type: 'switch', default: true },
    { key: 'localLrc', label: '本地 LRC', type: 'textarea', hint: '粘贴 LRC 文本后优先使用，不联网' },
    { key: 'refresh', label: '刷新间隔（秒）', type: 'number', default: 30 },
  ],

  async run(ctx) {
    const started = Date.now();
    const o = ctx.options || {};
    if (o.__action === 'refresh') memoryCache.clear();
    if (o.__action === 'toggleTrans') showTrans = !showTrans;
    const title = str(o.title).trim();
    const artist = str(o.artist).trim();
    const album = str(o.album).trim();
    const duration = Math.max(0, Number(o.duration) || 0);
    const wantTrans = o.showTranslation === false ? false : showTrans;
    const result = { view: 'lyrics', lines: [], source: '', score: 0, wordLevel: false, tried: [], status: 'idle' };

    if (!title && !str(o.localLrc).trim()) {
      result.status = 'idle';
      result.hint = '等待媒体信息或填写本地 LRC';
      return finish(result, started);
    }

    // 1. 本地 LRC 优先
    const local = str(o.localLrc).trim();
    if (local) {
      const lines = parseLRC(local, '', '');
      if (lines.length) {
        result.lines = lines;
        result.source = 'local';
        result.score = 100;
        result.status = 'ready';
        result.tried.push({ source: 'local', score: 100, state: 'hit' });
        return finish(result, started);
      }
    }

    // 2. 内存缓存
    const key = cacheKey(title, artist, duration, o.providers);
    const cached = memoryCache.get(key);
    if (cached && Date.now() - cached.at < (cached.found ? 3600e3 : 30e3)) {
      memoryCache.delete(key);
      memoryCache.set(key, cached);
      Object.assign(result, cached.data);
      result.cached = true;
      return finish(result, started);
    }

    // 3. companion 聚合
    const companion = companionEndpoint(o);
    if (companion) {
      try {
        const data = await fetchCompanion(companion, { title, artist, album, duration, providers: o.providers }, ctx);
        if (data) {
          if (Array.isArray(data.lines)) {
            result.lines = wantTrans ? data.lines : data.lines.map((l) => ({ ...l, trans: '' }));
          }
          result.source = str(data.source);
          result.score = Number(data.score) || 0;
          result.wordLevel = Boolean(data.wordLevel);
          result.tried = Array.isArray(data.tried) ? data.tried : [];
          result.status = data.found ? 'ready' : 'none';
          result.latencyMs = Number(data.latencyMs) || 0;
          if (!data.found) result.hint = str(data.hint) || 'companion 没有找到歌词';
          remember(key, result);
          return finish(result, started);
        }
      } catch (err) {
        result.tried.push({ source: 'companion', score: 0, state: 'error' });
        result.warning = `companion 不可用，回退 LRCLIB：${err.message || err}`;
      }
    }

    // 4. 纯前端 LRCLIB
    try {
      const hit = await findLRCLIB(title, artist, duration, ctx);
      if (hit) {
        result.lines = parseLRC(hit.syncedLyrics, '', '');
        result.source = 'LRCLIB';
        result.score = hit.score;
        result.status = result.lines.length ? 'ready' : 'instrumental';
        result.tried.push({ source: 'lrclib', score: hit.score, state: hit.score ? 'hit' : 'miss' });
      } else {
        result.status = 'none';
        result.tried.push({ source: 'lrclib', score: 0, state: 'miss' });
        result.hint = 'LRCLIB 没有找到同步歌词';
      }
    } catch (err) {
      result.status = 'error';
      result.hint = `LRCLIB 请求失败：${err.message || err}`;
    }
    remember(key, result);
    return finish(result, started);
  },
};

function finish(result, started) {
  result.latencyMs = result.latencyMs || Math.round(Date.now() - started);
  result.updatedAt = Math.floor(Date.now() / 1000);
  result.actions = [
    { key: 'refresh', label: '重新匹配' },
    { key: 'toggleTrans', label: '译文' },
  ];
  return result;
}

function str(v) { return v == null ? '' : String(v); }

function cacheKey(title, artist, duration, providers) {
  return `${norm(title)}\u0000${norm(artist)}\u0000${Math.round(duration)}\u0000${str(providers)}`;
}

function remember(key, result) {
  memoryCache.set(key, { at: Date.now(), found: result.status === 'ready', data: { ...result, actions: undefined } });
  while (memoryCache.size > CACHE_LIMIT) {
    memoryCache.delete(memoryCache.keys().next().value);
  }
}

// ---------- companion ----------

function companionEndpoint(o) {
  const raw = str(o.companionUrl).trim();
  if (!raw) return null;
  let u;
  try { u = new URL(raw); } catch (_) { return null; }
  if (!/^https?:$/.test(u.protocol) || !/^(127\.0\.0\.1|localhost|\[::1\])$/.test(u.hostname)) return null;
  const token = str(o.companionToken).trim() || u.searchParams.get('token') || '';
  u.pathname = `${u.pathname.replace(/\/+$/, '')}/lyrics`;
  u.search = '';
  u.hash = '';
  const q = { token };
  return { base: u.toString(), token };
}

async function fetchCompanion(c, params, ctx) {
  const u = new URL(c.base);
  Object.entries(params).forEach(([k, v]) => { if (v !== '' && v != null) u.searchParams.set(k, String(v)); });
  if (c.token) u.searchParams.set('token', c.token);
  return ctx.fetchJson(u.toString(), { timeout: 15 });
}

// ---------- 纯前端 LRCLIB ----------

async function findLRCLIB(title, artist, duration, ctx) {
  let best = null;
  for (const q of queryVariants(title, artist)) {
    const u = new URL(LRCLIB_SEARCH);
    u.searchParams.set('track_name', q.title);
    if (q.artist) u.searchParams.set('artist_name', q.artist);
    let items;
    try { items = await ctx.fetchJson(u.toString(), { timeout: 10 }); } catch (_) { continue; }
    if (!Array.isArray(items)) continue;
    for (const it of items) {
      if (!it || (!it.syncedLyrics && !it.plainLyrics)) continue;
      // LRCLIB 字段：trackTitle / artistName / albumName / duration / syncedLyrics / plainLyrics / instrumental
      const cand = {
        title: it.trackTitle || it.trackName || it.name || '',
        artist: it.artistName || it.artist || '',
        album: it.albumName || it.album || '',
        duration: it.duration || 0,
      };
      const score = metadataScore(title, artist, duration, cand);
      if (score < 60) continue;
      if (it.instrumental) return { instrumental: true, score, syncedLyrics: '', source: 'lrclib' };
      if (!it.syncedLyrics) continue;
      if (!best || score > best.score) best = { score, syncedLyrics: it.syncedLyrics, source: 'lrclib' };
    }
    if (best && best.score >= 80) break;
  }
  return best;
}

// queryVariants 生成有序查询：原名+歌手 → 去后缀+歌手 → 原名 → 去后缀。
function queryVariants(title, artist) {
  const stripped = title.replace(BRACKET_RE, ' ').replace(/\s+/g, ' ').trim();
  const seen = new Set();
  const out = [];
  const add = (t, a) => {
    t = str(t).trim(); a = str(a).trim();
    if (!t) return;
    const k = `${t.toLowerCase()}\u0000${a.toLowerCase()}`;
    if (seen.has(k)) return;
    seen.add(k);
    out.push({ title: t, artist: a });
  };
  add(title, artist);
  add(stripped, artist);
  add(title, '');
  add(stripped, '');
  return out;
}

// metadataScore 与 companion 同口径：标题 0.40 歌手 0.40 专辑 0.10 时长 0.10。
function metadataScore(title, artist, duration, it) {
  let t = similarity(title, it.title);
  // 候选没有标题（LRCLIB 常见）视为"未知"而非"不匹配"，给中性分，交给歌手+时长判定。
  if (!t && norm(title) && !norm(it.title)) t = 0.5;
  const a = artist ? similarity(artist, it.artist) : 0;
  const al = 0; // 请求侧没有专辑信息，专辑项不参与打分
  const d = duration > 0 && Number(it.duration) > 0 ? durationScore(duration, Number(it.duration)) : 0;
  return Math.round(100 * (0.4 * t + 0.4 * a + 0.1 * al + 0.1 * d));
}

function durationScore(a, b) {
  const d = Math.abs(a - b);
  if (d <= 1) return 1;
  if (d >= 10) return 0;
  return 1 - (d - 1) / 9;
}

function similarity(a, b) {
  const x = norm(a); const y = norm(b);
  if (!x || !y) return 0;
  if (x === y) return 1;
  return jaroWinkler(x, y);
}

function norm(v) { return str(v).normalize('NFKC').toLowerCase().replace(/[^\p{L}\p{N}]/gu, ''); }

function jaroWinkler(a, b) {
  const j = jaro(a, b);
  if (j < 0.7) return j;
  let p = 0;
  while (p < 4 && p < a.length && p < b.length && a[p] === b[p]) p++;
  return j + 0.1 * p * (1 - j);
}

function jaro(a, b) {
  if (!a.length || !b.length) return 0;
  const w = Math.max(0, Math.floor(Math.max(a.length, b.length) / 2) - 1);
  const ax = new Array(a.length).fill(false);
  const ay = new Array(b.length).fill(false);
  let m = 0;
  for (let i = 0; i < a.length; i++) {
    for (let j = Math.max(0, i - w); j < Math.min(b.length, i + w + 1); j++) {
      if (ay[j] || a[i] !== b[j]) continue;
      ax[i] = ay[j] = true; m++; break;
    }
  }
  if (!m) return 0;
  let t = 0; let k = 0;
  for (let i = 0; i < a.length; i++) {
    if (!ax[i]) continue;
    while (!ay[k]) k++;
    if (a[i] !== b[k]) t++;
    k++;
  }
  t /= 2;
  return (m / a.length + m / b.length + (m - t) / m) / 3;
}

// ---------- LRC 解析 ----------

const TIME_RE = /\[(\d{1,3}):(\d{2})(?:[.:](\d{1,3}))?\]/g;

export function parseLRC(main, trans, roma) {
  const tr = timedMap(trans);
  const rm = timedMap(roma);
  let offset = 0;
  const om = str(main).match(/\[offset:([+-]?\d+)\]/i);
  if (om) offset = Number(om[1]) / 1000;
  const out = [];
  const seen = new Set();
  for (const row of str(main).replace(/\r/g, '').split('\n')) {
    TIME_RE.lastIndex = 0;
    const stamps = [...row.matchAll(TIME_RE)];
    if (!stamps.length) continue;
    const text = row.replace(/\[[^\]]*\]/g, '').trim();
    if (!text || CREDIT_RE.test(text)) continue;
    for (const st of stamps) {
      const time = Math.max(0, Number(st[1]) * 60 + Number(st[2]) + frac(st[3]) + offset);
      const k = `${time.toFixed(2)}\u0000${text}`;
      if (seen.has(k)) continue;
      seen.add(k);
      out.push({ start: time, end: 0, text, trans: nearest(tr, time), roma: nearest(rm, time) });
    }
  }
  out.sort((a, b) => a.start - b.start);
  out.forEach((l, i) => { l.end = i + 1 < out.length ? out[i + 1].start : l.start + 5; });
  return out;
}

function frac(s) { return s ? Number(`0.${s.padEnd(3, '0').slice(0, 3)}`) : 0; }

function timedMap(raw) {
  const m = new Map();
  for (const row of str(raw).replace(/\r/g, '').split('\n')) {
    TIME_RE.lastIndex = 0;
    const stamps = [...row.matchAll(TIME_RE)];
    if (!stamps.length) continue;
    const text = row.replace(/\[[^\]]*\]/g, '').trim();
    if (!text) continue;
    for (const st of stamps) m.set(Number(st[1]) * 60 + Number(st[2]) + frac(st[3]), text);
  }
  return m;
}

function nearest(m, t) {
  let best = ''; let bd = 0.5;
  for (const [k, v] of m) {
    const d = Math.abs(k - t);
    if (d <= bd) { bd = d; best = v; }
  }
  return best;
}
