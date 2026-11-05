<script lang="ts" setup>
import {onMounted, ref} from 'vue'
import {FindProfile, GetSavedProfile, SaveAPIKey, SaveProfile} from '../../wailsjs/go/main/App'
import {main} from '../../wailsjs/go/models'
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime'
import ApiKeyForm from './ApiKeyForm.vue'
import ProfileForm from './ProfileForm.vue'

defineEmits<{ back: [] }>()

const message = (e: unknown) => e instanceof Error ? e.message : String(e)

// API key: the saved key is never sent here, only replaced
const key = ref('')
const keyError = ref('')
const keySaved = ref(false)
const savingKey = ref(false)

async function saveKey() {
  keyError.value = ''
  keySaved.value = false
  savingKey.value = true
  try {
    await SaveAPIKey(key.value)
    key.value = ''
    keySaved.value = true
  } catch (e) {
    keyError.value = message(e)
  } finally {
    savingKey.value = false
  }
}

// Profile: same find → confirm → save flow as the first setup
const current = ref<main.Profile | null>(null)
const input = ref('')
const found = ref<main.Profile | null>(null)
const profileError = ref('')
const busy = ref(false)

async function run(action: () => Promise<void>) {
  profileError.value = ''
  busy.value = true
  try {
    await action()
  } catch (e) {
    profileError.value = message(e)
  } finally {
    busy.value = false
  }
}

const find = () => run(async () => {
  found.value = await FindProfile(input.value)
})

const confirm = () => run(async () => {
  await SaveProfile(found.value!.steamId)
  current.value = found.value
  found.value = null
})

// The profile field starts with the saved SteamID64
onMounted(() => run(async () => {
  current.value = await GetSavedProfile()
  input.value = current.value.steamId
}))
</script>

<template>
  <main class="setup">
    <button class="back" @click="$emit('back')">← Back</button>
    <h1>Settings</h1>

    <h2>Steam Web API key</h2>
    <p class="hint">A key is saved. Enter a new one to replace it.</p>
    <ApiKeyForm v-model="key" label="Save" :busy="savingKey" placeholder="New API key (32 characters)" masked
                @submit="saveKey"/>
    <p v-if="keyError" class="error">{{ keyError }}</p>
    <p v-else-if="keySaved" class="hint">New key saved.</p>
    <p class="hint">
      Get a free key at
      <a href="#" @click.prevent="BrowserOpenURL('https://steamcommunity.com/dev/apikey')">steamcommunity.com/dev/apikey</a>
    </p>

    <h2>Steam profile</h2>
    <div v-if="current && !found" class="profile">
      <img v-if="current.avatarUrl" :src="current.avatarUrl" alt="" width="48" height="48"/>
      <div>
        <strong>{{ current.name }}</strong>
        <div class="hint">{{ current.steamId }}</div>
      </div>
    </div>

    <ProfileForm v-if="!found" v-model="input" :busy="busy" placeholder="New profile link or SteamID64"
                 :current="current?.steamId" @submit="find"/>

    <template v-else>
      <p>Switch to this profile?</p>
      <div class="profile">
        <img v-if="found.avatarUrl" :src="found.avatarUrl" alt="" width="48" height="48"/>
        <div>
          <strong>{{ found.name }}</strong>
          <div class="hint">{{ found.steamId }}</div>
        </div>
      </div>
      <form @submit.prevent="confirm">
        <button type="submit" :disabled="busy">{{ busy ? 'Saving…' : 'Yes, switch' }}</button>
        <button type="button" :disabled="busy" @click="found = null">No</button>
      </form>
    </template>
    <p v-if="profileError" class="error">{{ profileError }}</p>
  </main>
</template>

<style scoped>
.setup {
  padding-top: 24px;
}

h2 {
  margin: 28px 0 4px;
  font-size: 1.1em;
}

.profile {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 8px;
}

.profile img {
  border-radius: 4px;
}

.back {
  padding: 4px 0;
  border: none;
  background: none;
  color: inherit;
  opacity: .7;
  cursor: pointer;
}

.back:hover {
  opacity: 1;
}
</style>
