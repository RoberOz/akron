<script lang="ts" setup>
import {computed, ref} from 'vue'
import {main} from '../../wailsjs/go/models'

// showProgress adds the completion % and achievements-left columns and sorts by % by default
const props = defineProps<{ games: main.GameStats[], showProgress?: boolean }>()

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

const sorted = computed(() => {
  const dir = descending.value ? -1 : 1
  return [...props.games].sort((a, b) => {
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
    </tr>
    </thead>
    <tbody>
    <tr v-for="g in sorted" :key="g.appId" :class="g.completed ? 'completed' : 'unfinished'">
      <td>{{ g.name }}</td>
      <td class="num">{{ g.unlocked }}/{{ g.total }}</td>
      <template v-if="showProgress">
        <td class="num">{{ Math.floor(percent(g)) }}%</td>
        <td class="num">{{ g.total - g.unlocked }}</td>
      </template>
      <td class="num">{{ g.setsCompleted }}/{{ g.sets }}</td>
      <td class="num">{{ hours(g.playtime) }} h</td>
    </tr>
    </tbody>
  </table>
</template>

<style scoped>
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

.num {
  text-align: center;
  white-space: nowrap;
}
</style>
