<script lang="ts" setup>
import {profileProblem} from '../steamInput'

// current is the saved SteamID64; finding it again (by ID or /profiles/ link) needs no lookup.
// masked shows the field as dots, like a password, and clears it on focus for a new entry.
const props = defineProps<{ busy: boolean, placeholder: string, current?: string, masked?: boolean }>()
defineEmits<{ submit: [] }>()
const input = defineModel<string>({required: true})

const isCurrent = () => !!props.current && input.value.includes(props.current)

function onFocus() {
  if (props.masked && input.value === props.current) input.value = ''
}

function onBlur() {
  if (props.masked && props.current && !input.value.trim()) input.value = props.current
}
</script>

<template>
  <form @submit.prevent="$emit('submit')">
    <input v-model="input" :type="masked ? 'password' : 'text'" :placeholder="placeholder"
           autocomplete="off" spellcheck="false" :disabled="busy" @focus="onFocus" @blur="onBlur"/>
    <button type="submit" :disabled="busy || !input.trim() || !!profileProblem(input) || isCurrent()">
      {{ busy ? $t('common.searching') : $t('common.find') }}
    </button>
  </form>
  <p v-if="input.trim() && profileProblem(input)" class="error">{{ profileProblem(input) }}</p>
</template>
