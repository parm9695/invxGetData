<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const config = useRuntimeConfig()
const { user, signOut, changePassword } = useAuth()

const passwordForm = reactive({
  currentPassword: '',
  nextPassword: '',
  confirmPassword: '',
})

const passwordVisibility = reactive({
  currentPassword: false,
  nextPassword: false,
  confirmPassword: false,
})

const passwordLoading = ref(false)
const passwordError = ref('')
const passwordSuccess = ref('')

const operatorName = computed(() => {
  return user.value?.email?.split('@')[0]?.replaceAll(/[._-]/g, ' ').toUpperCase() || 'ANALYST_01'
})

const controlCards = computed(() => [
  {
    label: 'Session Identity',
    value: operatorName.value,
    caption: user.value?.email || 'Secure operator link',
    icon: 'shield_lock',
  },
  {
    label: 'Backend Channel',
    value: config.public.apiBase.replace('http://', '').replace('https://', ''),
    caption: 'Primary automation endpoint',
    icon: 'hub',
  },
  {
    label: 'Security Posture',
    value: 'Active',
    caption: 'Bioluminescent vault hardening',
    icon: 'verified_user',
  },
])

const protocolNotes = [
  'Mode 1 reuses ticker configuration from Supabase and searches the latest monthly window.',
  'Mode 2 replaces the active ticker set after upload confirmation and dispatches email immediately.',
  'Workers keep previous Excel values whenever audited or consensus data cannot be verified.',
]

const workspaceNotes = [
  'Frontend shell now follows the Thai Stock Research design system from Stitch.',
  'Recipients management lives on its own route so navigation reflects the supplied UI.',
  'Supabase publishable key is loaded from the local frontend environment only.',
]

const credentialNotes = [
  'Re-enter the current password before rotating this operator credential.',
  'The new password will be required on the next sign-in across all devices.',
  'Use at least 6 characters. Longer phrases remain safer in shared environments.',
]

function resetPasswordForm() {
  passwordForm.currentPassword = ''
  passwordForm.nextPassword = ''
  passwordForm.confirmPassword = ''
}

async function handlePasswordChange() {
  passwordError.value = ''
  passwordSuccess.value = ''

  if (!passwordForm.currentPassword || !passwordForm.nextPassword || !passwordForm.confirmPassword) {
    passwordError.value = 'Enter the current password, the new password, and the confirmation.'
    return
  }

  if (passwordForm.nextPassword.length < 6) {
    passwordError.value = 'Use a password with at least 6 characters.'
    return
  }

  if (passwordForm.currentPassword === passwordForm.nextPassword) {
    passwordError.value = 'Choose a new password that differs from the current one.'
    return
  }

  if (passwordForm.nextPassword !== passwordForm.confirmPassword) {
    passwordError.value = 'The new password and confirmation do not match.'
    return
  }

  passwordLoading.value = true

  try {
    await changePassword(passwordForm.currentPassword, passwordForm.nextPassword)
    passwordSuccess.value = 'Password updated. Use the new password for future sign-ins.'
    resetPasswordForm()
  } catch (error_: any) {
    passwordError.value = error_?.message || 'Unable to update password.'
  } finally {
    passwordLoading.value = false
  }
}
</script>

<template>
  <section>
    <header class="ledger-page-header">
      <p class="ledger-kicker">Control Plane</p>
      <h1 class="ledger-title">System Settings</h1>
      <p class="ledger-subtitle">
        Review session identity, runtime endpoints, and the operating protocols that govern Thai
        stock ingestion, recipient delivery, and secure report dispatch.
      </p>
    </header>

    <div class="ledger-stats-grid" style="margin-bottom: 24px;">
      <article v-for="card in controlCards" :key="card.label" class="ledger-glass-panel ledger-stat-card">
        <div class="ledger-stat-card__top">
          <div class="ledger-stat-icon">
            <span class="material-symbols-outlined">{{ card.icon }}</span>
          </div>
          <div class="ledger-stat-meta">Authorized</div>
        </div>

        <div class="ledger-stat-meta" style="margin-top: 28px;">{{ card.label }}</div>
        <div class="ledger-stat-value" style="font-size: clamp(1.6rem, 3vw, 2.5rem);">{{ card.value }}</div>
        <div class="ledger-stat-caption">{{ card.caption }}</div>
      </article>
    </div>

    <div class="ledger-two-column">
      <section class="ledger-panel">
        <h2 class="ledger-panel-title">Operator Actions</h2>
        <p class="ledger-panel-copy">
          Use these controls to move between secure surfaces or terminate the current authenticated
          session.
        </p>

        <div class="ledger-button-row" style="margin-top: 28px;">
          <NuxtLink to="/upload" class="ledger-primary-button">
            <span class="material-symbols-outlined">cloud_upload</span>
            Open Upload
          </NuxtLink>

          <NuxtLink to="/recipients" class="ledger-secondary-button">
            <span class="material-symbols-outlined">group</span>
            Manage Recipients
          </NuxtLink>

          <button type="button" class="ledger-danger-button" @click="signOut">
            <span class="material-symbols-outlined">logout</span>
            Sign Out
          </button>
        </div>

        <form class="ledger-panel" style="margin-top: 24px; padding: 24px; background: rgba(45, 52, 73, 0.35);" @submit.prevent="handlePasswordChange">
          <div style="display: flex; justify-content: space-between; gap: 16px; align-items: flex-start; flex-wrap: wrap;">
            <div>
              <h3 class="ledger-card-title" style="font-size: 1rem;">Change Password</h3>
              <p class="ledger-panel-copy" style="margin-top: 10px; max-width: 620px;">
                Rotate the credential bound to {{ user?.email || 'this session' }}. The current session stays active until you sign out.
              </p>
            </div>

            <div class="ledger-status-pill ledger-status-running">Authenticated</div>
          </div>

          <div class="ledger-field-row" style="margin-top: 20px;">
            <div class="ledger-field">
              <label class="ledger-field-label" for="settings-current-password">Current Password</label>
              <div class="ledger-input-wrap">
                <input
                  v-if="passwordVisibility.currentPassword"
                  id="settings-current-password"
                  v-model="passwordForm.currentPassword"
                  class="ledger-input"
                  type="text"
                  placeholder="ENTER CURRENT PASSWORD"
                  autocomplete="off"
                />
                <input
                  v-else
                  id="settings-current-password"
                  v-model="passwordForm.currentPassword"
                  class="ledger-input"
                  type="password"
                  placeholder="ENTER CURRENT PASSWORD"
                  autocomplete="current-password"
                />
                <button
                  type="button"
                  class="ledger-field-toggle"
                  :aria-label="passwordVisibility.currentPassword ? 'Hide current password' : 'Show current password'"
                  @click="passwordVisibility.currentPassword = !passwordVisibility.currentPassword"
                >
                  <span class="material-symbols-outlined">{{ passwordVisibility.currentPassword ? 'visibility_off' : 'visibility' }}</span>
                </button>
              </div>
            </div>

            <div class="ledger-field">
              <label class="ledger-field-label" for="settings-next-password">New Password</label>
              <div class="ledger-input-wrap">
                <input
                  v-if="passwordVisibility.nextPassword"
                  id="settings-next-password"
                  v-model="passwordForm.nextPassword"
                  class="ledger-input"
                  type="text"
                  placeholder="SET NEW PASSWORD"
                  autocomplete="off"
                />
                <input
                  v-else
                  id="settings-next-password"
                  v-model="passwordForm.nextPassword"
                  class="ledger-input"
                  type="password"
                  placeholder="SET NEW PASSWORD"
                  autocomplete="new-password"
                />
                <button
                  type="button"
                  class="ledger-field-toggle"
                  :aria-label="passwordVisibility.nextPassword ? 'Hide new password' : 'Show new password'"
                  @click="passwordVisibility.nextPassword = !passwordVisibility.nextPassword"
                >
                  <span class="material-symbols-outlined">{{ passwordVisibility.nextPassword ? 'visibility_off' : 'visibility' }}</span>
                </button>
              </div>
            </div>
          </div>

          <div class="ledger-field" style="margin-top: 12px;">
            <label class="ledger-field-label" for="settings-confirm-password">Confirm New Password</label>
            <div class="ledger-input-wrap">
              <input
                v-if="passwordVisibility.confirmPassword"
                id="settings-confirm-password"
                v-model="passwordForm.confirmPassword"
                class="ledger-input"
                type="text"
                placeholder="CONFIRM NEW PASSWORD"
                autocomplete="off"
              />
              <input
                v-else
                id="settings-confirm-password"
                v-model="passwordForm.confirmPassword"
                class="ledger-input"
                type="password"
                placeholder="CONFIRM NEW PASSWORD"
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

          <div v-if="passwordError" class="ledger-alert ledger-alert--error" style="margin-top: 18px;">
            <span class="material-symbols-outlined">error</span>
            <div>{{ passwordError }}</div>
          </div>

          <div v-if="passwordSuccess" class="ledger-alert ledger-alert--success" style="margin-top: 18px;">
            <span class="material-symbols-outlined">check_circle</span>
            <div>{{ passwordSuccess }}</div>
          </div>

          <div class="ledger-button-row" style="margin-top: 18px;">
            <button type="submit" class="ledger-primary-button" :disabled="passwordLoading">
              <span class="material-symbols-outlined">{{ passwordLoading ? 'progress_activity' : 'password' }}</span>
              {{ passwordLoading ? 'Updating...' : 'Update Password' }}
            </button>

            <button type="button" class="ledger-secondary-button" :disabled="passwordLoading" @click="resetPasswordForm">
              <span class="material-symbols-outlined">ink_eraser</span>
              Clear
            </button>
          </div>

          <ul class="ledger-bullet-list" style="margin-top: 20px;">
            <li v-for="note in credentialNotes" :key="note">{{ note }}</li>
          </ul>
        </form>

        <div class="ledger-panel" style="margin-top: 24px; padding: 24px; background: rgba(45, 52, 73, 0.35);">
          <h3 class="ledger-card-title" style="font-size: 1rem;">Workspace Notes</h3>
          <ul class="ledger-bullet-list" style="margin-top: 18px;">
            <li v-for="note in workspaceNotes" :key="note">{{ note }}</li>
          </ul>
        </div>
      </section>

      <div class="ledger-stack">
        <section class="ledger-glass-panel">
          <h2 class="ledger-panel-title">Execution Protocol</h2>
          <ul class="ledger-bullet-list" style="margin-top: 22px;">
            <li v-for="note in protocolNotes" :key="note">{{ note }}</li>
          </ul>
        </section>

        <section class="ledger-panel">
          <h2 class="ledger-panel-title">Runtime Snapshot</h2>
          <div class="ledger-meta-list" style="margin-top: 22px;">
            <div class="ledger-meta-item">
              <div class="ledger-meta-item__label">API Base</div>
              <div class="ledger-meta-item__value">{{ config.public.apiBase }}</div>
            </div>
            <div class="ledger-meta-item">
              <div class="ledger-meta-item__label">Auth Status</div>
              <div class="ledger-meta-item__value">Bound to Supabase</div>
            </div>
            <div class="ledger-meta-item">
              <div class="ledger-meta-item__label">Visual System</div>
              <div class="ledger-meta-item__value">Thai Stock Research</div>
            </div>
          </div>
        </section>
      </div>
    </div>
  </section>
</template>
