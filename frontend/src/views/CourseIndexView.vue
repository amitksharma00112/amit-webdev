<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const course = ref(null)

onMounted(async () => {
  const res = await fetch(`/api/courses/${route.params.course}`)
  if (res.ok) course.value = await res.json()
})
</script>

<template>
  <section v-if="course" class="space-y-6">
    <div>
      <RouterLink to="/learn" class="text-sm text-blue-600 hover:underline">← All Courses</RouterLink>
      <h1 class="mt-2 text-2xl font-bold text-slate-900">{{ course.title }}</h1>
      <p class="mt-1 text-slate-600">{{ course.description }}</p>
    </div>

    <ul class="divide-y divide-slate-100 border-y border-slate-200">
      <li v-for="(lesson, idx) in course.lessons" :key="lesson.slug">
        <RouterLink
          :to="`/learn/${course.slug}/${lesson.slug}`"
          class="flex items-center gap-3 py-2.5 text-slate-800 hover:text-blue-600"
        >
          <span class="w-6 text-xs font-mono text-slate-400">{{ idx + 1 }}.</span>
          <span class="font-medium">{{ lesson.title }}</span>
        </RouterLink>
      </li>
    </ul>
  </section>
</template>