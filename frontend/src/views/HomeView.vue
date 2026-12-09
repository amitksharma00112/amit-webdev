<script setup>
import { ref, onMounted } from 'vue'

const message = ref('')
const status = ref('')

onMounted(async()=>{
    try{
        const res = await fetch('/api/health')
        if(!res.ok){
            throw new Error(`HTTP ${res.status} - ${res.statusText}`)
        }
        const data = await res.json()
        message.value = data.message
        status.value = data.status === 'success' ? 'Connected' : data.status    
    }catch(err){
        message.value = err.message || 'Backend connection failed'
        status.value = 'Disconnected'
    }
})

</script>

<template>
  <section class="space-y-4">
    <h1 class="text-3xl font-bold text-slate-900">Amit WebDev</h1>
    <p class="text-slate-600">Full-stack Go + Vue Portfolio & Learning Platform</p>

    <div class="rounded-lg border border-slate-200 bg-slate-50 p-4">
      <p class="text-sm font-medium text-slate-500">Backend Status: {{ status }}</p>
      <p class="mt-1 text-lg font-semibold text-emerald-700">{{ message }}</p>
    </div>
  </section>
</template>