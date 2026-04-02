<script setup lang="ts">
definePageMeta({ layout: false })

const { signIn } = useAuth()
const router = useRouter()
const supabase = useSupabaseClient()

const form = reactive({ username: '', email: '', password: '', confirmPassword: '' })
const passwordVisibility = reactive({ password: false, confirmPassword: false })
const loading = ref(false)
const error = ref('')
const success = ref('')

async function handleSignup() {
  error.value = ''
  success.value = ''

  if (!form.username || !form.email || !form.password || !form.confirmPassword) {
    error.value = 'Please complete all credential fields'
    return
  }

  if (form.username.length < 3) {
    error.value = 'Username must be at least 3 characters'
    return
  }

  if (form.password.length < 6) {
    error.value = 'Password must be at least 6 characters'
    return
  }

  if (form.password !== form.confirmPassword) {
    error.value = 'Passwords do not match'
    return
  }

  loading.value = true

  try {
    const { error: signupError, data } = await supabase.auth.signUp({
      email: form.email,
      password: form.password,
    })

    if (signupError) {
      error.value = signupError.message
      return
    }

    if (data.user?.id) {
      const { error: updateError } = await supabase
        .from('users')
        .update({ username: form.username })
        .eq('id', data.user.id)

      if (updateError) {
        error.value = `Account created but failed to save username: ${updateError.message}`
        return
      }
    }

    success.value = 'Account created. Synchronizing secure session...'
    await signIn(form.email, form.password)
    await router.push('/')
  } catch (error_: any) {
    error.value = error_?.message || 'Sign up failed'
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

    <main class="ledger-auth-shell" style="width: min(100%, 680px);">
      <header class="ledger-auth-brand">
        <div class="ledger-auth-logo">
          <span class="material-symbols-outlined">account_balance</span>
        </div>
        <h1 class="ledger-brand-title">THAI STOCK RESEARCH</h1>
        <div class="ledger-brand-tagline">Elite Institutional Research Platform</div>
      </header>

      <section class="ledger-auth-card">
        <div class="ledger-auth-intro">
          <h2>Create Account</h2>
          <p>Initialize your secure terminal access.</p>
        </div>

        <form class="ledger-form-grid" @submit.prevent="handleSignup">
          <div class="ledger-field-row">
            <div class="ledger-field">
              <label class="ledger-field-label" for="signup-username">Username</label>
              <div class="ledger-input-wrap">
                <input
                  id="signup-username"
                  v-model="form.username"
                  class="ledger-input"
                  type="text"
                  placeholder="quantum_trader"
                  autocomplete="username"
                />
                <span class="material-symbols-outlined ledger-field-icon">person</span>
              </div>
            </div>

            <div class="ledger-field">
              <label class="ledger-field-label" for="signup-email">Email Address</label>
              <div class="ledger-input-wrap">
                <input
                  id="signup-email"
                  v-model="form.email"
                  class="ledger-input"
                  type="email"
                  placeholder="terminal@vault.ledger"
                  autocomplete="email"
                />
                <span class="material-symbols-outlined ledger-field-icon">alternate_email</span>
              </div>
            </div>
          </div>

          <div class="ledger-field-row">
            <div class="ledger-field">
              <label class="ledger-field-label" for="signup-password">Password</label>
              <div class="ledger-input-wrap">
                <input
                  v-if="passwordVisibility.password"
                  id="signup-password"
                  v-model="form.password"
                  class="ledger-input"
                  type="text"
                  placeholder="••••••••"
                  autocomplete="off"
                />
                <input
                  v-else
                  id="signup-password"
                  v-model="form.password"
                  class="ledger-input"
                  type="password"
                  placeholder="••••••••"
                  autocomplete="new-password"
                />
                <button
                  type="button"
                  class="ledger-field-toggle"
                  :aria-label="passwordVisibility.password ? 'Hide password' : 'Show password'"
                  @click="passwordVisibility.password = !passwordVisibility.password"
                >
                  <span class="material-symbols-outlined">{{ passwordVisibility.password ? 'visibility_off' : 'visibility' }}</span>
                </button>
              </div>
            </div>

            <div class="ledger-field">
              <label class="ledger-field-label" for="signup-confirm">Confirm Password</label>
              <div class="ledger-input-wrap">
                <input
                  v-if="passwordVisibility.confirmPassword"
                  id="signup-confirm"
                  v-model="form.confirmPassword"
                  class="ledger-input"
                  type="text"
                  placeholder="••••••••"
                  autocomplete="off"
                />
                <input
                  v-else
                  id="signup-confirm"
                  v-model="form.confirmPassword"
                  class="ledger-input"
                  type="password"
                  placeholder="••••••••"
                  autocomplete="new-password"
                />
                <button
                  type="button"
                  class="ledger-field-toggle"
                  :aria-label="passwordVisibility.confirmPassword ? 'Hide password confirmation' : 'Show password confirmation'"
                  @click="passwordVisibility.confirmPassword = !passwordVisibility.confirmPassword"
                >
                  <span class="material-symbols-outlined">{{ passwordVisibility.confirmPassword ? 'visibility_off' : 'visibility' }}</span>
                </button>
              </div>
            </div>
          </div>

          <div v-if="error" class="ledger-alert ledger-alert--error">
            <span class="material-symbols-outlined">error</span>
            <div>{{ error }}</div>
          </div>

          <div v-if="success" class="ledger-alert ledger-alert--success">
            <span class="material-symbols-outlined">check_circle</span>
            <div>{{ success }}</div>
          </div>

          <button type="submit" class="ledger-primary-button" style="width: 100%;" :disabled="loading">
            <span v-if="loading" class="material-symbols-outlined">progress_activity</span>
            <span v-else class="material-symbols-outlined">arrow_forward</span>
            {{ loading ? 'Creating account...' : 'Create Account' }}
          </button>

          <div style="display: flex; justify-content: center; gap: 10px; align-items: center; flex-wrap: wrap;">
            <span class="ledger-inline-link">Already registered?</span>
            <NuxtLink to="/login" class="ledger-secondary-button" style="min-height: 42px; padding: 0 18px; font-size: 0.78rem;">
              Login
            </NuxtLink>
          </div>
        </form>
      </section>

      <div class="ledger-auth-status-grid" style="grid-template-columns: repeat(3, minmax(0, 1fr));">
        <div class="ledger-auth-status-card">
          <div class="ledger-auth-status-card__meta">Transport</div>
          <div class="ledger-auth-status-card__value">
            <span class="material-symbols-outlined" style="color: var(--tertiary-fixed-dim);">shield</span>
            256-bit SSL
          </div>
        </div>

        <div class="ledger-auth-status-card">
          <div class="ledger-auth-status-card__meta">Telemetry</div>
          <div class="ledger-auth-status-card__value">
            <span class="material-symbols-outlined" style="color: var(--primary-container);">monitoring</span>
            Real-time Data
          </div>
        </div>

        <div class="ledger-auth-status-card">
          <div class="ledger-auth-status-card__meta">Compliance</div>
          <div class="ledger-auth-status-card__value">
            <span class="material-symbols-outlined" style="color: var(--tertiary-fixed-dim);">verified</span>
            SEC Ready
          </div>
        </div>
      </div>
    </main>
  </div>
</template>