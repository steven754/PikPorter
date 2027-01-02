package app

const indexHTML = `<!DOCTYPE html><html lang="zh"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Pik直下</title><style>
*{box-sizing:border-box}body{margin:0;font-family:-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;background:#f4f6fa;color:#1c2430}
.wrap{display:flex;min-height:100vh}.side{width:200px;background:#fff;border-right:1px solid #e5e9f0;padding:18px 12px;flex:none}
.logo{font-size:20px;font-weight:700;padding:4px 10px}.sub{color:#7a8699;font-size:12px;padding:2px 10px 16px}
.nav button{display:block;width:100%;text-align:left;border:0;background:none;padding:11px 12px;border-radius:10px;font-size:15px;cursor:pointer}
.nav button.on{background:#e8f1fe;color:#1668dc;font-weight:600}
.main{flex:1;padding:22px;min-width:0}h1{font-size:24px;margin:0 0 6px}.hint{color:#7a8699;font-size:13px;margin-bottom:16px}
.card{background:#fff;border:1px solid #e5e9f0;border-radius:14px;padding:16px;margin-bottom:14px}
input,select{padding:10px 12px;border:1px solid #d5dce6;border-radius:10px;font-size:14px;width:100%}
button{touch-action:manipulation;-webkit-tap-highlight-color:transparent}.btn:active{transform:scale(.97);opacity:.85}.btn{background:#1668dc;color:#fff;border:0;padding:10px 18px;border-radius:10px;font-size:14px;cursor:pointer;white-space:nowrap}
.btn.ghost{background:#fff;color:#1c2430;border:1px solid #d5dce6}.btn.red{background:#fff;color:#d92d20;border:1px solid #f0c6c2}
.btn:disabled{opacity:.5}.btn.ready{box-shadow:0 0 0 3px #b9d6fe;animation:pulse 1.2s ease-in-out 3}@keyframes pulse{50%{transform:scale(1.06)}}.row{display:flex;gap:10px;align-items:center}.grow{flex:1;min-width:0}
.item{display:flex;gap:10px;align-items:center;padding:10px 4px;border-bottom:1px solid #eef1f6}
.item .grow{overflow-wrap:anywhere;word-break:break-word}.item .btn{flex:none}.err{overflow-wrap:anywhere}
#fileList{min-width:0;margin:0 0 14px}
.download-row{margin-top:14px;flex-wrap:wrap}
#downloadStatus{overflow-wrap:anywhere;min-width:min(180px,100%)}
#downloadBtn[aria-busy=true]{opacity:1;cursor:wait}
#downloadBtn[aria-busy=true]::before{content:"";display:inline-block;width:12px;height:12px;border:2px solid #ffffff66;border-top-color:white;border-radius:50%;margin-right:8px;vertical-align:-3px;animation:submitting .8s linear infinite}
@keyframes submitting{to{transform:rotate(360deg)}}
@media(prefers-reduced-motion:reduce){#downloadBtn[aria-busy=true]::before{animation:none}}
.modal-mask{position:fixed;inset:0;background:rgba(16,24,40,.45);display:flex;align-items:center;justify-content:center;z-index:50;padding:16px}
.modal{background:#fff;border-radius:16px;width:min(560px,100%);max-height:86vh;display:flex;flex-direction:column;overflow:hidden}
.modal-head{padding:16px 18px 10px;border-bottom:1px solid #eef1f6}.modal-body{overflow-y:auto;padding:8px 18px}
.modal-foot{padding:12px 18px;border-top:1px solid #eef1f6;display:flex;gap:10px;flex-wrap:wrap}
.dir-row{display:flex;gap:8px;align-items:center;padding:10px 2px;border-bottom:1px solid #eef1f6}
.dir-row .grow{overflow-wrap:anywhere}
.thumb{width:44px;height:44px;border-radius:8px;object-fit:cover;flex:none;cursor:zoom-in;background:#eef1f6;border:1px solid #e5e9f0;display:block}
.thumb-empty{width:44px;height:44px;border-radius:8px;flex:none;background:#eef1f6;border:1px solid #e5e9f0;color:#98a2b3;font-size:11px;display:flex;align-items:center;justify-content:center;text-align:center}
.preview-mask{position:fixed;inset:0;background:rgba(10,15,26,.86);display:flex;align-items:center;justify-content:center;z-index:60;padding:18px}
.preview-box{width:min(960px,100%);max-height:100%;display:flex;flex-direction:column;align-items:center;gap:10px;min-width:0}
.preview-head{display:flex;gap:10px;align-items:center;width:100%;color:#fff;overflow-wrap:anywhere}
.preview-img{max-width:100%;max-height:calc(100vh - 140px);max-height:calc(100dvh - 140px);object-fit:contain;border-radius:10px;background:#101828}
.preview-cap{color:#d0d5dd;font-size:13px;text-align:center;overflow-wrap:anywhere;max-width:100%}
.tag{font-size:12px;padding:2px 8px;border-radius:99px;white-space:nowrap}
.direct{background:#e6f7ec;color:#12805c}.transcoded{background:#fff3e0;color:#b54708}.need-account{background:#eef1f6;color:#667085}.image{background:#e8f1fe;color:#1668dc}.folder{background:#e8f1fe;color:#1668dc}
.startbar{display:flex;gap:8px 14px;flex-wrap:wrap;align-items:center;margin-bottom:14px;font-size:14px;color:#475467}
.startbar .btn{font-weight:600}.startbar [role=status]{color:#1668dc;font-size:13px}
.batchbar{display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin-bottom:12px}.batchbar .btn{flex:1 1 auto;padding:12px 10px}.tsel{width:26px;height:26px;flex:none;accent-color:#1668dc;cursor:pointer}.bar{height:8px;background:#eef1f6;border-radius:99px;overflow:hidden;margin-top:6px}.bar i{display:block;height:100%;background:#1668dc}
.small{color:#7a8699;font-size:12px}.phint{color:#b54708;background:#fffaeb;border:1px solid #fedf89;border-radius:10px;padding:10px 12px;font-size:13px;margin-top:10px;display:none}.phint.show{display:block}.err{color:#d92d20;font-size:13px;white-space:pre-wrap}
label{font-size:13px;color:#475467;display:block;margin:12px 0 6px}
@media(max-width:700px){.wrap{flex-direction:column}.side{width:auto;border-right:0;border-bottom:1px solid #e5e9f0;padding:10px}
.nav{display:flex;overflow-x:auto;gap:6px}.nav button{width:auto;white-space:nowrap}.main{padding:14px}.sub{display:none}
.parse-row{flex-wrap:wrap}.parse-row .url-wrap{flex:1 1 100%}.parse-row .pwd-wrap{flex:1;width:auto!important}
#downloadBtn{flex-basis:100%}
.card{padding:14px}.item{flex-wrap:wrap;align-items:flex-start}
.item .grow{flex:1 1 calc(100% - 96px);min-width:0}
.preview-mask{padding:10px}.preview-img{width:100%;max-height:calc(100vh - 130px);max-height:calc(100dvh - 130px)}
.item .btn{flex:1 1 30%;padding:10px 6px}
.row{flex-wrap:wrap}.row .btn{flex:1 1 auto}
.modal-mask{padding:10px;align-items:flex-end}.modal{max-height:92vh}
.modal-foot .btn{flex:1 1 40%}.dir-row{flex-wrap:wrap}.dir-row .grow{flex:1 1 calc(100% - 90px)}
h1{font-size:21px}.hint{overflow-wrap:anywhere}}
</style></head><body><div class="wrap">
<div class="side"><div class="logo">Pik直下</div><div class="sub">分享链接直接下载到 NAS</div>
<div class="nav" id="nav"></div></div>
<div class="main" id="main"><div class="small">加载中…</div></div></div>
<div id="previewModal"></div>
<script>
const $=s=>document.querySelector(s);
// fnOS 网关入口 /app/pikporter 无尾斜杠：相对 fetch('api/...') 会解析到 /app/api/... 而 404，
// 必须以当前路径补斜杠为基准拼绝对路径。
const BASE=(()=>{let p=location.pathname;if(p.endsWith('/index.html'))p=p.slice(0,-'index.html'.length);if(!p.endsWith('/'))p+='/';return p})();
let page='parse',parsed=null,checked=new Set(),settings=null,tasks=[],lastUrl='',lastPwd='';
const pages=[['parse','链接解析'],['tasks','下载任务'],['history','历史记录'],['settings','设置']];
function fmt(n){if(!n)return '0 B';const u=['B','KB','MB','GB','TB'];let i=0;while(n>=1024&&i<4){n/=1024;i++}return n.toFixed(i?1:0)+' '+u[i]}
function esc(s){return String(s||'').replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]))}
async function api(p,opt){const r=await fetch(BASE+p,opt);const d=await r.json().catch(()=>({}));if(!r.ok)throw new Error(d.error||('HTTP '+r.status));return d}
function nav(){$('#nav').innerHTML=pages.map(p=>'<button class="'+(page===p[0]?'on':'')+'" onclick="go(\''+p[0]+'\')">'+p[1]+'</button>').join('')}
function go(p,message=''){
 cancelParse();stopThumbs();page=p;taskSig='';startResult=message;nav();
 if(p==='tasks'&&message){
  $('#main').innerHTML='<h1>下载任务</h1><div class="card" role="status">'+esc(message)+' · 正在加载任务列表…</div>';
  window.scrollTo(0,0);
 }
 render();
}
async function loadSettings(){settings=await api('api/settings')}
async function render(){
 try{
  if(!settings)await loadSettings();
  if(page==='parse')renderParse();else if(page==='tasks'||page==='history')await renderTasks();else renderSettings();
 }catch(e){
  $('#main').innerHTML='<h1>加载失败</h1><div class="card">'+(page==='tasks'&&startResult?'<p>'+esc(startResult)+'</p>':'')+'<div class="err">'+esc(e.message)+'</div><div class="row" style="margin-top:12px"><button class="btn" onclick="settings=null;render()">重试</button></div></div>';
 }
}
let submitting=null,downloadError='',thumbQueue=null;
function renderParse(){
 stopThumbs();
 let h='<h1>链接解析</h1><div class="hint">粘贴 PikPak 分享链接，勾选文件直接下载到 NAS。视频免账号免转存；非视频需在设置里配可选账号。列表每行直接显示图片缩略图/视频封面，点缩略图看大图。</div>';
 h+='<div class="card"><div class="row parse-row"><div class="grow url-wrap"><input id="url" placeholder="https://mypikpak.com/s/xxxx" value="'+esc(lastUrl)+'" inputmode="url" autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false" oninput="onUrlInput(this)" onpaste="onPasteText(event)" onkeydown="if(event.key===\'Enter\')doParse()"></div><button class="btn ghost" id="pasteBtn" onclick="pasteLink()">粘贴</button><div class="pwd-wrap" style="width:130px"><input id="pwd" placeholder="提取码(可选)" value="'+esc(lastPwd)+'" oninput="onPwdInput(this)" onkeydown="if(event.key===\'Enter\')doParse()"></div><button class="btn" id="parseBtn" onclick="doParse()">解析</button></div><div class="phint" id="phint"></div><div class="err" id="perr"></div></div>';
 if(parsed){
  if(parsed.backfilled>0)h+='<div id="backfilled" class="card" style="border-color:#9fd3a8;background:#f0faf2">已为 '+parsed.backfilled+' 个旧任务回填提取码，可直接到「下载任务」批量重试，无需重新勾选下载。</div>';
  h+='<fieldset class="card" id="fileList"><div class="row"><b>文件列表</b><span class="small">共 '+parsed.items.filter(i=>!i.isFolder).length+' 个文件</span><span class="grow"></span><button class="btn ghost" onclick="selAll(true)">全选可下</button><button class="btn ghost" onclick="selAll(false)">取消全选</button></div>';
  for(const i of parsed.items){
   const dis=i.isFolder||(i.status==='need-account'&&!parsed.hasAccount);
   const label={'direct':'可直下','transcoded':'转码版','need-account':'需账号','image':'大图直下','folder':'文件夹'}[i.status];
   // 每行直接展示缩略图：图片缩略图/视频封面都显示，点开大图；无图占位+小字说明
   let thumbHtml,note='';
   if(i.isFolder){thumbHtml='<div class="thumb-empty" title="文件夹">📁</div>';}
   else if(i.thumb){
    thumbHtml='<img class="thumb" loading="lazy" fetchpriority="low" data-src="'+esc(BASE+'api/thumb?u='+encodeURIComponent(i.thumb))+'" alt="" data-alt="'+esc(i.path)+'" title="点击看大图" onclick="openPreview(\''+i.id+'\')" onerror="thumbError(this)">';
    if(i.thumbKind==='thumbnail'&&i.media==='image')note=' · 可预览（点缩略图看大图）';
    else if(i.thumbKind==='thumbnail'&&i.media==='video')note=' · 视频封面（点缩略图看大图）';
    else if(i.thumbKind==='thumbnail')note=' · 点缩略图看大图';
    else if(i.media==='image'||i.media==='video')note=' · 无预览图（仅文件图标）';
   }else{thumbHtml='<div class="thumb-empty">无图</div>';note=' · 无预览图';}
   h+='<div class="item"><input type="checkbox" class="fileCheck" value="'+esc(i.id)+'" style="width:auto" '+(checked.has(i.id)?'checked':'')+(dis?' disabled':'')+' onchange="toggle(this.value,this.checked)">'+thumbHtml+'<div class="grow"><div>'+esc(i.path)+'</div><div class="small">'+(i.isFolder?'':fmt(i.size))+note+(i.status==='need-account'&&!parsed.hasAccount?' · 未配账号不可下':'')+(i.status==='transcoded'?' · 大视频原画受限，下完整转码版':'')+(i.status==='image'?' · 预览大图，非原图（原图需账号）':'')+'</div></div><span class="tag '+i.status+'">'+label+'</span></div>';
  }
  h+='<div class="row download-row"><span id="downloadCount"></span><span class="grow small" id="downloadStatus" role="status"></span><button class="btn" id="downloadBtn" onclick="startDl()">开始下载</button></div></fieldset>';
 }
 $('#main').innerHTML=h;
 if(parsed){updateSelection();loadThumbs();}
}
// 勾选时保留列表和已加载的封面，只更新统计与按钮。
function updateSelection(){
 let count=0,total=0;
 for(const i of parsed.items)if(checked.has(i.id)){count++;total+=i.size;}
 $('#downloadCount').textContent='已选 '+count+' 个 · '+fmt(total);
 updateDownloadState();
}
function toggle(id,on){
 if(submitting)return;
 on?checked.add(id):checked.delete(id);
 downloadError='';updateSelection();
}
function selAll(on){
 if(submitting)return;
 checked.clear();
 for(const box of document.querySelectorAll('#fileList .fileCheck')){
  if(box.disabled)continue;
  box.checked=on;
  if(on)checked.add(box.value);
 }
 downloadError='';updateSelection();
}
// 限制同源封面请求，给提交下载和读取任务列表留出连接。
function stopThumbs(){
 if(thumbQueue&&thumbQueue.observer)thumbQueue.observer.disconnect();
 thumbQueue=null;
}
function loadThumbs(){
 const waiting=new Set();
 let active=0;
 const queue={observer:null,pump(){
  if(submitting||queue!==thumbQueue)return;
  while(active<3&&waiting.size){
   const img=waiting.values().next().value;
   waiting.delete(img);
   if(queue.observer)queue.observer.unobserve(img);
   active++;
   const done=event=>{
    img.removeEventListener('load',done);img.removeEventListener('error',done);
    if(event.type==='load')img.alt=img.dataset.alt;
    active--;queue.pump();
   };
   img.addEventListener('load',done);
   img.addEventListener('error',done);
   img.loading='eager';img.src=img.dataset.src;
  }
 }};
 thumbQueue=queue;
 if('IntersectionObserver' in window){
  queue.observer=new IntersectionObserver(entries=>{
   for(const entry of entries){
    if(entry.target.hasAttribute('src'))continue;
    if(entry.isIntersecting)waiting.add(entry.target);else waiting.delete(entry.target);
   }
   queue.pump();
  },{rootMargin:'200px 0px'});
 }
 for(const img of document.querySelectorAll('#fileList img.thumb')){
  if(queue.observer)queue.observer.observe(img);else waiting.add(img);
 }
 queue.pump();
}
// 大图预览 modal：点背景/关闭按钮/Esc 关闭；图片经后端 /api/thumb 代理加载
function openPreview(id){
 const i=(parsed&&parsed.items||[]).find(x=>x.id===id);
 if(!i||!i.thumb)return;
 const cap=i.thumbKind==='icon'?'文件图标（PikPak 未返回预览图/封面）':i.media==='video'?'视频封面':i.media==='image'?'图片预览':'预览图';
 $('#previewModal').innerHTML='<div class="preview-mask" onclick="if(event.target===this)closePreview()"><div class="preview-box">'
  +'<div class="preview-head"><div class="grow">'+esc(i.path)+'</div><button class="btn ghost" onclick="closePreview()">关闭</button></div>'
  +'<img class="preview-img" src="'+esc(BASE+'api/thumb?u='+encodeURIComponent(i.thumb))+'" alt="'+esc(i.path)+'" onerror="previewError(this)">'
  +'<div class="preview-cap">'+cap+' · '+fmt(i.size)+'</div></div></div>';
}
function closePreview(){const m=$('#previewModal');if(m)m.innerHTML='';}
function thumbError(el){const d=document.createElement('div');d.className='thumb-empty';d.textContent='无图';d.title='预览图加载失败';el.replaceWith(d);}
function previewError(el){el.outerHTML='<div class="preview-cap" style="padding:32px 12px">预览图加载失败（地址可能已过期，重新解析后再试）</div>';}
document.addEventListener('keydown',e=>{if(e.key==='Escape')closePreview();});
// 分享文本常是「标题 + 链接 + 提取码: xxxx」整段，从中提取链接与提取码
function extractShareText(text){
 const urls=String(text||'').match(/https?:\/\/[^\s<>"'，。；、）】]+/gi)||[];
 let url=urls.find(u=>/mypikpak\.(com|net)\/s\//i.test(u))||urls[0]||'';
 url=url.replace(/[)\].,;!?]+$/,'');
 const m=String(text||'').match(/(?:提取码|访问码|密码|pwd|pass_?code)\s*[:：=]?\s*([A-Za-z0-9]{4,8})/i);
 return {url:url,code:m?m[1]:''};
}
let inputTimer=null,pendingParse=null;
function cancelParse(){
 clearTimeout(inputTimer);
 if(!pendingParse)return;
 pendingParse.controller.abort();pendingParse=null;
 const btn=$('#parseBtn');
 if(btn){btn.disabled=false;btn.textContent='解析';}
}
function clearParseResult(){
 cancelParse();stopThumbs();closePreview();
 parsed=null;checked.clear();downloadError='';
 $('#fileList')?.remove();$('#backfilled')?.remove();
 const err=$('#perr');if(err)err.textContent='';
}
function setShareInput(url,code){
 if(url!==lastUrl||code!==lastPwd)clearParseResult();
 lastUrl=url;lastPwd=code;
 const u=$('#url'),p=$('#pwd');if(u&&u.value!==url)u.value=url;if(p&&p.value!==code)p.value=code;
}
function applyShareText(text){
 const ex=extractShareText(text);
 if(!ex.url)return false;
 setShareInput(ex.url,ex.code||(ex.url===lastUrl?lastPwd:''));
 return true;
}
function showPasteHint(msg){const h=$('#phint');if(h){h.textContent=msg;h.classList.add('show');}}
function hidePasteHint(){const h=$('#phint');if(h){h.textContent='';h.classList.remove('show');}}
function focusForManualPaste(){
 const u=$('#url');if(!u)return;
 u.focus({preventScroll:false});
 try{u.scrollIntoView({block:'center',behavior:'smooth'});}catch(e){}
 // 不全选：iOS WebView 全选后长按菜单容易只剩复制，聚焦后长按即可出现粘贴
 showPasteHint('手机端不允许网页直接读取剪贴板。已定位到链接框：长按输入框，点「粘贴」，粘贴后会自动提取链接和提取码，确认后点「解析」。');
}
async function pasteLink(){
 const btn=$('#pasteBtn'),url=lastUrl,code=lastPwd;
 const current=()=>page==='parse'&&btn===$('#pasteBtn')&&url===lastUrl&&code===lastPwd;
 btn.disabled=true;btn.textContent='粘贴中…';$('#perr').textContent='';hidePasteHint();
 try{
  if(!window.isSecureContext||!navigator.clipboard||!navigator.clipboard.readText)throw new Error('unavailable');
  const text=await navigator.clipboard.readText();
  if(!current())return;
  if(!text||!text.trim()){
   showPasteHint('剪贴板里暂时没有内容。先复制 PikPak 分享链接，再回来长按链接框粘贴，确认后点「解析」。');
   const u=$('#url');if(u)u.focus();
   return;
  }
  if(applyShareText(text)){highlightParse();return;}
  setShareInput(text.trim(),'');
  showPasteHint('剪贴板里没识别到 PikPak 分享链接，已填入原文，请确认后点解析。');
 }catch(e){
  // 飞牛手机 App WebView / 非安全上下文读不了剪贴板：不报英文错误，降级长按粘贴
  if(current())focusForManualPaste();
 }finally{btn.disabled=false;btn.textContent='粘贴';}
}
function onPasteText(e){
 const text=(e.clipboardData||window.clipboardData||{}).getData?((e.clipboardData||window.clipboardData).getData('text')||''):'';
 if(text&&applyShareText(text)){e.preventDefault();hidePasteHint();highlightParse();}
}
// 粘贴后不自动解析：只提取填入链接/提取码并高亮解析按钮，等用户点
function highlightParse(){const b=$('#parseBtn');if(b){b.classList.remove('ready');void b.offsetWidth;b.classList.add('ready');b.focus({preventScroll:true});}}
function onPwdInput(el){
 if(lastPwd!==el.value){clearParseResult();lastPwd=el.value;}
}
function onUrlInput(el){
 if(el.value!==lastUrl)setShareInput(el.value,'');
 clearTimeout(inputTimer);
 inputTimer=setTimeout(()=>{
  if(page!=='parse'||el!==$('#url'))return;
  const ex=extractShareText(el.value);
  if(ex.url&&/mypikpak\.(com|net)\/s\//i.test(ex.url)&&(el.value.trim()!==ex.url||ex.code)){
   if(applyShareText(el.value)){hidePasteHint();highlightParse();}
  }else if(ex.url){highlightParse();}
 },350);
}
async function doParse(){
 const btn=$('#parseBtn'),u=$('#url'),p=$('#pwd');
 if(page!=='parse'||!btn||!u||!p)return;
 const url=u.value,passCode=p.value;
 if(pendingParse&&pendingParse.url===url&&pendingParse.passCode===passCode)return;
 clearParseResult();lastUrl=url;lastPwd=passCode;
 const request={url,passCode,controller:new AbortController()};
 pendingParse=request;
 const current=()=>pendingParse===request&&page==='parse'&&btn===$('#parseBtn')&&$('#url')?.value===url&&$('#pwd')?.value===passCode;
 btn.classList.remove('ready');btn.disabled=true;btn.textContent='解析中…';hidePasteHint();
 try{
  const result=await api('api/parse',{method:'POST',signal:request.controller.signal,headers:{'Content-Type':'application/json'},body:JSON.stringify({url,passCode})});
  if(!current())return;
  parsed={...result,source:url};renderParse();
 }catch(e){
  if(current()&&$('#perr'))$('#perr').textContent=e.message;
 }finally{
  if(pendingParse===request){pendingParse=null;btn.disabled=false;btn.textContent='解析';}
 }
}
function updateDownloadState(){
 const btn=$('#downloadBtn'),status=$('#downloadStatus');
 if(!btn)return;
 const busy=!!submitting;
 $('#fileList').disabled=busy;
 btn.disabled=busy||!checked.size;
 btn.setAttribute('aria-busy',String(busy));
 btn.textContent=busy?'正在提交 '+submitting.count+' 个任务…':'开始下载';
 status.className=downloadError?'grow err':'grow small';
 status.textContent=busy?'等待服务器确认':downloadError||('保存到 '+(settings.saveDir||'（未设置保存目录）'));
}
async function startDl(){
 if(submitting||!parsed||!checked.size)return;
 const share=parsed,started=Date.now(),controller=new AbortController();
 submitting={count:checked.size};downloadError='';updateDownloadState();
 const clock=setInterval(()=>{
  const status=$('#downloadStatus');
  if(status)status.textContent='等待服务器确认 · 已等待 '+Math.floor((Date.now()-started)/1000)+' 秒';
 },1000);
 const timeout=setTimeout(()=>controller.abort(),60000);
 try{
  // 与创建任务接口对齐，避免将每个文件的长封面地址等预览字段传回 NAS。
  const items=share.items.filter(i=>checked.has(i.id)).map(({id,name,path,size,status})=>({id,name,path,size,status}));
  const d=await api('api/tasks',{method:'POST',priority:'high',signal:controller.signal,headers:{'Content-Type':'application/json'},body:JSON.stringify({shareId:share.shareId,passToken:share.passToken,passCode:share.passCode||'',source:share.source,items})});
  if(!d.ok)throw new Error('未收到有效回执，请先到下载任务页核对');
  const result='已加入队列 '+(d.count||0)+' 个'+(d.skipped?'，跳过重复 '+d.skipped+' 个'+(d.alreadyDone?'（其中 '+d.alreadyDone+' 个已下载完成）':''):'')
   +(d.removed?'，已清理 '+d.removed+' 条重复失败记录':'');
  if(share===parsed&&(page==='parse'||page==='tasks'))go('tasks',result);
 }catch(e){
  if(share===parsed){
   if(controller.signal.aborted)downloadError='提交超时，请先到下载任务页核对，再重试。';
   else if(e instanceof TypeError)downloadError='网络连接中断，请先到下载任务页核对，再重试。';
   else downloadError='提交失败，'+e.message;
  }
 }finally{
  clearTimeout(timeout);clearInterval(clock);submitting=null;
  if(page==='parse'){updateDownloadState();if(thumbQueue)thumbQueue.pump();}
 }
}
let taskSig='',startResult='',taskLoad=0,taskApplied=0;const taskSel=new Set();
function canCancel(t){return t.status!=='completed'&&t.status!=='cancelled';}
function taskButtons(t){
 let h='';
 if(t.status==='downloading'||t.status==='queued')h+='<button class="btn ghost" onclick="act(this,\''+t.id+'\',\'pause\')">暂停</button>';
 if(t.status==='paused'||t.status==='failed'||t.status==='cancelled')h+='<button class="btn ghost" onclick="act(this,\''+t.id+'\',\'retry\')">继续/重试</button>';
 if(canCancel(t))h+='<button class="btn red" onclick="act(this,\''+t.id+'\',\'cancel\')">取消</button>';
 h+='<button class="btn ghost" onclick="act(this,\''+t.id+'\',\'delete\')">删除记录</button>';
 return h;
}
function taskMeta(t){
 const pct=t.size?Math.min(100,Math.round(t.done*100/t.size)):0;
 const eta=t.speed>0&&t.size>t.done?' · 剩 '+Math.ceil((t.size-t.done)/t.speed/60)+' 分钟':'';
 const st={'downloading':'下载中','queued':'排队','paused':'已暂停','completed':'已完成','failed':'失败','cancelled':'已取消'}[t.status]||t.status;
 return {pct:pct,text:st+' · '+pct+'% · '+fmt(t.done)+' / '+fmt(t.size)+(t.speed?' · '+fmt(t.speed)+'/s'+eta:'')+(t.note?' · '+t.note:'')};
}
async function renderTasks(){
 const view=page;
 if(view!=='tasks'&&view!=='history')return;
 const seq=++taskLoad,d=await api('api/tasks');
 if(page!==view||seq<taskApplied)return;
 taskApplied=seq;tasks=d.tasks||[];
 if(taskSel.size){
  const existing=new Set(tasks.map(t=>t.id));
  for(const id of taskSel)if(!existing.has(id))taskSel.delete(id);
 }
 const list=page==='history'?tasks.filter(t=>t.status==='completed'):tasks;
 // 结构签名（任务集合+状态+错误）不变时只增量更新进度文本/进度条，
 // 不替换 DOM 节点，轮询不会吞掉手机点击
 const sig=page+'|'+list.map(t=>t.id+':'+t.status+':'+(t.error||'')+':'+(t.note||'')).join(',');
 if(sig===taskSig&&$('#taskList')){
  for(const t of list){
   const m=taskMeta(t);
   const meta=document.querySelector('[data-meta="'+t.id+'"]');
   const bar=document.querySelector('[data-bar="'+t.id+'"]');
   if(meta)meta.textContent=m.text;
   if(bar)bar.style.width=m.pct+'%';
  }
  updateBatchBar(list);
  return;
 }
 taskSig=sig;
 let h='<h1>'+(page==='history'?'历史记录':'下载任务')+'</h1><div class="hint">进行中优先 · 实时速度/剩余时间 · 断点续传 · 完成校验大小 · 重复自动去重</div>';
 if(page==='tasks'){
  h+='<div class="startbar"><button class="btn" id="startAll" onclick="batchAct(this,\'startAll\')" aria-describedby="startCount">全部开始</button><span id="startCount"></span><span role="status" id="startResult"></span></div>';
  h+='<div class="batchbar"><button class="btn ghost" onclick="selFailed()">全选失败</button><button class="btn ghost" id="batchRetry" onclick="batchAct(this,\'retry\')">批量重试失败</button><button class="btn red" id="batchCancel" onclick="batchAct(this,\'cancel\')">批量取消</button><button class="btn ghost" id="batchDelete" onclick="batchAct(this,\'delete\')">批量删除记录</button><span class="small" id="selCount"></span></div>';
 }
 h+='<div class="card" id="taskList">';
 if(!list.length)h+='<div class="small">暂无任务</div>';
 for(const t of list){
  const m=taskMeta(t);
  h+='<div class="item">'+(page==='tasks'?'<input type="checkbox" class="tsel" '+(taskSel.has(t.id)?'checked ':'')+'onchange="toggleSel(\''+t.id+'\',this.checked)">':'')+'<div class="grow"><div>'+esc(t.savedAs||t.path)+(t.transcoded?' <span class="tag transcoded">转码版</span>':'')+'</div><div class="small" data-meta="'+t.id+'">'+esc(m.text)+'</div>'+(t.error?'<div class="err">'+esc(t.error)+'</div>':'')+'<div class="bar"><i data-bar="'+t.id+'" style="width:'+m.pct+'%"></i></div></div>'+taskButtons(t)+'</div>';
 }
 h+='</div>';$('#main').innerHTML=h;updateBatchBar(list);
}
function toggleSel(id,on){on?taskSel.add(id):taskSel.delete(id);updateBatchBar(tasks);}
function selFailed(){taskSel.clear();for(const t of tasks)if(t.status==='failed')taskSel.add(t.id);taskSig='';renderTasks();}
function updateBatchBar(list){
 const start=$('#startAll');
 if(!start)return;
 const paused=list.filter(t=>t.status==='paused').length;
 const failed=list.filter(t=>t.status==='failed').length;
 const selected=list.filter(t=>taskSel.has(t.id)),sel=selected.length;
 const retries=sel?selected.filter(t=>t.status==='failed').length:failed;
 const cancellable=selected.filter(canCancel).length;
 start.textContent='全部开始 ('+(paused+failed)+')';
 start.disabled=batchPending||!(paused+failed);
 $('#startCount').textContent='已暂停 '+paused+' · 失败 '+failed+(sel&&paused+failed?' · 不受勾选限制':'');
 $('#startResult').textContent=startResult;
 const r=$('#batchRetry'),c=$('#batchCancel'),d=$('#batchDelete'),n=$('#selCount');
 r.textContent='批量重试失败 ('+retries+')';r.disabled=batchPending||!retries;
 c.textContent='批量取消'+(sel?' ('+cancellable+')':'');c.disabled=batchPending||!cancellable;
 d.textContent='批量删除记录'+(sel?' ('+sel+')':'');d.disabled=batchPending||!sel;
 n.textContent=sel?'已选 '+sel+' 个':'未选时重试全部失败';
}
function retryResult(d){
 const removed=d.removed||0,done=d.alreadyDone||0,kept=(d.skipped||0)-removed-done;
 const parts=[];
 if(d.count)parts.push('已加入队列 '+d.count+' 个');
 if(removed)parts.push('已清理 '+removed+' 条重复失败记录');
 if(done)parts.push('已确认下载完成 '+done+' 个');
 if(kept>0)parts.push('已保留 '+kept+' 条同名记录，请核对');
 return parts.join('，')||'没有需要启动的任务';
}
let batchPending=false;
async function batchAct(btn,a){
 if(batchPending)return;
 const all=a==='startAll',selected=tasks.filter(t=>taskSel.has(t.id));
 let targets=selected;
 if(a==='retry')targets=(selected.length?selected:tasks).filter(t=>t.status==='failed');
 if(a==='cancel')targets=selected.filter(canCancel);
 const ids=targets.map(t=>t.id);
 if(!all&&!ids.length){alert('请先勾选任务，或点全选失败');return;}
 if(a==='delete'&&!confirm('删除选中的 '+ids.length+' 条记录？已下载文件不删。'))return;
 if(a==='cancel'&&!confirm('取消选中的 '+ids.length+' 个任务？断点保留。'))return;
 batchPending=true;startResult='';updateBatchBar(tasks);btn.textContent='处理中…';
 try{const d=await api('api/tasks/batch',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(all?{action:a}:{action:a,ids})});
  if(!d.ok)throw new Error('未收到有效回执，请刷新任务列表核对');
  if(!all)ids.forEach(id=>taskSel.delete(id));
  if(page==='tasks'){
   if(all||a==='retry')startResult=retryResult(d);
   else startResult=a==='delete'?'已删除 '+d.count+' 条记录':'已取消 '+d.count+' 个任务';
  }
  taskSig='';await renderTasks();
 }
 catch(e){alert(e.message);}
 finally{batchPending=false;updateBatchBar(tasks);}
}
const actPending=new Set();
async function act(btn,id,a){
 const key=id+':'+a;
 if(actPending.has(key))return; // 防重复提交
 actPending.add(key);
 if(btn){btn.disabled=true;btn.dataset.label=btn.textContent;btn.textContent='处理中…';}
 try{
  const d=await api('api/tasks/'+id+'/'+a,{method:'POST'});
  taskSig='';startResult='';
  if(a==='retry'&&page==='tasks'){
   taskSel.delete(id);
   if(d.dedup==='removed')startResult=retryResult({removed:1});
   else if(d.dedup==='completed')startResult=retryResult({alreadyDone:1});
   else if(d.dedup==='skipped')startResult='任务未启动，请核对当前状态和同名任务';
  }
  await renderTasks();
 }
 catch(e){alert(e.message);if(btn){btn.disabled=false;btn.textContent=btn.dataset.label||btn.textContent;}}
 finally{actPending.delete(key);}
}
function renderSettings(){
 const roots=settings.accessibleStatus||[];
 let auth;
 if(roots.length)auth=roots.map(r=>'<div class="item"><div class="grow">'+esc(r.path)+'</div><span class="tag '+(r.writable?'direct':'need-account')+'">'+(r.exists?(r.writable?'已授权 · 可写':'已授权 · 不可写'):'已授权 · 不存在')+'</span></div>').join('');
 else auth='<div class="err">未注入已授权目录：请在飞牛应用中心打开 Pik直下设置，授权保存目录所在文件夹（读写）后重启应用，只授权不重启不生效。</div>';
 const ss=settings.saveDirStatus||{};
 const saveState=settings.saveDirError?'<div class="err">'+esc(settings.saveDirError)+'</div>'
  :(settings.saveDir?'<div class="small">当前保存目录：'+esc(ss.path||settings.saveDir)+' · '+(ss.exists?(ss.writable?'可写':'不可写（确认授权读写并重启应用）'):'不存在（保存时自动创建）')+'</div>':'<div class="small">尚未设置保存目录</div>');
 $('#main').innerHTML='<h1>设置</h1><div class="hint">保存目录须在飞牛已授权目录内，可弹窗浏览选择，也可手动输入绝对路径。</div><div class="card"><label>飞牛已授权目录</label>'+auth
 +'<label>保存目录</label><div class="row"><div class="grow"><input id="saveDir" placeholder="/vol3/1000/4T/video/pik" value="'+esc(settings.saveDir)+'"></div><button class="btn ghost" onclick="openDirPicker()">从 NAS 选择</button></div>'+saveState+'<div id="dirs"></div>'
 +'<label>同时下载数 (1-16)</label><input id="conc" type="number" min="1" max="16" value="'+settings.concurrency+'">'
 +'<label>全局代理（可选，http:// 或 socks5://，解析与下载都走代理）</label><input id="proxy" placeholder="http://192.168.31.6:7891" value="'+esc(settings.proxy)+'">'
 +'<label>可选 PikPak 账号（非视频兜底，非必填）</label><input id="account" value="'+esc(settings.account)+'" placeholder="邮箱/手机号">'
 +'<label>账号密码（加密保存，掩码显示）</label><input id="password" type="password" placeholder="'+(settings.hasPassword?'已保存，留空不改':'未保存')+'">'
 +'<div class="row" style="margin-top:16px"><button class="btn" onclick="saveSet()">保存设置</button><span class="small" id="smsg"></span></div></div><div id="dirModal"></div>';
}
// 目录弹窗选择（与 TG搬运工一致）：已授权目录内浏览、上级、新建文件夹、选定当前目录
let dirCur='',dirParent='',dirRequest=0;
async function openDirPicker(){await loadDir('');}
async function loadDir(path){
 const modal=$('#dirModal'),request=++dirRequest;
 if(!modal)return;
 const current=()=>request===dirRequest&&modal===$('#dirModal');
 let d;
 try{d=await api('api/dirs'+(path?'?path='+encodeURIComponent(path):''));}
 catch(e){if(current())alert(e.message);return;}
 if(!current())return;
 dirCur=d.path||'';dirParent=d.parent||'';
 let h='<div class="modal-mask" onclick="if(event.target===this)closeDirPicker()"><div class="modal">'
  +'<div class="modal-head"><b>选择保存目录</b><div class="small" style="margin-top:6px;overflow-wrap:anywhere">当前：'+esc(dirCur||'已授权目录')+(dirCur?' · '+(d.writable?'可写':'不可写'):'')+'</div>'
  +(d.hint?'<div class="err" style="margin-top:8px">'+esc(d.hint)+'</div>':'')+'</div><div class="modal-body">';
 if(dirParent||dirCur)h+='<div class="dir-row"><div class="grow">⬆ 上级目录</div><button class="btn ghost" data-path="'+esc(dirParent)+'" onclick="loadDir(this.dataset.path)">打开</button></div>';
 if(!(d.dirs||[]).length&&!d.hint)h+='<div class="small" style="padding:14px 2px">没有子文件夹，可新建文件夹或直接选定当前目录。</div>';
 for(const dir of (d.dirs||[])){
  h+='<div class="dir-row"><div class="grow">📁 '+esc(dir.name)+'<div class="small">'+esc(dir.path)+' · '+(dir.writable?'可写':'不可写')+'</div></div>'
   +'<button class="btn ghost" data-path="'+esc(dir.path)+'" onclick="loadDir(this.dataset.path)">打开</button>'
   +'<button class="btn" '+(dir.writable?'':'disabled')+' data-path="'+esc(dir.path)+'" onclick="chooseDir(this.dataset.path)">选择</button></div>';
 }
 h+='</div><div class="modal-foot">'
  +(dirCur?'<button class="btn ghost" onclick="newFolder()">新建文件夹</button><button class="btn" '+(d.writable?'':'disabled')+' data-path="'+esc(dirCur)+'" onclick="chooseDir(this.dataset.path)">选定当前目录</button>':'')
  +'<button class="btn ghost" onclick="closeDirPicker()">取消</button></div></div></div>';
 modal.innerHTML=h;
}
function closeDirPicker(){dirRequest++;const m=$('#dirModal');if(m)m.innerHTML='';}
function chooseDir(path){$('#saveDir').value=path;closeDirPicker();$('#smsg').textContent='已选择，点保存设置生效';}
async function newFolder(){
 const name=prompt('新文件夹名');if(!name)return;
 try{const d=await api('api/dirs',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({parent:dirCur,name})});await loadDir(d.path);}
 catch(e){alert(e.message)}
}
async function saveSet(){
 try{await api('api/settings',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({saveDir:$('#saveDir').value,concurrency:+$('#conc').value,proxy:$('#proxy').value,account:$('#account').value,password:$('#password').value})});
 settings=null;await loadSettings();$('#smsg').textContent='已保存';}catch(e){$('#smsg').textContent=e.message}
}
const q=new URLSearchParams(location.search);if(pages.some(p=>p[0]===q.get('page')))page=q.get('page');
nav();render().then(()=>{if(q.get('picker'))openDirPicker();});
setInterval(()=>{if(page==='tasks'||page==='history')renderTasks().catch(()=>{})},2000);
</script></body></html>`
