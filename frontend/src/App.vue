<script lang="ts" setup>
import {onMounted, ref} from 'vue'
import {GetDateSettings, GetSavedProfile, GetSetupStatus} from '../wailsjs/go/main/App'
import {setDateSettings} from './dates'
import {errorText} from './i18n'
import {main} from '../wailsjs/go/models'
import ApiKeySetup from './components/ApiKeySetup.vue'
import ProfileSetup from './components/ProfileSetup.vue'
import AppHeader from './components/AppHeader.vue'
import Home from './components/Home.vue'
import GamesPage from './components/GamesPage.vue'
import Settings from './components/Settings.vue'
import UpdateBanner from './components/UpdateBanner.vue'

const status = ref<main.SetupStatus | null>(null)
const error = ref('')
const page = ref<'home' | 'perfect' | 'almost' | 'hidden' | 'unplayed' | 'settings'>('home')
// The saved profile, loaded once for the header and settings; stays null if Steam can't be reached
const profile = ref<main.Profile | null>(null)
// "Hide my info": masks the profile name, avatar and IDs on screen
const hideInfo = ref(false)

async function refresh() {
  try {
    status.value = await GetSetupStatus()
  } catch (e) {
    error.value = errorText(e)
    return
  }
  hideInfo.value = status.value.hideInfo
  // Dates fall back to the system's style if the settings can't be read
  await GetDateSettings().then(setDateSettings).catch(() => {})
  if (status.value.hasApiKey && status.value.hasProfile) {
    profile.value = await GetSavedProfile().catch(() => null)
  }
}

onMounted(refresh)
</script>

<template>
  <p v-if="error" class="error">{{ $t('app.configError', {error}) }}</p>
  <template v-else-if="status">
    <ApiKeySetup v-if="!status.hasApiKey" @saved="refresh"/>
    <ProfileSetup v-else-if="!status.hasProfile" @saved="refresh"/>
    <template v-else>
      <AppHeader :profile="profile" :hide-info="hideInfo" @home="page = 'home'" @settings="page = 'settings'"/>
      <UpdateBanner/>
      <Home v-if="page === 'home'" @open="page = $event"/>
      <Settings v-else-if="page === 'settings'" v-model:hide-info="hideInfo" :profile="profile"
                @changed="profile = $event" @back="page = 'home'"/>
      <GamesPage v-else :key="page" :mode="page" @back="page = 'home'"/>
    </template>
  </template>
</template>
