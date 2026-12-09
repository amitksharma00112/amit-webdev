<script setup>
import { ref, onMounted } from 'vue'

const message = ref('')
const status = ref('')
const error = ref('')
const loading = ref(true)

onMounted(async () => {
  try {
    const res = await fetch('/api/hello')
    if (!res.ok) {
      throw new Error(`HTTP ${res.status} - ${res.statusText}`)
    }
    const data = await res.json()
    message.value = data.message
    status.value = data.status === 'success' ? 'Connected' : data.status
  } catch (err) {
    error.value = err.message || 'Failed to connect'
    status.value = 'Disconnected'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <main style="font-family: system-ui, sans-serif; padding: 2rem;">
    <p>Vue 3 + Vite + Go</p>
    <p v-if="loading">Loading...</p>
    <p v-else-if="error">Error: {{ error }}</p>
    <template v-else>
      <h1>{{ message }}</h1>
      <p>Backend Status: {{ status }}</p>
    </template>
  </main>
</template>