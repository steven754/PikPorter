// 直接运行内嵌脚本，使用模拟元素和请求，不连接真实服务。
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {test} from 'node:test';
import {runInNewContext} from 'node:vm';

const html=readFileSync(new URL('./index.go',import.meta.url),'utf8');
const script=html.split('<script>')[1].split('const q=new URLSearchParams(location.search)')[0];
function ui(names,setup=''){
  const els=Object.fromEntries(names.map(n=>['#'+n,{setAttribute(k,v){this[k]=v;}}]));
  const calls=[],answers=[],prompts=[];
  const env={
    document:{querySelector:q=>els[q],querySelectorAll:()=>[],addEventListener(){}},
    location:{pathname:'/app/pikporter'},AbortController,clearTimeout,setTimeout,clearInterval,setInterval,
    confirm:m=>{prompts.push(m);return env.agree;},
    async fetch(url,options){
      calls.push({url,body:options?.body&&JSON.parse(options.body)});
      const answer=answers.shift();
      return {ok:true,json:async()=>answer};
    }
  };
  runInNewContext(script+'\nsettings={quality:"auto"};'+setup,env);
  return {els,calls,answers,prompts,env,run:src=>runInNewContext(src,env)};
}

test('本批视频选择覆盖默认值并随提交发送，预估和最终画质分开显示',async()=>{
  const x=ui(['batchQualityHint','downloadCount','fileList','downloadBtn','downloadStatus'],
   'parsed={items:[{id:"test",name:"clip.mp4",path:"clip.mp4",status:"transcoded",size:20}]};checked.add("test");go=()=>{};');
  x.env.changeQuality({id:'batchQuality',value:'original'});
  assert.match(x.els['#batchQualityHint'].textContent,/不下载转码版/);
  assert.match(x.els['#downloadCount'].textContent,/已选 1 个.*仅原画/);
  x.answers.push({ok:true,count:1});
  await x.env.startDl();
  assert.equal(x.calls[0].body.quality,'original');
  assert.equal(x.run('settings.quality'),'auto');
  assert.equal(x.env.predictedLabel('auto',true),'预计转码');
  assert.equal(x.env.variantLabel({quality:'prefer',resolved:true,transcoded:true}),'转码版');
  assert.equal(x.env.variantLabel({quality:'prefer',resolved:true,transcoded:false}),'原画');
  assert.equal(x.env.variantLabel({transcoded:true,path:'pic.jpg'}),'预览大图');
});

test('稳定的任务列表只更新下载行，换页后获取完整数据',async()=>{
  const x=ui(['main','taskList'],'page="tasks";');
  x.answers.push({version:'101',tasks:[{id:'a',status:'downloading',size:10,done:1},{id:'b',status:'completed'}]},
    {version:'101',progress:[{id:'a',speed:100,done:8,size:10,note:'继续'}]});
  await x.env.renderTasks();
  x.els['#main'].innerHTML='stable';
  const bar=x.els['[data-bar="a"]']={style:{}};
  const row=x.els['[data-meta="a"]']={};
  await x.env.renderTasks();
  assert.equal(x.calls[1].url,'/app/pikporter/api/tasks?version=101');
  assert.equal(x.els['#main'].innerHTML,'stable');
  assert.equal(bar.style.width,'80%');
  assert.match(row.textContent,/继续/);
  x.answers.push({version:'102',tasks:[]});
  x.run('taskSig="";page="history"');
  await x.env.renderTasks();
  assert.equal(x.calls[2].url,'/app/pikporter/api/tasks');
});

test('残留扫描不默认勾选，批量选择排除普通文件，取消确认不会发清理请求',async()=>{
  const x=ui(['main','scanBox','scanDir','scanStatus','scanBtn','cleanBtn','scanCount'],'page="residue";');
  x.answers.push({id:'token',dir:'/test',protected:1,bytes:12,items:[
    {id:'app',path:'test.1234567890abcdef.part',size:10,kind:'任务断点',modified:1},
    {id:'other',path:'<other>.bak',size:2,kind:'普通 .bak',unknown:true,modified:1}
  ]});
  await x.env.scanFiles();
  assert.equal(x.els['#cleanBtn'].disabled,true);
  assert.equal(x.els['#scanDir'].textContent,'/test');
  x.env.toggleUnknown(true);
  x.env.selectParts();
  assert.match(x.els['#scanCount'].textContent,/已选 1 个/);
  assert.match(x.els['#scanBox'].innerHTML,/&lt;other&gt;/);
  x.env.toggleResidue('other',true);
  x.env.agree=false;
  await x.env.cleanFiles();
  assert.equal(x.calls.length,1);
  assert.match(x.prompts[0],/其他应用/);
  x.env.toggleUnknown(false);
  x.env.agree=true;
  x.answers.push({removed:1,skipped:0,bytes:10},{id:'later',protected:1,bytes:0,items:[]});
  await x.env.cleanFiles();
  assert.match(x.prompts[1],/保存目录 \/test/);
  assert.deepEqual(x.calls[1].body,{scan:'token',ids:['app'],confirm:true,includeUnknown:false});
  assert.match(x.els['#scanStatus'].innerHTML,/已清理 1 个/);
});

test('日志详情带换链次数、失败原因和速度图，导出链接保持网关前缀',async()=>{
  const x=ui(['logsBody','exportLogs'],'page="logs";logID="video1";');
  x.answers.push({tasks:[{name:'<one>.mp4',status:'failed',reason:'HTTP 403',refreshes:3,peak:2048,samples:[{at:123,speed:1024}],events:[{at:123,kind:'failed',message:'连接中断',done:10}]}]});
  await x.env.loadLogs();
  const body=x.els['#logsBody'].innerHTML;
  for(const text of ['&lt;one&gt;','换链次数','HTTP 403','连接中断','class="chart"','1.0 KB/s'])assert.ok(body.includes(text),text);
  assert.equal(x.els['#exportLogs'].href,'/app/pikporter/api/logs?id=video1&export=1');
});
