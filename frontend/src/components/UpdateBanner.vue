<script lang="ts" setup>
import {onMounted, ref} from 'vue'
import {CheckUpdate, InstallUpdate} from '../../wailsjs/go/main/App'
import {errorText} from '../i18n'

const version = ref('') // the newer version, "" when up to date or closed
const updating = ref(false)
const error = ref('')

onMounted(async () => {
  version.value = await CheckUpdate()
})

async function update() {
  updating.value = true
  error.value = ''
  try {
    await InstallUpdate() // Akron restarts when it's done
  } catch (e) {
    error.value = errorText(e)
  }
  updating.value = false
}
</script>

<template>
  <div v-if="version" class="update">
    <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8"
         stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <circle cx="12" cy="12" r="9"/>
      <path d="M12 11v5M12 8h.01"/>
    </svg>
    <span :class="{error}">{{ error || $t('update.available', {version}) }}</span>
    <button class="install" :disabled="updating" @click="update">{{ updating ? $t('update.updating') : $t('update.update') }}</button>
    <button class="close" :title="$t('common.close')" @click="version = ''">✕</button>
  </div>
</template>

<style scoped>
/* Floats over the page right under the header: absolute without "top" keeps its in-flow position but takes no space */
.update {
  position: absolute;
  z-index: 1;
  left: 5%;
  right: 5%;
  display: flex;
  align-items: center;
  gap: var(--space-3);
  margin-top: var(--space-2);
  padding: var(--space-2) var(--space-4);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  font-size: 14px;
  background: var(--orange-bg);
  box-shadow: var(--shadow);
}

svg {
  flex-shrink: 0;
  color: var(--orange);
}

span {
  flex: 1;
}

.install {
  padding: var(--space-1) var(--space-3);
  background: none;
  color: var(--orange);
}

.close {
  padding: var(--space-1);
  background: none;
  color: var(--muted);
}

.close:hover {
  color: var(--orange);
}
</style>
