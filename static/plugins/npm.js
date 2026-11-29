/* 演示 ctx.fetchJson：插件可以自己请求允许 CORS 的公开 API。 */
export default {
  id: 'npm',
  name: 'npm 实时信息',

  async run(ctx) {
    const started = performance.now();
    const data = await ctx.fetchJson('https://registry.npmjs.org/echarts/latest');
    return {
      view: 'kv',
      values: [
        { label: '包', value: 'echarts' },
        { label: '版本', value: ctx.pickPath(data, 'version') || '—' },
        { label: '许可证', value: ctx.pickPath(data, 'license') || '—' },
        { label: '文件数', value: `${ctx.pickPath(data, 'dist.fileCount') || '—'} 个` },
      ],
      latencyMs: Math.round(performance.now() - started),
      updatedAt: Math.floor(Date.now() / 1000),
    };
  },
};
