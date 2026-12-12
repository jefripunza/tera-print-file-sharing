<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import type { UploadItem } from '@/types/upload'
import { formatBytes, formatSpeed } from '@/utils/formatters'

const props = defineProps<{
  item: UploadItem
}>()

const emit = defineEmits<{
  cancel: [id: string]
  retry: [id: string]
  remove: [id: string]
}>()

const displayedPercent = ref(props.item.progress)
let rafId: number | null = null

watch(
  () => props.item.progress,
  (target) => {
    if (
      typeof window === 'undefined' ||
      typeof window.requestAnimationFrame !== 'function' ||
      window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    ) {
      displayedPercent.value = target
      return
    }

    if (rafId !== null) {
      cancelAnimationFrame(rafId)
      rafId = null
    }

    const start = displayedPercent.value
    const delta = target - start
    if (delta === 0) return

    const duration = 180
    const startTime = performance.now()

    const step = () => {
      const ratio = Math.max(0, Math.min(1, (performance.now() - startTime) / duration))
      const eased = 1 - (1 - ratio) ** 3
      displayedPercent.value = Math.round(start + delta * eased)
      if (ratio < 1) {
        rafId = requestAnimationFrame(step)
      } else {
        displayedPercent.value = target
        rafId = null
      }
    }

    rafId = requestAnimationFrame(step)
  },
)

onBeforeUnmount(() => {
  if (rafId !== null && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(rafId)
  }
})

const STATUS_LABELS: Record<UploadItem['status'], string> = {
  queued: 'Antrean',
  uploading: 'Mengunggah',
  completed: 'Tersimpan',
  cancelled: 'Dibatalkan',
  error: 'Gagal',
}

const statusLabel = computed(() => STATUS_LABELS[props.item.status])

const speedLabel = computed(() => formatSpeed(props.item.speedBytesPerSec))
</script>

<template>
  <li class="rounded-xl border border-border bg-surface p-4">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="min-w-0 flex-1 space-y-1">
        <p class="truncate text-sm font-semibold text-foreground" :title="item.name">
          {{ item.name }}
        </p>
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted">
          <span>{{ formatBytes(item.loadedBytes) }} / {{ formatBytes(item.size) }}</span>
          <span
            v-if="item.status === 'uploading' && displayedPercent < 100"
            data-testid="upload-speed"
            class="font-medium tabular-nums text-foreground"
          >
            {{ speedLabel }}
          </span>
          <span
            class="inline-flex items-center rounded-md px-2 py-0.5 text-[11px] font-semibold"
            :class="{
              'bg-primary/20 text-foreground':
                item.status === 'uploading' || item.status === 'queued',
              'bg-primary text-primary-foreground': item.status === 'completed',
              'bg-secondary text-secondary-foreground':
                item.status === 'error' || item.status === 'cancelled',
            }"
          >
            {{ statusLabel }}
          </span>
        </div>
      </div>

      <div class="flex items-center gap-3">
        <span
          class="min-w-[3.25rem] text-right text-sm font-bold tabular-nums text-foreground"
          aria-live="polite"
        >
          {{ displayedPercent }}%
        </span>

        <button
          v-if="item.status === 'uploading' || item.status === 'queued'"
          type="button"
          class="rounded-lg border border-border bg-background px-3 py-1.5 text-xs font-medium text-foreground"
          @click="emit('cancel', item.id)"
        >
          Batal
        </button>

        <button
          v-if="item.status === 'error' || item.status === 'cancelled'"
          type="button"
          class="rounded-lg bg-primary px-3 py-1.5 text-xs font-semibold text-primary-foreground"
          @click="emit('retry', item.id)"
        >
          Coba Lagi
        </button>

        <button
          v-if="item.status !== 'uploading'"
          type="button"
          class="rounded-lg border border-border bg-background px-2.5 py-1.5 text-xs font-medium text-muted"
          aria-label="Hapus dari daftar"
          @click="emit('remove', item.id)"
        >
          Hapus
        </button>
      </div>
    </div>

    <!-- Progress bar animatif -->
    <div
      role="progressbar"
      aria-label="Progres unggahan file"
      :aria-valuenow="displayedPercent"
      aria-valuemin="0"
      aria-valuemax="100"
      class="mt-3 h-2.5 w-full overflow-hidden rounded-full border border-border bg-background"
    >
      <div
        class="relative h-full rounded-full bg-primary transition-[width] duration-200 ease-out"
        :class="{ 'progress-shimmer': item.status === 'uploading' }"
        :style="{ width: `${displayedPercent}%` }"
      />
    </div>

    <p
      v-if="item.result"
      class="mt-2 truncate text-xs text-muted"
      :title="item.result.relativePath"
    >
      Lokasi: <span class="font-mono text-foreground">{{ item.result.relativePath }}</span>
    </p>
    <p v-else-if="item.errorMessage" class="mt-2 text-xs font-medium text-foreground">
      {{ item.errorMessage }}
    </p>
  </li>
</template>
