import { execSync } from 'node:child_process'

const normalizeVersion = (value?: string) => {
  const trimmed = String(value || '').trim()
  if (!trimmed) {
    return ''
  }

  const semverMatch = /(\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?)/.exec(trimmed)
  if (semverMatch?.[1]) {
    return semverMatch[1]
  }

  return trimmed.replace(/^v/i, '')
}

const resolveAppVersion = () => {
  const envCandidates = [
    process.env.NUXT_PUBLIC_APP_VERSION,
    process.env.TAG_NAME,
    process.env.GITHUB_REF_NAME,
    process.env.CI_COMMIT_TAG,
  ]

  for (const candidate of envCandidates) {
    const normalized = normalizeVersion(candidate)
    if (normalized) {
      return normalized
    }
  }

  try {
    const gitTag = execSync('git describe --tags --abbrev=0', {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    }).trim()

    const normalized = normalizeVersion(gitTag)
    if (normalized) {
      return normalized
    }
  } catch {
    // Fallback when local workspace does not have git metadata available.
  }

  return '0.0.0'
}

const appVersion = resolveAppVersion()

export default {
  devtools: { enabled: true },
  compatibilityDate: '2026-04-01',

  app: {
    head: {
      title: 'Invx4Q',
    },
  },

  modules: [
    '@nuxtjs/supabase',
    '@pinia/nuxt',
  ],

  css: [
    'vuetify/styles',
    '@mdi/font/css/materialdesignicons.css',
    '~/app.css',
  ],

  build: {
    transpile: ['vuetify'],
  },

  vite: {
    define: {
      'process.env.DEBUG': false,
    },
    ssr: {
      noExternal: ['vuetify'],
    },
  },

  supabase: {
    redirect: false,
    url: process.env.SUPABASE_URL || process.env.NUXT_PUBLIC_SUPABASE_URL,
    key:
      process.env.SUPABASE_KEY ||
      process.env.SUPABASE_ANON_KEY ||
      process.env.NUXT_PUBLIC_SUPABASE_KEY ||
      process.env.NUXT_PUBLIC_SUPABASE_ANON_KEY,
  },

  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080',
      appVersion,
    },
  },

  colorMode: {
    preference: 'light',
  },

  typescript: {
    strict: true,
  },
}
