<script setup lang="ts">
import {onMounted,onUnmounted,ref} from 'vue'

const props=defineProps<{
  dialog: HTMLDialogElement|null
  host: {
    addEventListener:(event:'message',callback:(e:MessageEvent)=>void)=>void
    removeEventListener:(event:'message',callback:(e:MessageEvent)=>void)=>void
  }
}>()
const maximized=ref(false)
function state(e:MessageEvent) {
  maximized.value=e.data==='maximized'
}
const key=new URLSearchParams(location.hash.slice(1)).get('window')
const failed=ref(false)
async function send(command:string) {
  try {
    const response=await fetch('/api/window/'+command,{
      method:'POST', headers:{'X-EmbedStock-Window':key || ''}, signal:AbortSignal.timeout(3000)
    })
    failed.value=!response.ok
  } catch {
    failed.value=true
  }
}
function draggable(e:MouseEvent) {
  return e.button===0 && e.target instanceof Element &&
    e.target.closest('.brand,.heading,.drawer-head') &&
    !e.target.closest('button,input,a,select,.search')
}
let start: MouseEvent|null=null
function down(e:MouseEvent) {
  start=draggable(e)?e:null
}
function move(e:MouseEvent) {
  if (!start || !(e.buttons&1)) { start=null; return }
  if (Math.hypot(e.screenX-start.screenX,e.screenY-start.screenY)<4) return
  start=null
  send('move')
}
function doubleClick(e:MouseEvent) {
  if (draggable(e)) send('maximize')
}
onMounted(()=>{
  props.host.addEventListener('message',state)
  send('ready')
  window.addEventListener('mousedown',down)
  window.addEventListener('mousemove',move)
  window.addEventListener('dblclick',doubleClick)
})
onUnmounted(()=>{
  props.host.removeEventListener('message',state)
  window.removeEventListener('mousedown',down)
  window.removeEventListener('mousemove',move)
  window.removeEventListener('dblclick',doubleClick)
})
</script>
<template>
  <Teleport :to="dialog || 'body'" :disabled="!dialog">
    <div class="window-controls">
      <span v-if="failed" role="alert">窗口操作失败，可按 Alt+F4 退出</span>
      <button aria-label="最小化" title="最小化" @click="send('minimize')">
        <svg viewBox="0 0 16 16"><path d="M2 8.5h12"/></svg>
      </button>
      <button :aria-label="maximized?'还原':'最大化'" :title="maximized?'还原':'最大化'" @click="send('maximize')">
        <svg viewBox="0 0 16 16">
          <path v-if="maximized" d="M5 4.5v-2h8.5V11h-2m-9-6h8.5v8.5H2.5z"/>
          <rect v-else x="2.5" y="2.5" width="11" height="11" rx="1"/>
        </svg>
      </button>
      <button aria-label="关闭应用" title="关闭应用" @click="send('close')">
        <svg viewBox="0 0 16 16"><path d="m2.5 2.5 11 11m0-11-11 11"/></svg>
      </button>
    </div>
    <template v-if="!maximized">
      <div v-for="edge in ['n','s','w','e','nw','ne','sw','se']" :key="edge"
        :class="['resize',edge]" :style="{cursor:edge+'-resize'}"
        @mousedown.left.prevent="send(edge)"/>
    </template>
  </Teleport>
</template>

<style scoped>
.window-controls { position:fixed; top:0; right:0; display:flex; z-index:5; background:var(--surface) }
.window-controls span { position:absolute; right:0; top:100%; padding:8px; white-space:nowrap; color:var(--ink); background:var(--surface); border:1px solid var(--line) }
.window-controls button { background:transparent; color:var(--muted); border:0; border-radius:0; width:42px; height:38px; padding:0 }
.window-controls button:hover { color:var(--ink); background:var(--line) }
.window-controls button:last-child:hover { color:white; background:#c42b1c }
.window-controls svg { stroke:currentColor; fill:none; width:14px; height:14px; stroke-width:1.2 }
.resize { position:fixed; z-index:6; width:5px; height:5px }
.n,.s { width:100vw; left:0 }
.e,.w { height:100dvh; top:0 }
.n,.nw,.ne { top:0 }
.s,.sw,.se { bottom:0 }
.w,.nw,.sw { left:0 }
.e,.ne,.se { right:0 }
.nw,.ne,.sw,.se { width:9px; height:9px }
</style>
