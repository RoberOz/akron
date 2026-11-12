<script lang="ts" setup>
import {computed, ref} from 'vue'
import {main} from '../../wailsjs/go/models'
import {formatDate, formatDateTime} from '../dates'

// showProgress adds the completion % and achievements-left columns and sorts by % by default.
// Games in hidden (appid → Unix time hidden) get grey rows; showHiddenOn adds the date they were hidden.
// showPerfectedOn adds the date each game became 100% ("—" for games that aren't anymore).
const props = defineProps<{
  games: main.GameStats[], showProgress?: boolean, hidden?: Map<number, number>, showHiddenOn?: boolean,
  showPerfectedOn?: boolean
}>()
// Rows of games with locked achievements can be clicked to see what's missing
const emit = defineEmits<{ select: [game: main.GameStats] }>()

type SortKey = 'name' | 'total' | 'percent' | 'playtime' | 'hiddenOn' | 'perfectedOn'
const sortKey = ref<SortKey>(props.showProgress ? 'percent' : 'playtime')
const descending = ref(true)

// Clicking the active column flips the order; a new column starts A→Z for names, highest first for numbers
function sortBy(key: SortKey) {
  if (sortKey.value === key) {
    descending.value = !descending.value
  } else {
    sortKey.value = key
    descending.value = key !== 'name'
  }
}

const percent = (g: main.GameStats) => g.total ? g.unlocked / g.total * 100 : 0
const hiddenOn = (g: main.GameStats) => props.hidden?.get(g.appId) ?? 0
const perfectedOn = (g: main.GameStats) => g.perfectedAt ?? 0

const search = ref('')

const sorted = computed(() => {
  const dir = descending.value ? -1 : 1
  const query = search.value.trim().toLocaleLowerCase()
  return props.games.filter(g => g.name.toLocaleLowerCase().includes(query)).sort((a, b) => {
    const k = sortKey.value
    const cmp = k === 'name' ? a.name.localeCompare(b.name)
        : k === 'percent' ? percent(a) - percent(b)
            : k === 'hiddenOn' ? hiddenOn(a) - hiddenOn(b)
                : k === 'perfectedOn' ? perfectedOn(a) - perfectedOn(b)
                    : a[k] - b[k]
    return cmp * dir
  })
})

const arrow = (key: SortKey) => sortKey.value === key ? (descending.value ? ' ▼' : ' ▲') : ''
const hours = (minutes: number) => (minutes / 60).toFixed(1)
</script>

<template>
  <input v-model="search" class="search" type="text" placeholder="Search games…" spellcheck="false"/>
  <table>
    <thead>
    <tr>
      <th class="sortable" @click="sortBy('name')">Name{{ arrow('name') }}</th>
      <th class="sortable" @click="sortBy('total')">Achievements{{ arrow('total') }}</th>
      <template v-if="showProgress">
        <th class="sortable" @click="sortBy('percent')">%{{ arrow('percent') }}</th>
        <th>Left</th>
      </template>
      <th>Sets</th>
      <th class="sortable" @click="sortBy('playtime')">Playtime{{ arrow('playtime') }}</th>
      <th v-if="showHiddenOn" class="sortable" @click="sortBy('hiddenOn')">Hidden on{{ arrow('hiddenOn') }}</th>
      <th v-if="showPerfectedOn" class="sortable" @click="sortBy('perfectedOn')">
        Perfected on{{ arrow('perfectedOn') }}
      </th>
    </tr>
    </thead>
    <tbody>
    <tr v-for="g in sorted" :key="g.appId"
        :class="[g.completed && g.unlocked === g.total ? 'completed' : 'unfinished',
                 {clickable: g.locked?.length, dimmed: hidden?.has(g.appId)}]"
        @click="g.locked?.length && emit('select', g)">
      <td>{{ g.name }}</td>
      <td class="num">{{ g.unlocked }}/{{ g.total }}</td>
      <template v-if="showProgress">
        <td class="num">{{ Math.floor(percent(g)) }}%</td>
        <td class="num">{{ g.total - g.unlocked }}</td>
      </template>
      <td class="num">{{ g.setsCompleted }}/{{ g.sets }}</td>
      <td class="num">{{ hours(g.playtime) }} h</td>
      <td v-if="showHiddenOn" class="num">{{ formatDate(hiddenOn(g)) }}</td>
      <td v-if="showPerfectedOn" class="num">{{ perfectedOn(g) ? formatDateTime(perfectedOn(g)) : '—' }}</td>
    </tr>
    </tbody>
  </table>
  <p v-if="!sorted.length" class="hint">No games match "{{ search }}".</p>
</template>

<style scoped>
.search {
  width: 100%;
  box-sizing: border-box;
  margin-top: 16px;
  padding: 8px 10px;
  border: 1px solid rgba(255, 255, 255, .15);
  border-radius: 4px;
  /* WebKitGTK (Linux) draws inputs with the GTK theme unless appearance is reset */
  -webkit-appearance: none;
  appearance: none;
  background: rgba(255, 255, 255, .06);
  color: inherit;
  font: inherit;
}

.search::placeholder {
  color: rgba(255, 255, 255, .5);
}

table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 16px;
}

th {
  background: #1F4E78;
  text-align: left;
  white-space: nowrap;
}

th.sortable {
  cursor: pointer;
  user-select: none;
}

th, td {
  padding: 6px 10px;
  border-bottom: 1px solid rgba(255, 255, 255, .1);
}

tr.completed td {
  background: rgba(112, 173, 71, .35);
}

tr.unfinished td {
  background: rgba(192, 0, 0, .35);
}

tr.clickable {
  cursor: pointer;
}

/* Only unfinished games have locked achievements, so clickable rows are always red */
tr.clickable:hover td {
  background: rgba(192, 0, 0, .55);
}

.num {
  text-align: center;
  white-space: nowrap;
}

tr.dimmed td {
  background: rgba(128, 128, 128, .3);
  color: rgba(255, 255, 255, .5);
}

tr.dimmed.clickable:hover td {
  background: rgba(128, 128, 128, .45);
}
</style>
