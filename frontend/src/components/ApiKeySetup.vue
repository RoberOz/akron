<script lang="ts" setup>
import {ref} from 'vue'
import {SaveAPIKey} from '../../wailsjs/go/main/App'
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime'

const emit = defineEmits<{ saved: [] }>()

const key = ref('')
const error = ref('')
const saving = ref(false)

async function save() {
  error.value = ''
  saving.value = true
  try {
    await SaveAPIKey(key.value)
    emit('saved')
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <main class="setup">
    <p class="step">Step 1 of 2</p>
    <h1>Welcome</h1>
    <p>Enter your Steam Web API key. It is stored only on this computer.</p>
    <form @submit.prevent="save">
      <input v-model="key" type="password" placeholder="Steam Web API key (32 characters)"
             autocomplete="off" spellcheck="false" :disabled="saving"/>
      <button type="submit" :disabled="saving || !key.trim()">{{ saving ? 'Checking…' : 'Next' }}</button>
    </form>
    <p v-if="error" class="error">{{ error }}</p>
    <p class="hint">
      Don't have one? Get a free key at
      <a href="#" @click.prevent="BrowserOpenURL('https://steamcommunity.com/dev/apikey')">steamcommunity.com/dev/apikey</a>
    </p>
  </main>
</template>

<style scoped>
input {
  font-family: monospace;
}
</style>
