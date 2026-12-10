<script lang="ts" setup>
import {ref} from 'vue'
import {FindProfile, SaveProfile} from '../../wailsjs/go/main/App'
import {main} from '../../wailsjs/go/models'
import {errorText} from '../i18n'
import ProfileForm from './ProfileForm.vue'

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
    error.value = errorText(e)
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
    <p class="step">{{ $t('setup.step', {step: 2}) }}</p>
    <h1>{{ $t('setup.profileTitle') }}</h1>

    <template v-if="!profile">
      <p>{{ $t('setup.enterProfile') }}</p>
      <ProfileForm v-model="input" :busy="busy" placeholder="https://steamcommunity.com/profiles/7656119…"
                   @submit="find"/>
    </template>

    <template v-else>
      <p>{{ $t('setup.isThisYou') }}</p>
      <div class="profile">
        <img v-if="profile.avatarUrl" :src="profile.avatarUrl" alt="" width="64" height="64"/>
        <div>
          <strong>{{ profile.name }}</strong>
          <div class="hint">{{ profile.steamId }}</div>
        </div>
      </div>
      <form @submit.prevent="confirm">
        <button type="submit" :disabled="busy">{{ busy ? $t('common.saving') : $t('setup.yesMe') }}</button>
        <button type="button" :disabled="busy" @click="profile = null">{{ $t('common.no') }}</button>
      </form>
    </template>

    <p v-if="error" class="error">{{ error }}</p>
  </main>
</template>

<style scoped>
.profile {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}

.profile img {
  border-radius: var(--radius);
}
</style>
