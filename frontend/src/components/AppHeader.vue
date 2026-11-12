<script lang="ts" setup>
import {main} from '../../wailsjs/go/models'
import AvatarPlaceholder from './AvatarPlaceholder.vue'

// profile is null until it loads, or if Steam couldn't be reached; then only the name and gear show
// hideInfo swaps the name and avatar for placeholders
defineProps<{ profile: main.Profile | null, hideInfo: boolean }>()
defineEmits<{ home: [], settings: [] }>()
</script>

<template>
  <header>
    <button class="home" @click="$emit('home')">Akron</button>
    <div class="right">
      <div v-if="profile" class="profile">
        <AvatarPlaceholder v-if="hideInfo" :size="28"/>
        <img v-else-if="profile.avatarUrl" :src="profile.avatarUrl" alt="" width="28" height="28"/>
        <span v-if="hideInfo" class="redacted" style="width: 72px"></span>
        <span v-else>{{ profile.name }}</span>
      </div>
      <button title="Settings" aria-label="Settings" @click="$emit('settings')">
        <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8"
             stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <circle cx="12" cy="12" r="3"/>
          <path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>
        </svg>
      </button>
    </div>
  </header>
</template>

<style scoped>
header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  border-bottom: 1px solid rgba(255, 255, 255, .1);
}

.right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.profile {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
}

.profile img {
  border-radius: 4px;
}

button {
  display: flex;
  padding: 4px;
  border: none;
  background: none;
  color: inherit;
  opacity: .7;
  cursor: pointer;
}

button:hover {
  opacity: 1;
}

.home {
  font: inherit;
  font-weight: bold;
  opacity: 1;
}
</style>
