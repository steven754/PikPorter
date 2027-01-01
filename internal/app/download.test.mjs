// node --test internal/app/download.test.mjs
// 直接运行内嵌脚本的事件处理函数。模拟 DOM、时钟和请求，不启动浏览器。
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { runInNewContext } from 'node:vm';

const html = readFileSync(new URL('./index.go', import.meta.url), 'utf8');
const script = html.split('<script>')[1].split('const q=new URLSearchParams(location.search)')[0];

function setup() {
  const elements = {
    '#downloadBtn': { setAttribute(k, v) { this[k] = v; } },
    '#downloadStatus': {}, '#fileList': {}, '#downloadCount': {},
  };
  const items = Array.from({length: 213}, (_, n) => ({
    id: String(n), name: n+'.mp4', path: 'dir/'+n+'.mp4', size: 100, status: 'direct',
    thumb: 'preview', thumbKind: 'thumbnail', media: 'video',
  }));
  const requests = [];
  let timeout, tick, result;
  const env = {
    location: {pathname: '/'}, AbortController, items,
    document: {querySelector: key => elements[key], addEventListener() {}},
    setTimeout(fn) { timeout = fn; }, clearTimeout() { timeout = null; },
    setInterval(fn) { tick = fn; }, clearInterval() { tick = null; },
    onPage(page, message) { result = { page, message }; },
    fetch(url, options) {
      return new Promise((resolve, reject) => {
        options.signal.addEventListener('abort', () => reject(new Error('abort')));
        requests.push({url, body: JSON.parse(options.body), reply(data) {
          resolve({ok: !data.error, json: async () => data});
        }});
      });
    },
  };
  runInNewContext(script + '\nsettings={}; parsed={items}; checked=new Set(items.map(i=>i.id)); go=onPage;', env);
  return {
    start: env.startDl, requests, btn: elements['#downloadBtn'], status: elements['#downloadStatus'],
    timeout: () => timeout(), tick: () => tick(), result: () => result,
    idle: () => !timeout && !tick && !elements['#fileList'].disabled && !elements['#downloadBtn'].disabled,
  };
}

test('开始下载立即反馈，阻止重复提交，失败后保留勾选并可重试', async () => {
  const ui = setup();
  const first = ui.start();
  assert.match(ui.btn.textContent, /正在提交 213 个任务/);
  assert.equal(ui.btn.disabled, true);
  ui.tick();
  assert.match(ui.status.textContent, /已等待/);
  await ui.start();
  assert.equal(ui.requests.length, 1);
  assert.equal(ui.requests[0].url, '/api/tasks');
  assert.equal(ui.requests[0].body.items.length, 213);
  assert.deepEqual(Object.keys(ui.requests[0].body.items[0]).sort(), ['id','name','path','size','status']);
  ui.requests[0].reply({error: '保存目录不可用'});
  await first;
  assert.ok(ui.idle());
  assert.match(ui.status.textContent, /保存目录不可用/);
  const second = ui.start();
  assert.deepEqual(ui.requests[1].body, ui.requests[0].body);
  ui.requests[1].reply({ok: true, count: 209, skipped: 4, alreadyDone: 3});
  await second;
  assert.equal(ui.result().page, 'tasks');
  assert.match(ui.result().message, /209 个.*跳过重复 4 个.*3 个已下载完成/);
});

test('超时后恢复按钮，提示核对任务，不自动重发', async () => {
  const ui = setup();
  const pending = ui.start();
  ui.timeout();
  await pending;
  assert.ok(ui.idle());
  assert.match(ui.status.textContent, /超时.*核对/);
  assert.equal(ui.requests.length, 1);
  assert.equal(ui.result(), undefined);
});
