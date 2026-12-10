<script lang="ts" setup>
import {onMounted, onUnmounted, reactive} from 'vue'
import {main} from '../../wailsjs/go/models'
import {formatNumber} from '../dates'

// hidden is set only where games can be hidden (Almost Perfect, Not Started, Hidden Games); it adds a Hide / Show button
defineProps<{ game: main.GameStats, hidden?: boolean }>()
const emit = defineEmits<{ close: [], toggleHidden: [] }>()

const onKey = (e: KeyboardEvent) => e.key === 'Escape' && emit('close')

// Achievements whose icon failed to load show the placeholder instead
const broken = reactive(new Set<string>())

// Hidden achievements stay blank, like on Steam, until clicked
const revealed = reactive(new Set<string>())
const isConcealed = (a: main.LockedAchievement) => a.hidden && !revealed.has(a.name)

onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <div class="backdrop" @click.self="$emit('close')">
    <section class="panel">
      <header>
        <div>
          <h2>{{ game.name }}</h2>
          <span class="hint">{{ $t('achievements.left', game.locked?.length ?? 0) }}</span>
        </div>
        <div class="actions">
          <button v-if="hidden !== undefined" class="toggle" @click="$emit('toggleHidden')">
            {{ hidden ? $t('achievements.show') : $t('achievements.hide') }}
          </button>
          <button class="close" @click="$emit('close')">✕</button>
        </div>
      </header>
      <ul>
        <li v-for="a in game.locked" :key="a.name" :class="{concealed: isConcealed(a), revealed: revealed.has(a.name)}"
            @click="isConcealed(a) && revealed.add(a.name)">
          <div v-if="isConcealed(a)" class="placeholder" aria-hidden="true">
            <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="1.6"
                 stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="9"/>
              <path d="M9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.6.3-1 .9-1 1.6v.6M12 17h.01"/>
            </svg>
          </div>
          <img v-else-if="a.icon && !broken.has(a.name)" :src="a.icon" alt="" width="48" height="48" loading="lazy"
               @error="broken.add(a.name)"/>
          <div v-else class="placeholder" aria-hidden="true">
            <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="1.6"
                 stroke-linecap="round" stroke-linejoin="round">
              <path d="M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0V4z"/>
              <path d="M17 6h2.5a1.5 1.5 0 0 1 0 3H17M7 6H4.5a1.5 1.5 0 0 0 0 3H7"/>
            </svg>
          </div>
          <div v-if="isConcealed(a)" class="info">
            <strong>{{ $t('achievements.hidden') }}</strong>
            <p class="hint">{{ $t('achievements.reveal') }}</p>
          </div>
          <div v-else class="info">
            <strong>{{ a.name }}</strong>
            <p class="hint">{{ a.description }}</p>
            <div v-if="a.maxProgress" class="progress">
              <div class="bar"><span :style="{width: Math.min(100, (a.progress ?? 0) / a.maxProgress * 100) + '%'}"></span></div>
              <span class="hint">{{ formatNumber(a.progress ?? 0) }} / {{ formatNumber(a.maxProgress) }}</span>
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
  z-index: 2;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--overlay);
}

.panel {
  display: flex;
  flex-direction: column;
  width: min(600px, 90vw);
  max-height: 85vh;
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  background: var(--bg);
  box-shadow: var(--shadow);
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

.actions {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-shrink: 0;
}

header button {
  background: none;
  color: var(--muted);
}

header button:hover {
  color: var(--accent);
}

.close {
  padding: var(--space-1) var(--space-2);
  font-size: 18px;
}

.toggle {
  padding: var(--space-1) 10px;
  border: 1px solid var(--border);
  font-size: .85em;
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
  border-bottom: 1px solid var(--border);
}

li img {
  border-radius: var(--radius);
  flex-shrink: 0;
}

li.concealed {
  cursor: pointer;
}

li.concealed:hover .info {
  opacity: .8;
}

/* Revealed content fades in from a blur; it runs once, when the icon and text replace the placeholder */
li.revealed img,
li.revealed .placeholder,
li.revealed .info {
  animation: reveal .25s cubic-bezier(.2, .8, .2, 1);
}

@keyframes reveal {
  from {
    opacity: 0;
    filter: blur(3px);
    transform: scale(.98);
  }
  to {
    opacity: 1;
    filter: blur(0);
    transform: scale(1);
  }
}

.placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  flex-shrink: 0;
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--muted);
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
  background: var(--surface-hover);
  overflow: hidden;
}

.bar span {
  display: block;
  height: 100%;
  background: var(--accent);
}

.progress .hint {
  white-space: nowrap;
}
</style>
