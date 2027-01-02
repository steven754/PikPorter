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
#fileList .item,#taskList .item{content-visibility:auto;contain-intrinsic-size:auto 70px}
.download-row{margin-top:14px;flex-wrap:wrap;position:sticky;bottom:0;background:#fff;padding:12px 0;border-top:1px solid #e5e9f0;z-index:1}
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

.quality-row,.tools,.toolbar,.log-line,.file-line,.event{display:flex;gap:12px;align-items:center;flex-wrap:wrap}
.quality-row{padding:12px 14px;background:#f4f8ff;border:1px solid #dae7fb;border-radius:10px;margin:0 0 14px}
.quality-row label,.tools label,.toolbar label,.log-line label{margin:0}
.quality-row select,.tools select,.tools input[type=search]{width:auto;min-width:145px;max-width:100%;background:#fff;color:inherit}
.quality-row .small{min-width:160px;flex:1;color:#536988;line-height:1.65}
.tools,.toolbar{margin:0 0 14px;gap:10px}
.tools input[type=search]{flex:1 1 210px;min-width:120px}
.tools label,.toolbar label{display:flex;align-items:center;gap:6px;cursor:pointer}
.tools input[type=checkbox],.toolbar input[type=checkbox],.file-line input{width:18px;height:18px;accent-color:#1668dc;flex:none}
.small-link{color:#145dc5;text-decoration:none;background:transparent;border:0;font-size:14px;padding:8px 5px;cursor:pointer}
.small-link:hover{text-decoration:underline}
.btn:disabled{cursor:not-allowed}
.btn.danger{color:white;background:#bc3326}
.log-line,.file-line,.event{padding:13px 0;border-bottom:1px solid #e7ecf4;font-size:14px}
.log-line:last-child,.file-line:last-child,.event:last-child{border-bottom:0}
.file-line{margin:0;cursor:pointer;flex-wrap:nowrap}
.log-line .grow,.file-line .grow,.event .grow,.path{overflow-wrap:anywhere;min-width:120px}
.log-line .small,.file-line .small,.event .small,.notice{line-height:1.7;color:#596b85}
.log-line .small,.file-line .small{margin-top:5px}
.log-line .err{margin-top:5px}
.metrics{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;margin-bottom:14px}
.metrics div{background:#fff;border:1px solid #dfe7f3;border-radius:12px;padding:15px 16px;font-size:13px;color:#5b6c83}
.metrics b{display:block;color:#1e3452;font-size:20px;line-height:1.4;margin-top:4px;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
.pager{display:flex;gap:12px;justify-content:center;align-items:center;margin:10px auto}
.notice{padding:10px 12px;border-radius:9px;background:#f0f5fc;font-size:13px;margin-bottom:12px;overflow-wrap:anywhere}
.notice.warn{background:#fff6e6;color:#884111}
.notice.good{background:#edf8f3;color:#146849}
.path{font-size:15px;font-weight:600}
.chart{display:flex;align-items:flex-end;gap:4px;height:105px;border-bottom:1px solid #dce4ed;margin:16px 0 8px;background:repeating-linear-gradient(to top,#eaf0f9 0 1px,transparent 1px 33.33%)}
.chart span{display:block;flex:1;max-width:48px;min-width:2px;background:#558fee;border-radius:4px 4px 0 0}
.chart span:hover,.chart span:focus{background:#1758ba}
.empty{text-align:center;padding:24px 6px;color:#627693;font-size:14px;line-height:1.8}
#scanBox .toolbar{position:sticky;top:0;background:#fff;z-index:1;padding:8px 0;border-bottom:1px solid #e4eaf1}
@media(max-width:700px){
 .metrics{grid-template-columns:repeat(2,minmax(0,1fr));gap:7px}
 .metrics div{padding:11px}.metrics b{font-size:17px}
 .quality-row .small{flex-basis:100%}.quality-row select{flex:1}
 .log-line,.event{gap:6px 10px}.log-line .grow{flex-basis:65%}.event .grow{flex-basis:100%}
 .event .small{font-size:11px}.file-line{gap:8px}.file-line .grow{min-width:0}.file-line .tag{white-space:normal}
 .tools input[type=search]{flex-basis:100%}.tools .btn{flex:1 1 auto}
 .nav{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:4px}.nav button{text-align:center;padding:9px 4px;font-size:14px}
 .btn.log-btn{flex:1 1 23%}
}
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
const pages=[['parse','链接解析'],['tasks','下载任务'],['history','历史记录'],['logs','下载日志'],['residue','残留文件'],['settings','设置']];
function fmt(n){if(!n)return '0 B';const u=['B','KB','MB','GB','TB'];let i=0;while(n>=1024&&i<4){n/=1024;i++}return n.toFixed(i?1:0)+' '+u[i]}
function esc(s){return String(s||'').replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]))}
async function api(p,opt){const r=await fetch(BASE+p,opt);const d=await r.json().catch(()=>({}));if(!r.ok)throw new Error(d.error||('HTTP '+r.status));return d}
function nav(){$('#nav').innerHTML=pages.map(p=>'<button class="'+(page===p[0]?'on':'')+'" onclick="go(\''+p[0]+'\')">'+p[1]+'</button>').join('')}
function go(p,message='',taskID=''){
 cancelParse();stopThumbs();logSeq++;scanSeq++;
 if(p!=='residue'){scanData=null;scanSel.clear();}
 if(p==='logs')logID=taskID;
 page=p;taskSig='';taskVersion='';startResult=message;nav();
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
  if(page==='parse')renderParse();
  else if(page==='tasks'||page==='history')await renderTasks();
  else if(page==='logs')renderLogs();
  else if(page==='residue')renderResidue();
  else renderSettings();
 }catch(e){
  $('#main').innerHTML='<h1>加载失败</h1><div class="card">'+(page==='tasks'&&startResult?'<p>'+esc(startResult)+'</p>':'')+'<div class="err">'+esc(e.message)+'</div><div class="row" style="margin-top:12px"><button class="btn" onclick="settings=null;render()">重试</button></div></div>';
 }
}
let submitting=null,downloadError='',thumbQueue=null;
const qualityNames={auto:'允许转码',prefer:'原画优先',original:'仅原画'};
const qualityHints={
 auto:'延续旧版规则。超过约 1.8 GB 或大小未知的视频优先用转码版，其他视频优先原画。',
 prefer:'优先下载原画。没有原画或原画直链连续两次拒绝访问时，允许改用转码版。',
 original:'没有可用原画时会提示失败并保留断点，不下载转码版。'
};
function qualityPicker(value,forBatch){
 const mode=qualityNames[value]?value:'auto',id=forBatch?'batchQuality':'quality';
 return '<div class="quality-row"><label for="'+id+'">'+(forBatch?'本批视频画质':'默认视频画质')+'</label>'
  +'<select id="'+id+'" onchange="changeQuality(this)">'+Object.entries(qualityNames).map(([k,name])=>'<option value="'+k+'" '+(mode===k?'selected':'')+'>'+name+'</option>').join('')+'</select>'
  +'<span class="small" id="'+id+'Hint">'+qualityHints[mode]+(forBatch?' 实际版本会显示在任务中。':' 只影响新提交的视频。')+'</span></div>';
}
function predictedLabel(mode,large){
 return mode==='original'?'仅原画':mode==='prefer'?'原画优先':large?'预计转码':'优先原画';
}
function changeQuality(el){
 const batch=el.id==='batchQuality';
 $('#'+el.id+'Hint').textContent=qualityHints[el.value]+(batch?' 实际版本会显示在任务中。':' 只影响新提交的视频。');
 if(batch&&parsed){
  parsed.quality=el.value;
  updateSelection();
  for(const tag of document.querySelectorAll('[data-large]')){
   tag.textContent=predictedLabel(el.value,tag.dataset.large==='1');
   tag.className='tag '+(tag.textContent==='预计转码'?'transcoded':'direct');
  }
 }
}
function variantLabel(t){
 if(!t.resolved&&t.status!=='completed'&&t.quality)return qualityNames[t.quality]||'';
 if(t.transcoded)return /\.(png|jpe?g|webp|gif|bmp|heic|heif|avif|tiff?|svg)$/i.test(t.name||t.path||'')?'预览大图':'转码版';
 return t.quality?'原画':'';
}
function variantTag(t){
 const label=variantLabel(t);
 return label?' <span class="tag '+(t.transcoded&&t.resolved?'transcoded':'direct')+'">'+label+'</span>':'';
}
function renderParse(){
 stopThumbs();
 let h='<h1>链接解析</h1><div class="hint">粘贴 PikPak 分享链接，勾选文件直接下载到 NAS。视频免账号免转存；非视频需在设置里配可选账号。列表每行直接显示图片缩略图/视频封面，点缩略图看大图。</div>';
 h+='<div class="card"><div class="row parse-row"><div class="grow url-wrap"><input id="url" placeholder="https://mypikpak.com/s/xxxx" value="'+esc(lastUrl)+'" inputmode="url" autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false" oninput="onUrlInput(this)" onpaste="onPasteText(event)" onkeydown="if(event.key===\'Enter\')doParse()"></div><button class="btn ghost" id="pasteBtn" onclick="pasteLink()">粘贴</button><div class="pwd-wrap" style="width:130px"><input id="pwd" placeholder="提取码(可选)" value="'+esc(lastPwd)+'" oninput="onPwdInput(this)" onkeydown="if(event.key===\'Enter\')doParse()"></div><button class="btn" id="parseBtn" onclick="doParse()">解析</button></div><div class="phint" id="phint"></div><div class="err" id="perr"></div></div>';
 if(parsed){
  if(parsed.backfilled>0)h+='<div id="backfilled" class="card" style="border-color:#9fd3a8;background:#f0faf2">已为 '+parsed.backfilled+' 个旧任务回填提取码，可直接到「下载任务」批量重试，无需重新勾选下载。</div>';
  const mode=parsed.quality||settings.quality||'auto';
  const hasVideo=parsed.items.some(i=>i.media==='video'||i.status==='direct'||i.status==='transcoded');
  h+='<fieldset class="card" id="fileList">'+(hasVideo?qualityPicker(mode,true):'')+'<div class="row"><b>文件列表</b><span class="small">共 '+parsed.items.filter(i=>!i.isFolder).length+' 个文件</span><span class="grow"></span><button class="btn ghost" onclick="selAll(true)">全选可下</button><button class="btn ghost" onclick="selAll(false)">取消全选</button></div>';
  for(const i of parsed.items){
   const dis=i.isFolder||(i.status==='need-account'&&!parsed.hasAccount);
   const video=i.status==='direct'||i.status==='transcoded',large=i.status==='transcoded'||!i.size;
   const label=video?predictedLabel(mode,large):{'need-account':'需账号','image':'大图直下','folder':'文件夹'}[i.status];
   // 每行直接展示缩略图：图片缩略图/视频封面都显示，点开大图；无图占位+小字说明
   let thumbHtml,note='';
   if(i.isFolder){thumbHtml='<div class="thumb-empty" title="文件夹">📁</div>';}
   else if(i.thumb){
    thumbHtml='<img class="thumb" loading="lazy" fetchpriority="low" data-src="'+esc(BASE+'api/thumb?u='+encodeURIComponent(i.thumb))+'" alt="" data-alt="'+esc(i.path)+'" title="点击看大图" data-id="'+esc(i.id)+'" onclick="openPreview(this.dataset.id)" onerror="thumbError(this)">';
    if(i.thumbKind==='thumbnail'&&i.media==='image')note=' · 可预览（点缩略图看大图）';
    else if(i.thumbKind==='thumbnail'&&i.media==='video')note=' · 视频封面（点缩略图看大图）';
    else if(i.thumbKind==='thumbnail')note=' · 点缩略图看大图';
    else if(i.media==='image'||i.media==='video')note=' · 无预览图（仅文件图标）';
   }else{thumbHtml='<div class="thumb-empty">无图</div>';note=' · 无预览图';}
   h+='<div class="item"><input type="checkbox" class="fileCheck" value="'+esc(i.id)+'" style="width:auto" '+(checked.has(i.id)?'checked':'')+(dis?' disabled':'')+' onchange="toggle(this.value,this.checked)">'+thumbHtml+'<div class="grow"><div>'+esc(i.path)+'</div><div class="small">'+(i.isFolder?'':fmt(i.size))+note+(i.status==='need-account'&&!parsed.hasAccount?' · 未配账号不可下':'')+(i.status==='image'?' · 预览大图，非原图（原图需账号）':'')+'</div></div><span class="tag '+(video?(label==='预计转码'?'transcoded':'direct'):i.status)+'"'+(video?' data-large="'+(large?1:0)+'"':'')+'>'+label+'</span></div>';
  }
  h+='<div class="row download-row"><span id="downloadCount"></span><span class="grow small" id="downloadStatus" role="status"></span><button class="btn" id="downloadBtn" onclick="startDl()">开始下载</button></div></fieldset>';
 }
 $('#main').innerHTML=h;
 if(parsed){updateSelection();loadThumbs();}
}
// 勾选时保留列表和已加载的封面，只更新统计与按钮。
function updateSelection(){
 let count=0,total=0,video=false;
 for(const i of parsed.items)if(checked.has(i.id)){
  count++;total+=i.size;
  if(i.status==='direct'||i.status==='transcoded')video=true;
 }
 const mode=parsed.quality||settings.quality||'auto';
 $('#downloadCount').textContent='已选 '+count+' 个 · '+fmt(total)+(video?' · '+qualityNames[mode]:'');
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
  const d=await api('api/tasks',{method:'POST',priority:'high',signal:controller.signal,headers:{'Content-Type':'application/json'},body:JSON.stringify({quality:share.quality||settings.quality||'auto',shareId:share.shareId,passToken:share.passToken,passCode:share.passCode||'',source:share.source,items})});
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
let taskSig='',taskVersion='',startResult='',taskLoad=0,taskApplied=0;const taskSel=new Set(),taskByID=new Map();
function canCancel(t){return t.status!=='completed'&&t.status!=='cancelled';}
function taskButtons(t){
 let h='';
 if(t.status==='downloading'||t.status==='queued')h+='<button class="btn ghost" onclick="act(this,\''+t.id+'\',\'pause\')">暂停</button>';
 if(t.status==='paused'||t.status==='failed'||t.status==='cancelled')h+='<button class="btn ghost" onclick="act(this,\''+t.id+'\',\'retry\')">继续/重试</button>';
 if(canCancel(t))h+='<button class="btn red" onclick="act(this,\''+t.id+'\',\'cancel\')">取消</button>';
 h+='<button class="btn ghost log-btn" data-task="'+esc(t.id)+'" onclick="openTaskLog(this.dataset.task)">日志</button>';
 h+='<button class="btn ghost" onclick="act(this,\''+t.id+'\',\'delete\')">删除记录</button>';
 return h;
}
function taskMeta(t){
 const pct=t.size?Math.min(100,Math.round(t.done*100/t.size)):0;
 const eta=t.speed>0&&t.size>t.done?' · 剩 '+Math.ceil((t.size-t.done)/t.speed/60)+' 分钟':'';
 const st={'downloading':'下载中','queued':'排队','paused':'已暂停','completed':'已完成','failed':'失败','cancelled':'已取消'}[t.status]||t.status;
 return {pct:pct,text:st+' · '+pct+'% · '+fmt(t.done)+' / '+fmt(t.size)+(t.speed?' · '+fmt(t.speed)+'/s'+eta:'')+(t.note?' · '+t.note:'')};
}
function updateProgress(t){
 const m=taskMeta(t);
 const meta=document.querySelector('[data-meta="'+t.id+'"]');
 const bar=document.querySelector('[data-bar="'+t.id+'"]');
 if(meta)meta.textContent=m.text;
 if(bar)bar.style.width=m.pct+'%';
}
async function renderTasks(){
 const view=page;
 if(view!=='tasks'&&view!=='history')return;
 const seq=++taskLoad,version=taskSig&&$('#taskList')?taskVersion:'';
 const d=await api('api/tasks'+(version?'?version='+encodeURIComponent(version):''));
 if(page!==view||seq<taskApplied)return;
 taskApplied=seq;
 if(version&&d.version===version&&'progress' in d){
  if(taskVersion!==version)return;
  for(const p of d.progress||[]){
   const task=taskByID.get(p.id);
   if(task){Object.assign(task,p);if(view==='tasks')updateProgress(task);}
  }
  return;
 }
 taskVersion=d.version||'';tasks=d.tasks||[];taskByID.clear();
 for(const t of tasks)taskByID.set(t.id,t);
 if(taskSel.size){
  const existing=new Set(tasks.map(t=>t.id));
  for(const id of taskSel)if(!existing.has(id))taskSel.delete(id);
 }
 const list=page==='history'?tasks.filter(t=>t.status==='completed'):tasks;
 // 结构签名（任务集合+状态+错误）不变时只增量更新进度文本/进度条，
 // 不替换 DOM 节点，轮询不会吞掉手机点击
 const sig=page+'|'+list.map(t=>[t.id,t.status,t.error,t.savedAs,t.transcoded,t.resolved,t.quality].join(':')).join(',');
 if(sig===taskSig&&$('#taskList')){
  for(const t of list)if(t.status==='downloading')updateProgress(t);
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
  h+='<div class="item">'+(page==='tasks'?'<input type="checkbox" class="tsel" '+(taskSel.has(t.id)?'checked ':'')+'onchange="toggleSel(\''+t.id+'\',this.checked)">':'')+'<div class="grow"><div>'+esc(t.savedAs||t.path)+variantTag(t)+'</div><div class="small" data-meta="'+t.id+'">'+esc(m.text)+'</div>'+(t.error?'<div class="err">'+esc(t.error)+'</div>':'')+'<div class="bar"><i data-bar="'+t.id+'" style="width:'+m.pct+'%"></i></div></div>'+taskButtons(t)+'</div>';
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
function clockText(sec){
 return new Date(sec*1000).toLocaleString('zh-CN',{hour12:false});
}
function metrics(entries){
 return '<div class="metrics">'+entries.map(([key,v])=>'<div>'+key+'<b>'+esc(String(v))+'</b></div>').join('')+'</div>';
}
function pager(current,count,size,action){
 if(count<=size)return '';
 const pages=Math.ceil(count/size);
 return '<div class="pager"><button class="btn ghost" '+(current<=1?'disabled':'')+' onclick="'+action+'('+(current-1)+')">上一页</button>'
  +'<span class="small">'+current+' / '+pages+'</span><button class="btn ghost" '+(current>=pages?'disabled':'')+' onclick="'+action+'('+(current+1)+')">下一页</button></div>';
}
let logSeq=0,logID='',logQuery='',logPage=1,logFailed=false,logLive=false;
const statusLabel={queued:'排队',downloading:'下载中',completed:'已完成',failed:'失败',paused:'已暂停',cancelled:'已取消'};
const eventLabel={start:'启动',retry:'重试',link:'版本',refresh:'换链',auth:'凭据',completed:'完成',failed:'失败',pause:'暂停',cancel:'取消'};
function openTaskLog(id){go('logs','',id);}
function logsURL(exportFile){
 const opt=logID?'id='+encodeURIComponent(logID):'page='+logPage+'&q='+encodeURIComponent(logQuery)+'&failed='+(logFailed?'1':'0');
 return 'api/logs?'+opt+(exportFile?'&export=1':'');
}
function searchLog(){
 logQuery=$('#logQuery').value.trim();logFailed=$('#logFailed').checked;
 showLogPage(1);
}
function showLogPage(n){logPage=n;loadLogs();}
function renderLogs(){
 logLive=false;
 const nav=logID?'<button class="btn ghost" onclick="go(\'logs\')">返回日志列表</button>':
  '<input type="search" placeholder="搜索文件名或相对路径" aria-label="搜索日志" id="logQuery" value="'+esc(logQuery)+'" onkeydown="if(event.key===\'Enter\')searchLog()">'
  +'<label><input type="checkbox" id="logFailed" '+(logFailed?'checked':'')+' onchange="searchLog()">只看失败</label>'
  +'<button class="btn" onclick="searchLog()">查询</button>';
 $('#main').innerHTML='<h1>下载日志</h1><div class="hint">记录任务的失败原因、换链和速度变化。导出会隐藏文件名、目录、链接和凭据。</div>'
  +'<div class="tools">'+nav+'<button class="btn ghost" onclick="loadLogs()">刷新</button><a class="small-link" id="exportLogs" download="pikporter-diagnostics.json">导出脱敏日志</a></div><div id="logsBody"></div>';
 loadLogs();
}
async function loadLogs(silent=false){
 const el=$('#logsBody');if(!el||page!=='logs')return;
 const seq=++logSeq;
 if(!silent)el.innerHTML='<div class="card empty" role="status">正在读取日志…</div>';
 try{
  const d=await api(logsURL(false));
  if(page!=='logs'||seq!==logSeq||el!==$('#logsBody'))return;
  $('#exportLogs').href=BASE+logsURL(true);
  if(logID){
   logLive=['queued','downloading'].includes(d.tasks[0].status);
   el.innerHTML=logDetails(d.tasks[0]);return;
  }
  if(logPage>1&&!d.tasks.length){showLogPage(Math.max(1,Math.ceil(d.total/d.pageSize)));return;}
  const rows=d.tasks.map(t=>'<div class="log-line"><div class="grow"><div class="path">'+esc(t.name)+variantTag(t)+'</div>'
   +'<div class="small">'+esc(statusLabel[t.status])+' · 启动 '+(t.starts||0)+' 次 · 换链 '+(t.refreshes||0)+' 次 · 峰值 '+(t.peak?fmt(t.peak)+'/s':'—')+'</div>'
   +(t.reason?'<div class="err">'+esc(t.reason)+'</div>':'')+'</div>'
   +'<button class="btn ghost" data-task="'+esc(t.id)+'" onclick="openTaskLog(this.dataset.task)">查看详情</button></div>').join('');
  el.innerHTML='<div class="card"><div class="small">共 '+d.total+' 条任务记录 · 日志随任务记录一同保留</div>'
   +(rows||'<div class="empty">没有匹配的任务日志</div>')+'</div>'+pager(d.page,d.total,d.pageSize,'showLogPage');
 }catch(e){if(page==='logs'&&seq===logSeq){logLive=false;el.innerHTML='<div class="card err">'+esc(e.message)+'</div>';}}
}
function logDetails(t){
 const samples=t.samples||[],events=t.events||[];
 const peak=Math.max(1,...samples.map(s=>s.speed));
 let chart='<div class="empty">有下载数据后显示采样速度</div>';
 if(samples.length){
  chart='<div class="chart">'+samples.map(s=>{
   const desc=clockText(s.at)+' · '+fmt(s.speed)+'/s';
   return '<span tabindex="0" title="'+esc(desc)+'" aria-label="'+esc(desc)+'" style="height:'+Math.max(2,s.speed/peak*100)+'%"></span>';
  }).join('')+'</div><div class="row small"><span class="grow">'+clockText(samples[0].at)+'</span>'
   +'<span>最近 '+fmt(samples[samples.length-1].speed)+'/s · '+clockText(samples[samples.length-1].at)+'</span></div>';
 }
 const timeline=events.slice().reverse().map(e=>'<div class="event"><time class="small">'+clockText(e.at)+'</time><span class="tag '+(e.kind==='failed'?'transcoded':'image')+'">'+esc(eventLabel[e.kind]||'记录')+'</span><div class="grow">'+esc(e.message)+'</div><span class="small">'+fmt(e.done)+'</span></div>').join('');
 return '<div class="card"><div class="path">'+esc(t.name)+variantTag(t)+'</div><div class="small" style="margin-top:6px">'+esc(statusLabel[t.status])+' · '+fmt(t.done)+' / '+fmt(t.size)+(t.quality&&t.resolved?' · '+esc(qualityNames[t.quality]):'')+(logLive?' · 自动刷新':'')+'</div></div>'
  +(t.reason?'<div class="notice warn">'+esc(t.reason)+'</div>':'')
  +metrics([['启动次数',t.starts||0],['换链次数',t.refreshes||0],['当前速度',t.speed?fmt(t.speed)+'/s':'—'],['峰值速度',t.peak?fmt(t.peak)+'/s':'—']])
  +'<div class="card"><b>速度变化</b> <span class="small">最近 36 个采样点</span>'+chart+'</div>'
  +'<div class="card"><b>任务事件</b> <span class="small">最近 32 条 · 最新在前</span>'+(timeline||'<div class="empty">暂无事件。升级前的任务从下次启动时开始记录。</div>')+'</div>';
}
let scanSeq=0,scanData=null,scanPage=1,scanUnknown=false;
const scanSel=new Set(),scanPageSize=40;
function renderResidue(){
 scanData=null;scanSel.clear();scanUnknown=false;
 $('#main').innerHTML='<h1>残留文件</h1><div class="hint">仅扫描当前保存目录。跳过符号链接、隐藏目录和任务关联文件。清理会永久删除所选文件。</div>'
  +'<div class="card"><div class="tools" style="margin:0"><div class="grow path" id="scanDir">'+esc(settings.saveDir||'请先在设置中选择保存目录')+'</div>'
  +'<button class="btn" id="scanBtn" '+(settings.saveDir?'':'disabled')+' onclick="scanFiles()">扫描目录</button></div></div>'
  +'<div id="scanStatus" role="status"></div><div id="scanBox"></div>';
}
function scanNotice(message,style=''){
 $('#scanStatus').innerHTML=message?'<div class="notice '+style+'">'+esc(message)+'</div>':'';
}
async function scanFiles(result=''){
 const seq=++scanSeq,btn=$('#scanBtn');
 scanData=null;scanSel.clear();scanPage=1;scanUnknown=false;
 btn.disabled=true;$('#scanBox').innerHTML='';
 scanNotice(result+' 正在扫描目录…');
 try{
  const d=await api('api/residue/scan',{method:'POST'});
  if(page!=='residue'||seq!==scanSeq)return;
  scanData=d;
  $('#scanDir').textContent=d.dir;
  const warning=(d.truncated?'结果达到上限，本次仅列出前 '+d.items.length+' 项。':'')+(d.unreadable?'有 '+d.unreadable+' 处无法读取。':'');
  scanNotice(result+warning,warning?'warn':'good');
  renderScan(1);
 }catch(e){if(page==='residue'&&seq===scanSeq)scanNotice(result+' 扫描失败，'+e.message,'warn');}
 finally{btn.disabled=false;btn.textContent='重新扫描';}
}
function renderScan(n){
 const d=scanData;if(!d)return;
 scanPage=n;
 const unknown=d.items.filter(f=>f.unknown).length,items=d.items.filter(f=>scanUnknown||!f.unknown);
 const rows=items.slice((n-1)*scanPageSize,n*scanPageSize).map(f=>
  '<label class="file-line"><input type="checkbox" data-key="'+esc(f.id)+'" '+(scanSel.has(f.id)?'checked':'')+' onchange="toggleResidue(this.dataset.key,this.checked)">'
  +'<div class="grow"><div class="path">'+esc(f.path)+'</div><div class="small">'+fmt(f.size)+' · '+clockText(f.modified)+'</div></div>'
  +'<span class="tag '+(f.unknown?'transcoded':'image')+'">'+esc(f.kind)+'</span></label>').join('');
 $('#scanBox').innerHTML=metrics([['候选文件',d.items.length],['候选总大小',fmt(d.bytes)],['任务保护',d.protected],['来源待核对',unknown]])
  +'<div class="card"><div class="tools"><div class="small grow">文件类型按名称识别，请核对用途。扫描结果 10 分钟内有效。</div>'
  +(unknown?'<label><input type="checkbox" '+(scanUnknown?'checked':'')+' onchange="toggleUnknown(this.checked)">显示普通 .part / .bak</label>':'')+'</div>'
  +(scanUnknown?'<div class="notice warn">普通文件可能属于其他应用。请逐项确认文件已经不再使用。</div>':'')
  +'<div class="toolbar"><button class="btn ghost" onclick="selectParts()">选中本页任务断点及备份</button>'
  +'<button class="small-link" onclick="scanSel.clear();renderScan(scanPage)">清空选择</button>'
  +'<div class="small grow" id="scanCount"></div><button id="cleanBtn" class="btn danger" disabled onclick="cleanFiles()">清理所选</button></div>'
  +(rows||'<div class="empty">'+(unknown?'没有匹配任务命名规则的残留文件，可展开普通文件核对。':'未发现可清理的残留文件')+'</div>')+'</div>'
  +pager(n,items.length,scanPageSize,'renderScan');
 updateScan();
}
function toggleUnknown(show){
 scanUnknown=show;
 if(!show)for(const f of scanData.items)if(f.unknown)scanSel.delete(f.id);
 renderScan(1);
}
function selectParts(){
 const visible=scanData.items.filter(f=>scanUnknown||!f.unknown);
 for(const f of visible.slice((scanPage-1)*scanPageSize,scanPage*scanPageSize))if(!f.unknown)scanSel.add(f.id);
 renderScan(scanPage);
}
function toggleResidue(id,checked){
 if(checked)scanSel.add(id);else scanSel.delete(id);
 updateScan();
}
function updateScan(){
 const bytes=scanData.items.reduce((sum,f)=>sum+(scanSel.has(f.id)?f.size:0),0);
 $('#scanCount').textContent='已选 '+scanSel.size+' 个 · '+fmt(bytes);
 $('#cleanBtn').disabled=!scanSel.size;
}
async function cleanFiles(){
 const d=scanData;
 if(!d||!scanSel.size)return;
 const files=d.items.filter(f=>scanSel.has(f.id)),unknown=files.filter(f=>f.unknown);
 if(unknown.length&&!confirm('其中 '+unknown.length+' 个普通文件可能属于其他应用。已逐项核对并确认不再使用？'))return;
 const size=fmt(files.reduce((sum,f)=>sum+f.size,0));
 if(!confirm('永久删除所选 '+files.length+' 个文件（'+size+'）？\n保存目录 '+d.dir+'\n删除后无法恢复。'))return;
 const seq=++scanSeq,btn=$('#scanBtn');
 btn.disabled=true;scanData=null;$('#scanBox').innerHTML='';scanNotice('正在复核并清理所选文件…');
 try{
  const res=await api('api/residue/clean',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({scan:d.id,ids:files.map(f=>f.id),confirm:true,includeUnknown:unknown.length>0})});
  if(seq!==scanSeq||page!=='residue')return;
  await scanFiles('已清理 '+res.removed+' 个文件（'+fmt(res.bytes)+'）。'+(res.skipped?'跳过 '+res.skipped+' 个发生变化、受保护或无法删除的文件。':''));
 }catch(e){
  if(seq===scanSeq&&page==='residue'){btn.disabled=false;scanNotice(e.message+'，请重新扫描核对。','warn');}
 }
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
 +'<div style="margin-top:16px">'+qualityPicker(settings.quality,false)+'</div>'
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
 try{await api('api/settings',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({quality:$('#quality').value,saveDir:$('#saveDir').value,concurrency:+$('#conc').value,proxy:$('#proxy').value,account:$('#account').value,password:$('#password').value})});
 settings=null;await loadSettings();$('#smsg').textContent='已保存';}catch(e){$('#smsg').textContent=e.message}
}
const q=new URLSearchParams(location.search);if(pages.some(p=>p[0]===q.get('page')))page=q.get('page');
nav();render().then(()=>{if(q.get('picker'))openDirPicker();});
setInterval(()=>{if(!document.hidden&&(page==='tasks'||page==='history'))renderTasks().catch(()=>{})},2000);
setInterval(()=>{if(!document.hidden&&page==='logs'&&logID&&logLive)loadLogs(true)},5000);
</script></body></html>`
