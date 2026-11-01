<script lang="ts" setup>
import {onMounted, onUnmounted} from 'vue'
import {main} from '../../wailsjs/go/models'

defineProps<{ game: main.GameStats }>()
const emit = defineEmits<{ close: [] }>()

const onKey = (e: KeyboardEvent) => e.key === 'Escape' && emit('close')
onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <div class="backdrop" @click.self="$emit('close')">
    <section class="panel">
      <header>
        <div>
          <h2>{{ game.name }}</h2>
          <span class="hint">{{ game.locked?.length }} achievement(s) left</span>
        </div>
        <button @click="$emit('close')">✕</button>
      </header>
      <ul>
        <li v-for="a in game.locked" :key="a.name">
          <img v-if="a.icon" :src="a.icon" alt="" width="48" height="48" loading="lazy"/>
          <div>
            <strong>{{ a.name }}</strong>
            <p class="hint">{{ a.description || 'Hidden achievement' }}</p>
          </div>
        </li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.backdrop {
  position: fixed;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, .6);
}

.panel {
  display: flex;
  flex-direction: column;
  width: min(600px, 90vw);
  max-height: 85vh;
  border-radius: 8px;
  background: rgba(27, 38, 54, 1);
}

header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 16px 20px 8px;
}

h2 {
  margin: 0;
}

header button {
  border: none;
  background: none;
  color: inherit;
  font-size: 18px;
  cursor: pointer;
}

ul {
  margin: 0;
  padding: 0 20px 16px;
  overflow-y: auto;
  list-style: none;
}

li {
  display: flex;
  gap: 12px;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid rgba(255, 255, 255, .1);
}

li img {
  border-radius: 4px;
  flex-shrink: 0;
}

li p {
  margin: 2px 0 0;
}
</style>
