<script setup>
import { ref, onMounted } from 'vue'

const courses = ref([])
const loading = ref(true)

onMounted(async () => {
  const res = await fetch('/api/courses')
  if (res.ok) courses.value = await res.json()
  loading.value = false
})
</script>

<template>
  <section class="space-y-6">
    <div>
      <h1 class="text-2xl font-bold text-slate-900">Courses</h1>
      <p class="mt-1 text-slate-600">Select a topic to open its lesson index.</p>
    </div>

    <div v-if="loading" class="text-slate-500">Loading courses...</div>

    <div v-else class="grid gap-4 sm:grid-cols-2">
      <RouterLink
        v-for="course in courses"
        :key="course.slug"
        :to="`/learn/${course.slug}`"
        class="block rounded-lg border border-slate-200 p-5 transition hover:border-blue-500 hover:bg-slate-50"
      >
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-semibold text-slate-900">{{ course.title }}</h2>
          <span class="rounded bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-600">
            {{ course.lessonCount }} lessons
          </span>
        </div>
        <p class="mt-2 text-sm text-slate-600">{{ course.description }}</p>
      </RouterLink>
    </div>
  </section>
</template>