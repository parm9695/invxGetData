import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { aliases, mdi } from 'vuetify/iconsets/mdi'

export default defineNuxtPlugin((nuxtApp) => {
  const vuetify = createVuetify({
    components,
    directives,
    icons: {
      defaultSet: 'mdi',
      aliases,
      sets: {
        mdi,
      },
    },
    theme: {
      defaultTheme: 'light',
      themes: {
        light: {
          colors: {
            primary: '#1a2744',
            secondary: '#c9a84c',
            accent: '#c9a84c',
            error: '#dc2626',
            warning: '#d97706',
            info: '#3b82f6',
            success: '#16a34a',
          },
        },
      },
    },
  })

  nuxtApp.vueApp.use(vuetify)
})
