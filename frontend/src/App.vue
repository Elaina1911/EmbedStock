<script setup lang="ts">
import {ref,onMounted,onUnmounted,watch,computed,nextTick} from 'vue'
import {Boxes,Package,Search,Plus,Pencil,ArrowRightLeft,Moon,Sun,X,MapPin,Download} from 'lucide-vue-next'
const panel=ref(''),page=ref('items'),category=ref(''),dark=ref(localStorage.getItem('theme')==='dark')
const searchInput=ref<HTMLInputElement|null>(null)
const drawer=ref<HTMLElement|null>(null)
const sortKey=ref<'name'|'category'|'code'|'quantity'>('name'), descending=ref(false)
let previousFocus:HTMLElement|null=null
function sortBy(key:typeof sortKey.value){if(sortKey.value===key)descending.value=!descending.value;else{sortKey.value=key;descending.value=false}}
function sortMark(key:typeof sortKey.value){return sortKey.value===key?(descending.value?' ↓':' ↑'):''}
function toggleTheme(){dark.value=!dark.value;localStorage.setItem('theme',dark.value?'dark':'light')}
function keydown(e:KeyboardEvent){if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='k'){e.preventDefault();page.value='items';requestAnimationFrame(()=>searchInput.value?.focus())}if(e.key==='Escape')panel.value='';if(e.key==='Tab'&&panel.value&&drawer.value){const nodes=Array.from(drawer.value.querySelectorAll<HTMLElement>('button:not(:disabled),input:not(:disabled),select:not(:disabled),textarea:not(:disabled),[tabindex="0"]')).filter(x=>x.getClientRects().length>0);const first=nodes[0],last=nodes[nodes.length-1];if(e.shiftKey&&document.activeElement===first){e.preventDefault();last?.focus()}else if(!e.shiftKey&&document.activeElement===last){e.preventDefault();first?.focus()}}}
type Location={id:number;code:string;name:string;notes:string;parent_id:number|null}
type Stock={id:number;name:string;model:string;code:string;location_id:number;quantity:number|null;mode:string;category:string;tags:string;specs:string;notes:string;unit:string}
const locations=ref<Location[]>([]), rows=ref<Stock[]>([])
const selected=ref<Set<string>>(new Set())
const query=ref(''), filter=ref(''), code=ref(''), boxName=ref(''), names=ref(''), target=ref<number|null>(null)
const error=ref(''), notice=ref(''), busy=ref(false)
const moving=ref<Stock|null>(null), destination=ref<number|null>(null), moveAmount=ref<number|null>(null)
const editing=ref<Stock|null>(null)
const boxEdit=ref<Location|null>(null)
const categories=computed(()=>[...new Set(rows.value.map(s=>s.category).filter(Boolean))].sort())
const visible=computed(()=>rows.value.filter(s=>!category.value||s.category===category.value).sort((a,b)=>{
 const key=sortKey.value
 const result=key==='quantity'?(a.quantity??-1)-(b.quantity??-1):String(a[key]).localeCompare(String(b[key]),'zh-CN',{numeric:true})
 return descending.value?-result:result
}))
watch(panel,async(value,old)=>{if(value){if(!old)previousFocus=document.activeElement as HTMLElement;await nextTick();drawer.value?.querySelector<HTMLElement>('input,textarea,select,button')?.focus()}else{await nextTick();previousFocus?.focus();previousFocus=null}})
function rowKey(s:Stock){return s.id+':'+s.location_id}
function toggleRow(s:Stock){const next=new Set(selected.value);const key=rowKey(s);if(next.has(key))next.delete(key);else next.add(key);selected.value=next}
function toggleAll(){selected.value=selected.value.size===visible.value.length?new Set():new Set(visible.value.map(rowKey))}
function exportSelected(){const list=visible.value.filter(s=>selected.value.has(rowKey(s)));const cell=(v:unknown)=>{let s=String(v??'');if(/^[=+@\-\t\r]/.test(s))s="'"+s;return '"'+s.replaceAll('"','""')+'"'};const csv=[['名称','型号','分类','位置','数量','数量模式','单位'],...list.map(s=>[s.name,s.model,s.category,s.code,s.quantity,s.mode,s.unit])].map(row=>row.map(cell).join(',')).join('\r\n');const url=URL.createObjectURL(new Blob(['\uFEFF',csv],{type:'text/csv;charset=utf-8'}));const a=document.createElement('a');a.href=url;a.download='EmbedStock-selection.csv';a.click();setTimeout(()=>URL.revokeObjectURL(url),1000)}
watch([query,filter,category],()=>{selected.value=new Set()})
function browse(id=''){filter.value=id;category.value='';page.value='items'}
const aiData=ref<unknown>(null), aiChanges=ref<{id:number;name:string;field:string;value:string}[]>([])
const aiReady=ref(false)
async function previewAI(e:Event){const file=(e.target as HTMLInputElement).files?.[0];aiReady.value=false;aiData.value=null;aiChanges.value=[];if(!file)return;await run(async()=>{const data=JSON.parse(await file.text());const result=await api('ai/import',data);aiData.value=data;aiChanges.value=result.changes;aiReady.value=true})}
function applyAI(){return run(async()=>{if(!aiReady.value)return;const result=await api('ai/import?apply=1',aiData.value);aiReady.value=false;aiData.value=null;aiChanges.value=[];await search();notice.value='已补充 '+result.changes.length+' 个字段'})}
let sequence=0
async function api(path:string,body?:unknown,method='POST'){
 const r=await fetch('/api/'+path,body===undefined?{method:method==='POST'?'GET':method}:{method,headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})
 const data=await r.json()
 if(!r.ok)throw new Error(data.error||'请求失败')
 return data
}
async function search(){
 const current=++sequence
 try{const data=await api('search?'+new URLSearchParams({q:query.value,location:filter.value}));if(current===sequence)rows.value=data}
 catch(e){if(current===sequence)error.value=String(e)}
}
async function load(){locations.value=await api('locations');if(target.value===null)target.value=locations.value[0]?.id??null;await search()}
async function run(fn:()=>Promise<void>){
 if(busy.value)return
 busy.value=true;error.value='';notice.value=''
 try{await fn()}catch(e){error.value=String(e)}finally{busy.value=false}
}
function addBox(){return run(async()=>{const result=await api('locations',{code:code.value,name:boxName.value});code.value='';boxName.value='';target.value=result.id;await load();panel.value='';notice.value='收纳盒已创建'})}
function addItems(){return run(async()=>{const result=await api('batch',{location_id:target.value,names:names.value.split('\n')});names.value='';await search();panel.value='';notice.value='已录入 '+result.count+' 项'})}
function move(){return run(async()=>{if(!moving.value)return;await api('move',{item_id:moving.value.id,from:moving.value.location_id,to:destination.value,amount:moveAmount.value===null||String(moveAmount.value)===''?null:moveAmount.value});moving.value=null;await search();panel.value='';notice.value='转移成功'})}
function saveItem(){return run(async()=>{const s=editing.value;if(!s)return;await api('items/'+s.id,{name:s.name,model:s.model,category:s.category,tags:s.tags,specs:s.specs,notes:s.notes,unit:s.unit},'PUT');await search();notice.value='物品资料已保存'})}
function saveQuantity(){return run(async()=>{const s=editing.value;if(!s)return;await api('stock',{item_id:s.id,location_id:s.location_id,mode:s.mode,quantity:s.mode==='presence'?null:s.quantity},'PUT');await search();notice.value='库存数量已保存'})}
function removeStock(){const s=editing.value;if(!s||!window.confirm('确认移除此位置的库存？'))return;return run(async()=>{await api('stock/'+s.id+'/'+s.location_id,undefined,'DELETE');editing.value=null;await search();panel.value='';notice.value='库存已移除'})}
function saveBox(){return run(async()=>{const b=boxEdit.value;if(!b)return;await api('locations/'+b.id,{code:b.code,name:b.name,notes:b.notes,parent_id:b.parent_id},'PUT');boxEdit.value=null;await load();panel.value='';notice.value='收纳盒已更新'})}
function deleteBox(){const b=boxEdit.value;if(!b||!window.confirm('确认删除空收纳盒？'))return;return run(async()=>{await api('locations/'+b.id,undefined,'DELETE');if(target.value===b.id)target.value=null;if(filter.value===String(b.id))filter.value='';boxEdit.value=null;await load();panel.value='';notice.value='收纳盒已删除'})}
watch([query,filter],search)
onMounted(()=>{run(load);window.addEventListener('keydown',keydown)})
onUnmounted(()=>window.removeEventListener('keydown',keydown))
</script>
<template>
<div class="app" :class="{dark}">
<aside class="sidebar"><div class="brand"><Boxes :size="24"/><div><strong>EmbedStock</strong><small>个人器件工作空间</small></div></div>
<button class="nav" @click="browse();$nextTick(()=>searchInput?.focus())"><Search :size="16"/>快速搜索 <kbd>Ctrl K</kbd></button>
<div class="nav-label">工作空间</div><button class="nav" :class="{active:page==='items'&&!filter}" @click="browse()"><Package :size="17"/>全部物品</button><button class="nav" :class="{active:page==='boxes'}" @click="page='boxes'"><Boxes :size="17"/>收纳位置</button><button class="nav" @click="panel='add'"><Plus :size="17"/>快速录入</button>
<div class="nav-label">收纳盒 <button class="icon" aria-label="创建收纳盒" @click="panel='box'"><Plus :size="16"/></button></div><div class="box-nav"><button v-for="l in locations" :key="l.id" class="nav" :class="{active:page==='items'&&filter===String(l.id)}" @click="browse(String(l.id))"><MapPin :size="15"/>{{l.code}} {{l.name}}</button></div>
<button class="nav" :class="{active:page==='ai'}" @click="page='ai'">AI 协作</button><a class="nav backup-link" href="/api/backup"><Download :size="17"/>备份数据库</a><button class="nav theme" @click="toggleTheme"><Sun v-if="dark" :size="17"/><Moon v-else :size="17"/>{{dark?'浅色模式':'深色模式'}}</button></aside>
<main><header>工作空间 / {{page==='ai'?'AI 协作':page==='boxes'?'收纳位置':'全部物品'}}</header><div class="content"><div class="heading"><div><h1>{{page==='ai'?'AI 协作':page==='boxes'?'收纳位置':'全部物品'}}</h1><p>快速查找、定位和复用已有器件</p></div><button v-if="page!=='ai'" class="primary" @click="panel=page==='boxes'?'box':'add'"><Plus :size="17"/>{{page==='boxes'?'创建收纳盒':'添加物品'}}</button></div>
<p v-if="error" role="alert" class="error">{{error}}</p><p v-if="notice" role="status" class="feedback">{{notice}}</p>
<div v-if="page==='items'"><div class="toolbar"><div class="search"><Search :size="17"/><input ref="searchInput" v-model="query" placeholder="搜索名称、型号、标签或位置"></div><select v-model="category"><option value="">全部分类</option><option v-for="c in categories" :key="c">{{c}}</option></select><select v-model="filter"><option value="">全部位置</option><option v-for="l in locations" :key="l.id" :value="String(l.id)">{{l.code}} {{l.name}}</option></select></div>
<div v-if="selected.size" class="selection"><span>已选 {{selected.size}} 项</span><button @click="exportSelected">导出所选 CSV</button><button @click="selected=new Set()">取消选择</button></div><div class="table-wrap"><table><thead><tr><th class="check-cell"><input type="checkbox" aria-label="全选" :checked="visible.length>0&&selected.size===visible.length" @change="toggleAll"></th><th><button class="sort" @click="sortBy('name')">物品名称{{sortMark('name')}}</button></th><th><button class="sort" @click="sortBy('category')">分类{{sortMark('category')}}</button></th><th><button class="sort" @click="sortBy('code')">存放位置{{sortMark('code')}}</button></th><th><button class="sort" @click="sortBy('quantity')">数量{{sortMark('quantity')}}</button></th><th>操作</th></tr></thead><tbody><tr v-for="s in visible" :key="s.id+':'+s.location_id"><td class="check-cell"><input type="checkbox" aria-label="选择物品" :checked="selected.has(rowKey(s))" @change="toggleRow(s)"></td><td><button class="item-name" @click="editing={...s};panel='edit'"><Package :size="17"/><span>{{s.name}}<small v-if="s.model">{{s.model}}</small></span></button></td><td>{{s.category||'—'}}</td><td><button class="location" @click="browse(String(s.location_id))"><MapPin :size="13"/>{{s.code}}</button></td><td>{{s.quantity===null?'有库存':(s.mode==='estimated'?'约 ':'')+s.quantity}} {{s.quantity===null?'':s.unit}}</td><td><div class="actions"><button class="icon" aria-label="编辑" title="编辑" @click="editing={...s};panel='edit'"><Pencil :size="16"/></button><button class="icon" aria-label="转移" title="转移" @click="moving=s;destination=null;moveAmount=null;panel='move'"><ArrowRightLeft :size="16"/></button></div></td></tr></tbody></table><div v-if="!visible.length" class="empty"><Package :size="32"/><strong>没有匹配的物品</strong><p>调整搜索条件，或者录入新的器件。</p><button @click="panel='add'">添加物品</button></div></div><footer>共 {{visible.length}} 条库存位置记录</footer></div>
<div v-else-if="page==='ai'" class="ai-workspace"><article class="box-card"><h3>1. 导出 AI 任务包</h3><p>将 JSON 文件交给 AI，按照文件内说明补充器件资料。</p><a href="/api/ai/export">下载 JSON 任务包</a></article><article class="box-card"><h3>2. 导入处理结果</h3><p>仅填充空白字段，不修改库存和已有资料。</p><input type="file" accept=".json,application/json" :disabled="busy" @change="previewAI"></article><article v-if="aiReady" class="box-card"><h3>3. 确认 {{aiChanges.length}} 项字段补充</h3><table><thead><tr><th>物品</th><th>字段</th><th>新增内容</th></tr></thead><tbody><tr v-for="c in aiChanges" :key="c.id+':'+c.field"><td>{{c.name}}</td><td>{{c.field}}</td><td>{{c.value}}</td></tr></tbody></table><button :disabled="busy||!aiChanges.length" @click="applyAI">确认导入</button></article></div><div v-else class="box-grid"><article v-for="l in locations" :key="l.id" class="box-card"><Boxes :size="24"/><h3>{{l.code}}</h3><p>{{l.name||'未命名收纳盒'}}</p><small>{{l.notes}}</small><div class="actions"><button @click="browse(String(l.id))">查看物品</button><button class="icon" aria-label="编辑收纳盒" @click="boxEdit={...l};panel='boxEdit'"><Pencil :size="16"/></button></div></article></div></div></main>
<div v-if="panel" class="overlay" @click.self="panel=''"><section ref="drawer" class="drawer" role="dialog" aria-modal="true" aria-label="库存操作"><div class="drawer-head"><h2>{{panel==='add'?'快速录入':panel==='box'?'创建收纳盒':panel==='move'?'库存转移':panel==='edit'?'物品详情':'编辑收纳盒'}}</h2><button class="icon" aria-label="关闭" @click="panel=''"><X :size="20"/></button></div><p v-if="error" class="error">{{error}}</p><div v-if="panel==='add'"><form @submit.prevent="addItems"><label>放在哪里</label><select v-model="target" required><option :value="null" disabled>先创建收纳盒</option><option v-for="l in locations" :key="l.id" :value="l.id">{{l.code}} {{l.name}}</option></select><label>物品名称（每行一个）</label><textarea v-model="names" rows="5" placeholder="HPM5361&#10;STM32H723 开发板&#10;ICM42688 模块" required></textarea><button :disabled="busy||!target||!names.trim()">录入库存</button></form><button class="link" @click="panel='box'">没有收纳盒？创建一个</button></div><div v-if="panel==='box'"><form @submit.prevent="addBox"><input v-model="code" placeholder="编号，例如 A01" required><input v-model="boxName" placeholder="名称，例如 MCU 开发板"><button :disabled="busy||!code.trim()">创建收纳盒</button></form></div><div v-if="editing && panel==='edit'" class="editor"><h3>编辑物品</h3><form @submit.prevent="saveItem"><label>名称</label><input v-model="editing.name" required><label>型号</label><input v-model="editing.model"><label>分类</label><input v-model="editing.category"><label>标签</label><input v-model="editing.tags"><label>规格</label><input v-model="editing.specs"><label>备注</label><textarea v-model="editing.notes"></textarea><label>单位</label><input v-model="editing.unit"><button :disabled="busy">保存物品资料</button></form><form @submit.prevent="saveQuantity"><label>数量模式</label><select v-model="editing.mode"><option value="presence">仅记录存在</option><option value="exact">精确数量</option><option value="estimated">估算数量</option></select><input v-if="editing.mode!=='presence'" v-model.number="editing.quantity" type="number" min="1" step="1" required><button :disabled="busy">保存数量</button><button type="button" :disabled="busy" @click="removeStock">移除此位置库存</button><button type="button" @click="panel=''">关闭</button></form></div>
 <form v-if="moving && panel==='move'" @submit.prevent="move"><h3>转移 {{moving.name}}</h3><select v-model="destination" required><option :value="null" disabled>目标收纳盒</option><option v-for="l in locations.filter(x=>x.id!==moving?.location_id)" :key="l.id" :value="l.id">{{l.code}} {{l.name}}</option></select><label v-if="moving.quantity!==null">转移数量（留空表示全部）</label><input v-if="moving.quantity!==null" v-model.number="moveAmount" type="number" min="1" :max="moving.quantity" step="1" placeholder="全部"><button :disabled="busy||destination===null">确认转移</button><button type="button" @click="panel=''">取消</button></form>
 <div v-if="panel==='boxEdit'"><form v-if="boxEdit" @submit.prevent="saveBox"><h3>编辑收纳盒</h3><input v-model="boxEdit.code" required><input v-model="boxEdit.name"><textarea v-model="boxEdit.notes" placeholder="备注"></textarea><select v-model="boxEdit.parent_id"><option :value="null">无上级</option><option v-for="l in locations.filter(x=>x.id!==boxEdit?.id)" :key="l.id" :value="l.id">{{l.code}}</option></select><button :disabled="busy">保存</button><button type="button" :disabled="busy" @click="deleteBox">删除空盒</button><button type="button" @click="boxEdit=null">取消</button></form></div></section></div>
</div></template>
<style src="./workspace.css"></style>
