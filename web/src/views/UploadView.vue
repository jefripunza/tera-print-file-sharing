<script setup lang="ts">
import logoTera from '@/assets/logo-tera.svg'
import DropZone from '@/components/DropZone.vue'
import UploadItemList from '@/components/UploadItemList.vue'
import { useUploadController } from '@/controllers/useUploadController'

const {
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
} = useUploadController()
</script>

<template>
  <main class="min-h-dvh bg-background px-4 py-10 text-foreground sm:px-6 sm:py-14">
    <div class="mx-auto flex w-full max-w-2xl flex-col gap-6">
      <header class="space-y-3 text-center">
        <img
          :src="logoTera"
          alt="Logo Tera Print"
          class="mx-auto h-16 w-16 rounded-2xl border border-border shadow-sm"
        />
        <div
          class="mx-auto inline-flex items-center gap-2 rounded-full border border-border bg-surface px-3.5 py-1 text-xs font-semibold text-foreground"
        >
          <span class="h-2.5 w-2.5 rounded-full bg-primary" aria-hidden="true" />
          Tera Print — Local File Uploader
        </div>
        <h1 class="text-2xl font-bold tracking-tight text-foreground sm:text-3xl">
          Unggah File Langsung
        </h1>
        <p class="text-sm text-muted">
          Tarik dan lepas atau pilih file untuk disimpan ke server lokal tanpa batas ukuran.
        </p>
      </header>

      <DropZone
        :is-dragging="isDragging"
        @dragenter="handleDragEnter"
        @dragover="handleDragOver"
        @dragleave="handleDragLeave"
        @drop="handleDrop"
        @select-files="handleFileInputChange"
      />

      <UploadItemList
        :items="store.items"
        :has-finished-items="store.hasFinishedItems"
        @cancel="cancelUpload"
        @retry="retryUpload"
        @remove="removeUpload"
        @clear-finished="clearFinished"
      />
    </div>
  </main>
</template>
