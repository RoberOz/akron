<script lang="ts" setup>
import {onMounted, ref} from 'vue'
import {GetSetupStatus} from '../wailsjs/go/main/App'
import {main} from '../wailsjs/go/models'
import ApiKeySetup from './components/ApiKeySetup.vue'
import ProfileSetup from './components/ProfileSetup.vue'
import Home from './components/Home.vue'
import PerfectGames from './components/PerfectGames.vue'

const status = ref<main.SetupStatus | null>(null)
const error = ref('')
const page = ref<'home' | 'perfect'>('home')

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
    <PerfectGames v-else-if="page === 'perfect'" @back="page = 'home'"/>
    <Home v-else @open="page = $event"/>
  </template>
</template>
