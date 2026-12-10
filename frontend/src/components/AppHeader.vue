<script lang="ts" setup>
import {onMounted, onUnmounted, ref, useTemplateRef} from 'vue'
import {main} from '../../wailsjs/go/models'
import {Quit} from '../../wailsjs/runtime/runtime'
import AvatarPlaceholder from './AvatarPlaceholder.vue'
import logo from '../assets/logo.png'

// profile is null until it loads, or if Steam couldn't be reached; then only the name and gear show
// hideInfo swaps the name and avatar for placeholders
defineProps<{ profile: main.Profile | null, hideInfo: boolean }>()
const emit = defineEmits<{ home: [], settings: [] }>()

const open = ref(false)
const menu = useTemplateRef('menu')

const onKey = (e: KeyboardEvent) => e.key === 'Escape' && (open.value = false)
const onClick = (e: MouseEvent) => !menu.value?.contains(e.target as Node) && (open.value = false)

function openSettings() {
  open.value = false
  emit('settings')
}

onMounted(() => {
  window.addEventListener('keydown', onKey)
  window.addEventListener('click', onClick)
})
onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
  window.removeEventListener('click', onClick)
})
</script>

<template>
  <header>
    <button class="home" @click="$emit('home')"><img :src="logo" alt="" width="24" height="24"/>Akron</button>
    <div class="right">
      <div v-if="profile" class="profile">
        <AvatarPlaceholder v-if="hideInfo" :size="28"/>
        <img v-else-if="profile.avatarUrl" :src="profile.avatarUrl" alt="" width="28" height="28"/>
        <span v-if="hideInfo" class="redacted" style="width: 72px"></span>
        <span v-else>{{ profile.name }}</span>
      </div>
      <div ref="menu" class="menu">
        <button :title="$t('common.menu')" :aria-label="$t('common.menu')" aria-haspopup="menu" :aria-expanded="open" @click="open = !open">
          <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8"
               stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <circle cx="12" cy="12" r="3"/>
            <path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>
          </svg>
        </button>
        <div v-if="open" class="dropdown" role="menu">
          <button role="menuitem" @click="openSettings">{{ $t('common.settings') }}</button>
          <button role="menuitem" @click="Quit()">{{ $t('common.quit') }}</button>
        </div>
      </div>
    </div>
  </header>
</template>

<style scoped>
header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--space-2) var(--space-4);
  border-bottom: 1px solid var(--border);
  background: var(--bg);
}

.right {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}

.profile {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font-size: 14px;
}

.profile img {
  border-radius: var(--radius);
}

button {
  display: flex;
  padding: var(--space-1);
  background: none;
  color: var(--muted);
}

button:hover {
  color: var(--accent);
}

.home {
  align-items: center;
  gap: var(--space-2);
  color: var(--text);
  font-weight: bold;
}

.menu {
  position: relative;
}

.dropdown {
  position: absolute;
  top: calc(100% + var(--space-1));
  right: 0;
  z-index: 2;
  display: flex;
  flex-direction: column;
  min-width: 120px;
  padding: var(--space-1);
  background: var(--bg-raised);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
}

.dropdown button {
  padding: var(--space-2) var(--space-3);
  border-radius: var(--radius);
  color: var(--text);
  font-size: 14px;
}

.dropdown button:hover {
  background: var(--surface);
}
</style>
