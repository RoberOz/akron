<script lang="ts" setup>
import {computed, onMounted, onUnmounted, ref} from 'vue'
import {ClearCache, GetLibrary} from '../../wailsjs/go/main/App'
import {main} from '../../wailsjs/go/models'
import {EventsOn} from '../../wailsjs/runtime/runtime'
import GamesTable from './GamesTable.vue'

// Both pages read the same cached library and only differ in which games they show
const props = defineProps<{ mode: 'perfect' | 'almost' }>()
defineEmits<{ back: [] }>()

const library = ref<main.Library | null>(null)
const progress = ref('')
const error = ref('')
const loading = ref(false)
const confirming = ref(false)
const minPercent = ref(80)

async function load(clearCache: boolean) {
  confirming.value = false
  error.value = ''
  progress.value = ''
  loading.value = true
  try {
    if (clearCache) {
      await ClearCache()
    }
    library.value = await GetLibrary()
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

const title = computed(() => props.mode === 'perfect' ? 'Perfect Games' : 'Almost Perfect')

// An empty or out-of-range input falls back to the nearest valid value
const threshold = computed(() => Math.min(99, Math.max(1, Math.floor(minPercent.value) || 1)))

const games = computed(() => {
  const all = library.value?.games ?? []
  if (props.mode === 'perfect') {
    return all.filter(g => g.completed)
  }
  return all.filter(g => !g.completed && g.total > 0 && g.unlocked * 100 >= threshold.value * g.total)
})
</script>

<template>
  <main class="page">
    <button class="back" @click="$emit('back')">← Back</button>
    <header>
      <h1>{{ title }} <span v-if="library" class="count">{{ games.length }}</span></h1>
      <div class="actions">
        <span v-if="library" class="hint">Updated {{ new Date(library.fetchedAt * 1000).toLocaleString() }}</span>
        <button :disabled="loading || confirming" @click="confirming = true">
          {{ loading ? 'Scanning…' : 'Clear cache' }}
        </button>
      </div>
    </header>

    <label v-if="mode === 'almost'" class="threshold">
      At least
      <input v-model.number="minPercent" type="number" min="1" max="99" step="1"/>
      % of achievements unlocked
    </label>

    <div v-if="confirming" class="confirm">
      <span>The cache will be cleared and your whole library will be scanned again. This can take a while.</span>
      <button @click="load(true)">OK</button>
      <button class="secondary" @click="confirming = false">Cancel</button>
    </div>

    <p v-if="loading" class="hint">{{ progress || 'Loading your library…' }}</p>
    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="library?.privateGames" class="hint">
      {{ library.privateGames }} game(s) were skipped because Steam keeps their achievements private.
    </p>

    <GamesTable v-if="games.length" :games="games" :show-progress="mode === 'almost'"/>
    <p v-else-if="library && !loading" class="hint">
      {{ mode === 'perfect' ? 'No perfect games yet.' : `No unfinished games at ${threshold}% or more.` }}
    </p>
  </main>
</template>

<style scoped>
.page {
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

.threshold input {
  width: 4em;
  padding: 4px 6px;
  border: none;
  border-radius: 4px;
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
