import { ref, onUnmounted } from 'vue'
import { useAuth } from './useAuth'

export interface Job {
  id: string
  file_type: string
  mode: string
  filename: string
  output_filename?: string
  date_range_preset?: string
  gcs_input: string
  gcs_output?: string
  search_from: string
  search_to: string
  status: string
  total: number
  done: number
  errors: number
  created_at: string
}

export const useJobStream = (jobId: string) => {
  const job = ref<Job | null>(null)
  const connected = ref(false)
  const error = ref<string | null>(null)

  const { getToken } = useAuth()
  const config = useRuntimeConfig()
  let es: EventSource | null = null

  const isTerminalStatus = (status?: string) => {
    return status === 'done' || status === 'error' || status === 'cancelled'
  }

  const loadJobSnapshot = async (token: string) => {
    const nextJob = await $fetch<Job>(`${config.public.apiBase}/api/jobs/${jobId}`, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })

    job.value = nextJob
  }

  const connect = async () => {
    try {
      error.value = null

      const token = await getToken({ forceRefresh: true })
      if (!token) {
        error.value = 'Session expired. Please login again.'
        return
      }

      await loadJobSnapshot(token)

      const url = `${config.public.apiBase}/ws/jobs/${jobId}?token=${token}`
      es = new EventSource(url)
      connected.value = false
      es.onopen = () => {
        connected.value = true
      }

      es.onmessage = (event) => {
        try {
          const nextJob = JSON.parse(event.data) as Job
          job.value = nextJob

          if (isTerminalStatus(nextJob.status)) {
            error.value = null
            connected.value = false
            es?.close()
          }
        } catch {
          // ignore parse errors
        }
      }

      es.onerror = () => {
        if (isTerminalStatus(job.value?.status)) {
          error.value = null
          connected.value = false
          es?.close()
          return
        }

        error.value = 'Connection lost'
        connected.value = false
        es?.close()
      }
    } catch (cause: any) {
      error.value = cause?.message || 'Unable to load job state.'
      connected.value = false
    }
  }

  const disconnect = () => {
    es?.close()
    connected.value = false
  }

  onUnmounted(disconnect)

  return { job, connected, error, connect, disconnect }
}
