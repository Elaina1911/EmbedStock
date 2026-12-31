<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  Layers3, ListTree, PanelRight, ListFilter, SlidersHorizontal, ListChecks, CheckCircle2, ChevronRight, Download, MapPin,
  Moon, Package, Pencil, Plus, QrCode, Search, Sparkles, Sun, X,
  Archive, Trash2, LoaderCircle, Smartphone, Power
} from 'lucide-vue-next'
import BoxLabel from './BoxLabel.vue'
import BoxFolder from './BoxFolder.vue'
import PhotoPicker from './PhotoPicker.vue'
import PhoneAccess from './PhoneAccess.vue'
import InventoryList from './InventoryList.vue'
import WindowControls from './WindowControls.vue'
import {groupStock, snapshot, summary, positionCount, type Stock, type PositionAction} from './stock'

type Location = {id:number; code:string; name:string; notes:string; parent_id:number|null}
const panels = {add:'快速录入', box:'创建收纳盒', move:'库存转移', edit:'物品详情', boxEdit:'编辑收纳盒', qr:'二维码标签', phone:'手机访问', restock:'补货', use:'取用',pick:'选择位置'}
const panel = ref<keyof typeof panels | ''>('')
const page = ref<'items'|'boxes'|'ai'>('items')
const dark = ref(localStorage.getItem('theme') === 'dark')
const searchInput = ref<HTMLInputElement|null>(null)
const dialog = ref<HTMLDialogElement|null>(null)
const host = (window as Window & {chrome?:{webview?:InstanceType<typeof WindowControls>['$props']['host']}}).chrome?.webview
const locations = ref<Location[]>([])
const boxQuery = ref('')
const visibleBoxes = computed(()=>{
  const term = boxQuery.value.trim().toLowerCase()
  return term ? locations.value.filter(l=>boxTitle(l).toLowerCase().includes(term)) : locations.value
})
watch(page,()=>{ boxQuery.value='' })
const rows = ref<Stock[]>([])
const scope = ref<'stock'|'all'|'empty'>('stock')
const inventory = ref<InstanceType<typeof InventoryList>>()
const split = ref(false)
const selecting = ref(false)
const sortOptions = {name:'物品名称',model:'型号',category:'分类',code:'位置',quantity:'数量'}
const sortKey = ref<keyof typeof sortOptions>('name')
const descending = ref(false)
function sortBy(column:keyof typeof sortOptions) {
  descending.value = column===sortKey.value && !descending.value
  sortKey.value = column
}
const grouped = ref(true)
const filterMenu = ref<HTMLDetailsElement>()
const viewMenu = ref<HTMLDetailsElement>()
function dismissMenus(e:Event) {
  for (const menu of [filterMenu.value,viewMenu.value]) {
    if (menu?.open && !menu.contains(e.target as Node)) menu.open=false
  }
}
function closeMenu(menu?:HTMLDetailsElement) {
  if (!menu) return
  menu.open=false
  menu.querySelector('summary')?.focus()
}
onMounted(()=>{
  document.addEventListener('pointerdown',dismissMenus)
  document.addEventListener('focusin',dismissMenus)
})
onUnmounted(()=>{
  document.removeEventListener('pointerdown',dismissMenus)
  document.removeEventListener('focusin',dismissMenus)
})
const wideScreen = window.matchMedia('(min-width: 960px)')
const wide = ref(wideScreen.matches)
const preview = ref(localStorage.getItem('preview')!=='hidden')
function updateWidth() { wide.value = wideScreen.matches }
function togglePreview() {
  preview.value = !preview.value
  localStorage.setItem('preview',preview.value?'visible':'hidden')
}
onMounted(()=>wideScreen.addEventListener('change',updateWidth))
onUnmounted(()=>wideScreen.removeEventListener('change',updateWidth))
const pickAction = ref<'use'|'move'>('use')
const pickLabels = {use:'取用',move:'转移'}
const choices = ref<Stock[]>([])
const query = ref(''), category = ref('')
const initial = new URLSearchParams(location.search).getAll('location')
const filter = ref(initial.length ? (initial.length === 1 && initial[0] || 'invalid') : '')
const filterCount = computed(()=>Number(!!category.value)+Number(!!filter.value || scope.value!=='stock'))
const current = computed(() => locations.value.find(l => String(l.id) === filter.value))
const title = computed(() => page.value === 'boxes' ? '收纳位置' : page.value === 'ai' ? 'AI 协作'
  : current.value ? boxTitle(current.value) : filter.value ? '位置不可用' : '全部物品')
const ready = ref(false), busy = ref(false), searching = ref(false)
const error = ref(''), notice = ref(''), searchError = ref('')
// Phone access is managed on the computer that runs EmbedStock. The server
// has no such endpoint for other devices, which leaves this null there.
const phone = ref<{enabled:boolean; links:string[]}|null>(null)
const lanOrigins = computed(() => (phone.value?.links || []).map(link => new URL(link).origin))
// Without a console window there is no Ctrl+C, so quitting moves into the UI.
const exited = ref(false)
async function quitApp() {
  if (!confirm('确认退出 EmbedStock？退出后手机将暂时无法访问，需要重新双击程序启动。')) return
  try { await fetch('/api/quit',{method:'POST'}) } catch { /* the server is already gone */ }
  exited.value = true
}
const names = ref(''), target = ref<number|null>(null), count = ref<number|''>('')
const entries = computed(() => names.value.split('\n').map(n => n.trim()).filter(Boolean))
const moving = ref<Stock|null>(null), destination = ref<number|null>(null), moveAmount = ref<number|''>('')
const editing = ref<Stock|null>(null)
const editPositions = ref<Stock[]>([])
const hasSource = ref(false)
const original = ref<Stock|null>(null)
const candidates = ref<Stock[][]>([])
const checkingNames = ref(false)
const fromQuickEntry = ref(false)
const suggestionError = ref('')
const positions = ref<Stock[]>([])
const adjusting = ref<Stock|null>(null)
const adjustLocation = ref(0)
const amount = ref<number|''>('')
const adjustRow = computed(() => positions.value.find(s=>s.location_id===adjustLocation.value))
const after = computed(() => {
  if (!amount.value) return null
  return (adjustRow.value?.quantity ?? 0) + (panel.value==='use' ? -amount.value : amount.value)
})
const newPhoto = ref(''), editPhoto = ref(''), processing = ref(false)
const singleOnly = computed(() => count.value !== '' || !!newPhoto.value)
const box = ref<Location>({id:0,code:'',name:'',notes:'',parent_id:null})
const continueAdding = ref(false)
const categories = computed(() => {
  const values = new Set(rows.value.map(s=>s.category).filter(Boolean))
  if (category.value) values.add(category.value)
  return [...values].sort()
})
const visible = computed(() => category.value ? rows.value.filter(s=>s.category===category.value) : rows.value)
const itemCount = computed(() => new Set(visible.value.map(s=>s.id)).size)
const byId = computed(() => new Map(locations.value.map(l => [l.id,l])))
function boxTitle(l:Location) { return [l.code,l.name].filter(Boolean).join(' · ') }
function ancestors(l:Location) {
  const parents:Location[] = []
  let parent = l.parent_id && byId.value.get(l.parent_id)
  while (parent) {
    parents.unshift(parent)
    parent = parent.parent_id && byId.value.get(parent.parent_id)
  }
  return parents
}
const parents = computed(() => locations.value.filter(l => l.id !== box.value.id && !ancestors(l).some(p => p.id === box.value.id)))
function pick(action:PositionAction, group:Stock[]) {
  if (action==='edit') {
    editPositions.value = group
    hasSource.value = group.length===1
    return edit(group[0])
  }
  if (group.length>1) {
    pickAction.value = action
    choices.value = group
    panel.value = 'pick'
    return
  }
  const [s] = group
  if (action==='use') return useStock(s)
  moving.value = s
  destination.value = null
  moveAmount.value = ''
  panel.value = 'move'
}
function toggleTheme() {
  dark.value = !dark.value
  localStorage.setItem('theme',dark.value ? 'dark' : 'light')
}
function focusSearch() {
  if (panel.value) return
  if (page.value!=='boxes') page.value = 'items'
  nextTick(() => searchInput.value?.focus())
}
function keydown(e:KeyboardEvent) {
  if (panel.value || e.isComposing) return
  const slash = e.key==='/' && !(e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLSelectElement)
  if (slash || ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k')) {
    e.preventDefault()
    focusSearch()
  }
}
function close() {
  if (panel.value==='edit' && editPhoto.value && !confirm('放弃尚未保存的照片？')) return
  editPhoto.value = ''
  panel.value = ''
  error.value = ''
}
watch(panel, async value => {
  error.value = ''
  if (!value) { dialog.value?.close(); return }
  notice.value = ''
  await nextTick()
  dialog.value?.showModal()
  dialog.value?.querySelector<HTMLElement>('[data-focus]')?.focus()
})
function browse(id = '') {
  page.value = 'items'
  query.value = category.value = ''
  scope.value = 'stock'
  filter.value = id
  notice.value = ''
}
function createBox(add = false) {
  continueAdding.value = add
  box.value = {id:0,code:'',name:'',notes:'',parent_id:null}
  panel.value = 'box'
}
function add() {
  if (!locations.value.length) return createBox(true)
  target.value = current.value?.id ?? target.value ?? locations.value[0].id
  panel.value = 'add'
}

const messages:Record<string,string> = {
  'stock changed':'库存已变化，本次操作未提交。请关闭窗口，核对最新库存后重试。',
  'stock update failed':'库存写入失败，请重新加载并检查数据目录。',
  'invalid photo':'照片格式或尺寸不支持，请重新拍照。',
  'photo conflict':'照片或物品已变化，请刷新页面确认后再操作。',
  'location could not be created':'无法创建，请检查编号是否重复、上级位置是否存在。',
  'code required':'请填写收纳盒编号。', 'name required':'请填写物品名称。',
  'invalid batch':'请填写 1 至 1000 个物品名称，数量只能用于单个物品。',
  'batch failed':'录入失败，请检查目标收纳盒是否仍然存在。',
  'move failed':'转移失败，请检查可用数量、目标位置和两处的数量模式是否一致。',
  'invalid quantity mode':'请输入正整数，或选择仅记录存在。',
  'operation conflicts with existing data':'操作冲突，请检查编号、上级位置或现有库存。',
  'not found':'记录已不存在，请刷新后重试。',
  'invalid AI pack':'任务包版本或条数不正确。', 'duplicate or invalid ID':'任务包中有重复或无效的 ID。',
  'item identity changed or missing':'物品名称或 ID 已变化，请重新导出任务包。',
  'invalid JSON':'请检查数据格式和大小（最多 1 MB）。'
}
async function api(path:string, body?:unknown, method = body === undefined ? 'GET' : 'POST', signal?:AbortSignal) {
  const response = await fetch('/api/' + path, {method,signal,
    headers:body === undefined ? {} : {'Content-Type':'application/json'},body:JSON.stringify(body)})
  if (response.status === 401) throw new Error('此设备的配对已失效。请在电脑的 EmbedStock 中打开“手机访问”，重新扫码。')
  const data = await response.json()
  if (data.error === 'stock changed') await search()
  if (!response.ok) throw new Error(messages[data.error] || data.error || '请求失败')
  return data
}
function explain(e:unknown) {
  if (e instanceof TypeError) return '连接失败，请检查 EmbedStock 是否正在运行，刷新确认数据后再操作。'
  return e instanceof Error ? e.message : String(e)
}
async function run(fn:()=>Promise<void>) {
  if (busy.value) return
  busy.value = true
  error.value = notice.value = ''
  try { await fn() } catch(e) { error.value = explain(e) } finally { busy.value = false }
}
let sequence = 0
async function search() {
  const ticket = ++sequence
  searchError.value = ''
  if (!ready.value || (filter.value && !current.value)) {
    rows.value = []
    searching.value = false
    return
  }
  searching.value = true
  try {
    const result = await api('search?' + new URLSearchParams({q:query.value,location:filter.value,scope:filter.value?'stock':scope.value}))
    if (ticket !== sequence) return
    rows.value = result
  } catch(e) {
    if (ticket === sequence) { rows.value = []; searchError.value = explain(e) }
  } finally {
    if (ticket === sequence) searching.value = false
  }
}
async function loadPhone() {
  const response = await fetch('/api/access')
  phone.value = response.ok ? await response.json() : null
}
// Both panels show this computer's current addresses, so ask again first.
async function openAccess(name:'phone'|'qr') {
  try { await loadPhone() } catch { /* keep the last known state */ }
  panel.value = name
}
function setPhone(enabled:boolean) {
  if (!enabled && !confirm('关闭后，已配对的手机将立即无法访问。确认关闭？')) return
  return run(async () => { phone.value = await api('access',{enabled},'PUT') })
}
async function load() {
  await loadPhone()
  locations.value = await api('locations')
  ready.value = true
  await search()
}
watch(filter, value => {
  const url = new URL(location.href)
  if (value) url.searchParams.set('location',value)
  else url.searchParams.delete('location')
  history.replaceState(null,'',url)
})
watch([query,filter,scope], () => {
  selecting.value = false
  search()
})
watch([category,split,page],()=>{selecting.value=false})
watch([panel,entries], ([active,list],_,cleanup) => {
  candidates.value = []
  suggestionError.value = ''
  checkingNames.value = active==='add' && list.length===1
  if (!checkingNames.value) return
  const controller = new AbortController()
  const timer = setTimeout(async () => {
    try {
      const signal = AbortSignal.any([controller.signal,AbortSignal.timeout(3000)])
      const matches:Stock[] = await api('search?scope=all&suggest='+encodeURIComponent(list[0]),undefined,'GET',signal)
      if (controller.signal.aborted) return
      candidates.value = [...groupStock(matches).values()]
    } catch (e) {
      if (!controller.signal.aborted) suggestionError.value = '已有物品查询失败。'+explain(e)
    } finally {
      if (!controller.signal.aborted) checkingNames.value = false
    }
  },180)
  cleanup(() => { clearTimeout(timer); controller.abort() })
})
function saveBox() {
  return run(async () => {
    const {id,code,name,parent_id,notes} = box.value
    const body = {code:code.trim(),name:name.trim(),parent_id,notes}
    const result = id ? await api('locations/'+id,body,'PUT') : await api('locations',body)
    if (!id) target.value = result.id
    boxQuery.value = ''
    close()
    notice.value = id ? '收纳盒已更新' : '已创建 ' + body.code
    await load()
    if (!id && continueAdding.value) panel.value = 'add'
  })
}
function deleteBox() {
  const b = box.value
  if (!confirm('确认删除空盒 ' + b.code + '？原二维码将失效。')) return
  return run(async () => {
    await api('locations/'+b.id,undefined,'DELETE')
    if (target.value === b.id) target.value = null
    if (filter.value === String(b.id)) filter.value = ''
    close()
    notice.value = '收纳盒已删除'
    await load()
  })
}
function addItems() {
  return run(async () => {
    const id = target.value
    const result = await api('batch',{location_id:id,names:entries.value,quantity:count.value || null,photo:newPhoto.value.split(',')[1]})
    names.value = count.value = newPhoto.value = ''
    close()
    const refresh = !query.value && scope.value==='stock' && (!filter.value || filter.value === String(id))
    browse(filter.value ? String(id) : '')
    notice.value = '已录入 ' + result.count + ' 项到 ' + byId.value.get(id!)?.code
    if (refresh) await search()
  })
}
function edit(s:Stock) {
  original.value = s
  editing.value = {...s}
  panel.value = 'edit'
}
function selectSource(s:Stock) {
  const item = editing.value!, saved = original.value!
  if (hasSource.value && (item.mode!==saved.mode || item.quantity!==saved.quantity)
    && !confirm('切换位置会放弃尚未保存的数量，继续吗？')) return
  Object.assign(item,{location_id:s.location_id,code:s.code,...snapshot(s)})
  original.value = s
  hasSource.value = true
  notice.value = error.value = ''
}
function useStock(s:Stock) {
  adjusting.value = s
  positions.value = [s]
  adjustLocation.value = s.location_id
  amount.value = s.quantity===null ? '' : 1
  panel.value = 'use'
}
function restock(s:Stock, fromEntry=false) {
  if (!locations.value.length) return createBox()
  return run(async () => {
    const matches:Stock[] = await api('search?scope=all&item_id='+s.id)
    if (!matches.length) { await search(); throw new Error('物品已被删除，请重新选择。') }
    positions.value = matches.filter(row => row.location_id)
    adjusting.value = matches[0]
    adjustLocation.value = (fromEntry ? target.value : s.location_id) || current.value?.id || locations.value[0].id
    amount.value = fromEntry ? count.value : ''
    fromQuickEntry.value = fromEntry
    panel.value = 'restock'
  })
}
function adjust() {
  return run(async () => {
    const item = adjusting.value!, row = adjustRow.value
    const loc = adjustLocation.value, action = panel.value
    const previous = row ? snapshot(row) : {mode:'empty'}
    if (action==='use' && row?.mode==='presence') {
      await api('stock/'+item.id+'/'+loc,{previous},'DELETE')
    } else {
      await api('stock/adjust',{item_id:item.id,location_id:loc,action,amount:amount.value || null,previous})
    }
    if (action==='restock' && fromQuickEntry.value) { names.value = ''; count.value = '' }
    const done = action==='use' ? (after.value===0 || row?.mode==='presence' ? '已用完' : '已取用 '+amount.value) : '已补货'
    close()
    const changeView = action==='restock' && (scope.value==='empty' || (!!filter.value && filter.value!==String(loc)))
    if (changeView) browse(filter.value ? String(loc) : '')
    notice.value = item.name+' · '+byId.value.get(loc)?.code+' '+done
    if (!changeView) await search()
  })
}
function deleteItem() {
  const item = original.value!
  if (!confirm('永久删除“'+item.name+'”的资料和照片？此操作无法撤销。')) return
  return run(async () => {
    await api('items/'+item.id,undefined,'DELETE')
    close()
    notice.value = '已删除物品资料和照片'
    await search()
  })
}
function move() {
  return run(async () => {
    const s = moving.value!
    await api('move',{item_id:s.id,from:s.location_id,to:destination.value,amount:moveAmount.value || null,previous:snapshot(s)})
    close()
    notice.value = s.name + ' 已转移到 ' + byId.value.get(destination.value!)?.code
    await search()
  })
}
function changePhoto(remove = false) {
  const item = editing.value!
  if (remove && !confirm('确认删除这张照片？该物品在所有收纳盒中共用此图。')) return
  return run(async () => {
    const result = await api('items/'+item.id+'/photo',{
      previous:item.photo_id, photo:remove ? undefined : editPhoto.value.split(',')[1]
    },remove ? 'DELETE' : 'PUT')
    item.photo_id = result.photo_id
    editPhoto.value = ''
    notice.value = remove ? '照片已删除' : '照片已保存'
    await search()
  })
}
function saveItem() {
  return run(async () => {
    const {id,name,model,category,tags,specs,notes,unit} = editing.value!
    await api('items/'+id,{name,model,category,tags,specs,notes,unit},'PUT')
    notice.value = '物品资料已保存'
    await search()
  })
}
function saveQuantity() {
  if (!hasSource.value) return
  return run(async () => {
    const s = editing.value!
    const next = {...s,quantity:s.mode==='presence' ? null : s.quantity}
    await api('stock',{item_id:s.id,location_id:s.location_id,...snapshot(next),previous:snapshot(original.value!)},'PUT')
    original.value = next
    s.quantity = next.quantity
    editPositions.value = editPositions.value.map(p=>p.location_id===next.location_id?next:p)
    notice.value = '库存数量已保存'
    await search()
  })
}
function removeStock() {
  const s = editing.value!
  if (!confirm('确认从 ' + s.code + ' 移除“' + s.name + '”的全部库存？其他位置不受影响。')) return
  return run(async () => {
    await api('stock/'+s.id+'/'+s.location_id,{previous:snapshot(original.value!)},'DELETE')
    close()
    notice.value = '库存已移除'
    await search()
  })
}
const aiData = ref<unknown>(null), aiChanges = ref<{id:number;name:string;field:string;value:string}[]>([])
async function previewAI(e:Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  aiData.value = null
  aiChanges.value = []
  if (!file) return
  await run(async () => {
    if (file.size > 1<<20) throw new Error('任务包超过 1 MB，请拆分后导入。')
    const data = JSON.parse(await file.text())
    const result = await api('ai/import',data)
    aiData.value = data
    aiChanges.value = result.changes
  })
}
function applyAI() {
  return run(async () => {
    const result = await api('ai/import?apply=1',aiData.value)
    aiData.value = null
    aiChanges.value = []
    notice.value = '已补充 ' + result.changes.length + ' 个字段'
    await search()
  })
}
onMounted(() => { run(load); window.addEventListener('keydown',keydown) })
onUnmounted(() => window.removeEventListener('keydown',keydown))
</script>
<template>
<div class="app" :class="{dark,exited,desktop:!!host}">
  <WindowControls v-if="host" :host="host" :dialog="panel?dialog:null"/>
  <aside v-if="!exited">
    <div class="brand">
      <svg viewBox="0 0 32 32" width="28" height="28" aria-hidden="true">
        <path fill="#8686f1" d="M16 1 30 8.5 16 16 2 8.5z"/>
        <path fill="#6262d8" d="M2 10.5l13 7v14l-13-7z"/>
        <path fill="#4848ae" d="M17 17.5l13-7v14l-13 7z"/>
        <path stroke="white" stroke-width="2" stroke-linecap="round" d="m6 17 5 2.7M6 22l5 2.7"/>
      </svg>EmbedStock
    </div>
    <nav>
      <button :class="{active:page==='items'&&!filter}" @click="page='items';filter='';category=''"><Package/>全部物品</button>
      <button :class="{active:page==='boxes'}" @click="page='boxes'"><Archive/>收纳位置</button>
      <button :class="{active:page==='ai'}" @click="page='ai'"><Sparkles/>AI 协作</button>
    </nav>
    <div class="group">收纳盒 <button class="icon" aria-label="创建收纳盒" title="创建收纳盒" @click="createBox()"><Plus/></button></div>
    <div class="boxes">
      <button v-for="l in locations" :key="l.id" :title="boxTitle(l)" :class="{active:page==='items'&&current===l}" @click="browse(String(l.id))">
        <BoxFolder/><span v-if="l.name">{{l.name}}</span><b>{{l.code}}</b>
      </button>
      <small v-if="ready&&!locations.length">创建后可在这里快速切换</small>
    </div>
    <div class="utilities">
      <button v-if="phone" aria-label="手机访问" :title="phone.enabled?'手机访问已开启':'手机访问'" @click="openAccess('phone')">
        <Smartphone/><span>手机访问{{phone.enabled?' · 已开启':''}}</span>
      </button>
      <a href="/api/backup" aria-label="备份数据库" title="备份数据库"><Download/><span>备份数据库</span></a>
      <button :aria-label="dark?'浅色模式':'深色模式'" :title="dark?'浅色模式':'深色模式'" @click="toggleTheme">
        <Sun v-if="dark"/><Moon v-else/><span>{{dark?'浅色模式':'深色模式'}}</span>
      </button>
      <button v-if="phone" aria-label="退出程序" title="退出程序" @click="quitApp"><Power/><span>退出程序</span></button>
    </div>
  </aside>
  <main>
    <div class="content">
      <div v-if="exited" class="empty card exit-card">
        <Power/><h2>EmbedStock 已退出</h2>
        <p>可以关闭此页面。再次使用时双击 embedstock.exe。</p>
      </div>
      <template v-else>
      <div v-if="!panel && (error||notice)" :key="error||notice" class="toast" :class="{error}" :role="error?'alert':'status'">
        <CheckCircle2 v-if="!error"/>{{error||notice}}
        <button class="icon" aria-label="关闭提示" @click="error=notice=''"><X/></button>
      </div>
      <div v-if="!ready" class="empty">
        <LoaderCircle v-if="busy" class="spin"/><button v-else @click="run(load)">重新连接</button>
      </div>
      <section v-else :key="page" class="page" :class="{catalog:page!=='ai'}">
        <div class="heading">
          <div class="page-title">
            <h1 :title="title">{{title}}</h1>
            <p v-if="page==='items' && current && (current.parent_id || current.notes)">
              <span v-if="current.parent_id">{{ancestors(current).map(boxTitle).join(' / ')}}</span>
              <span v-if="current.notes">{{current.parent_id?' · ':''}}{{current.notes}}</span>
            </p>
            <span v-else-if="page==='boxes'" class="item-total">{{visibleBoxes.length}}</span>
            <p v-else-if="page==='ai'">使用 JSON 任务包补充器件资料</p>
            <span v-else-if="!filter && locations.length" class="item-total">{{itemCount}}</span>
          </div>
          <div v-if="page==='items'&&(!filter||current)&&(locations.length||scope!=='stock')" class="search">
            <Search/><input ref="searchInput" v-model="query" placeholder="搜索名称、型号、标签或位置" aria-label="搜索物品"
              @keydown.down.prevent="!searching&&inventory?.focusFirst()" @keydown.esc="query=''">
            <kbd v-if="!query">Ctrl K</kbd>
            <button v-if="query" class="icon" aria-label="清空搜索" @click="query='';focusSearch()"><X/></button>
          </div>
          <div class="actions" v-if="page==='items' && locations.length && (!filter||current)">
            <button v-if="current" class="icon" title="二维码标签" aria-label="二维码标签" @click="box=current;openAccess('qr')"><QrCode/></button>
            <button class="primary" @click="add"><Plus/>添加物品</button>
          </div>
          <template v-if="page==='boxes'">
            <div v-if="locations.length" class="search">
              <Search/><input ref="searchInput" v-model="boxQuery" placeholder="搜索收纳盒名称或编号" aria-label="搜索收纳盒" @keydown.esc="boxQuery=''">
              <kbd v-if="!boxQuery">Ctrl K</kbd>
              <button v-else class="icon" aria-label="清空搜索" @click="boxQuery='';focusSearch()"><X/></button>
            </div>
            <button class="primary" @click="createBox()"><Plus/>创建收纳盒</button>
          </template>
        </div>
        <div v-if="page==='items'&&filter&&!current" class="empty card">
          <MapPin/><h2>找不到这个收纳盒</h2><p>请检查标签是否有效，或确认当前打开的是原库存数据库。</p>
          <button @click="browse()">查看全部物品</button>
        </div>
        <div v-else-if="!locations.length && (page==='boxes'||(page==='items'&&scope==='stock'))" class="welcome">
          <svg viewBox="0 0 300 190" class="cabinet" aria-hidden="true">
            <defs>
              <linearGradient id="drawer" x2=".15" y2="1"><stop stop-color="white"/><stop offset="1" stop-color="#dce1ed"/></linearGradient>
              <linearGradient id="casing" x2=".9" y2=".7"><stop stop-color="#b1b9ce"/><stop offset="1" stop-color="#78829b"/></linearGradient>
              <linearGradient id="front" x2=".2" y2="1"><stop stop-color="#8e91ff"/><stop offset="1" stop-color="#5656cc"/></linearGradient>
            </defs>
            <path d="M78 41 142 9q3-1.5 7-.8l119 21-63 34Z" fill="url(#drawer)" stroke="#d8deeb"/>
            <path d="M204 63 268 29v99l-64 34Z" fill="url(#casing)"/>
            <path d="M218 73 254 54m-36 26 36-19m-36 26 36-19" stroke="#738099" stroke-width="2" opacity=".55"/>
            <g transform="matrix(1 .175 0 1 78 41)">
              <rect width="127" height="99" rx="3" fill="#b6bfd1"/>
              <rect x="4" y="4" width="119" height="91" rx="2" fill="#777f92"/>
              <g v-for="n in 6" :key="n" :transform="'translate('+(5+(n-1)%2*60)+' '+(5+Math.floor((n-1)/2)*30)+')'">
                <rect width="57" height="28" rx="2" fill="url(#drawer)"/>
                <path d="M14 6h29v12H14z" fill="white"/>
                <text x="28.5" y="15" text-anchor="middle" fill="#535a71" font-family="monospace" font-size="10">A0{{n}}</text>
                <path d="M17 22h23" stroke="#9da5b9" stroke-linecap="round" stroke-width="2"/>
              </g>
              <path d="M5 35h57v29H5z" fill="#444d71"/>
              <path d="M5 35-42 67h57l47-32v27L15 94h-57V67" fill="#42459d"/>
              <path d="M5 35-42 67h57l47-32z" fill="#313787"/>
              <path d="M5 36v14l-25 17h-22z" fill="#757adf"/>
              <g transform="matrix(1 0 -.86 .58 0 41)">
                <rect width="44" height="36" rx="3" fill="#268b7f"/>
                <path d="M5 3v30M39 3v30" stroke="#ffdf92" stroke-dasharray="3 3" stroke-width="4"/>
                <path d="M12 9v20m20-20v20" stroke="#e5eef3" stroke-width="4" stroke-dasharray="2 2"/>
                <rect x="13" y="7" width="18" height="20" rx="1" fill="#202d3f"/>
              </g>
              <rect x="-42" y="67" width="57" height="28" rx="2" fill="url(#front)"/>
              <rect x="-29" y="72" width="31" height="13" rx="1.5" fill="white"/>
              <text x="-13.5" y="82" text-anchor="middle" fill="#4a4a9a" font-family="monospace" font-size="10">A03</text>
              <path d="M-25 89h23" stroke="#cfcdff" stroke-width="2" stroke-linecap="round"/>
            </g>
          </svg>
          <h2>从一个收纳盒开始</h2>
          <p>给手边的抽屉或零件盒一个编号，再粘贴器件清单。<br>数量可以稍后补充。</p>
          <button class="primary" @click="createBox(true)"><Plus/>创建并录入物品</button>
          <button v-if="page==='items'" class="link" @click="scope='empty'">查看已用完的物品</button>
        </div>
        <template v-else-if="page==='items'">
          <div class="toolbar">
            <div v-if="(!filter||current)&&(locations.length||scope!=='stock')" class="view-switch" aria-label="显示方式" role="group">
              <button title="按物品汇总" aria-label="按物品汇总" :aria-pressed="!split" @click="split=false"><Layers3/><span>按物品</span></button>
              <button title="按位置展开" aria-label="按位置展开" :aria-pressed="split" @click="split=true"><ListTree/><span>按位置</span></button>
            </div>
            <details ref="filterMenu" class="menu" @keydown.esc.prevent="closeMenu(filterMenu)">
              <summary><ListFilter/>筛选 <b v-if="filterCount">{{filterCount}}</b></summary>
              <div class="popover">
                <label>分类<select v-model="category" aria-label="分类"><option value="">全部分类</option><option v-for="c in categories" :key="c">{{c}}</option></select></label>
                <label v-if="!filter">库存状态<select v-model="scope" aria-label="库存状态">
                  <option value="stock">有库存</option><option value="all">全部状态</option><option value="empty">已用完</option>
                </select></label>
                <label v-if="filter||scope!=='empty'">位置<select v-model="filter" aria-label="位置"><option value="">全部位置</option><option v-for="l in locations" :key="l.id" :value="String(l.id)">{{boxTitle(l)}}</option></select></label>
                <div class="menu-actions"><button @click="category='';filter='';scope='stock'">重置筛选</button><button class="primary" @click="closeMenu(filterMenu)">完成</button></div>
              </div>
            </details>
            <div class="applied-filters">
              <button v-if="category" @click="category=''">{{category}}<X/></button>
              <button v-if="!filter&&scope!=='stock'" @click="scope='stock'">{{scope==='empty'?'已用完':'全部状态'}}<X/></button>
              <button v-if="filter" @click="filter=''">{{current?.code}}<X/></button>
            </div>
            <button class="select-mode" :aria-pressed="selecting" :disabled="!visible.length" @click="selecting=!selecting"><ListChecks/>{{selecting?'取消选择':'选择'}}</button>
            <details ref="viewMenu" class="menu display-menu" @keydown.esc.prevent="closeMenu(viewMenu)">
              <summary><SlidersHorizontal/>显示</summary>
              <div class="popover">
                <label>排序依据<select v-model="sortKey"><option v-for="(label,key) in sortOptions" :key="key" :value="key">{{label}}</option></select></label>
                <label>排序方向<select v-model="descending"><option :value="false">升序</option><option :value="true">降序</option></select></label>
                <label>分组<select v-model="grouped" aria-label="分组"><option :value="true">数量模式</option><option :value="false">不分组</option></select></label>
              </div>
            </details>
            <button v-if="wide" class="icon preview-toggle" :aria-pressed="preview" :title="preview?'收起预览':'显示预览'" aria-label="物品预览" @click="togglePreview"><PanelRight/></button>
          </div>
          <div v-if="searchError" role="alert" class="error">{{searchError}} <button @click="search">重试</button></div>
          <div v-else :aria-busy="searching">
            <InventoryList v-if="visible.length" ref="inventory" :preview="wide&&preview" :rows="visible" :boxes="byId" :split="split"
              :selecting="selecting" :grouped="grouped" :columns="sortOptions" :sort-key="sortKey" :descending="descending" :filtered="!!query.trim()" :busy="busy||searching"
              @pick="pick" @browse="browse" @restock="restock($event)" @search="focusSearch" @sort="sortBy"/>
            <div v-else class="empty card">
              <LoaderCircle v-if="searching" class="spin"/>
              <template v-else-if="query||category">
                <Search/><h2>没有匹配的物品</h2><button @click="browse()">清除全部筛选</button>
                <button v-if="!filter&&scope==='stock'" @click="scope='all'">同时查找已用完的物品</button>
              </template>
              <template v-else-if="scope==='empty'">
                <Package/><h2>没有已用完的物品</h2><button @click="browse()">返回库存</button>
              </template>
              <template v-else>
                <Package/><h2>{{current?'盒内还没有物品':'还没有库存记录'}}</h2>
                <p>每行输入一个名称，一次可以录入多件物品。</p>
                <button @click="add">快速录入</button>
              </template>
            </div>
          </div>
        </template>
        <div v-else-if="page==='boxes'" class="box-list">
          <div v-for="l in visibleBoxes" :key="l.id" class="box-row">
            <button class="open-box" @click="browse(String(l.id))" :title="'查看物品 · '+boxTitle(l)">
              <BoxFolder/>
              <span class="box-title"><b>{{l.name||'未命名收纳盒'}}</b>
                <small v-if="l.parent_id">{{ancestors(l).map(boxTitle).join(' / ')}}</small>
              </span>
              <span class="box-code">{{l.code}}</span>
              <span class="box-notes">{{l.notes}}</span>
              <ChevronRight/>
            </button>
            <div class="actions">
              <button class="icon" aria-label="二维码标签" :title="'二维码标签 · '+l.code" @click="box=l;openAccess('qr')"><QrCode/></button>
              <button class="icon" aria-label="编辑收纳盒" :title="'编辑收纳盒 · '+l.code" @click="box={...l};panel='boxEdit'"><Pencil/></button>
            </div>
          </div>
          <div v-if="!visibleBoxes.length" class="empty">
            <Search/><h2>没有匹配的收纳盒</h2><button @click="boxQuery='';focusSearch()">清空搜索</button>
          </div>
        </div>
        <div v-else class="ai">
          <article class="card"><h2>1. 导出 AI 任务包</h2><p>包含物品名称、型号、备注等资料。发送给 AI 前，请先检查内容。</p>
            <a class="button" href="/api/ai/export"><Download/>下载 JSON 任务包</a>
          </article>
          <article class="card"><h2>2. 导入处理结果</h2><p>仅填充空白字段，不修改库存和已有资料。</p>
            <input type="file" accept=".json,application/json" :disabled="busy" @change="previewAI">
          </article>
          <article v-if="aiData" class="card"><h2>3. 确认 {{aiChanges.length}} 项字段补充</h2>
            <table><thead><tr><th>物品</th><th>字段</th><th>新增内容</th></tr></thead>
              <tbody><tr v-for="c in aiChanges" :key="c.id+':'+c.field"><td>{{c.name}}</td><td>{{c.field}}</td><td>{{c.value}}</td></tr></tbody>
            </table>
            <button class="primary" :disabled="busy||!aiChanges.length" @click="applyAI">确认导入</button>
          </article>
        </div>
      </section>
      </template>
    </div>
  </main>
  <dialog ref="dialog" aria-labelledby="drawer-title" @cancel.prevent="!busy&&!processing&&close()" @click.self="!busy&&!processing&&close()">
    <section v-if="panel" class="drawer" :key="panel">
      <div class="drawer-head"><h2 id="drawer-title">{{panels[panel]}}</h2>
        <button class="icon" aria-label="关闭" :disabled="busy||processing" @click="close"><X/></button>
      </div>
      <div v-if="error||notice" :key="error||notice" class="toast" :class="{error}" :role="error?'alert':'status'">
        <CheckCircle2 v-if="!error"/>{{error||notice}}
      </div>
      <div v-if="panel==='pick'" class="position-picker">
        <h3>{{choices[0].name}} {{choices[0].model}}</h3>
        <p>请选择要{{pickLabels[pickAction]}}的库存位置</p>
        <button v-for="(s,index) in choices" :key="s.location_id" :data-focus="index===0?'':undefined" @click="pick(pickAction,[s])">
          <MapPin/><b>{{s.code}}</b><span>{{byId.get(s.location_id)?.name}}</span><strong>{{positionCount(s)}}</strong><ChevronRight/>
        </button>
      </div>
      <BoxLabel v-if="panel==='qr'" :box="box" :lan="lanOrigins"/>
      <PhoneAccess v-if="panel==='phone'&&phone" :state="phone" :busy="busy" @set="setPhone" @refresh="run(loadPhone)"/>
      <template v-if="panel==='add'">
        <form @submit.prevent="addItems">
          <label>放在哪里
            <select v-model="target" required><option v-for="l in locations" :key="l.id" :value="l.id">{{boxTitle(l)}}</option></select>
          </label>
          <label>物品名称（每行一个）
            <textarea v-model="names" data-focus rows="6" placeholder="HPM5361&#10;STM32H723 开发板&#10;ICM42688 模块" required></textarea>
          </label>
          <div v-if="candidates.length" class="suggestions">
            <small>已有物品 · 选择补货可沿用资料和照片{{candidates.length===8?'（最多显示 8 项）':''}}</small>
            <button v-for="group in candidates" :key="group[0].id" type="button" :disabled="busy||processing||!!newPhoto" @click="restock(group[0],true)">
              <span>{{group[0].name}} {{group[0].model}}<small>#{{group[0].id}} · {{group.map(s=>s.code).filter(Boolean).join(' / ')}} {{summary(group)}}</small></span>
              <b>补货</b>
            </button>
            <small v-if="newPhoto">请先移除新照片，补货后可在详情中更换。</small>
          </div>
          <p v-if="suggestionError" class="warning">{{suggestionError}}</p>
          <label v-if="entries.length<=1 || count!==''">精确数量（可选）
            <input v-model.number="count" type="number" min="1" step="1" max="9007199254740991" placeholder="留空仅记录有库存">
          </label>
          <PhotoPicker v-if="entries.length<=1||newPhoto||processing" v-model:draft="newPhoto" v-model:processing="processing" :disabled="busy"/>
          <p v-if="entries.length>1000" class="error">一次最多录入 1000 项。</p>
          <p v-else-if="entries.length>1 && singleOnly" class="warning">批量录入前请清空数量和照片，或保留一个物品名称。</p>
          <p v-else>{{entries.length}} 项 · 每行创建一条新记录，同名物品也会分别保存。</p>
          <button class="primary" :disabled="busy||processing||checkingNames||!target||!entries.length||entries.length>1000||(entries.length>1&&singleOnly)">{{checkingNames?'查询已有物品…':candidates.length?'仍作为新物品录入':'录入库存'}}</button>
        </form>
        <button class="link" :disabled="busy||processing" @click="createBox(true)"><Plus/>新建收纳盒</button>
      </template>
      <form v-if="panel==='box'||panel==='boxEdit'" @submit.prevent="saveBox">
        <label>收纳盒编号<input v-model="box.code" data-focus placeholder="编号，例如 A01" required></label>
        <label>名称（可选）<input v-model="box.name" placeholder="名称，例如 MCU 开发板"></label>
        <label v-if="parents.length">上级位置
          <select v-model="box.parent_id"><option :value="null">无上级</option><option v-for="l in parents" :key="l.id" :value="l.id">{{boxTitle(l)}}</option></select>
        </label>
        <label v-if="panel==='boxEdit'">备注<textarea v-model="box.notes" placeholder="备注"></textarea></label>
        <button class="primary" :disabled="busy||!box.code.trim()">{{panel==='boxEdit'?'保存':continueAdding?'创建并继续录入':'创建收纳盒'}}</button>
        <button v-if="panel==='boxEdit'" class="danger" type="button" :disabled="busy" @click="deleteBox"><Trash2/>删除空盒</button>
        <button type="button" :disabled="busy" @click="close">取消</button>
      </form>
      <template v-if="editing && panel==='edit'">
        <div class="photo-edit">
          <PhotoPicker :id="editing.photo_id" v-model:draft="editPhoto" v-model:processing="processing" :disabled="busy" @remove="changePhoto(true)"/>
          <button v-if="editPhoto" class="primary" :disabled="busy||processing" @click="changePhoto()">保存照片</button>
        </div>
        <form @submit.prevent="saveItem">
          <label>名称<input v-model="editing.name" required></label>
          <div class="pair">
            <label>型号<input v-model="editing.model"></label><label>分类<input v-model="editing.category"></label>
            <label>标签<input v-model="editing.tags"></label><label>单位<input v-model="editing.unit"></label>
          </div>
          <label>规格<input v-model="editing.specs"></label>
          <label>备注<textarea v-model="editing.notes"></textarea></label>
          <button :disabled="busy||!editing.name.trim()">保存物品资料</button>
        </form>
        <div v-if="editPositions.length>1" class="edit-positions">
          <h3>选择位置调整库存</h3>
          <button v-for="s in editPositions" :key="s.location_id" :disabled="busy"
            :aria-pressed="hasSource&&editing.location_id===s.location_id" @click="selectSource(s)">
            <MapPin/>{{s.code}} · {{positionCount(s)}}
          </button>
        </div>
        <form v-if="editing.location_id&&hasSource" @submit.prevent="saveQuantity">
          <h3>{{editing.code}} 的库存</h3>
          <label>数量模式<select v-model="editing.mode">
            <option value="presence">仅记录存在</option><option value="exact">精确数量</option><option value="estimated">估算数量</option>
          </select></label>
          <input v-if="editing.mode!=='presence'" v-model.number="editing.quantity" aria-label="数量" type="number" min="1" max="9007199254740991" step="1" required>
          <button class="primary" :disabled="busy">保存数量</button>
          <button type="button" class="danger" :disabled="busy||processing||!!editPhoto" @click="removeStock"><Trash2/>移除此位置库存</button>
        </form>
        <div v-else-if="!editing.location_id" class="retired">
          <p>已用完 · 资料和照片会保留，补货时可继续使用。</p>
          <button class="danger" :disabled="busy||processing||!!editPhoto" @click="deleteItem"><Trash2/>永久删除物品</button>
        </div>
      </template>
      <form v-if="adjusting && (panel==='restock'||panel==='use')" @submit.prevent="adjust">
        <div>
          <h3>{{adjusting.name}} {{adjusting.model}}</h3>
          <p v-if="panel==='restock'">#{{adjusting.id}} · {{summary(positions)}}</p>
          <p v-else>从 {{adjusting.code}} 取用</p>
        </div>
        <label v-if="panel==='restock'">补货位置
          <select v-model="adjustLocation" required :disabled="busy" @change="amount=''">
            <option v-for="l in locations" :key="l.id" :value="l.id">{{boxTitle(l)}}</option>
          </select>
        </label>
        <template v-if="adjustRow?.mode==='presence'">
          <p v-if="panel==='use'">这里仅记录了有库存。确认用完后将移除此位置的库存，保留物品资料和照片。</p>
          <p v-else class="warning">这里已记录有库存，无需重复添加。请选其他位置，或在物品详情中设置实际总数。</p>
          <button v-if="panel==='use'" class="primary" :disabled="busy">确认用完</button>
        </template>
        <template v-else>
          <p v-if="adjustRow">当前库存 {{adjustRow.mode==='estimated'?'约 ':''}}{{adjustRow.quantity}} {{adjusting.unit}}</p>
          <label>{{panel==='use'?'取用数量':adjustRow?'补货数量':'补货数量（可选）'}}
            <input v-model.number="amount" type="number" data-focus min="1" step="1" :required="!!adjustRow"
              :max="panel==='use'?adjustRow?.quantity??0:9007199254740991-(adjustRow?.quantity??0)"
              :placeholder="adjustRow?'输入数量':'留空仅记录有库存'">
          </label>
          <button v-if="panel==='use'" type="button" class="link" @click="amount=adjustRow?.quantity??''">全部用完</button>
          <p v-if="after!==null&&after>=0&&Number.isSafeInteger(after)" class="result">
            {{after===0?'此位置将用完，保留物品资料和照片':'操作后库存 '+(adjustRow?.mode==='estimated'?'约 ':'')+after+' '+adjusting.unit}}
          </p>
          <button class="primary" :disabled="busy">{{panel==='restock'?'确认补货':after===0?'确认用完':'确认取用'}}</button>
        </template>
        <button v-if="panel==='restock'&&fromQuickEntry" type="button" :disabled="busy" @click="panel='add'">返回快速录入</button>
        <button v-else type="button" :disabled="busy" @click="close">取消</button>
      </form>
      <form v-if="moving && panel==='move'" @submit.prevent="move">
        <h3>{{moving.name}}</h3>
        <p>从 {{moving.code}} 转出 · {{moving.quantity===null?'仅记录存在，将整项转移':(moving.mode==='estimated'?'约 ':'')+moving.quantity+' '+moving.unit}}</p>
        <template v-if="locations.length>1">
          <label>转移到<select v-model="destination" data-focus required>
            <option :value="null" disabled>目标收纳盒</option>
            <option v-for="l in locations.filter(x=>x.id!==moving?.location_id)" :key="l.id" :value="l.id">{{l.code}} {{l.name}}</option>
          </select></label>
          <label v-if="moving.quantity!==null">转移数量（留空表示全部）
            <input v-model.number="moveAmount" type="number" min="1" :max="moving.quantity" step="1" placeholder="全部">
          </label>
          <button class="primary" :disabled="busy||destination===null">确认转移</button>
        </template>
        <p v-else>请先在收纳位置中创建另一个收纳盒。</p>
        <button type="button" :disabled="busy" @click="close">取消</button>
      </form>
    </section>
  </dialog>
</div>
</template>
<style src="./workspace.css"></style>
