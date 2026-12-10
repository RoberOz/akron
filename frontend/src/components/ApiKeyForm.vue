<script lang="ts" setup>
import {computed, ref} from 'vue'
import {cleanKey, isKey} from '../steamInput'

// masked shows a fake value while the field is empty and not focused, for when a key is already
// saved; the saved key itself is never sent to the frontend
const props = defineProps<{ label: string, busy: boolean, placeholder: string, masked?: boolean }>()
defineEmits<{ submit: [] }>()
const key = defineModel<string>({required: true})

const MASK = '•'.repeat(32)
const focused = ref(false)
const shown = computed(() => props.masked && !focused.value && !key.value ? MASK : key.value)

// Only hex characters can be typed or pasted, up to 32
function onInput(e: Event) {
  const el = e.target as HTMLInputElement
  key.value = el.value = cleanKey(el.value)
}
</script>

<template>
  <form @submit.prevent="$emit('submit')">
    <input :value="shown" type="password" :placeholder="placeholder" maxlength="32"
           autocomplete="off" spellcheck="false" :disabled="busy"
           @input="onInput" @focus="focused = true" @blur="focused = false"/>
    <button type="submit" :disabled="busy || !isKey(key)">{{ busy ? $t('common.checking') : label }}</button>
  </form>
  <p v-if="key && !isKey(key)" class="hint">{{ $t('apiKey.length', {n: key.length}) }}</p>
</template>

<style scoped>
input {
  font-family: monospace;
}
</style>
