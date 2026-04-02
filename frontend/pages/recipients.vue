<script setup lang="ts">
import { useRuntimeConfig } from 'nuxt/app'
import { $fetch } from 'ofetch'
import { computed, onMounted, reactive, ref } from 'vue'

import { useAuth } from '../composables/useAuth'
import { useSweetAlert } from '../composables/useSweetAlert'

definePageMeta({ middleware: 'auth' })

const config = useRuntimeConfig()
const { getToken } = useAuth()
const { confirmDestructive, notifySuccess, notifyError } = useSweetAlert()

type Recipient = {
  id: string
  email: string
  name?: string
  active?: boolean
  created_at?: string
}

const recipients = ref<Recipient[]>([])
const loading = ref(false)
const adding = ref(false)
const deletingId = ref<string | null>(null)
const errorMsg = ref('')
const successMsg = ref('')
const addForm = reactive({ name: '', email: '' })

const normalizedRecipientEmail = (email: string) => {
  return email.trim().toLowerCase()
}

const displayedRecipients = computed(() => {
  return recipients.value.filter((recipient: Recipient) => recipient.active !== false)
})

const recipientErrorMessage = (error: any, fallback: string) => {
  return error?.data?.error || error?.response?._data?.error || error?.message || fallback
}

const mergeRecipient = (recipient: Recipient) => {
  const nextRecipients = [...recipients.value]
  const recipientEmail = normalizedRecipientEmail(recipient.email)
  const existingIndex = nextRecipients.findIndex(entry => {
    return entry.id === recipient.id || normalizedRecipientEmail(entry.email) === recipientEmail
  })

  if (existingIndex >= 0) {
    nextRecipients[existingIndex] = {
      ...nextRecipients[existingIndex],
      ...recipient,
    }
  } else {
    nextRecipients.unshift(recipient)
  }

  recipients.value = nextRecipients
}

const exportRecipients = () => {
  if (!displayedRecipients.value.length) {
    return
  }

  const csvRows = [
    ['name', 'email', 'status', 'created_at'],
    ...displayedRecipients.value.map((recipient: Recipient) => [
      recipient.name || '',
      recipient.email,
      recipientStatusLabel(recipient),
      recipient.created_at || '',
    ]),
  ]

  const csvContent = csvRows.map(columns => {
    return columns.map((value: string) => {
      return `"${String(value ?? '').replaceAll('"', '""')}"`
    }).join(',')
  }).join('\r\n')

  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8' })
  const downloadUrl = globalThis.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = downloadUrl
  link.download = `email_recipients_${new Date().toISOString().slice(0, 10)}.csv`
  link.click()
  globalThis.URL.revokeObjectURL(downloadUrl)
}

const recipientCountLabel = computed(() => {
  const total = displayedRecipients.value.length
  return `${total} secure ${total === 1 ? 'link' : 'links'} established`
})

const recipientInitials = (recipient: { name?: string; email?: string }) => {
  const source = (recipient.name || recipient.email || 'RC').split(/[\s@._-]+/).filter(Boolean)
  return source.slice(0, 2).map(part => part[0]?.toUpperCase()).join('') || 'RC'
}

const recipientStatusClass = (recipient: { active?: boolean }) => {
  return recipient.active ? 'ledger-status-pill ledger-status-success' : 'ledger-status-pill ledger-status-pending'
}

const recipientStatusLabel = (recipient: { active?: boolean }) => {
  return recipient.active ? 'Verified' : 'Pending'
}

const recipientTimestamp = (recipient: { created_at?: string }) => {
  if (!recipient.created_at) {
    return 'Live'
  }

  return new Date(recipient.created_at).toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  })
}

async function fetchRecipients() {
  loading.value = true
  errorMsg.value = ''

  try {
    const token = await getToken()
    const data = await $fetch<Recipient[]>(`${config.public.apiBase}/api/recipients`, {
      headers: { Authorization: `Bearer ${token}` },
    })

    recipients.value = Array.isArray(data) ? data : []
  } catch (error: any) {
    errorMsg.value = recipientErrorMessage(error, 'Unable to load recipients')
  } finally {
    loading.value = false
  }
}

async function addRecipient() {
  errorMsg.value = ''
  successMsg.value = ''

  const normalizedEmail = normalizedRecipientEmail(addForm.email)
  const normalizedName = addForm.name.trim()

  if (!normalizedEmail) {
    errorMsg.value = 'Secure email is required'
    return
  }

  const existingRecipient = displayedRecipients.value.find(recipient => {
    return normalizedRecipientEmail(recipient.email) === normalizedEmail
  })
  if (existingRecipient) {
    successMsg.value = `${existingRecipient.email} is already in the secure directory`
    addForm.name = ''
    addForm.email = normalizedEmail
    return
  }

  adding.value = true

  try {
    const token = await getToken()
    const recipient = await $fetch<Recipient>(`${config.public.apiBase}/api/recipients`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json',
      },
      body: {
        email: normalizedEmail,
        name: normalizedName || normalizedEmail,
      },
    })

    mergeRecipient(recipient)
    successMsg.value = `${recipient.name || recipient.email} authorized`
    addForm.name = ''
    addForm.email = ''
  } catch (error: any) {
    const existing = error?.data?.recipient as Recipient | undefined
    if (existing) {
      mergeRecipient(existing)
      addForm.name = ''
      addForm.email = ''
      successMsg.value = `${existing.email} is already in the secure directory`
    } else {
      errorMsg.value = recipientErrorMessage(error, 'Unable to add recipient')
    }
  } finally {
    adding.value = false
  }
}

async function removeRecipient(id: string) {
  const confirmed = await confirmDestructive({
    title: 'Remove Recipient?',
    text: 'This secure delivery endpoint will stop receiving manual exports and monthly dispatches.',
    confirmButtonText: 'Remove Recipient',
    cancelButtonText: 'Keep Recipient',
  })

  if (!confirmed) {
    return
  }

  deletingId.value = id
  errorMsg.value = ''
  successMsg.value = ''

  try {
    const token = await getToken()
    await $fetch(`${config.public.apiBase}/api/recipients/${id}`, {
      method: 'DELETE',
      headers: { Authorization: `Bearer ${token}` },
    })

    recipients.value = recipients.value.filter((recipient: Recipient) => recipient.id !== id)
    successMsg.value = 'Recipient removed from directory'
    void notifySuccess({
      title: 'Recipient removed',
      text: 'The secure recipient directory has been updated.',
    })
  } catch (error: any) {
    errorMsg.value = recipientErrorMessage(error, 'Unable to remove recipient')
    void notifyError({
      title: 'Removal failed',
      text: errorMsg.value,
    })
  } finally {
    deletingId.value = null
  }
}

onMounted(fetchRecipients)
</script>

<template>
  <section>
    <header class="ledger-page-header">
      <p class="ledger-kicker">Secure Distribution</p>
      <h1 class="ledger-title">Email Recipients</h1>
      <p class="ledger-subtitle">
        Manage the encrypted stakeholder directory that receives Thai market research exports,
        updated Excel artifacts, and monthly automation dispatches.
      </p>
    </header>

    <div class="ledger-two-column">
      <section class="ledger-glass-panel">
        <div style="display: grid; gap: 12px; margin-bottom: 28px;">
          <h2 class="ledger-panel-title">Add Recipient</h2>
          <p class="ledger-panel-copy">
            Provision a new secure endpoint for monthly delivery. Names are optional but useful for
            audit visibility.
          </p>
        </div>

        <form class="ledger-form-grid" @submit.prevent="addRecipient">
          <div class="ledger-field">
            <label class="ledger-field-label" for="recipient-name">Full Name</label>
            <div class="ledger-input-wrap">
              <input
                id="recipient-name"
                v-model="addForm.name"
                class="ledger-input"
                type="text"
                placeholder="e.g. Somchai R."
              />
              <span class="material-symbols-outlined ledger-field-icon">badge</span>
            </div>
          </div>

          <div class="ledger-field">
            <label class="ledger-field-label" for="recipient-email">Secure Email</label>
            <div class="ledger-input-wrap">
              <input
                id="recipient-email"
                v-model="addForm.email"
                class="ledger-input"
                type="email"
                placeholder="ledger@research.th"
              />
              <span class="material-symbols-outlined ledger-field-icon">alternate_email</span>
            </div>
          </div>

          <div v-if="errorMsg" class="ledger-alert ledger-alert--error">
            <span class="material-symbols-outlined">error</span>
            <div>{{ errorMsg }}</div>
          </div>

          <div v-if="successMsg" class="ledger-alert ledger-alert--success">
            <span class="material-symbols-outlined">check_circle</span>
            <div>{{ successMsg }}</div>
          </div>

          <div class="ledger-button-row">
            <button type="submit" class="ledger-primary-button" :disabled="adding">
              <span class="material-symbols-outlined">person_add</span>
              {{ adding ? 'Authorizing...' : 'Authorize Recipient' }}
            </button>
          </div>
        </form>

        <div class="ledger-panel" style="margin-top: 24px; padding: 24px; background: rgba(19, 27, 46, 0.6);">
          <h3 class="ledger-card-title" style="font-size: 1rem;">Protocol Notes</h3>
          <ul class="ledger-bullet-list" style="margin-top: 18px;">
            <li>Recipients receive the latest GCS export without archive duplication.</li>
            <li>Addresses should map to active stakeholders only to prevent duplicate sends.</li>
            <li>Delivery audit is preserved through Supabase email logs and active flags.</li>
          </ul>
        </div>
      </section>

      <section class="ledger-table-card">
        <div class="ledger-table-header">
          <div>
            <h2 class="ledger-panel-title">Active Recipients</h2>
            <div class="ledger-table-header__meta">{{ recipientCountLabel }}</div>
          </div>

          <button type="button" class="ledger-secondary-button" :disabled="!displayedRecipients.length" @click="exportRecipients">
            <span class="material-symbols-outlined">download</span>
            Export List
          </button>
        </div>

        <div v-if="loading" class="ledger-empty-state">
          <span class="material-symbols-outlined">hourglass_top</span>
          Loading secure directory...
        </div>

        <div v-else-if="!displayedRecipients.length" class="ledger-empty-state">
          <span class="material-symbols-outlined">group</span>
          No recipients provisioned yet.
        </div>

        <template v-else>
          <div class="ledger-table-wrap">
            <table class="ledger-table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Email</th>
                  <th>Last Updated</th>
                  <th>Status</th>
                  <th class="ledger-table-actions">Action</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="recipient in displayedRecipients" :key="recipient.id">
                  <td>
                    <div style="display: flex; align-items: center; gap: 14px;">
                      <div class="ledger-avatar" style="width: 40px; height: 40px; border-radius: 14px;">
                        {{ recipientInitials(recipient) }}
                      </div>

                      <div>
                        <div class="ledger-table-code">{{ recipient.name || recipient.email }}</div>
                        <div class="ledger-table-muted">Secure directory endpoint</div>
                      </div>
                    </div>
                  </td>
                  <td class="ledger-table-muted">{{ recipient.email }}</td>
                  <td class="ledger-table-muted">{{ recipientTimestamp(recipient) }}</td>
                  <td>
                    <span :class="recipientStatusClass(recipient)">{{ recipientStatusLabel(recipient) }}</span>
                  </td>
                  <td class="ledger-table-actions">
                    <button
                      type="button"
                      class="ledger-danger-button"
                      :disabled="deletingId === recipient.id"
                      @click="removeRecipient(recipient.id)"
                    >
                      <span class="material-symbols-outlined">delete</span>
                      {{ deletingId === recipient.id ? 'Removing...' : 'Remove' }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="ledger-mobile-list">
            <article v-for="recipient in displayedRecipients" :key="`${recipient.id}-mobile`" class="ledger-list-card">
              <div class="ledger-list-card__leading">
                <div class="ledger-avatar" style="width: 42px; height: 42px; border-radius: 14px;">
                  {{ recipientInitials(recipient) }}
                </div>

                <div>
                  <h3 class="ledger-list-card__title">{{ recipient.name || recipient.email }}</h3>
                  <div class="ledger-list-card__meta">{{ recipient.email }}</div>
                </div>
              </div>

              <div style="display: grid; gap: 10px; justify-items: end;">
                <span :class="recipientStatusClass(recipient)">{{ recipientStatusLabel(recipient) }}</span>

                <button
                  type="button"
                  class="ledger-link-button"
                  :disabled="deletingId === recipient.id"
                  @click="removeRecipient(recipient.id)"
                >
                  <span class="material-symbols-outlined">delete</span>
                  Remove
                </button>
              </div>
            </article>
          </div>
        </template>
      </section>
    </div>
  </section>
</template>