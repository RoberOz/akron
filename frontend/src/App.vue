<script lang="ts" setup>
import {onMounted, ref} from 'vue'
import {HasAPIKey} from '../wailsjs/go/main/App'
import ApiKeySetup from './components/ApiKeySetup.vue'

const hasKey = ref<boolean | null>(null)
const error = ref('')

onMounted(async () => {
  try {
    hasKey.value = await HasAPIKey()
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
})
</script>

<template>
  <p v-if="error" class="error">Could not read config: {{ error }}</p>
  <ApiKeySetup v-else-if="hasKey === false" @saved="hasKey = true"/>
  <main v-else-if="hasKey">
    <p>API key saved. Profile step comes next.</p>
  </main>
</template>
