<script lang="ts" setup>
import {onMounted, onUnmounted, ref} from 'vue'
import {ClearCache, GetPerfectGames} from '../../wailsjs/go/main/App'
import {main} from '../../wailsjs/go/models'
import {EventsOn} from '../../wailsjs/runtime/runtime'
import GamesTable from './GamesTable.vue'

defineEmits<{ back: [] }>()

const result = ref<main.PerfectGames | null>(null)
const progress = ref('')
const error = ref('')
const loading = ref(false)
const confirming = ref(false)

async function load(clearCache: boolean) {
  confirming.value = false
  error.value = ''
  progress.value = ''
  loading.value = true
  try {
    if (clearCache) {
      await ClearCache()
    }
    result.value = await GetPerfectGames()
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    loading.value = false
  }
}

let stopListening: () => void
onMounted(() => {
  stopListening = EventsOn('scan:progress', (done: number, total: number) => {
    progress.value = `Scanning ${done} / ${total} games…`
  })
  load(false)
})
onUnmounted(() => stopListening())
</script>

<template>
  <main class="perfect">
    <button class="back" @click="$emit('back')">← Back</button>
    <header>
      <h1>Perfect Games <span v-if="result" class="count">{{ result.games.length }}</span></h1>
      <div class="actions">
        <span v-if="result" class="hint">Updated {{ new Date(result.fetchedAt * 1000).toLocaleString() }}</span>
        <button :disabled="loading || confirming" @click="confirming = true">
          {{ loading ? 'Scanning…' : 'Clear cache' }}
        </button>
      </div>
    </header>

    <div v-if="confirming" class="confirm">
      <span>The cache will be cleared and your whole library will be scanned again. This can take a while.</span>
      <button @click="load(true)">OK</button>
      <button class="secondary" @click="confirming = false">Cancel</button>
    </div>

    <p v-if="loading" class="hint">{{ progress || 'Loading your library…' }}</p>
    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="result?.privateGames" class="hint">
      {{ result.privateGames }} game(s) were skipped because Steam keeps their achievements private.
    </p>

    <GamesTable v-if="result && result.games.length" :games="result.games"/>
    <p v-else-if="result && !loading" class="hint">No perfect games yet.</p>
  </main>
</template>

<style scoped>
.perfect {
  max-width: 900px;
  margin: 0 auto;
  padding: 24px;
}

header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
}

.count {
  background: #C00000;
  border-radius: 4px;
  padding: 0 8px;
  font-size: .7em;
  vertical-align: middle;
}

.actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

button {
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

button:disabled {
  cursor: default;
  opacity: .6;
}

.confirm {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: 6px;
  background: rgba(255, 193, 7, .15);
}

.confirm span {
  flex: 1;
}

.secondary {
  background: rgba(255, 255, 255, .15);
  color: inherit;
}

.back {
  padding: 4px 0;
  background: none;
  color: inherit;
  opacity: .7;
}

.back:hover {
  opacity: 1;
}
</style>
