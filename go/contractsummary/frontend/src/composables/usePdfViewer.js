import { ref, watch } from 'vue'
import * as pdfjsLib from 'pdfjs-dist'

// Set worker source - using CDN for simplicity
pdfjsLib.GlobalWorkerOptions.workerSrc =
  `https://cdnjs.cloudflare.com/ajax/libs/pdf.js/${pdfjsLib.version}/pdf.worker.min.js`

export function usePdfViewer(canvasRef) {
  const pdfDoc = ref(null)
  const currentPage = ref(1)
  const totalPages = ref(0)
  const loading = ref(false)
  const error = ref(null)
  const scale = ref(1.2)

  async function loadPdf(url) {
    loading.value = true
    error.value = null

    try {
      const loadingTask = pdfjsLib.getDocument(url)
      pdfDoc.value = await loadingTask.promise
      totalPages.value = pdfDoc.value.numPages
      currentPage.value = 1
      await renderPage(1)
    } catch (e) {
      error.value = e.message
      console.error('PDF load error:', e)
    } finally {
      loading.value = false
    }
  }

  async function renderPage(pageNum) {
    if (!pdfDoc.value || !canvasRef.value) return

    try {
      const page = await pdfDoc.value.getPage(pageNum)
      const canvas = canvasRef.value
      const context = canvas.getContext('2d')

      const viewport = page.getViewport({ scale: scale.value })

      canvas.height = viewport.height
      canvas.width = viewport.width

      await page.render({
        canvasContext: context,
        viewport: viewport
      }).promise
    } catch (e) {
      console.error('PDF render error:', e)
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

  // Re-render when page changes
  watch(currentPage, (newPage) => {
    renderPage(newPage)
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
