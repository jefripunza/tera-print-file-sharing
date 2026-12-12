import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import type { UploadItem, UploadedFileResult } from '@/types/upload'

export const useUploadStore = defineStore('upload', () => {
  const items = ref<UploadItem[]>([])

  const activeCount = computed(
    () =>
      items.value.filter((item) => item.status === 'uploading' || item.status === 'queued').length,
  )

  const completedCount = computed(
    () => items.value.filter((item) => item.status === 'completed').length,
  )

  const hasFinishedItems = computed(() =>
    items.value.some(
      (item) =>
        item.status === 'completed' || item.status === 'error' || item.status === 'cancelled',
    ),
  )

  const overallProgress = computed(() => {
    if (items.value.length === 0) return 0
    const totalBytes = items.value.reduce((acc, item) => acc + item.size, 0)
    if (totalBytes === 0) {
      const done = items.value.filter((item) => item.status === 'completed').length
      return Math.round((done / items.value.length) * 100)
    }
    const loaded = items.value.reduce((acc, item) => acc + item.loadedBytes, 0)
    return Math.min(100, Math.round((loaded / totalBytes) * 100))
  })

  function enqueueFiles(files: File[]): UploadItem[] {
    const added: UploadItem[] = files.map((file) => ({
      id: `${Date.now()}-${Math.random().toString(36).slice(2, 9)}`,
      file,
      name: file.name,
      size: file.size,
      status: 'queued',
      progress: 0,
      loadedBytes: 0,
      speedBytesPerSec: 0,
    }))
    items.value = [...added, ...items.value]
    return added
  }

  function markUploading(id: string) {
    const target = items.value.find((item) => item.id === id)
    if (!target) return
    target.status = 'uploading'
    target.errorMessage = undefined
  }

  function updateProgress(id: string, loaded: number, total: number, speedBytesPerSec: number) {
    const target = items.value.find((item) => item.id === id)
    if (!target || target.status !== 'uploading') return
    const safeTotal = total > 0 ? total : target.size
    target.loadedBytes = Math.min(loaded, safeTotal)
    target.speedBytesPerSec = speedBytesPerSec
    target.progress = safeTotal > 0 ? Math.min(100, Math.round((loaded / safeTotal) * 100)) : 100
  }

  function markCompleted(id: string, result: UploadedFileResult) {
    const target = items.value.find((item) => item.id === id)
    if (!target) return
    target.status = 'completed'
    target.progress = 100
    target.loadedBytes = target.size
    target.speedBytesPerSec = 0
    target.result = result
    target.errorMessage = undefined
  }

  function markError(id: string, message: string) {
    const target = items.value.find((item) => item.id === id)
    if (!target) return
    target.status = 'error'
    target.speedBytesPerSec = 0
    target.errorMessage = message
  }

  function markCancelled(id: string) {
    const target = items.value.find((item) => item.id === id)
    if (!target) return
    target.status = 'cancelled'
    target.speedBytesPerSec = 0
    target.errorMessage = 'Upload dibatalkan'
  }

  function resetToQueued(id: string) {
    const target = items.value.find((item) => item.id === id)
    if (!target) return
    target.status = 'queued'
    target.progress = 0
    target.loadedBytes = 0
    target.speedBytesPerSec = 0
    target.result = undefined
    target.errorMessage = undefined
  }

  function removeItem(id: string) {
    items.value = items.value.filter((item) => item.id !== id)
  }

  function clearFinished() {
    items.value = items.value.filter(
      (item) => item.status === 'uploading' || item.status === 'queued',
    )
  }

  return {
    items,
    activeCount,
    completedCount,
    hasFinishedItems,
    overallProgress,
    enqueueFiles,
    markUploading,
    updateProgress,
    markCompleted,
    markError,
    markCancelled,
    resetToQueued,
    removeItem,
    clearFinished,
  }
})
