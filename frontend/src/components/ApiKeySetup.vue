<script lang="ts" setup>
import {ref} from 'vue'
import {SaveAPIKey} from '../../wailsjs/go/main/App'
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime'
import {errorText} from '../i18n'
import ApiKeyForm from './ApiKeyForm.vue'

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
    error.value = errorText(e)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <main class="setup">
    <p class="step">{{ $t('setup.step', {step: 1}) }}</p>
    <h1>{{ $t('setup.welcome') }}</h1>
    <p>{{ $t('setup.enterKey') }}</p>
    <ApiKeyForm v-model="key" :label="$t('setup.next')" :busy="saving" :placeholder="$t('setup.keyPlaceholder')"
                @submit="save"/>
    <p v-if="error" class="error">{{ error }}</p>
    <i18n-t keypath="setup.noKey" tag="p" class="hint">
      <template #link>
        <a href="#" @click.prevent="BrowserOpenURL('https://steamcommunity.com/dev/apikey')">steamcommunity.com/dev/apikey</a>
      </template>
    </i18n-t>
  </main>
</template>
