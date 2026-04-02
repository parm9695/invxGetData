<script setup lang="ts">
definePageMeta({ layout: false })

const { signIn } = useAuth()
const router = useRouter()

const form = reactive({ email: '', password: '' })
const showPassword = ref(false)
const loading = ref(false)
const error = ref('')

async function handleLogin() {
  error.value = ''

  if (!form.email || !form.password) {
    error.value = 'Please enter both identifier and password'
    return
  }

  loading.value = true

  try {
    await signIn(form.email, form.password)
    await router.push('/')
  } catch (error_: any) {
    error.value = error_?.message || 'Authorization failed'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="ledger-auth-page">
    <div class="ledger-corner ledger-corner--top-left"></div>
    <div class="ledger-corner ledger-corner--top-right"></div>
    <div class="ledger-corner ledger-corner--bottom-left"></div>
    <div class="ledger-corner ledger-corner--bottom-right"></div>

    <main class="ledger-auth-shell">
      <header class="ledger-auth-brand">
        <div class="ledger-auth-logo">
          <span class="material-symbols-outlined">shield_lock</span>
        </div>
        <h1 class="ledger-brand-title">Thai Stock Research</h1>
        <div class="ledger-brand-tagline">© 2025 pcnt</div>
      </header>

      <section class="ledger-auth-card">
        <div class="ledger-auth-intro">
          <h2>Thai Stock Research</h2>
          <p>The Silent Architect: Secure Gateway</p>
        </div>

        <form class="ledger-form-grid" @submit.prevent="handleLogin">
          <div class="ledger-field">
            <label class="ledger-field-label" for="login-email">Email / Username</label>
            <div class="ledger-input-wrap">
              <input
                id="login-email"
                v-model="form.email"
                class="ledger-input"
                type="email"
                placeholder="ENTER IDENTIFIER"
                autocomplete="email"
              />
              <span class="material-symbols-outlined ledger-field-icon">person</span>
            </div>
          </div>

          <div class="ledger-field">
            <div style="display: flex; justify-content: space-between; gap: 12px; align-items: center;">
              <label class="ledger-field-label" for="login-password">Password</label>
              <button type="button" class="ledger-inline-link">Lost Key?</button>
            </div>

            <div class="ledger-input-wrap">
              <input
                v-if="showPassword"
                id="login-password"
                v-model="form.password"
                class="ledger-input"
                type="text"
                placeholder="••••••••••••"
                autocomplete="off"
              />
              <input
                v-else
                id="login-password"
                v-model="form.password"
                class="ledger-input"
                type="password"
                placeholder="••••••••••••"
                autocomplete="current-password"
              />
              <button
                type="button"
                class="ledger-field-toggle"
                :aria-label="showPassword ? 'Hide password' : 'Show password'"
                @click="showPassword = !showPassword"
              >
                <span class="material-symbols-outlined">{{ showPassword ? 'visibility_off' : 'visibility' }}</span>
              </button>
            </div>
          </div>

          <div v-if="error" class="ledger-alert ledger-alert--error">
            <span class="material-symbols-outlined">error</span>
            <div>{{ error }}</div>
          </div>

          <button type="submit" class="ledger-primary-button" style="width: 100%;" :disabled="loading">
            <span v-if="loading" class="material-symbols-outlined">progress_activity</span>
            <span v-else class="material-symbols-outlined">lock_open</span>
            {{ loading ? 'Authorizing...' : 'Authorize Access' }}
          </button>

          <div style="display: flex; justify-content: space-between; gap: 12px; flex-wrap: wrap;">
            <button type="button" class="ledger-inline-link">Stay Authenticated</button>
            <NuxtLink to="/signup" class="ledger-inline-link">Registry</NuxtLink>
          </div>
        </form>
      </section>

      <div class="ledger-auth-status-grid">
        <div class="ledger-auth-status-card">
          <div class="ledger-auth-status-card__meta">Network Status</div>
          <div class="ledger-auth-status-card__value">
            <span class="material-symbols-outlined" style="color: var(--tertiary-fixed-dim);">radio_button_checked</span>
            Encrypted
          </div>
        </div>

        <div class="ledger-auth-status-card">
          <div class="ledger-auth-status-card__meta">Latency</div>
          <div class="ledger-auth-status-card__value">
            <span class="material-symbols-outlined" style="color: var(--primary-container);">sensors</span>
            12ms Secure
          </div>
        </div>
      </div>

      <footer class="ledger-auth-footer">
        Regulatory Ledger v2.4
        <div class="ledger-auth-footer-links">
          <span>Privacy Policy</span>
          <span>Terms</span>
          <span>Support</span>
        </div>
      </footer>
    </main>
  </div>
</template>