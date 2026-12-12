<script setup lang="ts">
import type { UploadItem } from '@/types/upload'
import UploadItemCard from '@/components/UploadItemCard.vue'

defineProps<{
  items: UploadItem[]
  hasFinishedItems: boolean
}>()

const emit = defineEmits<{
  cancel: [id: string]
  retry: [id: string]
  remove: [id: string]
  clearFinished: []
}>()
</script>

<template>
  <section v-if="items.length > 0" aria-label="Daftar Progres Unggahan" class="space-y-3">
    <div class="flex items-center justify-between gap-2">
      <h2 class="text-sm font-semibold text-foreground">Daftar Unggahan ({{ items.length }})</h2>

      <button
        v-if="hasFinishedItems"
        type="button"
        class="rounded-lg border border-border bg-surface px-3 py-1.5 text-xs font-medium text-foreground"
        @click="emit('clearFinished')"
      >
        Bersihkan Selesai
      </button>
    </div>

    <ul class="space-y-3">
      <UploadItemCard
        v-for="item in items"
        :key="item.id"
        :item="item"
        @cancel="emit('cancel', $event)"
        @retry="emit('retry', $event)"
        @remove="emit('remove', $event)"
      />
    </ul>
  </section>
</template>
