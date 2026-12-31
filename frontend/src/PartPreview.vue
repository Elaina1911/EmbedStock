<script setup lang="ts">
import {computed} from 'vue'
import type {Stock} from './stock'
import PartIcon from './PartIcon.vue'

const props = defineProps<{item:Stock}>()
const kind = computed(()=>{
  const label = props.item.category
  if (/无线|蓝牙|射频|Wi-?Fi|开发板|模块|PCB/i.test(label)) return 'board'
  if (/芯片|控制器|电源|传感|MCU|\bIC\b/i.test(label)) return 'chip'
  return 'other'
})
</script>
<template>
  <div class="part-preview" :class="{illustration:!item.photo_id}">
    <img v-if="item.photo_id" :key="item.photo_id" :src="'/api/photos/'+item.photo_id" :alt="item.name+'的照片'">
    <PartIcon v-else-if="kind==='other'" :category="item.category"/>
    <svg v-else viewBox="0 0 280 184" aria-hidden="true" class="drawing">
      <defs>
        <linearGradient id="board-surface" x2="1" y2="1">
          <stop stop-color="#457a71"/><stop offset="1" stop-color="#163e39"/>
        </linearGradient>
        <linearGradient id="metal" x2="0" y2="1">
          <stop stop-color="#818994"/><stop offset=".36" stop-color="#f5f7fc"/><stop offset=".65" stop-color="#b3bdc5"/><stop offset="1" stop-color="#7f8996"/>
        </linearGradient>
        <linearGradient id="package" x2=".9" y2="1">
          <stop stop-color="#59616c"/><stop offset=".65" stop-color="#313841"/><stop offset="1" stop-color="#1f252c"/>
        </linearGradient>
        <g id="legs">
          <path v-for="n in 10" :key="n" :d="'M'+(n*8-46)+' 39v14h4V39'" fill="url(#metal)" stroke="#7a828d" stroke-width=".5"/>
        </g>
        <g id="processor">
          <use v-for="angle in [0,90,180,270]" :key="angle" href="#legs" :transform="'rotate('+angle+')'"/>
          <rect x="-43" y="-43" width="86" height="86" rx="5" fill="#15191e"/>
          <rect x="-46" y="-46" width="86" height="86" rx="5" fill="url(#package)" stroke="#5c6571"/>
          <circle cx="-36" cy="-36" r="3.1" fill="#252a34" stroke="#727a83"/>
          <path d="M-20 -7h34M-20 -1h24M-20 5h29" stroke="#939aa2" stroke-width="2.4"/>
          <path d="M12 15v9m3-9v9m5-9v9m4-9v9" stroke="#99a2ab" stroke-width="1.5"/>
        </g>
      </defs>
      <g v-if="kind==='board'" transform="matrix(.83 .41 -.74 .54 140 89)">
        <rect x="-89" y="-53" width="184" height="112" fill="#0d2d28" rx="7"/>
        <rect x="-92" y="-58" width="184" height="112" rx="7" fill="url(#board-surface)" stroke="#779990"/>
        <path d="M-68 -26h15l23 23h46l26-26h31M-50 43V22l30-30h36l28 28h34M-42 44V26l25-25h32l28 28h34M-35 -42v12l25 25m20 48v-60l23-23h17" stroke="#7fa999" stroke-width="1.3" fill="none" opacity=".6"/>
        <path d="M-70 37h10l21-21v-45l-11-11h-20M-65 32h6l16-16v-44l-8-8h-12M-20-10v-26h38l9 9h17M-16-15v-17h32l9 9h19M50 35h-29l-10-10v-35" fill="none" stroke="#8ec1b6" opacity=".65"/>
        <g v-for="edge in [-51,47]" :key="edge" :transform="'translate(0 '+edge+')'">
          <g v-for="n in 18" :key="n" :transform="'translate('+(n*10-95)+' 0)'">
            <circle r="3.45" fill="#edc876"/><circle r="1.85" fill="#102624"/>
          </g>
        </g>
        <g fill="#222933">
          <rect v-for="n in 5" :key="n" x="-61" :y="n*12-40" width="12" height="6" stroke="#bec2c6" stroke-width="1"/>
          <rect x="29" y="-27" width="18" height="26" rx="2"/>
        </g>
        <rect x="-98" y="-23" width="32" height="43" rx="3" fill="#666e76"/>
        <rect x="-102" y="-27" width="32" height="43" rx="3" fill="url(#metal)" stroke="#898e91"/>
        <path d="M-99 -19v27" stroke="#333c43" stroke-width="3"/>
        <path d="M58 31V-32h7v44h7v-44h7v44h7V-32" stroke="#d3b166" fill="none" stroke-width="3"/>
        <use href="#processor" transform="translate(-12 -5) scale(.63)"/>
        <g v-for="n in 4" :key="n" :transform="'translate('+(n*9-41)+' 31)'">
          <rect x="-2.5" width="5" height="10" rx=".8" fill="#c4c3ba"/>
          <rect x="-2.5" y="2" width="5" height="6" fill="#463b31"/>
        </g>
        <rect x="32" y="16" width="11" height="17" rx="4" fill="url(#metal)"/>
      </g>
      <use v-else href="#processor" transform="matrix(1.13 .62 -1.08 .71 141 94)"/>
    </svg>
    <small v-if="!item.photo_id">{{item.category?'分类示意':'暂无照片'}}</small>
  </div>
</template>
<style scoped>
.part-preview { height:clamp(160px,23vh,240px); display:grid; place-items:center; overflow:hidden; position:relative; border-radius:10px; background:var(--bg); border:1px solid var(--line) }
.part-preview.illustration { height:clamp(139px,21vh,205px); background:radial-gradient(circle,color-mix(in srgb,var(--muted) 19%,transparent) .7px,transparent 1px) center / 14px 14px,var(--bg) }
img,.drawing { width:100%; height:100%; object-fit:contain; position:absolute; inset:0 }
.drawing,.item-icon { filter:drop-shadow(0 12px 8px #192b3b30) }
.part-preview .item-icon { background:none; border:0; width:90px; height:90px }
.part-preview :deep(.item-icon svg) { width:90px; height:90px }
small { position:absolute; bottom:6px; right:9px; font-size:11px; background:var(--bg) }
</style>
