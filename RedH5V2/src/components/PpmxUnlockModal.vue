<script setup lang="ts">
import { usePpmxLocale } from '@/pages/ppmx-home/composables/usePpmxLocale'
import type { LocalizedText } from '@/pages/ppmx-home/types'

defineOptions({ name: 'PpmxUnlockModal' })

const props = defineProps<{
  modelValue: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  activate: []
  reject: []
}>()

const { pickText } = usePpmxLocale()

const unlockText = {
  title: {
    es: '¡Descarga el APK para jugar!',
    en: 'Download the APK to play!',
    zh: '下载 APK 即可解锁游戏！',
  },
  sub: {
    es: 'Instala la App oficial de PP.MX para entrar a todos los juegos con acceso más rápido y estable.',
    en: 'Install the official PP.MX App to enter all games with faster and smoother access.',
    zh: '安装 PP.MX 官方客户端，立即解锁全部游戏，体验更流畅！',
  },
  go: { es: 'Descargar APK', en: 'Download APK', zh: '立即下载 APK' },
  no: { es: 'Más tarde', en: 'Maybe later', zh: '暂不下载' },
} satisfies Record<string, LocalizedText>

function reject() {
  emit('update:modelValue', false)
  emit('reject')
}

function activate() {
  emit('update:modelValue', false)
  emit('activate')
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="props.modelValue"
      class="ppmx-unlock-modal"
      role="dialog"
      aria-modal="true"
      :aria-label="pickText(unlockText.title)"
    >
      <button class="ppmx-unlock-modal__backdrop" type="button" :aria-label="pickText(unlockText.no)" @click="reject" />

      <section class="ppmx-unlock-card">
        <span class="ppmx-unlock-glow" />
        <div class="ppmx-unlock-body">
          <div class="ppmx-unlock-hero">
            <span class="ppmx-unlock-coin"><i class="fa-solid fa-mobile-screen-button" /></span>
            <span class="ppmx-unlock-lock"><i class="fa-solid fa-download" /></span>
            <span class="ppmx-unlock-spark s1" />
            <span class="ppmx-unlock-spark s2" />
            <span class="ppmx-unlock-spark s3" />
          </div>
          <h2 class="ppmx-unlock-title">{{ pickText(unlockText.title) }}</h2>
          <p class="ppmx-unlock-sub">{{ pickText(unlockText.sub) }}</p>
          <div class="ppmx-unlock-actions">
            <button class="ppmx-unlock-btn ppmx-unlock-btn--go" type="button" @click="activate">
              <i class="fa-solid fa-download" />
              <span>{{ pickText(unlockText.go) }}</span>
            </button>
            <button class="ppmx-unlock-btn ppmx-unlock-btn--no" type="button" @click="reject">
              <span>{{ pickText(unlockText.no) }}</span>
            </button>
          </div>
        </div>
      </section>
    </div>
  </Teleport>
</template>
