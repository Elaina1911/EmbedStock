<script setup lang="ts">
import {ref,onMounted,watch} from 'vue'
type Location={id:number;code:string;name:string;notes:string;parent_id:number|null}
type Stock={id:number;name:string;model:string;code:string;location_id:number;quantity:number|null;mode:string;category:string;tags:string;specs:string;notes:string;unit:string}
const locations=ref<Location[]>([]), rows=ref<Stock[]>([])
const query=ref(''), filter=ref(''), code=ref(''), boxName=ref(''), names=ref(''), target=ref<number|null>(null)
const error=ref(''), notice=ref(''), busy=ref(false)
const moving=ref<Stock|null>(null), destination=ref<number|null>(null)
const editing=ref<Stock|null>(null)
const boxEdit=ref<Location|null>(null)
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
function addBox(){return run(async()=>{const result=await api('locations',{code:code.value,name:boxName.value});code.value='';boxName.value='';target.value=result.id;await load();notice.value='收纳盒已创建'})}
function addItems(){return run(async()=>{const result=await api('batch',{location_id:target.value,names:names.value.split('\n')});names.value='';await search();notice.value='已录入 '+result.count+' 项'})}
function move(){return run(async()=>{if(!moving.value)return;await api('move',{item_id:moving.value.id,from:moving.value.location_id,to:destination.value});moving.value=null;await search();notice.value='转移成功'})}
function saveItem(){return run(async()=>{const s=editing.value;if(!s)return;await api('items/'+s.id,{name:s.name,model:s.model,category:s.category,tags:s.tags,specs:s.specs,notes:s.notes,unit:s.unit},'PUT');await search();notice.value='物品资料已保存'})}
function saveQuantity(){return run(async()=>{const s=editing.value;if(!s)return;await api('stock',{item_id:s.id,location_id:s.location_id,mode:s.mode,quantity:s.mode==='presence'?null:s.quantity},'PUT');await search();notice.value='库存数量已保存'})}
function removeStock(){const s=editing.value;if(!s||!window.confirm('确认移除此位置的库存？'))return;return run(async()=>{await api('stock/'+s.id+'/'+s.location_id,undefined,'DELETE');editing.value=null;await search();notice.value='库存已移除'})}
function saveBox(){return run(async()=>{const b=boxEdit.value;if(!b)return;await api('locations/'+b.id,{code:b.code,name:b.name,notes:b.notes,parent_id:b.parent_id},'PUT');boxEdit.value=null;await load();notice.value='收纳盒已更新'})}
function deleteBox(){const b=boxEdit.value;if(!b||!window.confirm('确认删除空收纳盒？'))return;return run(async()=>{await api('locations/'+b.id,undefined,'DELETE');if(target.value===b.id)target.value=null;if(filter.value===String(b.id))filter.value='';boxEdit.value=null;await load();notice.value='收纳盒已删除'})}
watch([query,filter],search)
onMounted(()=>run(load))
</script>
<template>
<header><strong>EmbedStock</strong><span>个人电子器件仓库</span></header>
<main>
 <section class="search"><h1>找东西</h1><input v-model="query" placeholder="搜索型号、名称、标签或盒子编号" autofocus><select v-model="filter"><option value="">全部收纳盒</option><option v-for="l in locations" :key="l.id" :value="String(l.id)">{{l.code}} · {{l.name}}</option></select></section>
 <p v-if="error" role="alert" class="error">{{error}}</p><p v-if="notice" role="status">{{notice}}</p>
 <div class="layout">
 <section><h2>库存 <small>{{rows.length}} 条位置记录</small></h2><p v-if="!rows.length">没有匹配的物品。可以在右侧快速录入。</p>
 <article v-for="s in rows" :key="s.id+':'+s.location_id"><div><strong>{{s.name}}</strong><small v-if="s.model">{{s.model}}</small><div class="location">{{s.code}} · {{s.quantity===null?'有库存':(s.mode==='estimated'?'约 ':'')+s.quantity}}</div></div><div><button @click="editing={...s}">编辑</button> <button @click="moving=s;destination=null">转移</button></div></article>
 <div v-if="editing" class="editor"><h3>编辑物品</h3><form @submit.prevent="saveItem"><label>名称</label><input v-model="editing.name" required><label>型号</label><input v-model="editing.model"><label>分类</label><input v-model="editing.category"><label>标签</label><input v-model="editing.tags"><label>规格</label><input v-model="editing.specs"><label>备注</label><textarea v-model="editing.notes"></textarea><label>单位</label><input v-model="editing.unit"><button :disabled="busy">保存物品资料</button></form><form @submit.prevent="saveQuantity"><label>数量模式</label><select v-model="editing.mode"><option value="presence">仅记录存在</option><option value="exact">精确数量</option><option value="estimated">估算数量</option></select><input v-if="editing.mode!=='presence'" v-model.number="editing.quantity" type="number" min="1" step="1" required><button :disabled="busy">保存数量</button><button type="button" :disabled="busy" @click="removeStock">移除此位置库存</button><button type="button" @click="editing=null">关闭</button></form></div>
 <form v-if="moving" @submit.prevent="move"><h3>转移 {{moving.name}}</h3><select v-model="destination" required><option :value="null" disabled>目标收纳盒</option><option v-for="l in locations.filter(x=>x.id!==moving?.location_id)" :key="l.id" :value="l.id">{{l.code}} {{l.name}}</option></select><button :disabled="busy||destination===null">确认全部转移</button><button type="button" @click="moving=null">取消</button></form>
 </section>
 <aside><section><h2>快速录入</h2><form @submit.prevent="addItems"><label>放在哪里</label><select v-model="target" required><option :value="null" disabled>先创建收纳盒</option><option v-for="l in locations" :key="l.id" :value="l.id">{{l.code}} {{l.name}}</option></select><label>物品名称（每行一个）</label><textarea v-model="names" rows="5" placeholder="HPM5361&#10;STM32H723 开发板&#10;ICM42688 模块" required></textarea><button :disabled="busy||!target||!names.trim()">录入库存</button></form></section>
 <section><h2>收纳盒</h2><form @submit.prevent="addBox"><input v-model="code" placeholder="编号，例如 A01" required><input v-model="boxName" placeholder="名称，例如 MCU 开发板"><button :disabled="busy||!code.trim()">创建收纳盒</button></form><div v-for="l in locations" :key="l.id" class="boxes"><button @click="filter=String(l.id);target=l.id">{{l.code}} {{l.name}}</button><button @click="boxEdit={...l}">编辑</button></div><form v-if="boxEdit" @submit.prevent="saveBox"><h3>编辑收纳盒</h3><input v-model="boxEdit.code" required><input v-model="boxEdit.name"><textarea v-model="boxEdit.notes" placeholder="备注"></textarea><select v-model="boxEdit.parent_id"><option :value="null">无上级</option><option v-for="l in locations.filter(x=>x.id!==boxEdit?.id)" :key="l.id" :value="l.id">{{l.code}}</option></select><button :disabled="busy">保存</button><button type="button" :disabled="busy" @click="deleteBox">删除空盒</button><button type="button" @click="boxEdit=null">取消</button></form></section></aside>
 </div>
</main>
</template>
<style>
*{box-sizing:border-box}body{margin:0;background:#f5f6f8;color:#182331;font:15px system-ui,sans-serif}header{padding:18px max(20px,calc((100vw - 1120px)/2));background:#182331;color:white;display:flex;gap:20px;align-items:center}header strong{font-size:22px}header span{color:#c5cfda}main{max-width:1160px;margin:auto;padding:24px 20px}h1{font-size:28px;margin:0 0 16px}h2{font-size:18px;margin:0 0 16px}section{background:white;border:1px solid #dfe4ea;border-radius:12px;padding:20px;margin-bottom:16px}.layout{display:grid;grid-template-columns:2fr 1fr;gap:16px;align-items:start}.search input{margin-bottom:10px}input,select,textarea,button{font:inherit;border:1px solid #cbd3dc;border-radius:7px;padding:10px;min-width:0}input,select,textarea{width:100%;background:white;color:inherit}button{background:#234b79;color:white;cursor:pointer}button:disabled{opacity:.5;cursor:default}form{display:grid;gap:10px}article{display:flex;justify-content:space-between;align-items:center;gap:12px;padding:14px 0;border-bottom:1px solid #e7ebef}small{color:#64748b;font-weight:400;margin-left:8px}.location{margin-top:6px;color:#234b79}.boxes{display:flex;flex-wrap:wrap;gap:8px;margin-top:12px}.boxes button,article button{background:white;color:#234b79}.error{color:#a32020}@media(max-width:720px){.layout{grid-template-columns:1fr}main{padding:12px}header span{font-size:12px}section{padding:15px}}
</style>
