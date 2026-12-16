import { config } from '@vue/test-utils'
import { i18n } from './src/i18n'

// jsdom lacks matchMedia, which OpenVue's Select needs.
window.matchMedia ??= (query) =>
  ({
    matches: false,
    media: query,
    addEventListener: () => {},
    removeEventListener: () => {},
  }) as unknown as MediaQueryList

config.global.plugins = [i18n]
