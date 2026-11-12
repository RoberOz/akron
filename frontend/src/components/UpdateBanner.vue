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
    <button class="install" :disabled="updating" @click="update">{{ updating ? 'Updating…' : 'Update' }}</button>
    <button class="close" title="Close" @click="version = ''">✕</button>
  </div>
</template>

<style scoped>
.update {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 16px;
  font-size: 14px;
  background: rgba(112, 173, 71, .2);
}

span {
  flex: 1;
}

button {
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font: inherit;
}

.install {
  padding: 4px 12px;
  background: #70AD47;
  color: white;
}

.install:disabled {
  cursor: default;
  opacity: .6;
}

.close {
  padding: 4px;
  background: none;
  color: inherit;
  opacity: .7;
}

.close:hover {
  opacity: 1;
}
</style>
