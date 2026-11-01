<script lang="ts" setup>
import {onMounted, onUnmounted, reactive} from 'vue'
import {main} from '../../wailsjs/go/models'

defineProps<{ game: main.GameStats }>()
const emit = defineEmits<{ close: [] }>()

const onKey = (e: KeyboardEvent) => e.key === 'Escape' && emit('close')

// Achievements whose icon failed to load show the placeholder instead
const broken = reactive(new Set<string>())

// Dots as thousands separators, e.g. 159.547 / 1.000.000
const grouped = (n: number) => n.toLocaleString('tr-TR')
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
          <img v-if="a.icon && !broken.has(a.name)" :src="a.icon" alt="" width="48" height="48" loading="lazy"
               @error="broken.add(a.name)"/>
          <div v-else class="placeholder" aria-hidden="true">
            <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="1.6"
                 stroke-linecap="round" stroke-linejoin="round">
              <path d="M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0V4z"/>
              <path d="M17 6h2.5a1.5 1.5 0 0 1 0 3H17M7 6H4.5a1.5 1.5 0 0 0 0 3H7"/>
            </svg>
          </div>
          <div class="info">
            <strong>{{ a.name }}</strong>
            <p class="hint">{{ a.description || 'Hidden achievement' }}</p>
            <div v-if="a.maxProgress" class="progress">
              <div class="bar"><span :style="{width: Math.min(100, (a.progress ?? 0) / a.maxProgress * 100) + '%'}"></span></div>
              <span class="hint">{{ grouped(a.progress ?? 0) }} / {{ grouped(a.maxProgress) }}</span>
            </div>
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

.placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  flex-shrink: 0;
  border-radius: 4px;
  background: rgba(255, 255, 255, .08);
  color: rgba(255, 255, 255, .45);
}

li p {
  margin: 2px 0 0;
}

.info {
  flex: 1;
}

.progress {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
}

.bar {
  flex: 1;
  height: 6px;
  border-radius: 3px;
  background: rgba(255, 255, 255, .12);
  overflow: hidden;
}

.bar span {
  display: block;
  height: 100%;
  background: #70AD47;
}

.progress .hint {
  white-space: nowrap;
}
</style>
