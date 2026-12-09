<script lang="ts" setup>
import {onMounted, ref} from 'vue'
import {CheckUpdate, InstallUpdate} from '../../wailsjs/go/main/App'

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
    error.value = e instanceof Error ? e.message : String(e)
  }
  updating.value = false
}
</script>

<template>
  <div v-if="version" class="update">
    <span :class="{error}">{{ error || `Akron ${version} is available.` }}</span>
    <button class="install secondary" :disabled="updating" @click="update">{{ updating ? 'Updating…' : 'Update' }}</button>
    <button class="close" title="Close" @click="version = ''">✕</button>
  </div>
</template>

<style scoped>
.update {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-2) var(--space-4);
  border-bottom: 1px solid var(--border);
  font-size: 14px;
  background: var(--accent-bg);
}

span {
  flex: 1;
}

.install {
  padding: var(--space-1) var(--space-3);
}

.close {
  padding: var(--space-1);
  background: none;
  color: var(--muted);
}

.close:hover {
  color: var(--accent);
}
</style>
