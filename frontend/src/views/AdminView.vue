<script setup>
import { ref, computed, onMounted } from 'vue'
import SplitLessonContent from '../components/SplitLessonContent.vue'

const token = ref(localStorage.getItem('amit_admin_token') || '')
const loginInput = ref('')
const isAuthenticated = ref(false)
const authError = ref('')

const courses = ref([])
const expandedCourses = ref({})
const loading = ref(false)
const saving = ref(false)
const statusMsg = ref('')
const statusError = ref(false)

// Active mode: 'course' | 'lesson'
const mode = ref('lesson')
const selectedCourseSlug = ref('')

const courseForm = ref({
  oldSlug: '',
  slug: '',
  title: '',
  description: '',
  order: 1,
})

const lessonForm = ref({
  oldSlug: '',
  slug: '',
  title: '',
  order: 1,
  content: '',
})

const showPreview = ref(true)
const editorTextarea = ref(null)

const selectedCourse = computed(() =>
  courses.value.find((c) => c.slug === selectedCourseSlug.value) || null
)

function notify(msg, isErr = false) {
  statusMsg.value = msg
  statusError.value = isErr
  setTimeout(() => {
    statusMsg.value = ''
  }, 3000)
}

function toggleCourseCollapse(slug) {
  expandedCourses.value = {
    ...expandedCourses.value,
    [slug]: !isCourseExpanded(slug),
  }
}

function isCourseExpanded(slug) {
  if (expandedCourses.value[slug] !== undefined) {
    return expandedCourses.value[slug]
  }
  return slug === selectedCourseSlug.value
}

async function apiFetch(url, options = {}) {
  const res = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token.value}`,
      ...(options.headers || {}),
    },
  })
  if (res.status === 401) {
    isAuthenticated.value = false
    localStorage.removeItem('amit_admin_token')
    throw new Error('Unauthorized — please login again')
  }
  return res
}

async function handleLogin() {
  authError.value = ''
  try {
    const res = await fetch('/api/admin/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token: loginInput.value }),
    })
    if (!res.ok) {
      authError.value = 'Invalid admin password/token'
      return
    }
    token.value = loginInput.value
    localStorage.setItem('amit_admin_token', token.value)
    isAuthenticated.value = true
    await loadCourses()
  } catch (e) {
    authError.value = e.message
  }
}

function logout() {
  token.value = ''
  localStorage.removeItem('amit_admin_token')
  isAuthenticated.value = false
}

async function loadCourses() {
  loading.value = true
  try {
    const res = await apiFetch('/api/admin/courses')
    if (!res.ok) throw new Error('Failed to load courses')
    courses.value = (await res.json()) || []

    const nextExpanded = { ...expandedCourses.value }
    for (const c of courses.value) {
      if (nextExpanded[c.slug] === undefined) {
        nextExpanded[c.slug] = c.slug === selectedCourseSlug.value || courses.value.length === 1
      }
    }
    expandedCourses.value = nextExpanded

    if (!selectedCourseSlug.value && courses.value.length > 0) {
      selectedCourseSlug.value = courses.value[0].slug
      expandedCourses.value[courses.value[0].slug] = true
      const firstLesson = courses.value[0].lessons?.[0]
      if (firstLesson) {
        await editLesson(courses.value[0].slug, firstLesson.slug)
      } else {
        startNewLesson()
      }
    }
  } catch (e) {
    notify(e.message, true)
  } finally {
    loading.value = false
  }
}

function startNewCourse() {
  mode.value = 'course'
  courseForm.value = {
    oldSlug: '',
    slug: '',
    title: '',
    description: '',
    order: courses.value.length + 1,
  }
}

function editCourse(course) {
  mode.value = 'course'
  selectedCourseSlug.value = course.slug
  expandedCourses.value = { ...expandedCourses.value, [course.slug]: true }
  courseForm.value = {
    oldSlug: course.slug,
    slug: course.slug,
    title: course.title,
    description: course.description || '',
    order: course.order || 1,
  }
}

async function saveCourse() {
  saving.value = true
  try {
    const res = await apiFetch('/api/admin/courses', {
      method: 'POST',
      body: JSON.stringify(courseForm.value),
    })
    if (!res.ok) throw new Error(await res.text())
    selectedCourseSlug.value = courseForm.value.slug
    courseForm.value.oldSlug = courseForm.value.slug
    expandedCourses.value = { ...expandedCourses.value, [courseForm.value.slug]: true }
    await loadCourses()
    notify('Course saved!')
  } catch (e) {
    notify(e.message, true)
  } finally {
    saving.value = false
  }
}

async function deleteCourse(slug) {
  if (!confirm(`Delete course "${slug}" and all its lessons?`)) return
  try {
    const res = await apiFetch(`/api/admin/courses/${slug}`, { method: 'DELETE' })
    if (!res.ok) throw new Error(await res.text())
    if (selectedCourseSlug.value === slug) selectedCourseSlug.value = ''
    await loadCourses()
    notify('Course deleted')
  } catch (e) {
    notify(e.message, true)
  }
}

function startNewLesson() {
  if (!selectedCourseSlug.value) {
    notify('Select or create a course first', true)
    return
  }
  mode.value = 'lesson'
  expandedCourses.value = { ...expandedCourses.value, [selectedCourseSlug.value]: true }
  const count = selectedCourse.value?.lessons?.length || 0
  const nextNum = String(count + 1).padStart(2, '0')
  lessonForm.value = {
    oldSlug: '',
    slug: `${nextNum}-new-lesson`,
    title: '',
    order: count + 1,
    content: `Explain the concept clearly here.\n\n\`\`\`go\npackage main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("Hello, Go!")\n}\n\`\`\``,
  }
}

async function editLesson(courseSlug, lessonSlug) {
  selectedCourseSlug.value = courseSlug
  expandedCourses.value = { ...expandedCourses.value, [courseSlug]: true }
  mode.value = 'lesson'
  try {
    const res = await apiFetch(`/api/admin/courses/${courseSlug}/lessons/${lessonSlug}`)
    if (!res.ok) throw new Error('Failed to load lesson')
    const data = await res.json()
    lessonForm.value = {
      oldSlug: data.slug,
      slug: data.slug,
      title: data.title,
      order: data.order || 1,
      content: data.content || '',
    }
  } catch (e) {
    notify(e.message, true)
  }
}

async function saveLesson() {
  if (!selectedCourseSlug.value) return
  saving.value = true
  try {
    const res = await apiFetch(`/api/admin/courses/${selectedCourseSlug.value}/lessons`, {
      method: 'POST',
      body: JSON.stringify(lessonForm.value),
    })
    if (!res.ok) throw new Error(await res.text())
    lessonForm.value.oldSlug = lessonForm.value.slug
    await loadCourses()
    notify('Lesson published!')
  } catch (e) {
    notify(e.message, true)
  } finally {
    saving.value = false
  }
}

async function deleteLesson(courseSlug, lessonSlug) {
  if (!confirm(`Delete lesson "${lessonSlug}"?`)) return
  try {
    const res = await apiFetch(`/api/admin/courses/${courseSlug}/lessons/${lessonSlug}`, {
      method: 'DELETE',
    })
    if (!res.ok) throw new Error(await res.text())
    await loadCourses()
    if (lessonForm.value.slug === lessonSlug) startNewLesson()
    notify('Lesson deleted')
  } catch (e) {
    notify(e.message, true)
  }
}

function insertSnippet(snippet) {
  const el = editorTextarea.value
  if (!el) {
    lessonForm.value.content += '\n\n' + snippet
    return
  }
  const start = el.selectionStart
  const end = el.selectionEnd
  const text = lessonForm.value.content
  lessonForm.value.content = text.slice(0, start) + snippet + text.slice(end)
}

onMounted(async () => {
  if (token.value) {
    isAuthenticated.value = true
    await loadCourses()
  }
})
</script>

<template>
  <!-- Login Screen -->
  <div v-if="!isAuthenticated" class="mx-auto mt-16 max-w-sm rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
    <h1 class="text-xl font-bold text-slate-900">Admin Login</h1>
    <p class="mt-1 text-xs text-slate-500">Enter admin token to manage courses and lessons.</p>

    <form @submit.prevent="handleLogin" class="mt-4 space-y-3">
      <input
        v-model="loginInput"
        type="password"
        placeholder="Admin token"
        required
        class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-slate-900 focus:outline-none"
      />
      <p v-if="authError" class="text-xs text-rose-600">{{ authError }}</p>
      <button
        type="submit"
        class="w-full rounded-lg bg-slate-900 py-2 text-sm font-semibold text-white hover:bg-slate-800"
      >
        Unlock Admin Panel
      </button>
    </form>
  </div>

  <!-- Admin Dashboard -->
  <div v-else class="w-full space-y-5">
    <!-- Top Status Bar -->
    <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white px-4 py-3">
      <div class="flex items-center gap-3">
        <h3 class="text-lg font-bold text-slate-900">Course & Lesson CMS</h3>
        <span
          v-if="statusMsg"
          class="rounded-full px-3 py-0.5 text-xs font-medium"
          :class="statusError ? 'bg-rose-100 text-rose-700' : 'bg-emerald-100 text-emerald-700'"
        >
          {{ statusMsg }}
        </span>
      </div>

      <div class="flex items-center gap-2">
        <button
          @click="startNewCourse"
          class="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
        >
          + New Course
        </button>
        <button
          @click="startNewLesson"
          class="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800"
        >
          + New Lesson
        </button>
        <button
          @click="logout"
          class="rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs text-slate-500 hover:text-slate-800"
        >
          Logout
        </button>
      </div>
    </div>

    <!-- Top Row: Scrollable Collapsible Sidebar + Markdown Editor Box -->
    <div class="grid grid-cols-1 items-stretch gap-5 lg:grid-cols-[290px_1fr]">
      <!-- Collapsible & Scrollable Sidebar -->
      <aside class="flex max-h-[520px] flex-col overflow-y-auto rounded-xl border border-slate-200 bg-white p-3.5">
        <div class="mb-2 flex items-center justify-between px-1">
          <span class="text-[11px] font-semibold uppercase tracking-wider text-slate-400">
            Courses ({{ courses.length }})
          </span>
        </div>

        <div v-if="loading" class="px-1 py-2 text-xs text-slate-500">Loading courses...</div>

        <div class="space-y-2.5">
          <div
            v-for="course in courses"
            :key="course.slug"
            class="rounded-lg border p-2.5 transition"
            :class="selectedCourseSlug === course.slug ? 'border-slate-900 bg-slate-50/80' : 'border-slate-200'"
          >
            <div class="flex items-center justify-between gap-1.5">
              <div class="flex min-w-0 items-center gap-1.5">
                <button
                  type="button"
                  @click="toggleCourseCollapse(course.slug)"
                  class="flex h-5 w-5 shrink-0 items-center justify-center rounded text-xs text-slate-500 hover:bg-slate-200/70 hover:text-slate-900"
                  :title="isCourseExpanded(course.slug) ? 'Collapse course' : 'Expand course'"
                >
                  {{ isCourseExpanded(course.slug) ? '▾' : '▸' }}
                </button>
                <button
                  type="button"
                  @click="editCourse(course)"
                  class="truncate text-left text-sm font-semibold text-slate-900 hover:underline"
                >
                  {{ course.title }}
                </button>
              </div>

              <button
                type="button"
                @click="deleteCourse(course.slug)"
                title="Delete course"
                class="shrink-0 px-1 text-xs text-slate-400 hover:text-rose-600"
              >
                ×
              </button>
            </div>

            <div class="mt-0.5 pl-6 font-mono text-[11px] text-slate-400">
              /{{ course.slug }} · {{ (course.lessons || []).length }} lessons
            </div>

            <!-- Collapsible Lessons List -->
            <ul
              v-show="isCourseExpanded(course.slug)"
              class="mt-2 space-y-1 border-t border-slate-200/80 pt-2 pl-2"
            >
              <li
                v-for="lesson in course.lessons || []"
                :key="lesson.slug"
                class="flex items-center justify-between rounded px-2 py-1 text-xs"
                :class="
                  mode === 'lesson' && selectedCourseSlug === course.slug && lessonForm.slug === lesson.slug
                    ? 'bg-slate-900 text-white'
                    : 'text-slate-700 hover:bg-slate-100'
                "
              >
                <button
                  type="button"
                  @click="editLesson(course.slug, lesson.slug)"
                  class="flex-1 truncate text-left"
                >
                  {{ lesson.order }}. {{ lesson.title }}
                </button>
                <button
                  type="button"
                  @click.stop="deleteLesson(course.slug, lesson.slug)"
                  class="ml-1 opacity-60 hover:text-rose-400 hover:opacity-100"
                >
                  ×
                </button>
              </li>

              <li v-if="!(course.lessons || []).length" class="px-2 py-1 text-[11px] italic text-slate-400">
                No lessons yet
              </li>
            </ul>
          </div>
        </div>
      </aside>

      <!-- Main Editor Area -->
      <div class="flex max-h-[520px] flex-col overflow-hidden rounded-xl border border-slate-200 bg-white p-5">
        <!-- Course Form -->
        <form v-if="mode === 'course'" @submit.prevent="saveCourse" class="max-w-xl space-y-4 overflow-y-auto">
          <h2 class="text-base font-bold text-slate-900">Course Details</h2>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label class="block text-xs font-medium text-slate-600">Course Title</label>
              <input
                v-model="courseForm.title"
                required
                placeholder="Go by Example"
                class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
              />
            </div>
            <div>
              <label class="block text-xs font-medium text-slate-600">Slug (folder name)</label>
              <input
                v-model="courseForm.slug"
                required
                placeholder="golang"
                class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
              />
            </div>
          </div>

          <div>
            <label class="block text-xs font-medium text-slate-600">Description</label>
            <textarea
              v-model="courseForm.description"
              rows="2"
              placeholder="Hands-on introduction to Go with runnable examples."
              class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
            />
          </div>

          <div class="w-32">
            <label class="block text-xs font-medium text-slate-600">Display Order</label>
            <input
              v-model.number="courseForm.order"
              type="number"
              class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
            />
          </div>

          <button
            type="submit"
            :disabled="saving"
            class="rounded-lg bg-slate-900 px-5 py-2 text-sm font-semibold text-white hover:bg-slate-800 disabled:opacity-50"
          >
            {{ saving ? 'Saving...' : 'Save Course' }}
          </button>
        </form>

        <!-- Lesson Form -->
        <div v-else class="flex min-h-0 flex-1 flex-col gap-3">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-4">
            <div class="sm:col-span-2">
              <label class="block text-xs font-medium text-slate-600">Lesson Title</label>
              <input
                v-model="lessonForm.title"
                required
                placeholder="Values"
                class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
              />
            </div>
            <div>
              <label class="block text-xs font-medium text-slate-600">Slug (.md filename)</label>
              <input
                v-model="lessonForm.slug"
                required
                placeholder="02-values"
                class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-1.5 font-mono text-sm"
              />
            </div>
            <div>
              <label class="block text-xs font-medium text-slate-600">Order</label>
              <input
                v-model.number="lessonForm.order"
                type="number"
                class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-1.5 text-sm"
              />
            </div>
          </div>

          <!-- Snippet Toolbar -->
          <div class="flex flex-wrap items-center justify-between gap-2 border-y border-slate-200 py-2">
            <div class="flex flex-wrap gap-1.5">
              <button type="button" @click="insertSnippet('\n## Heading\n')" class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50">+ Heading</button>
              <button type="button" @click="insertSnippet('\n```go\npackage main\n\nimport &quot;fmt&quot;\n\nfunc main() {\n\tfmt.Println(&quot;hello&quot;)\n}\n```\n')" class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50">+ Go Code</button>
              <button type="button" @click="insertSnippet('\n```output\n$ go run main.go\nhello\n```\n')" class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50">+ Cmd / Output</button>
              <button type="button" @click="insertSnippet('\n![Caption](https://example.com/img.png)\n')" class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50">+ Image</button>
              <button type="button" @click="insertSnippet('\n@[youtube](https://www.youtube.com/watch?v=YS4e4q9oBaU)\n')" class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50">+ YouTube</button>
            </div>

            <div class="flex items-center gap-2">
              <button
                type="button"
                @click="showPreview = !showPreview"
                class="rounded border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
              >
                {{ showPreview ? 'Hide Preview' : 'Show Preview' }}
              </button>
              <button
                type="button"
                :disabled="saving"
                @click="saveLesson"
                class="rounded-lg bg-emerald-600 px-4 py-1.5 text-xs font-semibold text-white hover:bg-emerald-500 disabled:opacity-50"
              >
                {{ saving ? 'Publishing...' : 'Save & Publish Lesson' }}
              </button>
            </div>
          </div>

          <!-- Markdown Input Box -->
          <textarea
  ref="editorTextarea"
  v-model="lessonForm.content"
  spellcheck="false"
  placeholder="Write lesson explanation and ```go code blocks..."
  class="min-h-[500px] w-full resize-y overflow-y-auto rounded-lg border border-slate-300 p-3 font-mono text-[13px] leading-6 focus:border-slate-900 focus:outline-none"
/>
        </div>
      </div>
    </div>

    <!-- Bottom Row: Full-Width Live Split Preview -->
    <section
      v-if="mode === 'lesson' && showPreview"
      class="w-full rounded-xl border border-slate-200 bg-slate-50/60 p-5"
    >
      <div class="mb-4 flex items-center justify-between border-b border-slate-200 pb-2.5">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">
          Live Split Preview — Full Width
        </span>
        <span class="font-mono text-xs text-slate-400">
          {{ selectedCourseSlug }}/{{ lessonForm.slug || 'lesson' }}.md
        </span>
      </div>
      <SplitLessonContent :markdown="lessonForm.content"/>
    </section>
  </div>
</template>