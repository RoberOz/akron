<script lang="ts" setup>
defineEmits<{ open: ['perfect' | 'almost' | 'hidden' | 'settings'] }>()
</script>

<template>
  <button class="settings" title="Settings" aria-label="Settings" @click="$emit('open', 'settings')">
    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.8"
         stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <circle cx="12" cy="12" r="3"/>
      <path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>
    </svg>
  </button>
  <main class="home">
    <h1>Akron</h1>
    <p class="hint">Achievement tracker for Steam</p>
    <nav>
      <button @click="$emit('open', 'perfect')">
        <strong>Perfect Games</strong>
        <span class="hint">Games with every achievement set completed</span>
      </button>
      <button @click="$emit('open', 'almost')">
        <strong>Almost Perfect</strong>
        <span class="hint">Unfinished games close to 100%</span>
      </button>
      <button @click="$emit('open', 'hidden')">
        <strong>Hidden Games</strong>
        <span class="hint">Games you hid from Almost Perfect</span>
      </button>
    </nav>
  </main>
</template>

<style scoped>
.home {
  max-width: 480px;
  margin: 0 auto;
  padding-top: 15vh;
}

h1 {
  margin-bottom: 0;
}

nav {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 24px;
}

button {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding: 14px 16px;
  border: none;
  border-radius: 6px;
  background: rgba(255, 255, 255, .08);
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}

button:hover {
  background: rgba(255, 255, 255, .15);
}

.settings {
  position: fixed;
  top: 16px;
  right: 16px;
  padding: 8px;
  background: none;
  opacity: .7;
}

.settings:hover {
  opacity: 1;
}
</style>
