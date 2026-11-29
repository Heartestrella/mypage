/*
 * 网易云歌单 · 内置 JS 插件
 *
 * 设置项由插件自己声明（settings 数组），首页会把它们渲染进「编辑组件」面板，
 * 值直接写进 widget.options，run(ctx) 里通过 ctx.options 读取。
 *
 * 免登录：Meting 公共接口（需接口允许 CORS）
 * 私密歌单：指向自建 NeteaseCloudMusicApi，并把 MUSIC_U 塞进 cookie（同样需要 CORS）
 */

const DEFAULT_API = 'https://api.injahow.cn/meting/';

const SETTINGS = [
  {
    key: 'playlist',
    label: '歌单链接 / ID',
    type: 'text',
    placeholder: 'https://music.163.com/#/playlist?id=24381616',
    hint: '分享链接或纯数字 ID 都行',
  },
  {
    key: 'adapter',
    label: '接口类型',
    type: 'select',
    default: 'meting',
    options: [
      { value: 'meting', label: 'Meting（免登录）' },
      { value: 'ncm', label: 'NeteaseCloudMusicApi（可带 cookie）' },
    ],
  },
  {
    key: 'api',
    label: '接口地址',
    type: 'text',
    placeholder: DEFAULT_API,
    hint: '公共 Meting 挂了就换自建实例',
  },
  {
    key: 'cookie',
    label: '网易云 Cookie',
    type: 'text',
    placeholder: 'MUSIC_U=...',
    hint: '仅 ncm 模式；浏览器直连要求接口开了 CORS',
  },
  {
    key: 'level',
    label: '音质',
    type: 'select',
    default: 'standard',
    options: [
      { value: 'standard', label: '标准' },
      { value: 'higher', label: '较高' },
      { value: 'exhigh', label: '极高' },
    ],
  },
  { key: 'limit', label: '最多曲目', type: 'number', default: 50 },
  { key: 'list', label: '显示歌单列表', type: 'switch', default: true },
];

const SETTINGS_HTML = '<p class="css-hint">只填歌单 ID 也能用；私密歌单需要自建 NeteaseCloudMusicApi 并在上面填 cookie。</p>';

function playlistId(raw) {
  const text = String(raw || '').trim();
  if (!text) return '';
  if (/^\d+$/.test(text)) return text;
  const m = text.match(/[?&#]id=(\d+)/) || text.match(/\/playlist\/(\d+)/);
  return m ? m[1] : '';
}

async function fromMeting(ctx, api, id) {
  const url = `${String(api).replace(/\/+$/, '')}/?type=playlist&id=${encodeURIComponent(id)}`;
  const data = await ctx.fetchJson(url, { timeout: 15000 });
  const list = Array.isArray(data) ? data : (data && (data.data || data.songs)) || [];
  return list
    .filter((it) => it && typeof it === 'object')
    .map((it) => ({
      name: it.name || it.title || '',
      artist: it.artist || it.author || '',
      url: it.url || '',
      cover: it.pic || it.cover || '',
    }));
}

async function fromNcm(ctx, api, id, cookie, level, limit) {
  const base = String(api).replace(/\/+$/, '');
  const ck = cookie ? `&cookie=${encodeURIComponent(cookie)}` : '';
  const detail = await ctx.fetchJson(`${base}/playlist/detail?id=${encodeURIComponent(id)}${ck}`, { timeout: 15000 });
  const songs = (detail && detail.playlist && detail.playlist.tracks) || [];
  if (!songs.length) return [];
  const ids = songs.slice(0, limit).map((s) => s.id).filter(Boolean);
  const urls = await ctx.fetchJson(
    `${base}/song/url/v1?id=${ids.join(',')}&level=${encodeURIComponent(level || 'standard')}${ck}`,
    { timeout: 15000 },
  );
  const byId = new Map(((urls && urls.data) || []).map((row) => [String(row.id), row.url || '']));
  return songs.slice(0, limit).map((s) => {
    const album = s.al || s.album || {};
    const artists = s.ar || s.artists || [];
    return {
      name: s.name || '',
      artist: artists.map((a) => a && a.name).filter(Boolean).join(' / '),
      url: byId.get(String(s.id)) || '',
      cover: album.picUrl || '',
    };
  });
}

export default {
  id: 'music',
  name: '网易云歌单',
  settings: SETTINGS,
  settingsHtml: SETTINGS_HTML,

  async run(ctx) {
    const opt = ctx.options || {};
    const id = playlistId(opt.playlist);
    if (!id) {
      return { view: 'audio', tracks: [], hint: '在组件设置里填歌单链接或 ID' };
    }
    const adapter = String(opt.adapter || 'meting').toLowerCase();
    const api = String(opt.api || '').trim() || DEFAULT_API;
    const limit = Math.max(1, Math.min(200, Number(opt.limit) || 50));

    let tracks = [];
    try {
      tracks = adapter === 'ncm'
        ? await fromNcm(ctx, api, id, String(opt.cookie || '').trim(), opt.level, limit)
        : await fromMeting(ctx, api, id);
    } catch (err) {
      return { view: 'audio', tracks: [], hint: `抓取歌单失败：${err.message || err}` };
    }

    const playable = tracks.filter((t) => t.url);
    const skipped = tracks.length - playable.length;
    let hint = '';
    if (skipped && playable.length) hint = `${skipped} 首没有播放地址（VIP/版权限制）`;
    if (!playable.length) hint = hint || '接口没返回播放地址，可能是版权限制或需要 cookie';

    return {
      view: 'audio',
      tracks: playable.slice(0, limit),
      list: opt.list !== false,
      hint,
    };
  },
};
