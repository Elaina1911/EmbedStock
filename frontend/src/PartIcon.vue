<script setup lang="ts">
import {computed} from 'vue'
import {Activity, CircuitBoard, Cpu, Package, Plug, Radio, Scan, Zap} from 'lucide-vue-next'

// Decorative category marks only. Never infer or store part data from the name.
const props = defineProps<{category:string; compact?:boolean}>()
const symbols = {radio:Radio,board:CircuitBoard,passive:Activity,pin:Plug,power:Zap,sensor:Scan,ic:Cpu,'':Package}
const kind = computed(() => {
  const label = props.category
  if (/无线|蓝牙|射频|Wi-?Fi/i.test(label)) return 'radio'
  if (/开发板|模块|PCB/i.test(label)) return 'board'
  if (/电阻|电容|电感|无源/.test(label)) return 'passive'
  if (/连接器|接插件|排针/.test(label)) return 'pin'
  if (/电源|稳压/.test(label)) return 'power'
  if (/传感|陀螺仪/.test(label)) return 'sensor'
  if (/芯片|控制器|MCU|\bIC\b/i.test(label)) return 'ic'
  return ''
})
</script>
<template>
  <span class="item-icon" aria-hidden="true">
    <component v-if="compact" :is="symbols[kind]"/>
    <Package v-else-if="!kind"/>
    <svg v-else viewBox="0 0 32 32" fill="none" class="part" stroke-linejoin="round">
      <g v-if="kind==='radio'||kind==='board'">
        <rect x="6" y="3" width="20" height="26" rx="2.5" fill="#185650"/>
        <rect x="6" y="2" width="20" height="25" rx="2.5" fill="#299286"/>
        <path d="M8 6v18m16-18v18" stroke="#ffe19b" stroke-dasharray="2 2" stroke-width="2"/>
        <path v-if="kind==='radio'" d="M12 11V5h3v4h3V5h3v6" stroke="#ffe19b" stroke-width="1.6"/>
        <rect v-else x="12" y="1" width="8" height="7" rx="1" fill="#a6b6bf"/>
        <rect x="11" y="12" width="10" height="10" rx="1" :fill="kind==='radio'?'#ced9df':'#25393f'"/>
        <path d="M12 24h4" stroke="#f4cb77" stroke-width="2"/>
      </g>
      <g v-else-if="kind==='pin'">
        <path d="M7 5v21M13 5v21M19 5v21M25 5v21" stroke="#c99138" stroke-width="3"/>
        <rect x="3" y="10" width="26" height="10" rx="2" fill="#28393f"/>
        <rect x="3" y="10" width="26" height="5" rx="1" fill="#58727c"/>
      </g>
      <g v-else-if="kind==='passive'" transform="rotate(-27 16 16)">
        <rect x="3" y="10" width="26" height="13" rx="2" fill="#8b9da9"/>
        <rect x="3" y="9" width="26" height="11" rx="2" fill="#cbd4db"/>
        <path d="M8 9h16v14H8z" :fill="category.includes('电容')?'#b97c3c':'#344755'"/>
        <path d="M8 10h16" stroke="#fff" stroke-opacity=".3" stroke-width="2"/>
        <path v-if="category.includes('电阻')" d="M12 14h8m-8 3h5" stroke="#d5dde2"/>
      </g>
      <g v-else>
        <path d="M5 9h22M5 14h22M5 19h22M5 24h22" stroke="#96a5b0" stroke-width="3"/>
        <rect x="8" y="4" width="16" height="25" rx="2" fill="#202f38"/>
        <rect x="8" y="3" width="16" height="23" rx="2" :fill="kind==='sensor'?'#496ea0':'#435565'"/>
        <circle cx="11.5" cy="6.5" r="1.2" fill="#c8d3d6"/>
        <path v-if="kind==='power'" d="m18 8-6 9h4l-2 6 6-9h-4z" fill="#ffd37b"/>
        <circle v-else-if="kind==='sensor'" cx="16" cy="15" r="4.3" stroke="#b4d4f5" stroke-width="2"/>
        <path v-else d="M12 14h8m-8 3h5" stroke="#92bcc8" stroke-width="1.5"/>
      </g>
    </svg>
  </span>
</template>
<style scoped>
.item-icon .part { width:26px; height:26px }
</style>
