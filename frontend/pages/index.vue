<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const config = useRuntimeConfig()
const { getToken } = useAuth()
const { confirmDestructive, notifySuccess, notifyError } = useSweetAlert()

type DashboardJob = {
  id: string
  file_type?: string
  mode?: string
  filename?: string
  output_filename?: string
  status?: string
  total?: number
  done?: number
  errors?: number
  created_at?: string
}

type Recipient = {
  id: string
  email: string
  name?: string
  active?: boolean
  created_at?: string
}

type SendJobEmailResponse = {
  selected: number
  sent: number
  skipped: number
  failed: number
  filename: string
}

const recentJobs = ref<DashboardJob[]>([])
const loading = ref(true)
const loadError = ref('')
const cancellingId = ref<string | null>(null)
const exportJob = ref<DashboardJob | null>(null)
const recipients = ref<Recipient[]>([])
const recipientsLoading = ref(false)
const recipientsLoadError = ref('')
const selectedRecipientIds = ref<string[]>([])
const emailingJobId = ref<string | null>(null)
const exportError = ref('')
const exportSuccess = ref('')
let refreshTimer: ReturnType<typeof setInterval> | null = null

const latestJob = computed(() => recentJobs.value[0] || null)
const visibleJobs = computed(() => recentJobs.value.slice(0, 6))
const activeRecipients = computed(() => recipients.value.filter(recipient => recipient.active !== false))
const selectedRecipientCount = computed(() => selectedRecipientIds.value.length)
const exportFilename = computed(() => {
  if (!exportJob.value) {
    return 'research_export.xlsx'
  }

  const fallbackBase = exportJob.value.filename?.replace(/\.xlsx$/i, '').trim() || exportJob.value.file_type || 'research_export'
  const configured = exportJob.value.output_filename?.trim()
  return configured || `${fallbackBase}_updated.xlsx`
})

const statusClass = (status?: string) => {
  switch (status) {
    case 'done':
      return 'ledger-status-pill ledger-status-success'
    case 'error':
      return 'ledger-status-pill ledger-status-error'
    case 'running':
      return 'ledger-status-pill ledger-status-running'
    case 'queued':
      return 'ledger-status-pill ledger-status-neutral'
    case 'cancelled':
      return 'ledger-status-pill ledger-status-neutral'
    default:
      return 'ledger-status-pill ledger-status-pending'
  }
}

const statusLabel = (status?: string) => {
  switch (status) {
    case 'done':
      return 'Complete'
    case 'error':
      return 'Failed'
    case 'running':
      return 'Running'
    case 'queued':
      return 'Queued'
    case 'cancelled':
      return 'Cancelled'
    default:
      return 'Pending'
  }
}

const isCancellableStatus = (status?: string) => {
  return status === 'pending' || status === 'queued' || status === 'running'
}

const isCompletedStatus = (status?: string) => {
  return status === 'done'
}

const serviceLabel = (job: any) => {
  if (!job?.file_type) {
    return 'Research Pipeline'
  }

  if (job.file_type === '4q25') {
    return 'Audited Annual Extraction'
  }

  if (job.file_type === 'invx') {
    return 'Consensus Target Sweep'
  }

  return `${String(job.file_type).toUpperCase()} Processing`
}

const executionClock = computed(() => {
  if (!latestJob.value?.created_at) {
    return '--:--:--'
  }

  return new Date(latestJob.value.created_at).toLocaleTimeString('en-US', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  })
})

const executionPeriod = computed(() => {
  if (!latestJob.value?.created_at) {
    return 'STBY'
  }

  return new Date(latestJob.value.created_at)
    .toLocaleTimeString('en-US', { hour: '2-digit', hour12: true })
    .split(' ')[1] || 'AM'
})

const latestProgress = computed(() => {
  if (!latestJob.value) {
    return 0
  }

  if (latestJob.value.status === 'done') {
    return 100
  }

  if (!latestJob.value.total) {
    return 0
  }

  return Math.round((latestJob.value.done / latestJob.value.total) * 100)
})

const systemHeadline = computed(() => {
  if (!latestJob.value) {
    return 'STANDBY'
  }

  if (latestJob.value.status === 'error') {
    return 'ATTENTION'
  }

  if (latestJob.value.status === 'running') {
    return 'PROCESSING'
  }

  return 'OPTIMAL'
})

const systemMetric = computed(() => {
  if (!latestJob.value) {
    return 'Awaiting telemetry'
  }

  const penalty = Number(latestJob.value.errors || 0) * 2.5
  return `${Math.max(0, 100 - penalty).toFixed(1)}%` 
})

const successfulJobs = computed(() => {
  return recentJobs.value.filter(job => job.status === 'done').length
})

const failedJobs = computed(() => {
  return recentJobs.value.filter(job => job.status === 'error').length
})

const cancelledJobs = computed(() => {
  return recentJobs.value.filter(job => job.status === 'cancelled').length
})

const resolvedJobs = computed(() => {
  return successfulJobs.value + failedJobs.value + cancelledJobs.value
})

const outcomeSummary = computed(() => {
  if (!resolvedJobs.value) {
    return 'No resolved jobs yet'
  }

  return `${successfulJobs.value} success · ${failedJobs.value} failed · ${cancelledJobs.value} cancelled`
})

const timelineLabel = (value?: string) => {
  if (!value) {
    return '—'
  }

  return new Date(value).toLocaleString('en-US', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).replace(',', ' ·')
}

const recipientInitials = (recipient: Recipient) => {
  const source = (recipient.name || recipient.email || 'RC').split(/[\s@._-]+/).filter(Boolean)
  return source.slice(0, 2).map(part => part[0]?.toUpperCase()).join('') || 'RC'
}

const extractApiError = (error: any, fallback: string) => {
  return error?.data?.error || error?.response?._data?.error || error?.message || fallback
}

const defaultDownloadFilename = (job: DashboardJob) => {
  const fallbackBase = job.filename?.replace(/\.xlsx$/i, '').trim() || job.file_type || 'research_export'
  return job.output_filename?.trim() || `${fallbackBase}_updated.xlsx`
}

const uniqueRecipientIds = (ids: string[]) => {
  return [...new Set(ids.map(id => id.trim()).filter(Boolean))]
}

async function loadRecipients(force = false) {
  if (recipients.value.length && !force) {
    recipientsLoadError.value = ''
    return
  }

  recipientsLoading.value = true
  recipientsLoadError.value = ''

  try {
    const token = await getToken({ forceRefresh: true })
    const response = await $fetch<Recipient[]>(`${config.public.apiBase}/api/recipients`, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
    recipients.value = Array.isArray(response) ? response : []
  } catch (error: any) {
    recipientsLoadError.value = extractApiError(error, 'Unable to load recipients')
    recipients.value = []
  } finally {
    recipientsLoading.value = false
  }
}

async function openExportComposer(job: DashboardJob) {
  exportJob.value = job
  exportError.value = ''
  exportSuccess.value = ''
  await loadRecipients()
  selectedRecipientIds.value = activeRecipients.value.map(recipient => recipient.id)
}

function closeExportComposer() {
  exportJob.value = null
  exportError.value = ''
  exportSuccess.value = ''
  selectedRecipientIds.value = []
}

function toggleRecipientSelection(recipientId: string) {
  selectedRecipientIds.value = selectedRecipientIds.value.includes(recipientId)
    ? selectedRecipientIds.value.filter(id => id !== recipientId)
    : [...selectedRecipientIds.value, recipientId]
}

function selectAllRecipients() {
  selectedRecipientIds.value = activeRecipients.value.map(recipient => recipient.id)
}

function clearRecipientSelection() {
  selectedRecipientIds.value = []
}

async function downloadJobArtifact(job: DashboardJob) {
  try {
    const token = await getToken({ forceRefresh: true })
    const link = globalThis.document.createElement('a')
    link.href = `${config.public.apiBase}/api/jobs/${job.id}/download?token=${encodeURIComponent(token)}`
    link.download = defaultDownloadFilename(job)
    link.target = '_blank'
    link.rel = 'noopener'
    link.click()
  } catch (error: any) {
    exportError.value = extractApiError(error, 'Unable to download export')
  }
}

async function sendSelectedRecipients() {
  if (!exportJob.value) {
    return
  }

  const recipientIds = uniqueRecipientIds(selectedRecipientIds.value)
  if (!recipientIds.length) {
    exportError.value = 'Select at least one recipient before sending email'
    exportSuccess.value = ''
    return
  }

  emailingJobId.value = exportJob.value.id
  exportError.value = ''
  exportSuccess.value = ''

  try {
    const token = await getToken({ forceRefresh: true })
    const result = await $fetch<SendJobEmailResponse>(`${config.public.apiBase}/api/jobs/${exportJob.value.id}/email`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json',
      },
      body: {
        recipient_ids: recipientIds,
      },
    })

    exportSuccess.value = `Sent ${result.sent}, skipped ${result.skipped}, failed ${result.failed} for ${result.filename}`
  } catch (error: any) {
    exportError.value = extractApiError(error, 'Unable to send export email')
  } finally {
    emailingJobId.value = null
  }
}

async function loadJobs() {
  try {
    const token = await getToken({ forceRefresh: true })
    const response = await $fetch<DashboardJob[]>(`${config.public.apiBase}/api/jobs`, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
    recentJobs.value = Array.isArray(response) ? response : []
    if (exportJob.value) {
      const nextExportJob = recentJobs.value.find(job => job.id === exportJob.value?.id)
      if (nextExportJob) {
        exportJob.value = nextExportJob
      }
    }
    loadError.value = ''
  } catch (error: any) {
    loadError.value = error?.message || 'Unable to synchronize jobs'
    recentJobs.value = []
  } finally {
    loading.value = false
  }
}

async function cancelJob(jobId: string) {
  const confirmed = await confirmDestructive({
    title: 'Cancel Research Job?',
    text: 'The worker will stop this queued or running batch before the workbook finishes.',
    confirmButtonText: 'Cancel Job',
    cancelButtonText: 'Keep Running',
  })

  if (!confirmed) {
    return
  }

  cancellingId.value = jobId

  try {
    const token = await getToken({ forceRefresh: true })
    await $fetch(`${config.public.apiBase}/api/jobs/${jobId}`, {
      method: 'DELETE',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })

    recentJobs.value = recentJobs.value.map(job =>
      job.id === jobId
        ? {
            ...job,
            status: 'cancelled',
          }
        : job,
    )
    await loadJobs()
    void notifySuccess({
      title: 'Job cancelled',
      text: 'The selected research batch has been removed from active processing.',
    })
  } catch (error: any) {
    loadError.value = error?.message || 'Unable to cancel job'
    void notifyError({
      title: 'Cancel failed',
      text: loadError.value,
    })
  } finally {
    cancellingId.value = null
  }
}

onMounted(async () => {
  await loadJobs()
  refreshTimer = setInterval(loadJobs, 30000)
})

onUnmounted(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
  }
})
</script>

<template>
  <section>
    <header class="ledger-page-header">
      <p class="ledger-kicker">Markets</p>
      <h1 class="ledger-title">Thai Stock Research</h1>
      <p class="ledger-subtitle">
        Real-time terminal for SET index intelligence, automated ingestion jobs, and progress
        telemetry across the full research pipeline.
      </p>
    </header>

    <div class="ledger-stats-grid" style="margin-bottom: 24px;">
      <article class="ledger-glass-panel ledger-stat-card">
        <div class="ledger-stat-card__top">
          <div class="ledger-stat-icon">
            <span class="material-symbols-outlined">update</span>
          </div>
          <div class="ledger-stat-meta">Last Run</div>
        </div>

        <div class="ledger-stat-meta" style="margin-top: 28px;">Execution Window</div>
        <div class="ledger-stat-value">{{ executionClock }} <span style="font-size: 0.42em; color: var(--on-surface-variant);">{{ executionPeriod }}</span></div>
        <div class="ledger-progress-track" style="margin-top: 18px;">
          <div class="ledger-progress-bar" :style="{ width: `${Math.max(latestProgress, 12)}%` }"></div>
        </div>
      </article>

      <article class="ledger-glass-panel ledger-stat-card">
        <div class="ledger-stat-card__top">
          <div class="ledger-stat-icon" style="color: var(--tertiary-fixed-dim);">
            <span class="material-symbols-outlined">sensors</span>
          </div>
          <div class="ledger-stat-meta">System Status</div>
        </div>

        <div class="ledger-stat-meta" style="margin-top: 28px;">Integrity Sweep</div>
        <div class="ledger-stat-value">{{ systemHeadline }}</div>
        <div class="ledger-stat-caption">{{ systemMetric }}</div>
        <div class="ledger-segment-row" style="margin-top: 18px;">
          <span class="is-active"></span>
          <span class="is-active"></span>
          <span :class="{ 'is-active': latestJob?.status !== 'error' }"></span>
          <span :class="{ 'is-active': latestJob?.status === 'done' }"></span>
        </div>
      </article>

      <article class="ledger-glass-panel ledger-stat-card">
        <div class="ledger-stat-card__top">
          <div class="ledger-stat-icon">
            <span class="material-symbols-outlined">assignment_turned_in</span>
          </div>
          <div class="ledger-stat-meta">Job Outcomes</div>
        </div>

        <div class="ledger-stat-meta" style="margin-top: 28px;">Resolved Jobs</div>
        <div class="ledger-stat-value">{{ resolvedJobs }}</div>
        <div class="ledger-stat-caption">{{ outcomeSummary }}</div>
      </article>
    </div>

    <section class="ledger-market-panel" style="margin-bottom: 24px;">
      <div class="ledger-market-copy">
        <p class="ledger-kicker" style="margin-bottom: 6px;">Volatility Analysis</p>
        <h2 class="ledger-market-title">SET Index Pulse</h2>
        <p class="ledger-market-caption">
          {{ latestJob ? serviceLabel(latestJob) : 'Awaiting next synchronization cycle' }}
        </p>
      </div>
    </section>

    <section v-if="exportJob" class="ledger-table-card" style="margin-bottom: 24px;">
      <div class="ledger-table-header" style="align-items: flex-start; gap: 16px; flex-wrap: wrap;">
        <div>
          <p class="ledger-kicker">Export Dispatch</p>
          <h2 class="ledger-panel-title">{{ serviceLabel(exportJob) }} Workbook</h2>
          <div class="ledger-table-header__meta">
            Download {{ exportFilename }} or deliver it directly to selected active recipients.
          </div>
        </div>

        <button type="button" class="ledger-secondary-button" @click="closeExportComposer">
          <span class="material-symbols-outlined">close</span>
          Close
        </button>
      </div>

      <div class="ledger-table-meta" style="margin-bottom: 22px; display: flex; gap: 12px; flex-wrap: wrap; color: var(--on-surface-variant); font-size: 0.84rem; letter-spacing: 0.08em; text-transform: uppercase;">
        <span>ID {{ exportJob.id.slice(0, 8) }}</span>
        <span>{{ timelineLabel(exportJob.created_at) }}</span>
        <span>{{ selectedRecipientCount }} selected</span>
        <span>{{ activeRecipients.length }} active recipients</span>
      </div>

      <div v-if="exportSuccess" class="ledger-alert ledger-alert--success" style="margin-bottom: 18px;">
        <span class="material-symbols-outlined">check_circle</span>
        <span>{{ exportSuccess }}</span>
      </div>

      <div v-if="exportError" class="ledger-alert" style="margin-bottom: 18px;">
        <span class="material-symbols-outlined">warning</span>
        <span>{{ exportError }}</span>
      </div>

      <div v-if="recipientsLoading" class="ledger-empty-state" style="min-height: 180px;">
        <span class="material-symbols-outlined">forward_to_inbox</span>
        Loading active recipients...
      </div>

      <div v-else-if="recipientsLoadError" class="ledger-empty-state" style="min-height: 180px; gap: 12px;">
        <span class="material-symbols-outlined">wifi_off</span>
        {{ recipientsLoadError }}
      </div>

      <div v-else-if="!activeRecipients.length" class="ledger-empty-state" style="min-height: 180px; gap: 12px;">
        <span class="material-symbols-outlined">mark_email_unread</span>
        No active recipients available. Activate recipients before sending this export.
      </div>

      <template v-else>
        <div style="display: flex; gap: 10px; flex-wrap: wrap; margin-bottom: 22px;">
          <button type="button" class="ledger-secondary-button" @click="selectAllRecipients">
            <span class="material-symbols-outlined">done_all</span>
            Select All
          </button>

          <button type="button" class="ledger-secondary-button" @click="clearRecipientSelection">
            <span class="material-symbols-outlined">deselect</span>
            Clear
          </button>

          <button type="button" class="ledger-secondary-button" @click="downloadJobArtifact(exportJob)">
            <span class="material-symbols-outlined">download</span>
            Download Excel
          </button>

          <button
            type="button"
            class="ledger-primary-button"
            :disabled="!selectedRecipientCount || emailingJobId === exportJob.id"
            @click="sendSelectedRecipients"
          >
            <span class="material-symbols-outlined">{{ emailingJobId === exportJob.id ? 'progress_activity' : 'send' }}</span>
            {{ emailingJobId === exportJob.id ? 'Sending…' : `Send to ${selectedRecipientCount} Recipient${selectedRecipientCount === 1 ? '' : 's'}` }}
          </button>
        </div>

        <div class="ledger-recipient-grid">
          <label
            v-for="recipient in activeRecipients"
            :key="recipient.id"
            :class="['ledger-recipient-option', { 'is-selected': selectedRecipientIds.includes(recipient.id) }]"
          >
            <input
              class="ledger-recipient-option__checkbox"
              type="checkbox"
              :checked="selectedRecipientIds.includes(recipient.id)"
              @change="toggleRecipientSelection(recipient.id)"
            >

            <div class="ledger-avatar" style="width: 44px; height: 44px;">
              {{ recipientInitials(recipient) }}
            </div>

            <div class="ledger-recipient-option__body">
              <div class="ledger-table-code">{{ recipient.name || recipient.email }}</div>
              <div class="ledger-table-muted">{{ recipient.email }}</div>
            </div>
          </label>
        </div>
      </template>
    </section>

    <section class="ledger-table-card">
      <div class="ledger-table-header">
        <div>
          <h2 class="ledger-panel-title">Recent Research Jobs</h2>
          <div class="ledger-table-header__meta">Real-time job ledger and automated ingestion logs</div>
        </div>

        <NuxtLink to="/upload" class="ledger-primary-button">
          <span class="material-symbols-outlined">add</span>
          New Research
        </NuxtLink>
      </div>

      <div v-if="loading" class="ledger-empty-state">
        <span class="material-symbols-outlined">hourglass_top</span>
        Synchronizing jobs...
      </div>

      <div v-else-if="loadError && !recentJobs.length" class="ledger-empty-state">
        <span class="material-symbols-outlined">wifi_off</span>
        {{ loadError }}
      </div>

      <div v-else-if="!visibleJobs.length" class="ledger-empty-state">
        <span class="material-symbols-outlined">inbox</span>
        No jobs recorded yet. Start by uploading a research workbook.
      </div>

      <template v-else>
        <div class="ledger-table-wrap">
          <table class="ledger-table">
            <thead>
              <tr>
                <th>Job ID</th>
                <th>Service Type</th>
                <th>Status</th>
                <th>Progress</th>
                <th>Timestamp</th>
                <th class="ledger-table-actions">Action</th>
              </tr>
            </thead>

            <tbody>
              <tr v-for="job in visibleJobs" :key="job.id">
                <td class="ledger-table-code">#{{ job.id.slice(0, 8) }}</td>
                <td>
                  <div>{{ serviceLabel(job) }}</div>
                  <div class="ledger-table-muted">{{ String(job.mode || 'manual').toUpperCase() }} mode</div>
                </td>
                <td>
                  <span :class="statusClass(job.status)">{{ statusLabel(job.status) }}</span>
                </td>
                <td>
                  <div style="display: grid; gap: 10px; min-width: 180px;">
                    <div class="ledger-progress-track">
                      <div
                        class="ledger-progress-bar"
                        :style="{ width: `${job.total ? Math.round((job.done / job.total) * 100) : 0}%` }"
                      ></div>
                    </div>
                    <div class="ledger-table-muted">{{ job.done || 0 }}/{{ job.total || 0 }} processed</div>
                  </div>
                </td>
                <td class="ledger-table-muted">{{ timelineLabel(job.created_at) }}</td>
                <td class="ledger-table-actions">
                  <div style="display: flex; gap: 10px; justify-content: flex-end; flex-wrap: wrap;">
                    <button
                      v-if="isCompletedStatus(job.status)"
                      type="button"
                      class="ledger-primary-button"
                      @click="openExportComposer(job)"
                    >
                      <span class="material-symbols-outlined">outbox</span>
                      Export
                    </button>

                    <button
                      v-if="isCancellableStatus(job.status)"
                      type="button"
                      class="ledger-secondary-button"
                      :disabled="cancellingId === job.id"
                      @click="cancelJob(job.id)"
                    >
                      <span class="material-symbols-outlined">block</span>
                      {{ cancellingId === job.id ? 'Cancelling...' : 'Cancel' }}
                    </button>

                    <NuxtLink :to="`/jobs/${job.id}`" class="ledger-link-button">
                      <span class="material-symbols-outlined">north_east</span>
                      View
                    </NuxtLink>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="ledger-mobile-list">
          <article v-for="job in visibleJobs.slice(0, 4)" :key="`${job.id}-mobile`" class="ledger-list-card">
            <div class="ledger-list-card__leading">
              <div class="ledger-stat-icon" style="width: 44px; height: 44px; border-radius: 14px;">
                <span class="material-symbols-outlined">{{ job.status === 'done' ? 'check_circle' : job.status === 'error' ? 'error' : 'update' }}</span>
              </div>

              <div>
                <h3 class="ledger-list-card__title">{{ serviceLabel(job) }}</h3>
                <div class="ledger-list-card__meta">{{ timelineLabel(job.created_at) }}</div>
              </div>
            </div>

            <div style="display: grid; gap: 8px; justify-items: end;">
              <span :class="statusClass(job.status)">{{ statusLabel(job.status) }}</span>
              <button
                v-if="isCompletedStatus(job.status)"
                type="button"
                class="ledger-primary-button"
                @click="openExportComposer(job)"
              >
                Export
              </button>
              <button
                v-if="isCancellableStatus(job.status)"
                type="button"
                class="ledger-secondary-button"
                :disabled="cancellingId === job.id"
                @click="cancelJob(job.id)"
              >
                {{ cancellingId === job.id ? 'Cancelling...' : 'Cancel' }}
              </button>
              <NuxtLink :to="`/jobs/${job.id}`" class="ledger-link-button">View</NuxtLink>
            </div>
          </article>
        </div>
      </template>
    </section>
  </section>
</template>