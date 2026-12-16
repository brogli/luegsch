import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import OpenVue from 'openvue/config'
import { i18n } from '@/i18n'
import App from '@/App.vue'

describe('App', () => {
  it('switches between light and dark theme (MR-20)', async () => {
    const w = mount(App, {
      global: {
        plugins: [OpenVue, i18n],
        stubs: { DashboardPage: true, SettingsDialog: true },
      },
    })
    const html = document.documentElement
    const before = html.classList.contains('app-dark')
    await w.find('[aria-label="Switch light and dark theme"]').trigger('click')
    expect(html.classList.contains('app-dark')).toBe(!before)
  })
})
