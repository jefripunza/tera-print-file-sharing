export type UploadStatus = 'queued' | 'uploading' | 'completed' | 'error' | 'cancelled'

export interface UploadedFileResult {
  fileName: string
  originalName: string
  relativePath: string
  size: number
  uploadedAt: string
}

export interface UploadItem {
  id: string
  file: File
  name: string
  size: number
  status: UploadStatus
  progress: number
  loadedBytes: number
  speedBytesPerSec: number
  result?: UploadedFileResult
  errorMessage?: string
}
