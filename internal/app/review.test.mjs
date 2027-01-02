// Use Node VM with mock UI and mock fetch. No browser or external network.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { runInNewContext, Script } from 'node:vm';
const html = readFileSync(new URL('./index.go', import.meta.url), 'utf8');
const script = html.split('<script>')[1].split('const q=new URLSearchParams(location.search)')[0];
function makeUI() {
  const elements = Object.fromEntries(['url','pwd','parseBtn','phint','perr','dirModal'].map(k=>['#'+k,{value:'',classList:{add(){},remove(){}}}]));
  const requests = [];
  const env={
    AbortController,clearTimeout,setTimeout,
    document:{querySelector:k=>elements[k],addEventListener(){}}, location:{pathname:'/'},
    fetch(url,options){return new Promise(resolve=>requests.push({url, options, answer: data=>resolve({ok:true,json:async()=>data})}));},
    received:[],record: x=>env.received.push(x)
  };
  runInNewContext(script + '\nrenderParse=()=>record({id:parsed.shareId, source: parsed.source});',env);
  return {env,elements,requests};
}
test('switching shares clears the prior passcode', () => {
  const {env,elements}=makeUI();
  env.applyShareText('https://mypikpak.com/s/shareA 提取码 demo');
  assert.equal(elements['#pwd'].value,'demo');
  env.applyShareText('https://mypikpak.com/s/shareB');
  assert.equal(elements['#pwd'].value,'');
});
test('late result for A cannot overwrite B or assign B as its source URL', async () => {
  const {env,elements,requests}=makeUI();
  elements['#url'].value='https://mypikpak.com/s/shareA';
  const first=env.doParse();
  elements['#url'].value='https://mypikpak.com/s/shareB';
  const second=env.doParse(); // Enter in link box
  assert.equal(requests.length,2);
  assert.equal(requests[0].options.signal.aborted,true);
  requests[1].answer({shareId:'shareB',items:[]});
  await second;
  requests[0].answer({shareId:'shareA',items:[]});
  await first;
  assert.equal(env.received.length,1);
  assert.equal(env.received[0].id,'shareB');
  assert.equal(env.received[0].source,'https://mypikpak.com/s/shareB');
});
test('switching away during a parse does not reference a removed input', async () => {
  const {env,elements,requests}=makeUI();
  elements['#url'].value='https://mypikpak.com/s/shareA';
  const first=env.doParse();
  delete elements['#url'];delete elements['#perr'];delete elements['#parseBtn'];
  requests[0].answer({shareId:'shareA',items:[]});
  await first;
});
test('a directory name containing an apostrophe has usable buttons', async () => {
  const {env,elements,requests}=makeUI();
  const load=env.loadDir('');
  requests[0].answer({dirs:[{name:"Sam's Videos",path:"/media/Sam's Videos",writable:true}]});
  await load;
  const handlers=[...elements['#dirModal'].innerHTML.matchAll(/onclick="((?:loadDir|chooseDir)\([^"]*)"/g)].map(m=>m[1]);
  assert.equal(handlers.length,2);
  for(const h of handlers)new Script(h); // parse handler text only
});

test('重复回车只发一次请求，手改链接或提取码让旧文件列表和选择失效', async () => {
  const {env,elements,requests}=makeUI();
  env.applyShareText('https://mypikpak.com/s/shareA 提取码 demo');
  const first=env.doParse();
  await env.doParse();
  assert.equal(requests.length,1);
  requests[0].answer({shareId:'shareA',items:[{id:'A'}]});
  await first;
  runInNewContext("checked.add('A')",env);
  elements['#fileList']={remove(){delete elements['#fileList'];}};
  elements['#url'].value='https://mypikpak.com/s/shareB';
  env.onUrlInput(elements['#url']);
  assert.equal(elements['#pwd'].value,'');
  assert.equal(elements['#fileList'],undefined);
  assert.ok(runInNewContext('parsed===null && checked.size===0',env));
  await env.startDl();
  assert.equal(requests.length,1);
  const second=env.doParse();
  elements['#pwd'].value='demo';
  env.onPwdInput(elements['#pwd']);
  assert.equal(requests[1].options.signal.aborted,true);
  assert.equal(elements['#parseBtn'].disabled,false);
  requests[1].answer({shareId:'shareB',items:[]});
  await second;
  assert.equal(env.received.length,1);
});

test('切页取消解析，同一链接返回时不接受上一页的迟到响应', async () => {
  const {env,elements,requests}=makeUI();
  runInNewContext('nav=()=>{};render=()=>{};',env);
  elements['#url'].value='https://mypikpak.com/s/shareA';
  const first=env.doParse();
  env.go('settings');
  assert.equal(requests[0].options.signal.aborted,true);
  env.go('parse');
  const next=env.doParse();
  requests[0].answer({shareId:'old',items:[]});
  await first;
  assert.equal(elements['#parseBtn'].disabled,true);
  requests[1].answer({shareId:'new',items:[]});
  await next;
  assert.equal(env.received.length,1);
  assert.equal(env.received[0].id,'new');
});

test('目录选择器的上级、子目录及当前目录都从按钮属性读取路径', async () => {
  const {env,elements,requests}=makeUI();
  const current="/media/Sam's Videos", child=current+'/A & "B"';
  const load=env.loadDir(current);
  requests[0].answer({path:current,parent:'/media',writable:true,dirs:[{name:'A & "B"',path:child,writable:true}]});
  await load;
  const html=elements['#dirModal'].innerHTML;
  assert.match(html,/data-path="\/media\/Sam's Videos\/A &amp; &quot;B&quot;"/);
  const handlers=[...html.matchAll(/onclick="((?:loadDir|chooseDir)\([^"]*)"/g)].map(m=>m[1]);
  assert.equal(handlers.length,4);
  for(const handler of handlers){
    let actual;
    const capture=path=>{ actual=path; };
    runInNewContext(handler,{dataset:{path:child},loadDir:capture,chooseDir:capture});
    assert.equal(actual,child);
  }
});
