type SweetAlertResult = {
  isConfirmed?: boolean
}

type SweetAlertInstance = {
  fire: (options: Record<string, any>) => Promise<SweetAlertResult>
}

type ConfirmOptions = {
  title: string
  text: string
  confirmButtonText?: string
  cancelButtonText?: string
  icon?: 'warning' | 'question' | 'info' | 'success' | 'error'
}

type NotifyOptions = {
  title: string
  text?: string
  timer?: number
}

const SWEETALERT_SCRIPT_ID = 'ledger-sweetalert2-script'
const SWEETALERT_STYLE_ID = 'ledger-sweetalert2-style'
const SWEETALERT_SCRIPT_SRC = 'https://cdn.jsdelivr.net/npm/sweetalert2@11/dist/sweetalert2.all.min.js'
const SWEETALERT_STYLE_HREF = 'https://cdn.jsdelivr.net/npm/sweetalert2@11/dist/sweetalert2.min.css'

let sweetAlertPromise: Promise<SweetAlertInstance | null> | null = null

const getWindowSwal = () => {
  return (globalThis as typeof globalThis & { Swal?: SweetAlertInstance }).Swal || null
}

const baseOptions = {
  background: '#171f33',
  color: '#dae2fd',
  confirmButtonColor: '#1ed7d2',
  cancelButtonColor: '#31394d',
  reverseButtons: true,
  scrollbarPadding: false,
}

function appendSweetAlertStyle() {
  if (!import.meta.client || document.getElementById(SWEETALERT_STYLE_ID)) {
    return
  }

  const link = document.createElement('link')
  link.id = SWEETALERT_STYLE_ID
  link.rel = 'stylesheet'
  link.href = SWEETALERT_STYLE_HREF
  document.head.appendChild(link)
}

function loadSweetAlert(): Promise<SweetAlertInstance | null> {
  if (!import.meta.client) {
    return Promise.resolve(null)
  }

  const existing = getWindowSwal()
  if (existing) {
    return Promise.resolve(existing)
  }

  if (sweetAlertPromise) {
    return sweetAlertPromise
  }

  sweetAlertPromise = new Promise((resolve, reject) => {
    appendSweetAlertStyle()

    const current = getWindowSwal()
    if (current) {
      resolve(current)
      return
    }

    const existingScript = document.getElementById(SWEETALERT_SCRIPT_ID) as HTMLScriptElement | null
    if (existingScript) {
      existingScript.addEventListener('load', () => resolve(getWindowSwal()))
      existingScript.addEventListener('error', () => reject(new Error('Unable to load SweetAlert2')))
      return
    }

    const script = document.createElement('script')
    script.id = SWEETALERT_SCRIPT_ID
    script.src = SWEETALERT_SCRIPT_SRC
    script.async = true
    script.onload = () => resolve(getWindowSwal())
    script.onerror = () => reject(new Error('Unable to load SweetAlert2'))
    document.head.appendChild(script)
  }).catch(error => {
    sweetAlertPromise = null
    throw error
  })

  return sweetAlertPromise
}

export const useSweetAlert = () => {
  const confirmDestructive = async (options: ConfirmOptions) => {
    const swal = await loadSweetAlert()
    if (!swal) {
      return confirm(options.text)
    }

    const result = await swal.fire({
      ...baseOptions,
      icon: options.icon || 'warning',
      title: options.title,
      text: options.text,
      showCancelButton: true,
      focusCancel: true,
      confirmButtonText: options.confirmButtonText || 'Confirm',
      cancelButtonText: options.cancelButtonText || 'Keep',
    })

    return Boolean(result?.isConfirmed)
  }

  const notifySuccess = async (options: NotifyOptions) => {
    const swal = await loadSweetAlert()
    if (!swal) {
      return
    }

    await swal.fire({
      ...baseOptions,
      icon: 'success',
      title: options.title,
      text: options.text,
      timer: options.timer ?? 1800,
      showConfirmButton: false,
      timerProgressBar: true,
      toast: true,
      position: 'top-end',
    })
  }

  const notifyError = async (options: NotifyOptions) => {
    const swal = await loadSweetAlert()
    if (!swal) {
      return
    }

    await swal.fire({
      ...baseOptions,
      icon: 'error',
      title: options.title,
      text: options.text,
      confirmButtonText: 'Close',
    })
  }

  return {
    confirmDestructive,
    notifySuccess,
    notifyError,
  }
}