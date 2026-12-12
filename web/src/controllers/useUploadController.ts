import { ref } from 'vue'
import { useUploadStore } from '@/stores/uploadStore'
import {
  UploadCancelledError,
  uploadFileStream,
  type UploadTaskHandle,
} from '@/services/uploadService'

const MAX_CONCURRENT_UPLOADS = 2

export function useUploadController() {
  const store = useUploadStore()
  const isDragging = ref(false)
  const dragDepth = ref(0)

  const activeHandles = new Map<string, UploadTaskHandle>()
  let runningCount = 0

  function addFiles(fileList: FileList | File[]) {
    const files = Array.from(fileList)
    if (files.length === 0) return
    store.enqueueFiles(files)
    pumpQueue()
  }

  function pumpQueue() {
    while (runningCount < MAX_CONCURRENT_UPLOADS) {
      const nextItem = [...store.items].reverse().find((item) => item.status === 'queued')
      if (!nextItem) break
      void startSingleUpload(nextItem.id, nextItem.file)
    }
  }

  async function startSingleUpload(id: string, file: File) {
    runningCount++
    store.markUploading(id)

    let lastLoaded = 0
    let lastTimestamp = Date.now()
    let currentSpeed = 0

    const handle = uploadFileStream(file, {
      onProgress: (loaded, total) => {
        const now = Date.now()
        const elapsedSec = (now - lastTimestamp) / 1000
        if (elapsedSec >= 0.25) {
          const instantSpeed = Math.max(0, (loaded - lastLoaded) / elapsedSec)
          currentSpeed = currentSpeed > 0 ? currentSpeed * 0.4 + instantSpeed * 0.6 : instantSpeed
          lastLoaded = loaded
          lastTimestamp = now
        } else if (currentSpeed === 0 && loaded > 0) {
          currentSpeed = Math.max(0, loaded / Math.max(elapsedSec, 0.05))
        }
        store.updateProgress(id, loaded, total, currentSpeed)
      },
    })

    activeHandles.set(id, handle)

    try {
      const result = await handle.promise
      store.markCompleted(id, result)
    } catch (error) {
      if (error instanceof UploadCancelledError) {
        store.markCancelled(id)
      } else {
        const message = error instanceof Error ? error.message : 'Terjadi kesalahan saat upload'
        store.markError(id, message)
      }
    } finally {
      activeHandles.delete(id)
      runningCount = Math.max(0, runningCount - 1)
      pumpQueue()
    }
  }

  function handleDragEnter(event: DragEvent) {
    event.preventDefault()
    dragDepth.value += 1
    isDragging.value = true
  }

  function handleDragOver(event: DragEvent) {
    event.preventDefault()
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = 'copy'
    }
    isDragging.value = true
  }

  function handleDragLeave(event: DragEvent) {
    event.preventDefault()
    dragDepth.value = Math.max(0, dragDepth.value - 1)
    if (dragDepth.value === 0) {
      isDragging.value = false
    }
  }

  function handleDrop(event: DragEvent) {
    event.preventDefault()
    dragDepth.value = 0
    isDragging.value = false

    const files = event.dataTransfer?.files
    if (files && files.length > 0) {
      addFiles(files)
    }
  }

  function handleFileInputChange(event: Event) {
    const input = event.target as HTMLInputElement | null
    if (!input?.files || input.files.length === 0) return
    addFiles(input.files)
    input.value = ''
  }

  function cancelUpload(id: string) {
    const handle = activeHandles.get(id)
    if (handle) {
      handle.abort()
      return
    }
    store.markCancelled(id)
  }

  function retryUpload(id: string) {
    store.resetToQueued(id)
    pumpQueue()
  }

  function removeUpload(id: string) {
    const handle = activeHandles.get(id)
    if (handle) {
      handle.abort()
    }
    store.removeItem(id)
  }

  function clearFinished() {
    store.clearFinished()
  }

  return {
    items: store.items,
    store,
    isDragging,
    handleDragEnter,
    handleDragOver,
    handleDragLeave,
    handleDrop,
    handleFileInputChange,
    cancelUpload,
    retryUpload,
    removeUpload,
    clearFinished,
  }
}
