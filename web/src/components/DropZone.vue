<script setup lang="ts">
import { ref } from 'vue'

defineProps<{
  isDragging: boolean
}>()

const emit = defineEmits<{
  dragenter: [event: DragEvent]
  dragover: [event: DragEvent]
  dragleave: [event: DragEvent]
  drop: [event: DragEvent]
  selectFiles: [event: Event]
}>()

const fileInputRef = ref<HTMLInputElement | null>(null)

function openFilePicker() {
  fileInputRef.value?.click()
}
</script>

<template>
  <section
    aria-label="Area Unggah File"
    class="relative rounded-2xl border-2 border-dashed p-8 text-center transition-colors duration-250 sm:p-12"
    :class="
      isDragging
        ? 'dropzone-dragging border-primary'
        : 'border-border bg-surface hover:border-primary/70'
    "
    @dragenter="emit('dragenter', $event)"
    @dragover="emit('dragover', $event)"
    @dragleave="emit('dragleave', $event)"
    @drop="emit('drop', $event)"
  >
    <input
      ref="fileInputRef"
      type="file"
      multiple
      class="sr-only"
      aria-label="Pilih file untuk diunggah"
      @change="emit('selectFiles', $event)"
    />

    <div class="mx-auto flex max-w-md flex-col items-center gap-4">
      <div
        class="flex h-16 w-16 items-center justify-center rounded-2xl border transition-colors duration-250"
        :class="
          isDragging
            ? 'dropzone-icon-active border-primary bg-primary text-primary-foreground'
            : 'border-border bg-background text-foreground'
        "
      >
        <svg
          xmlns="http://www.w3.org/2000/svg"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          class="h-8 w-8"
          aria-hidden="true"
        >
          <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
          <polyline points="17 8 12 3 7 8" />
          <line x1="12" x2="12" y1="3" y2="15" />
        </svg>
      </div>

      <div class="space-y-1.5">
        <h2 class="text-lg font-semibold tracking-tight text-foreground sm:text-xl">
          {{
            isDragging ? 'Lepaskan file untuk langsung mengunggah' : 'Seret & lepas file ke sini'
          }}
        </h2>
        <p class="text-sm text-muted">
          Mendukung satu atau banyak file sekaligus hingga puluhan GB tanpa batas timeout.
        </p>
      </div>

      <div class="pt-2">
        <button
          type="button"
          class="inline-flex items-center gap-2 rounded-xl bg-primary px-6 py-3 text-sm font-semibold text-primary-foreground"
          @click="openFilePicker"
        >
          <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            class="h-4 w-4"
            aria-hidden="true"
          >
            <path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z" />
            <polyline points="14 2 14 8 20 8" />
          </svg>
          Pilih File
        </button>
      </div>
    </div>
  </section>
</template>
