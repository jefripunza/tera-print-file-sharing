import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import App from '@/App.vue'
import UploadView from '@/views/UploadView.vue'
import { useUploadStore } from '@/stores/uploadStore'
import * as uploadService from '@/services/uploadService'

describe('Uploader Satu Halaman (MVC)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('merender halaman uploader tunggal beserta dropzone dan tombol Pilih File', async () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/', component: UploadView }],
    })
    await router.push('/')
    await router.isReady()

    const wrapper = mount(App, {
      global: {
        plugins: [createPinia(), router],
      },
    })

    const logo = wrapper.find('img[alt="Logo Tera Print"]')
    expect(logo.exists()).toBe(true)
    expect(logo.attributes('src')).toBeTruthy()
    expect(wrapper.text()).toContain('Unggah File Langsung')
    expect(wrapper.text()).toContain('Seret & lepas file ke sini')
    expect(wrapper.find('button').text()).toContain('Pilih File')
    expect(wrapper.find('input[type="file"]').exists()).toBe(true)
  })

  it('mengaktifkan animasi drag-and-drop dan memperbarui progress bar serta persentase saat upload', async () => {
    vi.spyOn(uploadService, 'uploadFileStream').mockImplementation((file, callbacks) => {
      callbacks?.onProgress?.(50, 100)
      return {
        promise: Promise.resolve({
          fileName: `22.04-${file.name}`,
          originalName: file.name,
          relativePath: `storage/2026-12-25/22.04-${file.name}`,
          size: 100,
          uploadedAt: '2026-12-25T22:04:00+07:00',
        }),
        abort: vi.fn<() => void>(),
      }
    })

    const wrapper = mount(UploadView)
    const dropzone = wrapper.find('section[aria-label="Area Unggah File"]')

    await dropzone.trigger('dragenter')
    expect(dropzone.classes()).toContain('dropzone-dragging')
    expect(dropzone.text()).toContain('Lepaskan file untuk langsung mengunggah')

    const testFile = new File(['hello'], 'Laporan Akhir.pdf', { type: 'application/pdf' })
    await dropzone.trigger('drop', {
      dataTransfer: {
        files: [testFile],
      },
    })

    await new Promise((resolve) => setTimeout(resolve, 250))

    expect(dropzone.classes()).not.toContain('dropzone-dragging')
    const store = useUploadStore()
    expect(store.items).toHaveLength(1)
    expect(store.items[0]?.status).toBe('completed')
    expect(store.items[0]?.progress).toBe(100)
    expect(wrapper.find('[role="progressbar"]').attributes('aria-valuenow')).toBe('100')
    expect(wrapper.text()).toContain('100%')
    expect(wrapper.text()).toContain('storage/2026-12-25/22.04-Laporan Akhir.pdf')
  })
})
