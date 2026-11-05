<script lang="ts" setup>
import {onMounted, ref} from 'vue'
import {GetSetupStatus} from '../wailsjs/go/main/App'
import {main} from '../wailsjs/go/models'
import ApiKeySetup from './components/ApiKeySetup.vue'
import ProfileSetup from './components/ProfileSetup.vue'
import Home from './components/Home.vue'
import GamesPage from './components/GamesPage.vue'
import Settings from './components/Settings.vue'

const status = ref<main.SetupStatus | null>(null)
const error = ref('')
const page = ref<'home' | 'perfect' | 'almost' | 'hidden' | 'settings'>('home')

async function refresh() {
  try {
    status.value = await GetSetupStatus()
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
}

onMounted(refresh)
</script>

<template>
  <p v-if="error" class="error">Could not read config: {{ error }}</p>
  <template v-else-if="status">
    <ApiKeySetup v-if="!status.hasApiKey" @saved="refresh"/>
    <ProfileSetup v-else-if="!status.hasProfile" @saved="refresh"/>
    <Home v-else-if="page === 'home'" @open="page = $event"/>
    <Settings v-else-if="page === 'settings'" @back="page = 'home'"/>
    <GamesPage v-else :key="page" :mode="page" @back="page = 'home'"/>
  </template>
</template>
