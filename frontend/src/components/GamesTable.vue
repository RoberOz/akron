<script lang="ts" setup>
import {computed, h, ref} from 'vue'
import {main} from '../../wailsjs/go/models'
import {formatDate, formatDateTime, formatPercent} from '../dates'

// showProgress adds the completion % and achievements-left columns and sorts by % by default.
// Games in hidden (appid → Unix time hidden) get grey rows; showHiddenOn adds the date they were hidden.
// showPerfectedOn adds the date each game became 100% ("—" for games that aren't anymore).
// hidePlaytime drops the Playtime column and sorts by name by default.
const props = defineProps<{
  games: main.GameStats[], showProgress?: boolean, hidden?: Map<number, number>, showHiddenOn?: boolean,
  showPerfectedOn?: boolean, hidePlaytime?: boolean
}>()
// Rows of games with locked achievements can be clicked to see what's missing
const emit = defineEmits<{ select: [game: main.GameStats] }>()

type SortKey = 'name' | 'total' | 'percent' | 'playtime' | 'hiddenOn' | 'perfectedOn'
const defaultKey: SortKey = props.showProgress ? 'percent' : props.hidePlaytime ? 'name' : 'playtime'
// Names start A→Z, numbers highest first
const startsDescending = (key: SortKey) => key !== 'name'
const sortKey = ref<SortKey>(defaultKey)
const descending = ref(startsDescending(defaultKey))

// A new column starts in its first order; a second click flips the order, a third resets to the default sort
function sortBy(key: SortKey) {
  const firstDescending = startsDescending(key)
  if (sortKey.value !== key) {
    sortKey.value = key
    descending.value = firstDescending
  } else if (descending.value === firstDescending) {
    descending.value = !firstDescending
  } else {
    sortKey.value = defaultKey
    descending.value = startsDescending(defaultKey)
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

// Chevron next to the sorted column's label: down = descending, up = ascending
const SortIcon = () => h('svg', {
  class: ['sort-icon', {asc: !descending.value}], viewBox: '0 0 24 24', width: 14, height: 14, fill: 'none',
  stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round',
  'aria-hidden': 'true'
}, [h('path', {d: 'M6 9l6 6 6-6'})])
const hours = (minutes: number) => (minutes / 60).toFixed(1)
</script>

<template>
  <input v-model="search" class="search" type="text" :placeholder="$t('table.search')" spellcheck="false"/>
  <table>
    <thead>
    <tr>
      <th class="sortable" @click="sortBy('name')">{{ $t('table.name') }}<SortIcon v-if="sortKey === 'name'"/></th>
      <th class="sortable num" @click="sortBy('total')">{{ $t('table.achievements') }}<SortIcon v-if="sortKey === 'total'"/></th>
      <template v-if="showProgress">
        <th class="sortable num" @click="sortBy('percent')">%<SortIcon v-if="sortKey === 'percent'"/></th>
        <th class="num">{{ $t('table.left') }}</th>
      </template>
      <th class="num">{{ $t('table.sets') }}</th>
      <th v-if="!hidePlaytime" class="sortable num" @click="sortBy('playtime')">{{ $t('table.playtime') }}<SortIcon v-if="sortKey === 'playtime'"/></th>
      <th v-if="showHiddenOn" class="sortable num" @click="sortBy('hiddenOn')">
        {{ $t('table.hiddenOn') }}<SortIcon v-if="sortKey === 'hiddenOn'"/>
      </th>
      <th v-if="showPerfectedOn" class="sortable num" @click="sortBy('perfectedOn')">
        {{ $t('table.perfectedOn') }}<SortIcon v-if="sortKey === 'perfectedOn'"/>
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
        <td class="num">
          <span class="bar" :style="{'--pct': percent(g) + '%'}"></span><span class="pct">{{ formatPercent(Math.floor(percent(g))) }}</span>
        </td>
        <td class="num">{{ g.total - g.unlocked }}</td>
      </template>
      <td class="num">{{ g.setsCompleted }}/{{ g.sets }}</td>
      <td v-if="!hidePlaytime" class="num">{{ $t('table.hours', {hours: hours(g.playtime)}) }}</td>
      <td v-if="showHiddenOn" class="num">{{ formatDate(hiddenOn(g)) }}</td>
      <td v-if="showPerfectedOn" class="num">{{ perfectedOn(g) ? formatDateTime(perfectedOn(g)) : '—' }}</td>
    </tr>
    </tbody>
  </table>
  <p v-if="!sorted.length" class="hint">{{ $t('table.noMatch', {search}) }}</p>
</template>

<style scoped>
.search {
  width: 100%;
  box-sizing: border-box;
  margin-top: var(--space-4);
}

table {
  width: 100%;
  border-collapse: collapse;
  margin-top: var(--space-4);
}

th {
  background: var(--bg);
  color: var(--muted);
  font-size: .85em;
  font-weight: normal;
  text-align: left;
  white-space: nowrap;
}

.sort-icon {
  margin-left: var(--space-1);
  color: var(--accent);
  vertical-align: middle;
}

.sort-icon.asc {
  transform: rotate(180deg);
}

th.sortable {
  cursor: pointer;
  user-select: none;
}

th.sortable:hover {
  color: var(--accent);
}

th, td {
  padding: 10px 12px;
  border-bottom: 1px solid var(--border);
}

td {
  font-size: 15px;
}

/* Status on every page: a mark and stripe, a green tint for completed games and a red tint for unfinished
   ones (lost their 100% or not yet perfect); hidden rows get a grey tint below */
tr td:first-child {
  border-left: 4px solid transparent;
}

tr td:first-child::before {
  margin-right: var(--space-2);
}

tr.completed td {
  background: var(--green-bg);
}

tr.completed td:first-child {
  border-left-color: var(--green);
}

tr.completed td:first-child::before {
  content: "✓";
  color: var(--green);
}

tr.unfinished td {
  background: var(--red-bg);
}

tr.unfinished td:first-child {
  border-left-color: var(--red);
}

tr.unfinished td:first-child::before {
  content: "✕";
  color: var(--red-text);
}

tr.clickable {
  cursor: pointer;
}

tr.clickable:hover td {
  background: var(--surface-hover);
}

.bar {
  display: inline-block;
  width: 60px;
  height: 6px;
  margin-right: var(--space-2);
  border-radius: var(--radius);
  background: linear-gradient(to right, var(--accent) var(--pct), var(--border) 0);
  vertical-align: middle;
}

.num {
  font-variant-numeric: tabular-nums;
  text-align: right;
  white-space: nowrap;
}

/* The % is the key number: bigger, in a fixed-width slot so the bars line up */
.pct {
  display: inline-block;
  min-width: 4ch;
  font-size: 18px;
  text-align: right;
}

tr.dimmed td {
  background: var(--grey-bg);
  color: var(--muted);
}

tr.dimmed td:first-child {
  border-left-color: var(--muted);
}

tr.dimmed td:first-child::before {
  color: var(--muted);
}
</style>
