<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {ArrowDown, ArrowRightLeft, ArrowUp, ArrowUpDown, FileSpreadsheet, MapPin, Pencil, X} from 'lucide-vue-next'
import PartPreview from './PartPreview.vue'
import PartIcon from './PartIcon.vue'
import {groupStock, positionCount, stockCount, type PositionAction, type Stock} from './stock'

const props = defineProps<{
  rows: Stock[]
  boxes: Map<number,{name:string}>
  preview: boolean
  split: boolean
  filtered: boolean
  busy: boolean
}>()
const emit = defineEmits<{
  pick: [action:PositionAction,positions:Stock[]]
  restock: [item:Stock]
  browse: [id:string]
  search: []
}>()
const headings = {name:'物品名称',model:'型号',category:'分类',code:'位置',quantity:'数量'}
const sortKey = ref<keyof typeof headings>('name')
const descending = ref(false)
const collator = new Intl.Collator('zh-CN',{numeric:true})
const groups = computed(() => {
  const lists = props.split ? props.rows.map(row=>[row]) : [...groupStock(props.rows).values()]
  return lists.map(positions => {
    const item = positions[0]
    const key = item.id + ':' + (props.split ? item.location_id : 'all')
    return {item,positions,key,...stockCount(positions)}
  })
})
const sorted = computed(() => [...groups.value].sort((a,b) => {
  const key = sortKey.value
  const result = key==='quantity' ? Number(a.total-b.total) : collator.compare(a.item[key],b.item[key])
  return descending.value ? -result : result
}))
function sortBy(key:typeof sortKey.value) {
  descending.value = sortKey.value===key && !descending.value
  sortKey.value = key
}
const activeKey = ref('')
const current = computed(()=>{
  const rows = sorted.value
  const id = Number(activeKey.value.split(':')[0])
  return rows.find(row=>row.key===activeKey.value) ?? rows.find(row=>row.item.id===id) ?? rows[0]
})
watch(current,row=>{ activeKey.value = row?.key || '' },{immediate:true})
const selected = ref(new Set<string>())
watch(groups,()=>selected.value.clear())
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

const table = ref<HTMLTableElement>()
function focusRow(index:number) {
  if (index<0) return emit('search')
  table.value?.tBodies[0]?.rows[index]?.querySelector<HTMLButtonElement>('.item button')?.focus()
}
defineExpose({focusFirst:()=>focusRow(0)})
</script>

<template>
  <div class="browser" :class="{inspecting:preview}">
  <div class="results">
  <div v-if="selected.size" class="selection">
    已选 {{selected.size}} {{split?'条记录':'种物品'}}
    <button @click="exportSelected"><FileSpreadsheet/>导出所选 CSV</button>
    <button class="icon" aria-label="取消选择" @click="selected.clear()"><X/></button>
  </div>
  <div class="table-wrap">
    <table ref="table" aria-label="库存明细">
      <thead><tr>
        <th class="check"><input type="checkbox" aria-label="全选" :checked="allSelected" :indeterminate="selected.size>0&&!allSelected" @change="toggleAll"></th>
        <th v-for="(label,key) in headings" :key="key" :class="'col-'+key" :aria-sort="sortKey===key?(descending?'descending':'ascending'):'none'">
          <button class="sort" @click="sortBy(key)">{{key==='quantity'&&filtered?'匹配数量':label}}
            <ArrowUpDown v-if="sortKey!==key"/><ArrowDown v-else-if="descending"/><ArrowUp v-else/>
          </button>
        </th>
        <th v-if="!preview" class="col-tools">操作</th>
      </tr></thead>
      <tbody @keydown.esc.prevent="emit('search')">
        <tr v-for="({item,positions,key,total,unknown,approximate},index) in sorted" :key="key"
          :class="{highlight:preview&&current?.key===key}" :aria-current="preview&&current?.key===key?'true':undefined"
          @click="activeKey=key" @focusin="activeKey=key" @keydown.down.prevent="focusRow(index+1)" @keydown.up.prevent="focusRow(index-1)">
          <td class="check"><input v-model="selected" type="checkbox" aria-label="选择物品" :value="key"></td>
          <td class="item">
            <button @click="!preview&&emit('pick','edit',positions)" @dblclick="preview&&emit('pick','edit',positions)"
              @keydown.enter.prevent="emit('pick','edit',positions)" :title="preview?'预览物品，双击编辑':'查看物品详情'">
              <img v-if="item.photo_id" class="item-icon" :src="'/api/photos/'+item.photo_id+'?thumb=1'" loading="lazy" alt="">
              <PartIcon v-else :category="item.category"/>
              <span>{{item.name}}<small class="inline-model" v-if="item.model&&item.model!==item.name">{{item.model}}</small></span>
            </button>
          </td>
          <td class="model">{{item.model||'—'}}</td>
          <td class="category">{{item.category||'—'}}</td>
          <td class="place">
            <div v-if="item.location_id" class="places">
              <button v-for="s in positions" :key="s.location_id" :title="boxes.get(s.location_id)?.name||s.code"
                @click="emit('browse',String(s.location_id))">
                <b>{{s.code}}</b>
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
  <footer>{{sorted.length}} {{split?'条记录':'种物品'}}
    <span><kbd>/</kbd> 搜索 <kbd>↑</kbd><kbd>↓</kbd> 切换 <kbd>Enter</kbd> 编辑</span>
  </footer>
  </div>
  <section v-if="preview&&current" class="inspector" aria-label="物品详情预览">
    <div class="preview-head">
      <span>物品预览</span>
      <button aria-label="编辑" :disabled="busy" @click="emit('pick','edit',current.positions)"><Pencil/>编辑</button>
    </div>
    <PartPreview :item="current.item"/>
    <h2>{{current.item.name}}</h2>
    <p v-if="current.item.model" class="model">{{current.item.model}}</p>
    <div class="preview-actions">
      <button v-if="current.item.location_id" class="primary" :disabled="busy" @click="emit('pick','use',current.positions)">{{current.unknown===current.positions.length?'用完':'取用'}}</button>
      <button :disabled="busy" @click="emit('restock',current.item)">{{boxes.size?'补货':'先建盒'}}</button>
      <button v-if="current.item.location_id" :disabled="busy" @click="emit('pick','move',current.positions)"><ArrowRightLeft/>转移</button>
    </div>
    <div class="position-head">
      <span>{{filtered?'匹配位置':'存放位置'}}</span>
      <strong v-if="current.item.mode==='empty'">已用完</strong>
      <strong v-else-if="current.total">{{current.unknown?'已计':'共'}} {{current.approximate?'约 ':''}}{{current.total}} {{current.item.unit}}</strong>
    </div>
    <template v-if="current.item.location_id">
      <button v-for="s in current.positions" :key="s.location_id" class="position-link" @click="emit('browse',String(s.location_id))">
        <MapPin/><b>{{s.code}}</b><span>{{boxes.get(s.location_id)?.name}}</span><strong>{{positionCount(s)}}</strong>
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
