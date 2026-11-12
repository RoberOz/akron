<script lang="ts" setup>
// Stands in for the profile picture while "Hide my info" is on
defineProps<{ size: number }>()
</script>

<template>
  <div class="avatar" :style="{width: size + 'px', height: size + 'px'}" aria-hidden="true">
    <svg viewBox="0 0 24 24" :width="size * .7" :height="size * .7" fill="currentColor">
      <circle cx="12" cy="8.5" r="4.5"/>
      <path d="M3.5 21c0-4.4 3.8-7.5 8.5-7.5s8.5 3.1 8.5 7.5z"/>
    </svg>
  </div>
</template>

<style scoped>
.avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  border-radius: 4px;
  background: linear-gradient(160deg, #3a5068, #24364a);
  color: rgba(255, 255, 255, .55);
}
</style>
