import {createApp} from 'vue'
import App from './App.vue'
import {i18n, setLanguage} from './i18n'
import {GetLanguage} from '../wailsjs/go/main/App'
import './style.css';

// The saved language is set before the first render, so the UI doesn't flash in English
setLanguage(await GetLanguage().catch(() => ''))
createApp(App).use(i18n).mount('#app')
