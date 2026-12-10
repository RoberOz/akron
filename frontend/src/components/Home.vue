<script lang="ts" setup>
import {computed, onMounted, onUnmounted, ref} from 'vue'
import {GetLibrary} from '../../wailsjs/go/main/App'
import {main} from '../../wailsjs/go/models'
import {EventsOn} from '../../wailsjs/runtime/runtime'
import {formatNumber, formatPercent} from '../dates'
import {errorText} from '../i18n'
import {useI18n} from 'vue-i18n'

defineEmits<{ open: ['perfect' | 'almost' | 'hidden' | 'unplayed'] }>()
const {t} = useI18n()

const library = ref<main.Library | null>(null)
const progress = ref('')
const error = ref('')
const loading = ref(true)

let stopListening: () => void
onMounted(async () => {
  stopListening = EventsOn('scan:progress', (done: number, total: number) => {
    progress.value = t('common.scanning', {done, total})
  })
  try {
    library.value = await GetLibrary()
  } catch (e) {
    error.value = errorText(e)
  } finally {
    loading.value = false
  }
})
onUnmounted(() => stopListening())

const metrics = computed(() => {
  const all = library.value?.games ?? []
  const games = all.filter(g => g.total > 0)
  const started = games.filter(g => g.unlocked > 0)
  const sum = (key: 'unlocked' | 'total') => formatNumber(games.reduce((n, g) => n + g[key], 0))
  // Average game completion rate: mean % over the games with at least one achievement unlocked
  const agcr = started.length ? started.reduce((n, g) => n + g.unlocked / g.total, 0) * 100 / started.length : 0
  return [
    // Same rule as isPerfect in GamesPage
    {label: t('home.perfectGames'), value: formatNumber(all.filter(g => g.completed && g.unlocked === g.total).length)},
    {label: t('home.unlocked'), value: `${sum('unlocked')} / ${sum('total')}`},
    {label: t('home.averageCompletion'), value: formatPercent(Math.floor(agcr))},
    {label: t('home.notStarted'), value: formatNumber(all.filter(g => g.playtime === 0).length)},
  ]
})
</script>

<template>
  <main class="home">
    <h1>Akron</h1>
    <p class="hint">{{ $t('home.tagline') }}</p>
    <p v-if="loading" class="hint">{{ progress || $t('common.loadingLibrary') }}</p>
    <p v-if="error" class="error">{{ error }}</p>
    <section v-if="library" class="metrics">
      <div v-for="m in metrics" :key="m.label">
        <strong>{{ m.value }}</strong>
        <span class="hint">{{ m.label }}</span>
      </div>
    </section>
    <nav>
      <button @click="$emit('open', 'perfect')">
        <strong>{{ $t('pages.perfect.title') }}</strong>
        <span class="hint">{{ $t('pages.perfect.description') }}</span>
      </button>
      <button @click="$emit('open', 'almost')">
        <strong>{{ $t('pages.almost.title') }}</strong>
        <span class="hint">{{ $t('pages.almost.description') }}</span>
      </button>
      <button @click="$emit('open', 'hidden')">
        <strong>{{ $t('pages.hidden.title') }}</strong>
        <span class="hint">{{ $t('pages.hidden.description') }}</span>
      </button>
      <button @click="$emit('open', 'unplayed')">
        <strong>{{ $t('pages.unplayed.title') }}</strong>
        <span class="hint">{{ $t('pages.unplayed.description') }}</span>
      </button>
    </nav>
  </main>
</template>

<style scoped>
.home {
  max-width: 900px;
  margin: 0 auto;
  padding: 15vh 24px 0;
}

h1 {
  margin-bottom: 0;
}

.metrics {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--space-3) 0;
  margin-top: 24px;
}

.metrics div {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  padding: 0 var(--space-4);
  border-left: 1px solid var(--border);
}

/* No divider before the first item of each row */
.metrics div:first-child {
  padding-left: 0;
  border-left: none;
}

@media (max-width: 899.98px) {
  .metrics {
    grid-template-columns: repeat(2, 1fr);
  }

  .metrics div:nth-child(odd) {
    padding-left: 0;
    border-left: none;
  }
}

/* Single column: dividers turn horizontal */
@media (max-width: 459.98px) {
  .metrics {
    grid-template-columns: 1fr;
  }

  .metrics div {
    padding: 0;
    border-left: none;
  }

  .metrics div + div {
    padding-top: var(--space-3);
    border-top: 1px solid var(--border);
  }
}

.metrics strong {
  font-size: 20px;
}

nav {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(320px, 100%), 1fr));
  gap: var(--space-2);
  margin-top: 24px;
}

/* Title and hint on the left, decorative chevron on the right */
button {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: var(--space-1) var(--space-4);
  padding: 14px var(--space-4);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  background: var(--surface);
  color: inherit;
  text-align: left;
}

button::after {
  content: '';
  grid-area: 1 / 2 / 3;
  align-self: center;
  width: 16px;
  height: 16px;
  background: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='%238f98a0' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M9 6l6 6-6 6'/%3E%3C/svg%3E") center / contain no-repeat;
}

button:hover {
  border-color: var(--accent);
}
</style>
