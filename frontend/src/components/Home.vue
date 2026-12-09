<script lang="ts" setup>
defineEmits<{ open: ['perfect' | 'almost' | 'hidden'] }>()
</script>

<template>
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
  gap: var(--space-2);
  margin-top: 24px;
}

button {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--space-1);
  padding: 14px var(--space-4);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  background: var(--surface);
  color: inherit;
  text-align: left;
}

button:hover {
  border-color: var(--accent);
}
</style>
