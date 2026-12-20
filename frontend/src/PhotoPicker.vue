<script setup lang="ts">
import { computed, ref } from 'vue'
import { Camera, ImagePlus, Trash2, Undo2 } from 'lucide-vue-next'

const props = defineProps<{ id?: number; disabled: boolean }>()
defineEmits<{ remove: [] }>()
const draft = defineModel<string>('draft',{required:true})
const processing = defineModel<boolean>('processing',{required:true})
const camera = ref<HTMLInputElement>()
const album = ref<HTMLInputElement>()
const error = ref('')
const preview = computed(() => draft.value || (props.id ? '/api/photos/' + props.id : ''))

async function choose(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || processing.value || props.disabled) return
  error.value = ''
  if (file.size > 25 * 1024 * 1024 || file.type === 'image/svg+xml') {
    error.value = '请选择 25 MB 以内的相机照片。'
    return
  }
  processing.value = true
  const url = URL.createObjectURL(file)
  try {
    const img = new Image()
    img.src = url
    await img.decode()
    const canvas = document.createElement('canvas')
    const ctx = canvas.getContext('2d')!
    // Drawing the decoded image applies camera orientation and drops EXIF.
    for (const edge of [1440,1080,800]) {
      const ratio = Math.min(1,edge/Math.max(img.naturalWidth,img.naturalHeight))
      canvas.width = Math.max(1,Math.round(img.naturalWidth*ratio))
      canvas.height = Math.max(1,Math.round(img.naturalHeight*ratio))
      ctx.fillStyle = '#fff'
      ctx.fillRect(0,0,canvas.width,canvas.height)
      ctx.drawImage(img,0,0,canvas.width,canvas.height)
      const blob = await new Promise<Blob|null>(resolve => canvas.toBlob(resolve,'image/jpeg',0.83))
      if (!blob || blob.size > 700 * 1024) continue
      draft.value = await new Promise<string>((resolve,reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(String(reader.result))
        reader.onerror = reject
        reader.readAsDataURL(blob)
      })
      return
    }
    error.value = '照片压缩后仍过大，请裁剪后再试。'
  } catch {
    error.value = '此浏览器无法读取照片，请选择 JPEG 或 PNG 格式。'
  } finally {
    URL.revokeObjectURL(url)
    processing.value = false
  }
}
</script>

<template>
  <div class="photo-picker">
    <img v-if="preview" :src="preview" alt="器件照片" @error="error='无法加载照片，请刷新后重试。'">
    <div class="actions">
      <input ref="camera" hidden type="file" accept="image/*" capture="environment" aria-label="拍摄器件" @change="choose">
      <input ref="album" hidden type="file" accept="image/*" aria-label="选择器件照片" @change="choose">
      <button type="button" :disabled="disabled||processing" @click="camera?.click()"><Camera/>拍照</button>
      <button type="button" :disabled="disabled||processing" @click="album?.click()"><ImagePlus/>选照片</button>
      <button v-if="draft" type="button" :disabled="disabled||processing" @click="draft='';error=''"><Undo2/>撤销</button>
      <button v-else-if="id" type="button" class="icon danger" aria-label="删除照片" :disabled="disabled||processing" @click="$emit('remove')"><Trash2/></button>
    </div>
    <small v-if="processing" role="status">正在压缩照片…</small>
    <p v-if="error" role="alert" class="error">{{error}}</p>
  </div>
</template>

<style scoped>
.photo-picker { display:grid; gap:10px; min-width:0 }
img { display:block; width:100%; max-height:36vh; object-fit:contain; border-radius:12px; background:var(--bg) }
.actions { flex-wrap:wrap; gap:8px }
button { padding:8px 11px; font-size:13px }
</style>
