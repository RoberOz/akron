<script lang="ts" setup>
import {onMounted, ref} from 'vue'
import {FindProfile, GetVersion, SaveAPIKey, SaveDateSettings, SaveProfile, SetHideInfo} from '../../wailsjs/go/main/App'
import {dateSettings, formatDateTime, formatNumber, timeZones} from '../dates'
import {main} from '../../wailsjs/go/models'
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime'
import ApiKeyForm from './ApiKeyForm.vue'
import ProfileForm from './ProfileForm.vue'
import AvatarPlaceholder from './AvatarPlaceholder.vue'

// profile is the saved one, loaded by App; null if Steam couldn't be reached
const props = defineProps<{ profile: main.Profile | null }>()
const emit = defineEmits<{ back: [], changed: [profile: main.Profile] }>()
// Masks the saved profile's name, avatar and IDs; a profile being switched to stays visible
const hideInfo = defineModel<boolean>('hideInfo', {required: true})

const message = (e: unknown) => e instanceof Error ? e.message : String(e)

const hideError = ref('')

const version = ref('')
onMounted(async () => version.value = await GetVersion())

async function toggleHideInfo(e: Event) {
  const box = e.target as HTMLInputElement
  hideError.value = ''
  try {
    await SetHideInfo(box.checked)
    hideInfo.value = box.checked
  } catch (err) {
    hideError.value = message(err)
    box.checked = hideInfo.value
  }
}

// Date, time & numbers: "" (Auto) follows the system; a change is saved right away
const systemTimeZone = Intl.DateTimeFormat().resolvedOptions().timeZone
const now = Math.floor(Date.now() / 1000)
const dateError = ref('')

async function setDate(field: 'timeZone' | 'dateFormat' | 'timeFormat' | 'numberFormat', e: Event) {
  const select = e.target as HTMLSelectElement
  dateError.value = ''
  try {
    await SaveDateSettings({...dateSettings, [field]: select.value})
    dateSettings[field] = select.value
  } catch (err) {
    dateError.value = message(err)
    select.value = dateSettings[field]
  }
}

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
// The profile field starts with the saved SteamID64
const input = ref(props.profile?.steamId ?? '')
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
  emit('changed', found.value!)
  found.value = null
})
</script>

<template>
  <main class="settings">
    <button class="back" @click="$emit('back')">← Back</button>
    <header>
      <h1>Settings</h1>
      <span v-if="version" class="hint version">v{{ version }}</span>
    </header>

    <section>
      <div>
        <h2>Steam Web API key</h2>
        <p class="hint">A key is saved. Enter a new one to replace it.</p>
      </div>
      <div class="controls">
        <ApiKeyForm v-model="key" label="Save" :busy="savingKey" placeholder="New API key (32 characters)" masked
                    @submit="saveKey"/>
        <p v-if="keyError" class="error">{{ keyError }}</p>
        <p v-else-if="keySaved" class="hint">New key saved.</p>
        <p class="hint">
          Get a free key at
          <a href="#" @click.prevent="BrowserOpenURL('https://steamcommunity.com/dev/apikey')">steamcommunity.com/dev/apikey</a>
        </p>
      </div>
    </section>

    <section>
      <div>
        <h2>Steam profile</h2>
      </div>
      <div class="controls">
        <div v-if="profile && !found" class="profile">
          <AvatarPlaceholder v-if="hideInfo" :size="48"/>
          <img v-else-if="profile.avatarUrl" :src="profile.avatarUrl" alt="" width="48" height="48"/>
          <div>
            <template v-if="hideInfo">
              <div><span class="redacted" style="width: 90px"></span></div>
              <div class="hint"><span class="redacted" style="width: 140px"></span></div>
            </template>
            <template v-else>
              <strong>{{ profile.name }}</strong>
              <div class="hint">{{ profile.steamId }}</div>
            </template>
          </div>
        </div>

        <ProfileForm v-if="!found" v-model="input" :busy="busy" placeholder="New profile link or SteamID64"
                     :current="profile?.steamId" :masked="hideInfo" @submit="find"/>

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
      </div>
    </section>

    <section>
      <div>
        <h2>Date, Time &amp; Numbers</h2>
      </div>
      <div class="controls">
        <div class="card">
          <label class="row">
            <span>Time zone</span>
            <select :value="dateSettings.timeZone" @change="setDate('timeZone', $event)">
              <option value="">Auto ({{ systemTimeZone }})</option>
              <option v-for="z in timeZones" :key="z" :value="z">{{ z }}</option>
            </select>
          </label>
          <label class="row">
            <span>Date format</span>
            <select :value="dateSettings.dateFormat" @change="setDate('dateFormat', $event)">
              <option value="">Auto (system)</option>
              <option value="dmy">DD.MM.YYYY</option>
              <option value="mdy">MM/DD/YYYY</option>
              <option value="ymd">YYYY-MM-DD</option>
            </select>
          </label>
          <label class="row">
            <span>Time format</span>
            <select :value="dateSettings.timeFormat" @change="setDate('timeFormat', $event)">
              <option value="">Auto (system)</option>
              <option value="24">24-hour (23:04)</option>
              <option value="12">12-hour (11:04 PM)</option>
            </select>
          </label>
          <label class="row">
            <span>Number format</span>
            <select :value="dateSettings.numberFormat" @change="setDate('numberFormat', $event)">
              <option value="">Auto (system)</option>
              <option value="comma">1,234.5</option>
              <option value="dot">1.234,5</option>
              <option value="space">1 234,5</option>
            </select>
          </label>
          <p class="hint preview">Now: {{ formatDateTime(now) }} · {{ formatNumber(1234.5) }}</p>
        </div>
        <p v-if="dateError" class="error">{{ dateError }}</p>
      </div>
    </section>

    <section>
      <div>
        <h2>Privacy</h2>
      </div>
      <div class="controls">
        <label class="toggle">
          <span>
            <strong>Hide my info</strong>
            <span class="hint">Masks your name, avatar and SteamID on screen, e.g. while streaming.</span>
          </span>
          <input type="checkbox" role="switch" :checked="hideInfo" @change="toggleHideInfo"/>
          <span class="switch" aria-hidden="true"></span>
        </label>
        <p v-if="hideError" class="error">{{ hideError }}</p>
      </div>
    </section>
  </main>
</template>

<style scoped>
.settings {
  max-width: 900px;
  margin: 0 auto;
  padding: 24px;
}

header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-4);
}

h1 {
  margin: var(--space-1) 0 var(--space-2);
}

.version {
  padding: 2px var(--space-2);
  border: 1px solid var(--border);
  border-radius: var(--radius);
}

/* Title and description on the left, controls on the right; the right column is never narrower than the old 480px layout */
section {
  display: grid;
  grid-template-columns: 180px minmax(0, 1fr);
  gap: var(--space-2) 32px;
  padding: 24px 0;
  border-top: 1px solid var(--border);
}

@media (max-width: 739.98px) {
  section {
    grid-template-columns: minmax(0, 1fr);
  }
}

h2 {
  margin: 0 0 4px;
  font-size: 1.1em;
}

.controls > :deep(:first-child) {
  margin-top: 0;
}

.controls :deep(form) {
  display: flex;
  gap: var(--space-2);
  margin: var(--space-4) 0 var(--space-2);
}

.controls :deep(form input) {
  flex: 1;
  min-width: 0;
}

.profile {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 8px;
}

.profile img {
  border-radius: var(--radius);
}

.toggle,
.card {
  margin-top: var(--space-2);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  background: var(--surface);
}

/* A settings row with a sliding switch; the real checkbox is hidden but still keyboard-focusable */
.toggle {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-4);
  padding: 14px var(--space-4);
  cursor: pointer;
}

.toggle > span:first-child {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.switch {
  position: relative;
  flex-shrink: 0;
  width: 40px;
  height: 22px;
  border-radius: 11px;
  background: var(--bg);
  transition: background .15s;
}

.switch::after {
  content: "";
  position: absolute;
  top: 2px;
  left: 2px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: var(--muted);
  transition: background .15s, transform .15s;
}

.toggle input:checked + .switch {
  background: var(--accent-bg);
}

.toggle input:checked + .switch::after {
  background: var(--accent);
  transform: translateX(18px);
}

.toggle input:focus-visible + .switch {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

/* Settings rows in a card, like the Hide my info switch */
.card {
  padding: var(--space-1) var(--space-4);
}

.row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-4);
  padding: 10px 0;
  border-bottom: 1px solid var(--border);
}

.preview {
  margin: 0;
  padding: 10px 0;
}

select {
  width: 55%;
  padding-right: 32px;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 24 24' fill='none' stroke='%238f98a0' stroke-width='2.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M6 9l6 6 6-6'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 10px center;
  cursor: pointer;
}

select option {
  background: var(--bg-raised);
  color: var(--text);
}

.toggle input {
  position: absolute;
  opacity: 0;
  width: 0;
  height: 0;
}
</style>
