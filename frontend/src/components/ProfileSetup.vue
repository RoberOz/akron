<script lang="ts" setup>
import {ref} from 'vue'
import {FindProfile, SaveProfile} from '../../wailsjs/go/main/App'
import {main} from '../../wailsjs/go/models'

const emit = defineEmits<{ saved: [] }>()

const input = ref('')
const profile = ref<main.Profile | null>(null)
const error = ref('')
const busy = ref(false)

async function run(action: () => Promise<void>) {
  error.value = ''
  busy.value = true
  try {
    await action()
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  } finally {
    busy.value = false
  }
}

const find = () => run(async () => {
  profile.value = await FindProfile(input.value)
})

const confirm = () => run(async () => {
  await SaveProfile(profile.value!.steamId)
  emit('saved')
})
</script>

<template>
  <main class="setup">
    <p class="step">Step 2 of 2</p>
    <h1>Your Steam profile</h1>

    <template v-if="!profile">
      <p>Paste your Steam profile link or your SteamID64.</p>
      <form @submit.prevent="find">
        <input v-model="input" placeholder="https://steamcommunity.com/profiles/7656119…"
               autocomplete="off" spellcheck="false" :disabled="busy"/>
        <button type="submit" :disabled="busy || !input.trim()">{{ busy ? 'Searching…' : 'Find' }}</button>
      </form>
    </template>

    <template v-else>
      <p>Is this you?</p>
      <div class="profile">
        <img v-if="profile.avatarUrl" :src="profile.avatarUrl" alt="" width="64" height="64"/>
        <div>
          <strong>{{ profile.name }}</strong>
          <div class="hint">{{ profile.steamId }}</div>
        </div>
      </div>
      <form @submit.prevent="confirm">
        <button type="submit" :disabled="busy">{{ busy ? 'Saving…' : "Yes, that's me" }}</button>
        <button type="button" :disabled="busy" @click="profile = null">No</button>
      </form>
    </template>

    <p v-if="error" class="error">{{ error }}</p>
  </main>
</template>

<style scoped>
.profile {
  display: flex;
  align-items: center;
  gap: 12px;
}

.profile img {
  border-radius: 4px;
}
</style>
