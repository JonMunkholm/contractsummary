import { ref, shallowRef, watch } from 'vue'
import * as pdfjsLib from 'pdfjs-dist'

// Import worker as URL - Vite bundles this locally
import workerSrc from 'pdfjs-dist/build/pdf.worker.min.mjs?url'

// Set worker source to local bundle (no CDN dependency)
pdfjsLib.GlobalWorkerOptions.workerSrc = workerSrc

export function usePdfViewer(canvasRef) {
  // Use shallowRef to prevent Vue from wrapping PDF.js objects in Proxy
  // PDF.js uses private class fields (#) which break when proxied
  const pdfDoc = shallowRef(null)
  const currentPage = ref(1)
  const totalPages = ref(0)
  const loading = ref(false)
  const error = ref(null)
  const scale = ref(1.2)

  // Track current render task to cancel if new render starts
  let currentRenderTask = null
  // Flag to prevent watch from triggering during loadPdf
  let isLoading = false

  async function loadPdf(url) {
    loading.value = true
    error.value = null
    isLoading = true

    // Cancel any pending render before loading new document
    if (currentRenderTask) {
      currentRenderTask.cancel()
      currentRenderTask = null
    }

    try {
      const loadingTask = pdfjsLib.getDocument(url)
      pdfDoc.value = await loadingTask.promise
      totalPages.value = pdfDoc.value.numPages
      currentPage.value = 1
      await renderPage(1)
    } catch (e) {
      error.value = e.message
      console.error('PDF load error:', e)
      throw e  // Re-throw so caller can handle it
    } finally {
      isLoading = false
      loading.value = false
    }
  }

  async function renderPage(pageNum) {
    if (!pdfDoc.value || !canvasRef.value) {
      return
    }

    // Cancel any pending render before starting new one
    if (currentRenderTask) {
      currentRenderTask.cancel()
      currentRenderTask = null
    }

    try {
      const page = await pdfDoc.value.getPage(pageNum)
      const canvas = canvasRef.value
      const context = canvas.getContext('2d')

      const viewport = page.getViewport({ scale: scale.value })

      canvas.height = viewport.height
      canvas.width = viewport.width

      const renderTask = page.render({
        canvasContext: context,
        viewport: viewport
      })
      currentRenderTask = renderTask

      await renderTask.promise
      currentRenderTask = null
    } catch (e) {
      // Ignore cancellation errors - they're expected when switching pages quickly
      if (e.name === 'RenderingCancelledException') {
        return
      }
      console.error('PDF render error:', e)
      error.value = 'Render failed: ' + e.message
    }
  }

  function goToPage(pageNum) {
    if (pageNum >= 1 && pageNum <= totalPages.value) {
      currentPage.value = pageNum
    }
  }

  function nextPage() {
    goToPage(currentPage.value + 1)
  }

  function prevPage() {
    goToPage(currentPage.value - 1)
  }

  function zoomIn() {
    scale.value = Math.min(scale.value + 0.2, 3.0)
    renderPage(currentPage.value)
  }

  function zoomOut() {
    scale.value = Math.max(scale.value - 0.2, 0.5)
    renderPage(currentPage.value)
  }

  // Re-render when page changes (but not during loadPdf which handles its own render)
  watch(currentPage, (newPage) => {
    if (!isLoading) {
      renderPage(newPage)
    }
  })

  return {
    loadPdf,
    currentPage,
    totalPages,
    loading,
    error,
    scale,
    goToPage,
    nextPage,
    prevPage,
    zoomIn,
    zoomOut,
    renderPage
  }
}
