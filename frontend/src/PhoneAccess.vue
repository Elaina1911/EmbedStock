<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RefreshCw } from 'lucide-vue-next'
import { encode } from 'uqr'

const props = defineProps<{ state: { enabled: boolean; links: string[] }; busy: boolean }>()
defineEmits<{ set: [enabled: boolean]; refresh: [] }>()

// One pairing link per network the computer is on. The server lists the
// network the phone most likely shares first. A different choice is kept as
// the address for box labels too, since those are scanned by the same phone.
const address = (pairing: string) => new URL(pairing).origin
const link = ref('')
watch(() => props.state.links, links => {
  if (links.includes(link.value)) return
  const saved = localStorage.getItem('labelOrigin')
  link.value = links.find(l => address(l) === saved) || links[0] || ''
}, { immediate: true })
function remember() { localStorage.setItem('labelOrigin', address(link.value)) }
const qr = computed(() => link.value ? encode(link.value, { ecc: 'M', border: 4 }) : null)
const modules = computed(() => qr.value!.data.map((row, y) =>
  row.map((dark, x) => dark ? `M${x} ${y}h1v1h-1z` : '').join('')).join(''))
</script>

<template>
  <div class="phone">
    <template v-if="!state.enabled">
      <p>开启后电脑照常使用，同一 Wi-Fi 下的手机扫码即可查找、录入和拍照。只需配对一次，重启程序后仍然有效。</p>
      <p class="warning">请只在家庭或办公室等可信网络中开启。局域网内的数据使用未加密的 HTTP 传输。</p>
      <button class="primary" data-focus :disabled="busy" @click="$emit('set', true)">开启手机访问</button>
      <small>Windows 首次开启时可能弹出防火墙提示，请选择允许。</small>
    </template>
    <template v-else>
      <template v-if="qr">
        <label v-if="state.links.length > 1">电脑地址（选择与手机相同的网络）
          <select v-model="link" @change="remember">
            <option v-for="l in state.links" :key="l" :value="l">{{ address(l) }}</option>
          </select>
        </label>
        <svg class="qr" :viewBox="`0 0 ${qr.size} ${qr.size}`" role="img" aria-label="手机配对二维码" shape-rendering="crispEdges">
          <rect width="100%" height="100%" fill="#fff"/><path :d="modules" fill="#000"/>
        </svg>
        <p>用手机相机扫码完成配对。之后在手机浏览器打开 <code>{{ address(link) }}</code> 或扫描收纳盒标签即可。</p>
        <small>二维码相当于登录密码，不要拍照外传。扫码后打不开时，请确认手机和电脑连接同一 Wi-Fi，并在 Windows 防火墙中允许 EmbedStock。</small>
      </template>
      <template v-else>
        <p class="warning">手机访问已开启，但电脑当前没有可用的局域网地址。请连接 Wi-Fi 或网线，或检查端口是否被其他程序占用。</p>
        <button :disabled="busy" @click="$emit('refresh')"><RefreshCw/>重新检测</button>
      </template>
      <button class="danger" :disabled="busy" @click="$emit('set', false)">关闭手机访问</button>
      <small>关闭后已配对的手机立即失效，重新开启需要再次扫码。</small>
    </template>
  </div>
</template>

<style scoped>
.phone { display: grid; gap: 16px; }
.qr { width: min(260px, 100%); margin: auto; border: 1px solid var(--line); border-radius: 12px; }
code { overflow-wrap: anywhere; }
</style>
