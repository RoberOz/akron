<script lang="ts" setup>
import {computed, ref} from 'vue'
import {main} from '../../wailsjs/go/models'

// showProgress adds the completion % and achievements-left columns and sorts by % by default.
// hidden (appids) adds a hide/unhide button per row; hidden games are shown dimmed.
const props = defineProps<{ games: main.GameStats[], showProgress?: boolean, hidden?: Set<number> }>()
// Rows of games with locked achievements can be clicked to see what's missing
const emit = defineEmits<{ select: [game: main.GameStats], toggleHidden: [game: main.GameStats] }>()

type SortKey = 'name' | 'total' | 'percent' | 'playtime'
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

const search = ref('')

const sorted = computed(() => {
  const dir = descending.value ? -1 : 1
  const query = search.value.trim().toLocaleLowerCase()
  return props.games.filter(g => g.name.toLocaleLowerCase().includes(query)).sort((a, b) => {
    const k = sortKey.value
    const cmp = k === 'name' ? a.name.localeCompare(b.name)
        : k === 'percent' ? percent(a) - percent(b)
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
      <th v-if="hidden"></th>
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
      <td v-if="hidden" class="num">
        <button class="hide" :title="hidden.has(g.appId) ? 'Show in list' : 'Hide from list'"
                @click.stop="emit('toggleHidden', g)">
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8"
               stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z"/>
            <circle cx="12" cy="12" r="3"/>
            <path v-if="!hidden.has(g.appId)" d="M3 3l18 18"/>
          </svg>
        </button>
      </td>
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
  opacity: .45;
}

.hide {
  display: flex;
  padding: 2px;
  border: none;
  background: none;
  color: inherit;
  opacity: .6;
  cursor: pointer;
}

.hide:hover {
  opacity: 1;
}
</style>
