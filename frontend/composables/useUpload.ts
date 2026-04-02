import { ref } from 'vue'
import { useAuth } from './useAuth'

export interface UploadResponse {
  job_id: string
  file_type: string
  filename: string
  tickers: string[]
  output_filename: string
  date_range_preset?: string
}

export interface RunJobOptions {
  output_filename?: string
  date_range_preset?: string
}

export const useUpload = () => {
  const uploading = ref(false)
  const error = ref<string | null>(null)
  const { getToken, signOut } = useAuth()
  const config = useRuntimeConfig()
  const router = useRouter()

  const handleTokenError = async () => {
    error.value = 'Your session has expired. Please login again.'
    await new Promise(resolve => setTimeout(resolve, 2000))
    try {
      await signOut()
    } catch {
      await router.push('/login')
    }
  }

  const getValidToken = async (forceRefresh = false): Promise<string> => {
    try {
      const token = await getToken({ forceRefresh })

      if (!token) {
        console.warn('No access token found, redirecting to login')
        await handleTokenError()
        throw new Error('No authentication token. Please login.')
      }

      return token
    } catch (e: any) {
      console.error('Token retrieval failed:', e.message)
      await handleTokenError()
      throw e
    }
  }

  const sendAuthorizedRequest = async (
    url: string,
    init: RequestInit,
  ): Promise<Response> => {
    let token = await getValidToken()
    const firstHeaders = init.headers
      ? { ...init.headers, Authorization: `Bearer ${token}` }
      : { Authorization: `Bearer ${token}` }
    let response = await fetch(url, {
      ...init,
      headers: firstHeaders,
    })

    if (response.status !== 401) {
      return response
    }

    token = await getValidToken(true)
    const retryHeaders = init.headers
      ? { ...init.headers, Authorization: `Bearer ${token}` }
      : { Authorization: `Bearer ${token}` }
    response = await fetch(url, {
      ...init,
      headers: retryHeaders,
    })

    return response
  }

  const uploadFile = async (file: File): Promise<UploadResponse> => {
    uploading.value = true
    error.value = null

    try {
      console.log('📤 Starting upload for file:', file.name)

      const form = new FormData()
      form.append('file', file)

      const uploadUrl = `${config.public.apiBase}/api/upload`
      console.log('🔗 Uploading to:', uploadUrl)

      const res = await sendAuthorizedRequest(uploadUrl, {
        method: 'POST',
        body: form,
      })

      console.log('📨 Response status:', res.status)

      // Handle 401 Unauthorized
      if (res.status === 401) {
        console.error('❌ 401 Unauthorized - Token invalid or expired')
        await handleTokenError()
        throw new Error('Session expired. Please login again.')
      }

      if (res.status === 403) {
        console.error('❌ 403 Forbidden - Not authorized')
        throw new Error('You are not authorized to upload files.')
      }

      if (!res.ok) {
        const contentType = res.headers.get('content-type')
        let errorMsg = `Upload failed (${res.status})`

        try {
          if (contentType?.includes('application/json')) {
            const data = await res.json()
            errorMsg = data.error || errorMsg
          } else {
            const text = await res.text()
            errorMsg = text || errorMsg
          }
        } catch {
          // If response body is not JSON, use status message
        }

        console.error('❌ Upload error:', errorMsg)
        throw new Error(errorMsg)
      }

      const data = await res.json()
      console.log('✅ Upload successful:', data)
      return data
    } catch (e: any) {
      const msg = e.message || 'Upload failed. Please try again.'
      error.value = msg
      console.error('💥 Upload failed:', msg)
      throw e
    } finally {
      uploading.value = false
    }
  }

  const triggerJob = async (jobId: string, options: RunJobOptions = {}) => {
    try {
      console.log('▶️  Starting job:', jobId)

      const res = await sendAuthorizedRequest(`${config.public.apiBase}/api/jobs/${jobId}/run`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(options),
      })

      console.log('📨 Job trigger response:', res.status)

      // Handle 401 Unauthorized
      if (res.status === 401) {
        console.error('❌ 401 Unauthorized - Token invalid or expired')
        await handleTokenError()
        throw new Error('Session expired. Please login again.')
      }

      if (!res.ok) {
        const contentType = res.headers.get('content-type')
        let errorMsg = `Failed to start job (${res.status})`

        try {
          if (contentType?.includes('application/json')) {
            const data = await res.json()
            errorMsg = data.error || errorMsg
          }
        } catch {
          // If response body is not JSON, use default message
        }

        console.error('❌ Job trigger error:', errorMsg)
        throw new Error(errorMsg)
      }

      const data = await res.json()
      console.log('✅ Job started:', data)
      return data
    } catch (e: any) {
      const msg = e.message || 'Failed to start job'
      error.value = msg
      console.error('💥 Job trigger failed:', msg)
      throw e
    }
  }

  return { uploading, error, uploadFile, triggerJob }
}
