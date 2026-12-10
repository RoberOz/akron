<script lang="ts" setup>
import {computed, onMounted, onUnmounted, ref} from 'vue'
import {ClearCache, GetLibrary, SetHidden} from '../../wailsjs/go/main/App'
import {main} from '../../wailsjs/go/models'
import {EventsOn} from '../../wailsjs/runtime/runtime'
import {formatDateTime, formatPercent} from '../dates'
import {errorText} from '../i18n'
import {useI18n} from 'vue-i18n'
import GamesTable from './GamesTable.vue'
import AchievementsPanel from './AchievementsPanel.vue'

// All pages read the same cached library and only differ in which games they show
const props = defineProps<{ mode: 'perfect' | 'almost' | 'hidden' | 'unplayed' }>()
const emit = defineEmits<{ back: [] }>()
const {t} = useI18n()

const library = ref<main.Library | null>(null)
const selected = ref<main.GameStats | null>(null)
const progress = ref('')
const error = ref('')
const loading = ref(false)
const confirming = ref(false)
const minPercent = ref(80)
// Games the user hid from Almost Perfect or Not Started (appid → Unix time hidden); they're listed again, in grey,
// while showHidden is on
const hidden = ref(new Map<number, number>())
const showHidden = ref(false)

async function load() {
  error.value = ''
  progress.value = ''
  loading.value = true
  try {
    library.value = await GetLibrary()
    hidden.value = new Map(Object.entries(library.value.hidden ?? {}).map(([id, at]) => [Number(id), at]))
  } catch (e) {
    error.value = errorText(e)
  } finally {
    loading.value = false
  }
}

// The library is rescanned the next time a page is opened
async function clearCache() {
  confirming.value = false
  try {
    await ClearCache()
    emit('back')
  } catch (e) {
    error.value = errorText(e)
  }
}

async function toggleHidden(g: main.GameStats) {
  const hide = !hidden.value.has(g.appId)
  try {
    await SetHidden(g.appId, hide)
    hide ? hidden.value.set(g.appId, Math.floor(Date.now() / 1000)) : hidden.value.delete(g.appId)
    selected.value = null
  } catch (e) {
    error.value = errorText(e)
  }
}

let stopListening: () => void
onMounted(() => {
  stopListening = EventsOn('scan:progress', (done: number, total: number) => {
    progress.value = t('common.scanning', {done, total})
  })
  load()
})
onUnmounted(() => stopListening())

// Progress columns only apply to the Almost Perfect and Hidden Games pages; hiding to every page but Perfect Games
const showProgress = props.mode === 'almost' || props.mode === 'hidden'
const canHide = props.mode !== 'perfect'

// The input keeps only digits and caps the value at 100; an empty input counts as 0
function setMinPercent(e: Event) {
  const input = e.target as HTMLInputElement
  const digits = input.value.replace(/\D/g, '')
  input.value = digits && String(Math.min(100, Number(digits)))
  minPercent.value = Number(input.value)
}

// Arrow keys step the value by 1, like a number input
function stepMinPercent(step: number) {
  minPercent.value = Math.min(100, Math.max(0, minPercent.value + step))
}

// 100%: Steam counts the game as completed and nothing was added since (same rule as GameStats.Perfect in Go)
const isPerfect = (g: main.GameStats) => g.completed && g.unlocked === g.total

// Not Started: unplayed games; Almost Perfect: unfinished games at or above the threshold. Hidden ones included
const candidates = computed(() => (library.value?.games ?? []).filter(props.mode === 'unplayed'
    ? g => g.playtime === 0
    : g => !isPerfect(g) && g.total > 0 && g.unlocked * 100 >= minPercent.value * g.total))
const hiddenCount = computed(() => candidates.value.filter(g => hidden.value.has(g.appId)).length)

const games = computed(() => {
  if (props.mode === 'perfect') {
    // Also show games that lost their 100% to new achievements or sets, so they stand out as red rows
    const before = new Set(library.value?.perfectBefore ?? [])
    return (library.value?.games ?? []).filter(g => g.completed || before.has(g.appId))
  }
  if (props.mode === 'hidden') {
    // Every hidden game, whatever the Almost Perfect threshold is
    return (library.value?.games ?? []).filter(g => hidden.value.has(g.appId))
  }
  return showHidden.value ? candidates.value : candidates.value.filter(g => !hidden.value.has(g.appId))
})

const perfectCount = computed(() => games.value.filter(isPerfect).length)
const brokenCount = computed(() => props.mode === 'perfect' ? games.value.length - perfectCount.value : 0)
</script>

<template>
  <main class="page">
    <button class="back" @click="$emit('back')">{{ $t('common.back') }}</button>
    <header>
      <h1>
        {{ $t(`pages.${mode}.title`) }}
        <span v-if="library" class="count">{{ mode === 'perfect' ? perfectCount : games.length }}</span>
        <span v-if="brokenCount" class="broken">{{ $t('games.broken', {n: brokenCount}) }}</span>
      </h1>
      <div class="actions">
        <span v-if="library" class="hint">{{ $t('games.updated', {date: formatDateTime(library.fetchedAt)}) }}</span>
        <button :disabled="loading || confirming" @click="confirming = true">
          {{ loading ? $t('games.scanning') : $t('games.clearCache') }}
        </button>
      </div>
    </header>

    <div v-if="mode === 'almost' || mode === 'unplayed'" class="filters">
      <i18n-t v-if="mode === 'almost'" keypath="games.threshold" tag="label" class="threshold">
        <template #input>
          <input :value="minPercent" type="text" inputmode="numeric" maxlength="3" @input="setMinPercent"
                 @keydown.up.prevent="stepMinPercent(1)" @keydown.down.prevent="stepMinPercent(-1)"/>
        </template>
      </i18n-t>
      <label v-if="hiddenCount || showHidden">
        <input v-model="showHidden" type="checkbox"/>
        {{ $t('games.showHidden', {n: hiddenCount}) }}
      </label>
    </div>

    <div v-if="confirming" class="confirm">
      <span>{{ $t('games.confirmClear') }}</span>
      <button @click="clearCache">{{ $t('games.ok') }}</button>
      <button class="secondary" @click="confirming = false">{{ $t('games.cancel') }}</button>
    </div>

    <p v-if="loading" class="hint">{{ progress || $t('common.loadingLibrary') }}</p>
    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="library?.privateGames" class="hint">
      {{ $t('games.privateSkipped', library.privateGames) }}
    </p>
    <p v-if="brokenCount" class="hint">
      {{ $t('games.brokenHint') }}
    </p>

    <GamesTable v-if="games.length" :games="games" :show-progress="showProgress"
                :hidden="canHide ? hidden : undefined" :show-hidden-on="mode === 'hidden'"
                :show-perfected-on="mode === 'perfect'" :hide-playtime="mode === 'unplayed'"
                @select="selected = $event"/>
    <p v-else-if="library && !loading" class="hint">
      {{ $t(`pages.${mode}.empty`, {percent: formatPercent(minPercent)}) }}
    </p>
    <AchievementsPanel v-if="selected" :game="selected"
                       :hidden="canHide ? hidden.has(selected.appId) : undefined"
                       @close="selected = null" @toggle-hidden="toggleHidden(selected)"/>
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
  background: var(--accent-bg);
  color: var(--accent);
  border-radius: var(--radius);
  padding: 0 var(--space-2);
  font-size: .7em;
  vertical-align: middle;
}

.broken {
  border: 1px solid var(--red);
  border-radius: var(--radius);
  padding: 0 var(--space-2);
  font-size: .5em;
  vertical-align: middle;
}

.actions {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}

.filters {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-4);
}

.threshold input {
  width: 4em;
  padding: var(--space-1) 6px;
}

.confirm {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin-top: var(--space-3);
  padding: 10px var(--space-3);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  background: var(--surface);
}

.confirm span {
  flex: 1;
}
</style>
