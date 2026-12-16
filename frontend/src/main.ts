import './assets/main.css'
import '@openvue/openicons/openicons.css'

import { createApp } from 'vue'
import OpenVue from 'openvue/config'
import { VueQueryPlugin } from '@tanstack/vue-query'

import App from './App.vue'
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
      },
    },
  })
  .use(VueQueryPlugin)
  .mount('#app')
