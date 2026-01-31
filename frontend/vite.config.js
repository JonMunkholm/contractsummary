import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      }
    }
  },
  optimizeDeps: {
    // Include pdfjs-dist in dependency optimization
    include: ['pdfjs-dist']
  },
  build: {
    rollupOptions: {
      output: {
        // Ensure worker files get proper names
        assetFileNames: (assetInfo) => {
          if (assetInfo.name && assetInfo.name.includes('worker')) {
            return 'assets/[name]-[hash][extname]'
          }
          return 'assets/[name]-[hash][extname]'
        }
      }
    }
  },
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src')
    }
  }
})
