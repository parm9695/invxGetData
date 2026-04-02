<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { uploadFile, triggerJob, uploading } = useUpload()
const { getToken } = useAuth()
const config = useRuntimeConfig()
const router = useRouter()

const dragOver = ref(false)
const uploadResult = ref<any>(null)
const startingJob = ref(false)
const errorMsg = ref('')
const fileInput = ref<HTMLInputElement | null>(null)
const exportFilename = ref('')
const dateRangePreset = ref('3m')
const recentJobs = ref<any[]>([])
const recentJobsLoading = ref(true)
const recentJobsError = ref('')
let refreshTimer: ReturnType<typeof setInterval> | null = null

const dateRangeOptions = [
  { label: 'ข่าววันนี้', value: 'today' },
  { label: '5D', value: '5d' },
  { label: '1M', value: '1m' },
  { label: '3M', value: '3m' },
]

const categoryOptions = [
  {
    value: 'quarterly-financials',
    label: 'Quarterly Financials',
    helper: 'ใช้กับ workbook สายงบการเงินเพื่อเช็กข้อมูล F45 และกำไรที่ตรวจสอบแล้ว',
  },
  {
    value: 'analyst-consensus',
    label: 'Analyst Consensus',
    helper: 'ใช้กับ workbook สายราคาเป้าหมายเพื่อเทียบ High / Avg / Low จาก Settrade',
  },
  {
    value: 'annual-audit-update',
    label: 'Annual Audit Update',
    helper: 'ใช้เมื่อ operator ต้องการกำกับว่าไฟล์นี้เน้น annual audited refresh มากกว่ารอบปกติ',
  },
] as const

const metadata = reactive({
  ticker: '',
  category: categoryOptions[0].value,
})

type UploadLedgerRow = {
  id: string
  name: string
  workbook: string
  meta: string
  status: string
  icon: string
  subtitle: string
}

const workbookLabel = (fileType?: string) => {
  if (fileType === '4q25') {
    return '4Q25 Annual'
  }

  if (fileType === 'invx') {
    return 'INVX Monthly'
  }

  return fileType ? String(fileType).toUpperCase() : 'Unknown'
}

const workbookIcon = (fileType?: string) => {
  return fileType === 'invx' ? 'table_chart' : 'description'
}

const defaultOutputFilename = (sourceFilename?: string, fileType?: string) => {
  const fallbackBase = sourceFilename?.replace(/\.xlsx$/i, '').trim() || fileType || 'research_export'
  return `${fallbackBase}_updated.xlsx`
}

const is4QUpload = computed(() => String(uploadResult.value?.file_type || '').startsWith('4q'))

const selectedCategoryOption = computed(() => {
  return categoryOptions.find(option => option.value === metadata.category) || categoryOptions[0]
})

const timelineLabel = (value?: string | Date) => {
  if (!value) {
    return 'Awaiting timestamp'
  }

  return new Date(value).toLocaleString('en-US', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).replace(',', ' ·')
}

const mapJobToUploadRow = (job: any): UploadLedgerRow => {
  const matchesCurrentUpload = uploadResult.value?.job_id === job.id
  const tickerCount = Number(uploadResult.value?.tickers?.length || job.total || 0)
  const status = matchesCurrentUpload && job.status === 'pending' && !startingJob.value
    ? 'ready'
    : matchesCurrentUpload && startingJob.value
      ? 'queued'
      : String(job.status || 'pending')

  return {
    id: job.id,
    name: job.filename || `Workbook ${job.id?.slice?.(0, 8) || 'pending'}`,
    workbook: workbookLabel(job.file_type),
    meta: `${tickerCount} tickers · ${timelineLabel(job.created_at)}`,
    status,
    icon: workbookIcon(job.file_type),
    subtitle: job.mode === 'auto' ? 'Scheduled ingestion ledger entry' : 'Manual upload ledger entry',
  }
}

const previewUploadRow = computed<UploadLedgerRow | null>(() => {
  if (!uploadResult.value?.job_id) {
    return null
  }

  return {
    id: uploadResult.value.job_id,
    name: uploadResult.value.filename,
    workbook: workbookLabel(uploadResult.value.file_type),
    meta: `${uploadResult.value.tickers?.length || 0} tickers · ${timelineLabel(new Date())}`,
    status: startingJob.value ? 'queued' : 'ready',
    icon: workbookIcon(uploadResult.value.file_type),
    subtitle: 'Workbook staged for processing',
  }
})

const recentFiles = computed<UploadLedgerRow[]>(() => {
  const items = recentJobs.value
    .filter(job => job?.id && job?.filename)
    .map(mapJobToUploadRow)

  if (previewUploadRow.value && !items.some(item => item.id === previewUploadRow.value?.id)) {
    items.unshift(previewUploadRow.value)
  }

  return items.slice(0, 6)
})

const fileStatusClass = (status: string) => {
  switch (status) {
    case 'done':
    case 'ready':
      return 'ledger-status-pill ledger-status-success'
    case 'error':
      return 'ledger-status-pill ledger-status-error'
    case 'queued':
      return 'ledger-status-pill ledger-status-neutral'
    case 'cancelled':
      return 'ledger-status-pill ledger-status-neutral'
    case 'pending':
      return 'ledger-status-pill ledger-status-pending'
    case 'running':
    case 'processing':
      return 'ledger-status-pill ledger-status-running'
    default:
      return 'ledger-status-pill ledger-status-neutral'
  }
}

const fileStatusLabel = (status: string) => {
  switch (status) {
    case 'ready':
      return 'Ready'
    case 'pending':
      return 'Uploaded'
    case 'queued':
      return 'Queued'
    case 'running':
    case 'processing':
      return 'Processing'
    case 'done':
      return 'Complete'
    case 'error':
      return 'Failed'
    case 'cancelled':
      return 'Cancelled'
    default:
      return 'Unknown'
  }
}

async function loadRecentJobs(silent = false) {
  if (!silent) {
    recentJobsLoading.value = true
  }

  try {
    const token = await getToken({ forceRefresh: true })
    const response = await $fetch<any[]>(`${config.public.apiBase}/api/jobs`, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })

    recentJobs.value = Array.isArray(response) ? response.filter(job => job?.filename) : []
    recentJobsError.value = ''
  } catch (error: any) {
    recentJobsError.value = error?.message || 'Unable to synchronize upload ledger'
  } finally {
    recentJobsLoading.value = false
  }
}

function onDragOver(event: DragEvent) {
  event.preventDefault()
  dragOver.value = true
}

function onDragLeave() {
  dragOver.value = false
}

async function onDrop(event: DragEvent) {
  event.preventDefault()
  dragOver.value = false
  const file = event.dataTransfer?.files?.[0]

  if (file) {
    await handleFile(file)
  }
}

async function onFileInput(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]

  if (file) {
    await handleFile(file)
  }
}

async function handleFile(file: File) {
  errorMsg.value = ''
  uploadResult.value = null
  exportFilename.value = ''
  dateRangePreset.value = '3m'

  try {
    uploadResult.value = await uploadFile(file)
    exportFilename.value = uploadResult.value.output_filename || defaultOutputFilename(uploadResult.value.filename, uploadResult.value.file_type)
    dateRangePreset.value = uploadResult.value.date_range_preset || '3m'
    await loadRecentJobs(true)
  } catch (error: any) {
    errorMsg.value = error?.message || 'Upload failed'
  }
}

function resetUploadResult() {
  uploadResult.value = null
  exportFilename.value = ''
  dateRangePreset.value = '3m'
}

async function confirmAndRun() {
  if (!uploadResult.value?.job_id) {
    return
  }

  startingJob.value = true

  try {
    await triggerJob(uploadResult.value.job_id, {
      output_filename: exportFilename.value,
      date_range_preset: is4QUpload.value ? dateRangePreset.value : undefined,
    })
    await router.push(`/jobs/${uploadResult.value.job_id}`)
  } catch (error: any) {
    errorMsg.value = error?.message || 'Failed to start job'
  } finally {
    startingJob.value = false
  }
}

onMounted(async () => {
  await loadRecentJobs()
  refreshTimer = setInterval(() => {
    loadRecentJobs(true)
  }, 30000)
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
      <p class="ledger-kicker">Thai Stock Research</p>
      <h1 class="ledger-title">Ingest Research Data</h1>
      <p class="ledger-subtitle">
        Securely upload 4Q25 or INVX workbooks, map metadata, and launch the scraping pipeline for
        audited financials and consensus targets.
      </p>
    </header>

    <div class="ledger-two-column" style="margin-bottom: 24px;">
      <section class="ledger-panel">
        <div
          :class="['ledger-upload-dropzone', { 'is-drag-over': dragOver }]"
          @dragover="onDragOver"
          @dragleave="onDragLeave"
          @drop="onDrop"
          @click="fileInput?.click()"
        >
          <div class="ledger-upload-dropzone__orb">
            <span class="material-symbols-outlined" style="font-size: 2.7rem;">cloud_upload</span>
          </div>
          <h2 class="ledger-upload-dropzone__title">Drag and drop files here</h2>
          <p class="ledger-upload-dropzone__meta">
            Supported formats: XLSX research workbooks up to 50MB per file.
          </p>
          <button type="button" class="ledger-secondary-button">
            <span class="material-symbols-outlined">folder_open</span>
            Browse Local Files
          </button>

          <input ref="fileInput" type="file" accept=".xlsx" hidden @change="onFileInput" />
        </div>

        <div v-if="uploading" class="ledger-alert ledger-alert--info" style="margin-top: 18px;">
          <span class="material-symbols-outlined">progress_activity</span>
          <div>Scanning workbook structure and detecting active tickers...</div>
        </div>

        <div v-if="errorMsg" class="ledger-alert ledger-alert--error" style="margin-top: 18px;">
          <span class="material-symbols-outlined">error</span>
          <div>{{ errorMsg }}</div>
        </div>

        <div v-if="uploadResult" class="ledger-panel" style="margin-top: 18px; padding: 24px; background: rgba(45, 52, 73, 0.32);">
          <h3 class="ledger-card-title">{{ uploadResult.filename }}</h3>
          <p class="ledger-panel-copy">{{ uploadResult.file_type?.toUpperCase() }} workbook detected with {{ uploadResult.tickers?.length || 0 }} mapped tickers.</p>

          <div class="ledger-field-row" style="margin-top: 20px; align-items: start;">
            <div class="ledger-field" style="min-width: 0;">
              <label class="ledger-field-label" for="export-filename">Export Filename</label>
              <div class="ledger-input-wrap">
                <input
                  id="export-filename"
                  v-model="exportFilename"
                  class="ledger-input"
                  type="text"
                  placeholder="e.g. 4Q25_Custom_Update.xlsx"
                />
                <span class="material-symbols-outlined ledger-field-icon">drive_file_rename_outline</span>
              </div>
              <div class="ledger-field-hint">This name will be used for download and email export. `.xlsx` is kept automatically.</div>
            </div>

            <div v-if="is4QUpload" class="ledger-field">
              <div class="ledger-field-label">Search Window</div>
              <div class="ledger-toggle-group">
                <button
                  v-for="option in dateRangeOptions"
                  :key="option.value"
                  type="button"
                  :class="['ledger-toggle-button', { 'is-active': dateRangePreset === option.value }]"
                  @click="dateRangePreset = option.value"
                >
                  {{ option.label }}
                </button>
              </div>
              <div class="ledger-field-hint">ใช้กับ 4Q workbook เท่านั้นเพื่อกำหนดช่วงข่าว F45 ที่ต้องค้นหา</div>
            </div>
          </div>

          <div class="ledger-chip-row" style="margin-top: 18px;">
            <span v-for="ticker in uploadResult.tickers?.slice(0, 18) || []" :key="ticker" class="ledger-chip">
              {{ ticker }}
            </span>
          </div>

          <div class="ledger-button-row" style="margin-top: 22px;">
            <button type="button" class="ledger-primary-button" :disabled="startingJob" @click="confirmAndRun">
              <span class="material-symbols-outlined">play_arrow</span>
              {{ startingJob ? 'Starting Pipeline...' : 'Start Processing' }}
            </button>

            <button type="button" class="ledger-secondary-button" @click="resetUploadResult">
              <span class="material-symbols-outlined">close</span>
              Reset
            </button>
          </div>
        </div>
      </section>

      <div class="ledger-stack">
        <section class="ledger-glass-panel">
          <h2 class="ledger-panel-title">Metadata Mapping</h2>
          <p class="ledger-panel-copy">Optional hints help operators confirm context before launch.</p>

          <div class="ledger-form-grid" style="margin-top: 24px;">
            <div class="ledger-field">
              <label class="ledger-field-label" for="upload-ticker">Stock Ticker</label>
              <div class="ledger-input-wrap">
                <input id="upload-ticker" v-model="metadata.ticker" class="ledger-input" type="text" placeholder="e.g. PTT, CPALL" />
                <span class="material-symbols-outlined ledger-field-icon">search</span>
              </div>
            </div>

            <div class="ledger-field">
              <label class="ledger-field-label" for="upload-category">Data Category</label>
              <div class="ledger-input-wrap">
                <select id="upload-category" v-model="metadata.category" class="ledger-select">
                  <option v-for="option in categoryOptions" :key="option.value" :value="option.value">
                    {{ option.label }}
                  </option>
                </select>
                <span class="material-symbols-outlined ledger-field-icon">expand_more</span>
              </div>
              <div class="ledger-field-hint">
                ใช้ไว้กำกับบริบทของไฟล์ก่อนกดรันเท่านั้น ไม่ได้ override การ detect ประเภทไฟล์จาก workbook จริง
              </div>
            </div>
          </div>

          <div class="ledger-panel" style="margin-top: 20px; padding: 20px 24px; background: rgba(45, 52, 73, 0.28);">
            <h3 class="ledger-card-title" style="font-size: 1rem;">Selected Category</h3>
            <div class="ledger-meta-list" style="margin-top: 16px; gap: 14px;">
              <div class="ledger-meta-item">
                <div class="ledger-meta-item__label">Category</div>
                <div class="ledger-meta-item__value">{{ selectedCategoryOption.label }}</div>
              </div>
              <div class="ledger-meta-item">
                <div class="ledger-meta-item__label">Use Case</div>
                <div class="ledger-meta-item__value">{{ selectedCategoryOption.helper }}</div>
              </div>
            </div>
          </div>

          <div class="ledger-panel" style="margin-top: 24px; padding: 24px; background: rgba(19, 27, 46, 0.64);">
            <h3 class="ledger-card-title" style="font-size: 1rem;">Security Protocol</h3>
            <div class="ledger-meta-list" style="margin-top: 18px;">
              <div class="ledger-meta-item">
                <div class="ledger-meta-item__label">Encryption</div>
                <div class="ledger-meta-item__value">AES-256</div>
              </div>
              <div class="ledger-meta-item">
                <div class="ledger-meta-item__label">Detection</div>
                <div class="ledger-meta-item__value">Ticker Auto Scan</div>
              </div>
              <div class="ledger-meta-item">
                <div class="ledger-meta-item__label">Maximum Size</div>
                <div class="ledger-meta-item__value">50 MB</div>
              </div>
            </div>
          </div>
        </section>

        <section class="ledger-panel">
          <h2 class="ledger-panel-title">Processing Pipeline</h2>
          <ul class="ledger-bullet-list" style="margin-top: 22px;">
            <li>Validate workbook type and infer current stock universe from column B.</li>
            <li>Persist detected tickers into the active Supabase ticker configuration.</li>
            <li>Run SET and Settrade scrapers before writing audited values back into Excel.</li>
          </ul>
        </section>
      </div>
    </div>

    <section class="ledger-table-card">
      <div class="ledger-table-header">
        <div>
          <h2 class="ledger-panel-title">Recently Uploaded Files</h2>
          <div class="ledger-table-header__meta">Real-time vault status for the latest ingestion attempts</div>
        </div>

        <NuxtLink to="/" class="ledger-secondary-button">
          <span class="material-symbols-outlined">history</span>
          Full Ledger History
        </NuxtLink>
      </div>

      <div v-if="recentJobsLoading && !recentFiles.length" class="ledger-empty-state">
        <span class="material-symbols-outlined">hourglass_top</span>
        Synchronizing upload ledger...
      </div>

      <div v-else-if="recentJobsError && !recentFiles.length" class="ledger-empty-state">
        <span class="material-symbols-outlined">wifi_off</span>
        {{ recentJobsError }}
      </div>

      <div v-else-if="!recentFiles.length" class="ledger-empty-state">
        <span class="material-symbols-outlined">upload_file</span>
        No uploads recorded yet. Drop a workbook above to create the first ledger entry.
      </div>

      <template v-else>
        <div v-if="recentJobsError" class="ledger-alert ledger-alert--error" style="margin-bottom: 18px;">
          <span class="material-symbols-outlined">sync_problem</span>
          <div>{{ recentJobsError }}</div>
        </div>

        <div class="ledger-table-wrap">
          <table class="ledger-table">
            <thead>
              <tr>
                <th>File Name</th>
                <th>Workbook</th>
                <th>Metadata</th>
                <th>Status</th>
              </tr>
            </thead>

            <tbody>
              <tr v-for="file in recentFiles" :key="file.id">
                <td>
                  <div style="display: flex; align-items: center; gap: 14px;">
                    <div class="ledger-stat-icon" style="width: 40px; height: 40px; border-radius: 14px;">
                      <span class="material-symbols-outlined">{{ file.icon }}</span>
                    </div>
                    <div>
                      <div class="ledger-table-code">{{ file.name }}</div>
                      <div class="ledger-table-muted">{{ file.subtitle }}</div>
                    </div>
                  </div>
                </td>
                <td class="ledger-table-muted">{{ file.workbook }}</td>
                <td class="ledger-table-muted">{{ file.meta }}</td>
                <td>
                  <span :class="fileStatusClass(file.status)">{{ fileStatusLabel(file.status) }}</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="ledger-mobile-list">
          <article v-for="file in recentFiles" :key="`${file.id}-mobile`" class="ledger-list-card">
            <div class="ledger-list-card__leading">
              <div class="ledger-stat-icon" style="width: 42px; height: 42px; border-radius: 14px;">
                <span class="material-symbols-outlined">{{ file.icon }}</span>
              </div>

              <div>
                <h3 class="ledger-list-card__title">{{ file.name }}</h3>
                <div class="ledger-list-card__meta">{{ file.meta }}</div>
              </div>
            </div>

            <span :class="fileStatusClass(file.status)">{{ fileStatusLabel(file.status) }}</span>
          </article>
        </div>
      </template>
    </section>
  </section>
</template>