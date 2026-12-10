<script setup>
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import SplitLessonContent from '../components/SplitLessonContent.vue'

const route = useRoute()
const lesson = ref(null)

async function fetchLesson() {
  const { course, slug } = route.params
  const res = await fetch(`/api/courses/${course}/${slug}`)
  if (res.ok) lesson.value = await res.json()
}

watch(() => [route.params.course, route.params.slug], fetchLesson, { immediate: true })
</script>

<template>
  <article v-if="lesson" class="mx-auto max-w-6xl space-y-5 text-left">
    <header class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 pb-3">
      <RouterLink
        :to="`/learn/${route.params.course}`"
        class="inline-flex items-center gap-1.5 rounded-md border border-slate-200 bg-slate-50 px-2.5 py-1 text-xs font-medium text-slate-600 transition hover:border-slate-300 hover:bg-slate-100 hover:text-slate-900"
      >
        <span>←</span>
        <span class="capitalize">{{ route.params.course }}</span>
      </RouterLink>

      <h1 class="!m-0 !text-xl !font-bold !leading-tight tracking-tight text-slate-900 sm:!text-2xl">
        {{ lesson.title }}
      </h1>

      <div class="flex items-center gap-1.5">
        <RouterLink
          v-if="lesson.prev"
          :to="`/learn/${route.params.course}/${lesson.prev.slug}`"
          title="Previous Lesson"
          class="rounded-md border border-slate-200 px-2.5 py-1 text-xs font-medium text-slate-600 hover:bg-slate-100"
        >
          ← Prev
        </RouterLink>
        <RouterLink
          v-if="lesson.next"
          :to="`/learn/${route.params.course}/${lesson.next.slug}`"
          title="Next Lesson"
          class="rounded-md border border-slate-200 px-2.5 py-1 text-xs font-medium text-slate-600 hover:bg-slate-100"
        >
          Next →
        </RouterLink>
      </div>
    </header>

    <SplitLessonContent :markdown="lesson.content" />
  </article>
</template>