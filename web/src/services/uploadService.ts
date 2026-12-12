import type { UploadedFileResult } from '@/types/upload'

export interface UploadTaskHandle {
  promise: Promise<UploadedFileResult>
  abort: () => void
}

export interface UploadProgressCallbacks {
  onProgress?: (loaded: number, total: number) => void
}

export class UploadCancelledError extends Error {
  constructor() {
    super('Upload dibatalkan')
    this.name = 'UploadCancelledError'
  }
}

export function uploadFileStream(
  file: File,
  callbacks: UploadProgressCallbacks = {},
): UploadTaskHandle {
  const xhr = new XMLHttpRequest()

  const promise = new Promise<UploadedFileResult>((resolve, reject) => {
    const formData = new FormData()
    formData.append('file', file, file.name)

    // Nonaktifkan timeout request agar transfer puluhan GB tidak terputus di tengah jalan.
    xhr.timeout = 0
    xhr.open('POST', '/api/upload', true)

    xhr.upload.onprogress = (event: ProgressEvent) => {
      const total = event.lengthComputable && event.total > 0 ? event.total : file.size
      callbacks.onProgress?.(event.loaded, total)
    }

    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        try {
          const parsed = JSON.parse(xhr.responseText) as UploadedFileResult
          resolve(parsed)
        } catch {
          reject(new Error('Respons server tidak valid'))
        }
        return
      }

      let message = `Upload gagal (HTTP ${xhr.status})`
      try {
        const errBody = JSON.parse(xhr.responseText) as { error?: string }
        if (errBody.error) {
          message = errBody.error
        }
      } catch {
        // Pertahankan pesan status default bila body bukan JSON.
      }
      reject(new Error(message))
    }

    xhr.onerror = () => {
      reject(new Error('Koneksi ke server terputus saat mengunggah'))
    }

    xhr.onabort = () => {
      reject(new UploadCancelledError())
    }

    xhr.send(formData)
  })

  return {
    promise,
    abort: () => xhr.abort(),
  }
}
