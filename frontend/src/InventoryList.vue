<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {ArrowRightLeft, ArrowUp, ArrowDown, ChevronUp, ChevronDown, ChevronRight, FileSpreadsheet, MapPin, Pencil, CircleCheck, CircleDashed, CircleMinus, CircleDot, Boxes, Plus, Minus} from 'lucide-vue-next'
import PartPreview from './PartPreview.vue'
import PartIcon from './PartIcon.vue'
import {groupStock, positionCount, stockCount, type PositionAction, type Stock} from './stock'

type SortColumn = 'name'|'model'|'category'|'code'|'quantity'
const props = defineProps<{
  rows: Stock[]
  boxes: Map<number,{name:string}>
  preview: boolean
  split: boolean
  sortKey:SortColumn
  columns:Record<SortColumn,string>
  descending:boolean
  grouped:boolean
  selecting:boolean
  filtered: boolean
  busy: boolean
}>()
const emit = defineEmits<{
  pick: [action:PositionAction,positions:Stock[]]
  restock: [item:Stock]
  browse: [id:string]
  search: []
  sort: [column:SortColumn]
}>()
const hasModels = computed(()=>props.rows.some(s=>s.model && s.model!==s.name))
const hasCategories = computed(()=>props.rows.some(s=>s.category))
const sections = [
  {mode:'exact',label:'精确数量', icon:CircleCheck},
  {mode:'estimated',label:'估算数量', icon:CircleDot},
  {mode:'partial',label:'部分计数', icon:CircleMinus},
  {mode:'presence',label:'未计数量', icon:CircleDashed},
  {mode:'empty',label:'已用完', icon:CircleMinus},
  {mode:'all',label:'全部结果', icon:Boxes}
] as const
const collator = new Intl.Collator('zh-CN',{numeric:true})
const groups = computed(() => {
  const lists = props.split ? props.rows.map(row=>[row]) : [...groupStock(props.rows).values()]
  return lists.map(positions => {
    const item = positions[0]
    const key = item.id + ':' + (props.split ? item.location_id : 'all')
    return {item,positions,key,...stockCount(positions)}
  })
})
const lists = computed(()=>{
  const buckets = new Map<(typeof sections)[number]['mode'],typeof groups.value>()
  for (const row of groups.value) {
    const mode = !props.grouped ? 'all' : row.item.mode==='empty' ? 'empty' :
      row.unknown===row.positions.length ? 'presence' : row.unknown ? 'partial' : row.approximate ? 'estimated' : 'exact'
    const bucket = buckets.get(mode)
    if (bucket) bucket.push(row)
    else buckets.set(mode,[row])
  }
  const key = props.sortKey
  let start = 0
  return sections.map(section=>{
    const items = buckets.get(section.mode) ?? []
    items.sort((a,b)=>{
      const result = key==='quantity' ? Number(a.total-b.total) : collator.compare(a.item[key],b.item[key])
      return props.descending ? -result : result
    })
    const list = {items,start,...section}
    start+=items.length
    return list
  }).filter(section=>section.items.length)
})
const sorted = computed(()=>lists.value.flatMap(list=>list.items))
const activeKey = ref('')
const current = computed(()=>{
  const rows = sorted.value
  const id = Number(activeKey.value.split(':')[0])
  return rows.find(row=>row.key===activeKey.value) ?? rows.find(row=>row.item.id===id) ?? rows[0]
})
watch(current,row=>{ activeKey.value = row?.key || '' },{immediate:true})
const currentIndex = computed(()=>sorted.value.indexOf(current.value))
const inspector = ref<HTMLElement>()
watch(activeKey,()=>inspector.value?.scrollTo(0,0))
const selected = ref(new Set<string>())
watch([groups,()=>props.selecting],()=>selected.value.clear())
const allSelected = computed(()=>selected.value.size===groups.value.length)
function toggleAll() {
  selected.value = allSelected.value ? new Set() : new Set(groups.value.map(g=>g.key))
}
function exportSelected() {
  const list = sorted.value.filter(g=>selected.value.has(g.key)).flatMap(g=>g.positions)
  function cell(value:unknown) {
    let s = String(value ?? '')
    if (/^\s*[=+@\-]|^[\t\r\n]/.test(s)) s = "'" + s
    return '"' + s.replaceAll('"','""') + '"'
  }
  const csv = [['名称','型号','分类','位置','数量','数量模式','单位'],
    ...list.map(s => [s.name,s.model,s.category,s.code,s.quantity,s.mode,s.unit])]
    .map(row => row.map(cell).join(',')).join('\r\n')
  const url = URL.createObjectURL(new Blob(['\uFEFF',csv],{type:'text/csv;charset=utf-8'}))
  const a = document.createElement('a')
  a.href = url
  a.download = 'EmbedStock-selection.csv'
  a.click()
  setTimeout(() => URL.revokeObjectURL(url),1000)
}

const table = ref<HTMLDivElement>()
function step(delta:number) {
  const index = currentIndex.value + delta
  if (sorted.value[index]) {
    activeKey.value = sorted.value[index].key
    table.value?.querySelectorAll('tbody tr')[index]?.scrollIntoView({block:'nearest'})
  }
}
watch([()=>props.sortKey,()=>props.descending,()=>props.grouped],()=>{
  if (props.preview) step(0)
  else table.value?.scrollTo(0,0)
},{flush:'post'})
watch(groups,(rows,previous)=>{
  if (table.value && (rows.length!==previous.length || rows.some((row,i)=>row.key!==previous[i].key))) {
    table.value.scrollTop=0
  }
})
function focusRow(index:number) {
  if (index<0) return emit('search')
  table.value?.querySelectorAll<HTMLButtonElement>('.item button')[index]?.focus()
}
defineExpose({focusFirst:()=>focusRow(0)})
</script>

<template>
  <div class="browser" :class="{inspecting:preview}">
  <div class="results">
  <div v-if="selecting" class="selection">
    <input type="checkbox" aria-label="全选" :checked="allSelected" :indeterminate="selected.size>0&&!allSelected" @change="toggleAll">
    已选 {{selected.size}} {{split?'条记录':'种物品'}}
    <button :disabled="!selected.size" @click="exportSelected"><FileSpreadsheet/>导出所选 CSV</button>
  </div>
  <div class="table-wrap" ref="table" :class="{'with-model':hasModels,'with-category':hasCategories}">
    <table class="column-head" aria-label="结果排序">
      <thead><tr>
        <th v-if="selecting" class="check"></th>
        <th v-for="(title,column) in columns" :key="column" :class="column"
          :aria-sort="sortKey===column?(descending?'descending':'ascending'):'none'">
          <button @click="emit('sort',column)" :aria-label="'按'+title+'排序'">
            {{title}}<component v-if="sortKey===column" :is="descending?ArrowDown:ArrowUp"/>
          </button>
        </th>
        <th v-if="!preview" class="tools">操作</th>
      </tr></thead>
    </table>
    <table v-for="list in lists" :key="list.mode" :aria-label="list.label">
      <caption>
        <component :is="list.icon" :class="'mode-'+list.mode"/>{{list.label}} <span>{{list.items.length}}</span>
      </caption>
      <tbody @keydown.esc.prevent="emit('search')">
        <tr v-for="({item,positions,key,total,unknown,approximate},index) in list.items" :key="key"
          :class="{highlight:preview&&current?.key===key}" :aria-current="preview&&current?.key===key?'true':undefined"
          @click="activeKey=key" @focusin="activeKey=key" @keydown.down.prevent="focusRow(list.start+index+1)" @keydown.up.prevent="focusRow(list.start+index-1)">
          <td v-if="selecting" class="check"><input v-model="selected" type="checkbox" aria-label="选择物品" :value="key"></td>
          <td class="item">
            <button @click="!preview&&emit('pick','edit',positions)" @dblclick="preview&&emit('pick','edit',positions)"
              @keydown.enter.prevent="emit('pick','edit',positions)" :title="preview?'预览物品，双击编辑':'查看物品详情'">
              <img v-if="item.photo_id" class="item-icon" :src="'/api/photos/'+item.photo_id+'?thumb=1'" loading="lazy" alt="">
              <PartIcon v-else :category="item.category"/>
              <span class="item-name" :title="item.name"><span class="name-label">{{item.name}}</span><span v-if="item.model&&item.model!==item.name" class="inline-model">{{item.model}}</span></span>
            </button>
          </td>
          <td v-if="hasModels" class="model" @dblclick="emit('pick','edit',positions)"><span :title="item.model">{{item.model!==item.name?item.model:''}}</span></td>
          <td v-if="hasCategories" class="category"><span v-if="item.category">{{item.category}}</span></td>
          <td class="place code">
            <div v-if="item.location_id" class="places">
              <button v-for="s in positions" :key="s.location_id" :title="boxes.get(s.location_id)?.name||s.code"
                @click="emit('browse',String(s.location_id))">
                <MapPin/><b>{{s.code}}</b>
                <span v-if="!preview&&positions.length>1">{{positionCount(s)}}</span>
              </button>
            </div>
            <small v-else>未存放</small>
          </td>
          <td class="quantity">
            <small v-if="item.mode==='empty'">已用完</small>
            <span v-else-if="unknown===positions.length" class="present">有库存</span>
            <template v-else>
              <strong>{{unknown?'已计 ':''}}{{approximate?'约 ':''}}{{total}} {{item.unit}}</strong>
              <small v-if="unknown">另有 {{unknown}} 处未计数</small>
            </template>
          </td>
          <td v-if="!preview" class="tools"><div class="actions">
            <button v-if="item.location_id" class="quick" @click="emit('pick','use',positions)">{{unknown===positions.length?'用完':'取用'}}</button>
            <button class="quick" :disabled="busy" @click="emit('restock',item)">{{boxes.size?'补货':'先建盒'}}</button>
            <button v-if="item.location_id" class="icon" aria-label="转移" title="转移" @click="emit('pick','move',positions)"><ArrowRightLeft/></button>
            <button class="icon" aria-label="编辑" title="编辑" @click="emit('pick','edit',positions)"><Pencil/></button>
          </div></td>
        </tr>
      </tbody>
    </table>
  </div>
  <footer><span>{{sorted.length}} {{split?'条记录':'种物品'}}</span><span><kbd>/</kbd> 搜索 <kbd>↑</kbd><kbd>↓</kbd> 切换 <kbd>Enter</kbd> 编辑</span></footer>
  </div>
  <section v-if="preview&&current" class="inspector" aria-label="物品详情预览" ref="inspector">
    <div class="preview-head">
      <span>物品详情</span>
      <div class="actions">
        <button title="上一件" aria-label="上一件" :disabled="currentIndex<=0" @click="step(-1)"><ChevronUp/></button>
        <button title="下一件" aria-label="下一件" :disabled="currentIndex>=sorted.length-1" @click="step(1)"><ChevronDown/></button>
      </div>
    </div>
    <PartPreview :item="current.item"/>
    <div class="part-title">
      <h2>{{current.item.name}}</h2>
      <button class="icon" aria-label="编辑" title="编辑物品" :disabled="busy" @click="emit('pick','edit',current.positions)"><Pencil/></button>
    </div>
    <p v-if="current.item.model&&current.item.model!==current.item.name" class="model">{{current.item.model}}</p>
    <div class="preview-actions">
      <button v-if="current.item.location_id" class="primary" :disabled="busy" @click="emit('pick','use',current.positions)"><Minus/>{{current.unknown===current.positions.length?'用完':'取用'}}</button>
      <button :disabled="busy" @click="emit('restock',current.item)"><Plus/>{{boxes.size?'补货':'先建盒'}}</button>
      <button v-if="current.item.location_id" :disabled="busy" @click="emit('pick','move',current.positions)"><ArrowRightLeft/>转移</button>
    </div>
    <div class="position-head">
      <span>{{filtered?'匹配位置':'存放位置'}}</span>
      <strong v-if="current.item.mode==='empty'">已用完</strong>
      <strong v-else-if="current.total">{{current.unknown?'已计':'共'}} {{current.approximate?'约 ':''}}{{current.total}} {{current.item.unit}}</strong>
    </div>
    <template v-if="current.item.location_id">
      <button v-for="s in current.positions" :key="s.location_id" class="position-link" @click="emit('browse',String(s.location_id))">
        <b>{{s.code}}</b><span>{{boxes.get(s.location_id)?.name}}</span><strong>{{positionCount(s)}}</strong><ChevronRight/>
      </button>
    </template>
    <dl>
      <template v-for="(title,field) in {category:'分类',specs:'规格',tags:'标签',notes:'备注'}" :key="field">
        <template v-if="current.item[field]"><dt>{{title}}</dt><dd>{{current.item[field]}}</dd></template>
      </template>
    </dl>
  </section>
  </div>
</template>
