<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { marked } from 'marked'

const route = useRoute()
const lesson = ref(null)

const renderedHtml = computed(() => {
  return lesson.value?.content ? marked.parse(lesson.value.content) : ''
})

async function fetchLesson() {
  const { course, slug } = route.params
  const res = await fetch(`/api/courses/${course}/${slug}`)
  if (res.ok) lesson.value = await res.json()
}

watch(() => [route.params.course, route.params.slug], fetchLesson, { immediate: true })
</script>

<template>
  <article v-if="lesson" class="space-y-6">
    <div class="border-b border-slate-200 pb-4">
      <RouterLink :to="`/learn/${route.params.course}`" class="text-sm text-blue-600 hover:underline">
        ↑ Back to Index
      </RouterLink>
      <h1 class="mt-2 text-2xl font-bold text-slate-900">{{ lesson.title }}</h1>
    </div>

    <div
      class="space-y-4 leading-relaxed text-slate-700 [&_h2]:mt-6 [&_h2]:text-xl [&_h2]:font-semibold [&_h2]:text-slate-900 [&_pre]:overflow-x-auto [&_pre]:rounded-lg [&_pre]:bg-slate-900 [&_pre]:p-4 [&_pre]:text-sm [&_pre]:text-slate-100 [&_ul]:list-disc [&_ul]:pl-6"
      v-html="renderedHtml"
    />

    <nav class="flex items-center justify-between border-t border-slate-200 pt-6 text-sm font-medium">
      <RouterLink
        v-if="lesson.prev"
        :to="`/learn/${route.params.course}/${lesson.prev.slug}`"
        class="text-blue-600 hover:underline"
      >
        ← {{ lesson.prev.title }}
      </RouterLink>
      <span v-else />

      <RouterLink
        v-if="lesson.next"
        :to="`/learn/${route.params.course}/${lesson.next.slug}`"
        class="text-blue-600 hover:underline"
      >
        {{ lesson.next.title }} →
      </RouterLink>
    </nav>
  </article>
</template>