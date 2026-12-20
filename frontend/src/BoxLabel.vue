<script setup lang="ts">
import { computed, ref } from 'vue'
import { Download } from 'lucide-vue-next'
import { encode } from 'uqr'

// lan lists this computer's addresses on the local network while phone access
// is on. A remembered address that is not among them is kept only if it is a
// name the user typed: a numeric one is this computer under an old address.
const props = defineProps<{ box: { id: number; code: string }; lan: string[] }>()
const saved = localStorage.getItem('labelOrigin') || ''
const numeric = /^https?:\/\/(localhost|[\d.]+|\[[\da-f:]+\])(:\d+)?$/i.test(saved)
const address = ref(props.lan.length
  ? (saved && (props.lan.includes(saved) || !numeric) ? saved : props.lan[0])
  : saved || window.location.origin)
const origin = computed(() => {
  const input = address.value.trim()
  if (!/^https?:\/\/[^\s/?#@\\]+\/?$/i.test(input)) return null
  try {
    const url = new URL(input)
    return url.hostname && url.port !== '0' ? url : null
  } catch {
    return null
  }
})
const local = computed(() => /^(localhost\.?|127\..*|0\.0\.0\.0|\[::1?\])$/i.test(origin.value?.hostname || ''))
const link = computed(() => origin.value ? origin.value.origin + '/?location=' + props.box.id : '')

// Keep a four-module quiet zone and use whole pixels for every module.
const image = computed(() => {
  if (!link.value) return ''
  const qr = encode(link.value, { ecc: 'M', border: 4 })
  const canvas = document.createElement('canvas')
  const scale = Math.ceil(600 / qr.size)
  const size = scale * qr.size
  canvas.width = size
  canvas.height = size + 88
  const ctx = canvas.getContext('2d')!
  ctx.fillStyle = '#fff'
  ctx.fillRect(0, 0, size, canvas.height)
  ctx.fillStyle = '#000'
  qr.data.forEach((row, y) => row.forEach((black, x) => {
    if (black) ctx.fillRect(x * scale, y * scale, scale, scale)
  }))
  ctx.font = 'bold 58px sans-serif'
  ctx.textAlign = 'center'
  ctx.fillText(props.box.code, size / 2, size + 54, size - 48)
  return canvas.toDataURL('image/png')
})

function download() {
  const a = document.createElement('a')
  a.href = image.value
  a.download = 'EmbedStock-' + props.box.code.replace(/[\\/:*?"<>|]/g, '_').slice(0, 80) + '.png'
  a.click()
  localStorage.setItem('labelOrigin', origin.value!.origin)
}
</script>

<template>
  <div class="label-preview">
    <label>扫码访问地址
      <input v-model="address" type="url" maxlength="256" placeholder="http://192.168.1.10:8080">
    </label>
    <p v-if="!origin" role="alert" class="error">请输入含 http:// 或 https:// 的服务地址，不含账号、密码、路径或参数。</p>
    <template v-else>
      <p v-if="local" class="warning">当前地址仅限本机，手机无法扫码打开。请先在侧栏开启“手机访问”，这里会自动填入电脑的局域网地址。</p>
      <p v-else>请先用同一网络的手机试扫。标签不包含配对信息，手机需先在“手机访问”中配对一次。</p>
      <img :src="image" :alt="box.code + ' 收纳盒二维码'">
      <code>{{ link }}</code>
      <button class="primary" @click="download"><Download :size="16"/>下载 PNG 标签</button>
      <small>下载时会在本浏览器记住地址。修改盒子编号后，原二维码仍可使用。</small>
    </template>
  </div>
</template>

<style scoped>
.label-preview { display: grid; gap: 16px; }
img { width: min(260px, 100%); margin: auto; border: 1px solid var(--line); border-radius: 12px; }
code { text-align: center; overflow-wrap: anywhere; }
</style>
