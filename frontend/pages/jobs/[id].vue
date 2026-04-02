<script setup lang="ts">
import { useRuntimeConfig } from 'nuxt/app'
import { $fetch } from 'ofetch'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import { useAuth } from '../../composables/useAuth'
import { useJobStream } from '../../composables/useJobStream'
import { useSweetAlert } from '../../composables/useSweetAlert'

definePageMeta({ middleware: 'auth' })

const route = useRoute()
const jobId = route.params.id as string
const { job, connected, error, connect, disconnect } = useJobStream(jobId)
const { getToken } = useAuth()
const { confirmDestructive, notifySuccess, notifyError } = useSweetAlert()
const config = useRuntimeConfig()
const downloadUrl = ref('#')
const cancelling = ref(false)
const queuePosition = ref<number | null>(null)
const jobsAhead = ref(0)
const activeQueueDepth = ref(0)
let queuePollHandle: ReturnType<typeof setInterval> | null = null

const defaultDownloadFilename = (filename?: string, fileType?: string) => {
  const fallbackBase = filename?.replace(/\.xlsx$/i, '').trim() || fileType || 'research_export'
  return `${fallbackBase}_updated.xlsx`
}

const isTerminalStatus = (status?: string) => {
  return status === 'done' || status === 'error' || status === 'cancelled'
}

const isCancellableStatus = (status?: string) => {
  return status === 'pending' || status === 'queued' || status === 'running'
}

const refreshDownloadUrl = async () => {
  if (!job.value?.id || job.value.status !== 'done') {
    downloadUrl.value = '#'
    return
  }

  try {
    const token = await getToken({ forceRefresh: true })
    downloadUrl.value = `${config.public.apiBase}/api/jobs/${job.value.id}/download?token=${encodeURIComponent(token)}`
  } catch {
    downloadUrl.value = '#'
  }
}

const resetQueueContext = () => {
  queuePosition.value = null
  jobsAhead.value = 0
  activeQueueDepth.value = 0
}

const loadQueueContext = async () => {
  if (job.value?.status !== 'queued') {
    resetQueueContext()
    return
  }

  try {
    const token = await getToken({ forceRefresh: true })
    const jobs = await $fetch<any[]>(`${config.public.apiBase}/api/jobs`, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })

    const activeJobs = (Array.isArray(jobs) ? jobs : [])
      .filter(entry => entry?.id && ['queued', 'running'].includes(String(entry.status || '')))
      .sort((left, right) => {
        return new Date(String(left.created_at || 0)).getTime() - new Date(String(right.created_at || 0)).getTime()
      })

    activeQueueDepth.value = activeJobs.length

    const currentIndex = activeJobs.findIndex(entry => entry.id === jobId)
    queuePosition.value = currentIndex >= 0 ? currentIndex + 1 : null
    jobsAhead.value = Math.max(currentIndex, 0)
  } catch {
    resetQueueContext()
  }
}

const stopQueuePolling = () => {
  if (queuePollHandle) {
    clearInterval(queuePollHandle)
    queuePollHandle = null
  }
}

const syncQueuePolling = () => {
  if (job.value?.status === 'queued') {
    void loadQueueContext()

    if (!queuePollHandle) {
      queuePollHandle = setInterval(() => {
        void loadQueueContext()
      }, 4000)
    }

    return
  }

  stopQueuePolling()
  resetQueueContext()
}

const queueWaitReason = computed(() => {
  if (job.value?.status !== 'queued') {
    return ''
  }

  if (queuePosition.value === null) {
    return 'Waiting for the worker to publish queue placement details.'
  }

  if (jobsAhead.value === 0) {
    return 'This batch is next in line. Waiting for the worker to claim the task.'
  }

  if (jobsAhead.value === 1) {
    return 'One active batch is ahead of this one before scraping can start.'
  }

  return `${jobsAhead.value} active batches are ahead of this one before scraping can start.`
})

const progressPct = computed(() => {
  if (!job.value || !job.value.total) {
    return 0
  }

  return Math.round((job.value.done / job.value.total) * 100)
})

const remainingCount = computed(() => {
  if (!job.value) {
    return 0
  }

  return Math.max(job.value.total - job.value.done, 0)
})

const statusClass = computed(() => {
  switch (job.value?.status) {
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
})

const statusLabel = computed(() => {
  switch (job.value?.status) {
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
})

const statusHint = computed(() => {
  switch (job.value?.status) {
    case 'queued':
      return queueWaitReason.value || 'Waiting for an available worker slot before scraping begins.'
    case 'running':
      return 'Worker is actively scraping and publishing progress updates.'
    case 'done':
      return 'Workbook processing finished and the output artifact is ready.'
    case 'error':
      return 'The worker stopped before the workbook could be finalized.'
    case 'cancelled':
      return 'Processing was cancelled before the workbook could finish.'
    default:
      return 'Preparing job metadata and waiting for the queue to start.'
  }
})

const cancelCurrentJob = async () => {
  if (!job.value?.id || !isCancellableStatus(job.value.status)) {
    return
  }

  const confirmed = await confirmDestructive({
    title: 'Cancel Research Job?',
    text: 'This stops the active pipeline before the workbook is finalized.',
    confirmButtonText: 'Cancel Job',
    cancelButtonText: 'Keep Running',
  })

  if (!confirmed) {
    return
  }

  cancelling.value = true

  try {
    const token = await getToken({ forceRefresh: true })
    await $fetch(`${config.public.apiBase}/api/jobs/${job.value.id}`, {
      method: 'DELETE',
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })

    job.value = {
      ...job.value,
      status: 'cancelled',
    }
    disconnect()
    void notifySuccess({
      title: 'Job cancelled',
      text: 'The pipeline has been marked as cancelled.',
    })
  } catch (cause: any) {
    console.error('Failed to cancel job:', cause)
    void notifyError({
      title: 'Cancel failed',
      text: cause?.message || 'Unable to cancel this research job.',
    })
  } finally {
    cancelling.value = false
  }
}

const streamLabel = computed(() => {
  if (connected.value) {
    return 'Live Stream'
  }

  if (isTerminalStatus(job.value?.status)) {
    return 'Stream Closed'
  }

  if (error.value) {
    return 'Disconnected'
  }

  return 'Awaiting Link'
})

const searchRangeLabel = computed(() => {
  if (!job.value) {
    return '—'
  }

  if (job.value.file_type === 'invx') {
    return 'Not required'
  }

  if (!job.value.search_from || !job.value.search_to) {
    return '—'
  }

  return `${job.value.search_from} → ${job.value.search_to}`
})

const configuredOutputFilename = computed(() => {
  return job.value?.output_filename || defaultDownloadFilename(job.value?.filename, job.value?.file_type)
})

const timelineLabel = (value?: string) => {
  if (!value) {
    return '—'
  }

  return new Date(value).toLocaleString('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const pipelineSteps = computed(() => {
  const status = job.value?.status
  const pct = progressPct.value

  return [
    {
      label: 'Queue Validation',
      detail: 'Redis state allocated for the active research batch.',
      active: Boolean(job.value),
    },
    {
      label: 'Ticker Sweep',
      detail: `${job.value?.done || 0} of ${job.value?.total || 0} tickers processed.`,
      active: pct > 0 || status === 'done',
    },
    {
      label: 'Workbook Writeback',
      detail: 'Preparing audited figures and consensus values for Excel output.',
      active: pct >= 60 || status === 'done',
    },
    {
      label: 'Delivery Ready',
      detail: job.value?.gcs_output || 'Waiting for final output artifact.',
      active: status === 'done',
    },
  ]
})

watch(
  () => [job.value?.id, job.value?.status],
  () => {
    void refreshDownloadUrl()
  },
  { immediate: true },
)

watch(
  () => job.value?.status,
  () => {
    syncQueuePolling()
  },
  { immediate: true },
)

onMounted(() => connect())
onUnmounted(() => {
  stopQueuePolling()
  disconnect()
})
</script>

<template>
  <section>
    <header class="ledger-page-header">
      <p class="ledger-kicker">Realtime Job Stream</p>
      <h1 class="ledger-title">Execution Monitor</h1>
      <p class="ledger-subtitle">
        Follow the live scraping pipeline, verify workbook writeback, and monitor output readiness
        for this research job.
      </p>
    </header>

    <div v-if="!job && !error" class="ledger-empty-state" style="padding: 120px 24px;">
      <span class="material-symbols-outlined">hourglass_top</span>
      Establishing live stream for job {{ jobId.slice(0, 8) }}...
    </div>

    <template v-else>
      <div class="ledger-two-column" style="margin-bottom: 24px;">
        <section class="ledger-hero-card">
          <div style="display: flex; justify-content: space-between; gap: 18px; align-items: flex-start; flex-wrap: wrap;">
            <div>
              <div class="ledger-kicker" style="margin-bottom: 6px;">Job {{ job?.id?.slice(0, 8) || jobId.slice(0, 8) }}</div>
              <h2 class="ledger-panel-title" style="font-size: 2rem;">
                {{ job ? `${String(job.file_type).toUpperCase()} ${String(job.mode).toUpperCase()}` : 'Research Batch' }}
              </h2>
              <p class="ledger-panel-copy">{{ job?.filename || 'Waiting for worker payload' }}</p>
            </div>

            <span :class="statusClass">{{ statusLabel }}</span>
          </div>

          <div style="display: grid; gap: 14px; margin-top: 28px;">
            <div class="ledger-table-muted">{{ statusHint }}</div>

            <div v-if="job?.status === 'queued'" class="ledger-panel" style="padding: 20px; background: rgba(45, 52, 73, 0.3); border: 1px solid rgba(201, 168, 76, 0.16);">
              <div class="ledger-stats-grid" style="gap: 16px; grid-template-columns: repeat(3, minmax(0, 1fr));">
                <div class="ledger-panel" style="padding: 18px; background: rgba(15, 18, 28, 0.46);">
                  <div class="ledger-stat-meta">Queue Position</div>
                  <div class="ledger-stat-value" style="font-size: 1.4rem;">{{ queuePosition === null ? '...' : `#${queuePosition}` }}</div>
                </div>

                <div class="ledger-panel" style="padding: 18px; background: rgba(15, 18, 28, 0.46);">
                  <div class="ledger-stat-meta">Batches Ahead</div>
                  <div class="ledger-stat-value" style="font-size: 1.4rem;">{{ queuePosition === null ? '...' : jobsAhead }}</div>
                </div>

                <div class="ledger-panel" style="padding: 18px; background: rgba(15, 18, 28, 0.46);">
                  <div class="ledger-stat-meta">Active Queue</div>
                  <div class="ledger-stat-value" style="font-size: 1.4rem;">{{ queuePosition === null ? '...' : activeQueueDepth }}</div>
                </div>
              </div>

              <p class="ledger-panel-copy" style="margin-top: 16px;">{{ queueWaitReason }}</p>
            </div>

            <div style="display: flex; justify-content: space-between; gap: 16px; align-items: center; flex-wrap: wrap;">
              <span class="ledger-stat-meta">Pipeline Progress</span>
              <span class="ledger-table-code">{{ progressPct }}%</span>
            </div>

            <div class="ledger-progress-track" style="height: 12px;">
              <div class="ledger-progress-bar" :style="{ width: `${progressPct}%` }"></div>
            </div>

            <div class="ledger-stats-grid" style="gap: 16px; grid-template-columns: repeat(3, minmax(0, 1fr));">
              <div class="ledger-panel" style="padding: 20px; background: rgba(45, 52, 73, 0.3);">
                <div class="ledger-stat-meta">Completed</div>
                <div class="ledger-stat-value" style="font-size: 1.8rem;">{{ job?.done || 0 }}</div>
              </div>

              <div class="ledger-panel" style="padding: 20px; background: rgba(45, 52, 73, 0.3);">
                <div class="ledger-stat-meta">Remaining</div>
                <div class="ledger-stat-value" style="font-size: 1.8rem;">{{ remainingCount }}</div>
              </div>

              <div class="ledger-panel" style="padding: 20px; background: rgba(45, 52, 73, 0.3);">
                <div class="ledger-stat-meta">Errors</div>
                <div class="ledger-stat-value" style="font-size: 1.8rem;">{{ job?.errors || 0 }}</div>
              </div>
            </div>
          </div>

          <div v-if="error && !isTerminalStatus(job?.status)" class="ledger-alert ledger-alert--error" style="margin-top: 20px;">
            <span class="material-symbols-outlined">wifi_off</span>
            <div>{{ error }}</div>
          </div>

          <div v-if="job?.status === 'done' || isCancellableStatus(job?.status)" class="ledger-button-row" style="margin-top: 24px;">
            <button
              v-if="isCancellableStatus(job?.status)"
              type="button"
              class="ledger-secondary-button"
              :disabled="cancelling"
              @click="cancelCurrentJob"
            >
              <span class="material-symbols-outlined">block</span>
              {{ cancelling ? 'Cancelling...' : 'Cancel Job' }}
            </button>

            <a v-if="job?.status === 'done'" :href="downloadUrl" :download="configuredOutputFilename" target="_blank" class="ledger-primary-button">
              <span class="material-symbols-outlined">download</span>
              Download Updated Excel
            </a>
          </div>
        </section>

        <div class="ledger-stack">
          <section class="ledger-glass-panel">
            <h2 class="ledger-panel-title">Stream Health</h2>
            <div class="ledger-meta-list" style="margin-top: 22px;">
              <div class="ledger-meta-item">
                <div class="ledger-meta-item__label">Connection</div>
                <div class="ledger-meta-item__value">{{ streamLabel }}</div>
              </div>
              <div class="ledger-meta-item">
                <div class="ledger-meta-item__label">Search Range</div>
                <div class="ledger-meta-item__value">{{ searchRangeLabel }}</div>
              </div>
              <div class="ledger-meta-item">
                <div class="ledger-meta-item__label">Started</div>
                <div class="ledger-meta-item__value">{{ timelineLabel(job?.created_at) }}</div>
              </div>
            </div>
          </section>

          <section class="ledger-panel">
            <h2 class="ledger-panel-title">Artifact Channel</h2>
            <div class="ledger-meta-list" style="margin-top: 18px;">
              <div class="ledger-meta-item">
                <div class="ledger-meta-item__label">Export Name</div>
                <div class="ledger-meta-item__value">{{ configuredOutputFilename }}</div>
              </div>
            </div>
            <p class="ledger-panel-copy" style="margin-top: 16px;">{{ job?.gcs_output || 'Output path will appear once the workbook is finalized.' }}</p>
          </section>
        </div>
      </div>

      <section class="ledger-table-card">
        <div class="ledger-table-header">
          <div>
            <h2 class="ledger-panel-title">Pipeline Steps</h2>
            <div class="ledger-table-header__meta">Worker state translated into operator-readable checkpoints</div>
          </div>

          <NuxtLink to="/upload" class="ledger-secondary-button">
            <span class="material-symbols-outlined">arrow_back</span>
            Back to Upload
          </NuxtLink>
        </div>

        <div class="ledger-table-wrap">
          <table class="ledger-table">
            <thead>
              <tr>
                <th>Step</th>
                <th>Detail</th>
                <th>Status</th>
              </tr>
            </thead>

            <tbody>
              <tr v-for="step in pipelineSteps" :key="step.label">
                <td class="ledger-table-code">{{ step.label }}</td>
                <td class="ledger-table-muted">{{ step.detail }}</td>
                <td>
                  <span :class="step.active ? 'ledger-status-pill ledger-status-success' : 'ledger-status-pill ledger-status-neutral'">
                    {{ step.active ? 'Ready' : 'Waiting' }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="ledger-mobile-list">
          <article v-for="step in pipelineSteps" :key="`${step.label}-mobile`" class="ledger-list-card">
            <div>
              <h3 class="ledger-list-card__title">{{ step.label }}</h3>
              <div class="ledger-list-card__meta">{{ step.detail }}</div>
            </div>
            <span :class="step.active ? 'ledger-status-pill ledger-status-success' : 'ledger-status-pill ledger-status-neutral'">
              {{ step.active ? 'Ready' : 'Waiting' }}
            </span>
          </article>
        </div>
      </section>
    </template>
  </section>
</template>