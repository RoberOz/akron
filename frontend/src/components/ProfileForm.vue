<script lang="ts" setup>
import {profileProblem} from '../steamInput'

// current is the saved SteamID64; finding it again (by ID or /profiles/ link) needs no lookup
const props = defineProps<{ busy: boolean, placeholder: string, current?: string }>()
defineEmits<{ submit: [] }>()
const input = defineModel<string>({required: true})

const isCurrent = () => !!props.current && input.value.includes(props.current)
</script>

<template>
  <form @submit.prevent="$emit('submit')">
    <input v-model="input" :placeholder="placeholder" autocomplete="off" spellcheck="false" :disabled="busy"/>
    <button type="submit" :disabled="busy || !input.trim() || !!profileProblem(input) || isCurrent()">
      {{ busy ? 'Searching…' : 'Find' }}
    </button>
  </form>
  <p v-if="input.trim() && profileProblem(input)" class="error">{{ profileProblem(input) }}</p>
</template>
