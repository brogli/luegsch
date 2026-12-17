import './assets/main.css'
import '@openvue/openicons/openicons.css'

import { createApp } from 'vue'
import OpenVue from 'openvue/config'
import { VueQueryPlugin } from '@tanstack/vue-query'

import App from './App.vue'
import { queryClientConfig } from './api/queryClient'
import { i18n } from './i18n'
import { AppPreset } from './theme/preset'

createApp(App)
  .use(OpenVue, {
    theme: {
      preset: AppPreset,
      options: {
        cssLayer: {
          name: 'openvue',
          order: 'theme, base, openvue, components, utilities',
        },
        darkModeSelector: '.app-dark',
      },
    },
  })
  .use(i18n)
  .use(VueQueryPlugin, { queryClientConfig })
  .mount('#app')
