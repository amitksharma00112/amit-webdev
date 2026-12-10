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
const highlightOverlay = ref(null)

const GO_SNIPPET_BODY = `package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("hello")\n}`
const OUTPUT_SNIPPET_BODY = `$ go run main.go\nhello`

const selectedCourse = computed(() =>
  courses.value.find((c) => c.slug === selectedCourseSlug.value) || null
)

function escapeHtml(str) {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

// Highlight inline `code` spans in a single (non-fenced) line
function highlightInlineLine(line) {
  let out = ''
  let last = 0
  for (const m of line.matchAll(/(?<!`)`([^`]+)`(?!`)/g)) {
    out += escapeHtml(line.slice(last, m.index))
    out += `<mark class="rounded bg-amber-200/85 font-semibold text-rose-700">\`${escapeHtml(m[1])}\`</mark>`
    last = m.index + m[0].length
  }
  return out + escapeHtml(line.slice(last))
}

// Fenced ``` blocks are skipped, only inline code gets highlighted
const highlightedTextareaHtml = computed(() => {
  const raw = (lessonForm.value.content || '').replace(/\r\n/g, '\n')
  let inFence = false
  let fenceStatic = false
  const html = raw
    .split('\n')
    .map((line) => {
      const fence = line.match(/^\s*```(.*)$/)
      if (fence) {
        if (!inFence) {
          inFence = true
          fenceStatic = /\bstatic\b/.test(fence[1])
        } else {
          inFence = false
          fenceStatic = false
        }
        return escapeHtml(line)
      }
      if (inFence) {
        // "static" blocks (non-runnable, copy-only) get the same amber highlight in the editor
        return fenceStatic
          ? `<mark class="rounded bg-amber-200/85 font-semibold text-rose-700">${escapeHtml(line)}</mark>`
          : escapeHtml(line)
      }
      return highlightInlineLine(line)
    })
    .join('\n')
  return html + (raw.endsWith('\n') ? ' ' : '')
})

function syncTextareaScroll() {
  if (!editorTextarea.value || !highlightOverlay.value) return
  highlightOverlay.value.scrollTop = editorTextarea.value.scrollTop
  highlightOverlay.value.scrollLeft = editorTextarea.value.scrollLeft
}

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

function insertOrWrap(prefix, suffix = '', fallbackText = 'code') {
  const el = editorTextarea.value
  const text = (lessonForm.value.content || '').replace(/\r\n/g, '\n')

  if (!el) {
    lessonForm.value.content = `${text}\n\n${prefix}${fallbackText}${suffix}`
    return
  }

  const start = el.selectionStart ?? text.length
  const end = el.selectionEnd ?? text.length
  const selected = text.slice(start, end)
  const body = selected.length > 0 ? selected : fallbackText

  const inserted = `${prefix}${body}${suffix}`
  lessonForm.value.content = text.slice(0, start) + inserted + text.slice(end)

  requestAnimationFrame(() => {
    el.focus()
    const newStart = start + prefix.length
    const newEnd = newStart + body.length
    el.setSelectionRange(newStart, newEnd)
    syncTextareaScroll()
  })
}

// Wraps selection as inline `code` in place (never creates a fenced/runnable block).
// cmdPrefix: e.g. '$ ' for inline commands.
function wrapInlineCode(cmdPrefix = '', fallbackText = 'code') {
  const el = editorTextarea.value
  const text = (lessonForm.value.content || '').replace(/\r\n/g, '\n')

  if (!el) {
    lessonForm.value.content = `${text}\n\n\`${cmdPrefix}${fallbackText}\``
    return
  }

  const start = el.selectionStart ?? text.length
  const end = el.selectionEnd ?? text.length
  const selected = text.slice(start, end)

  // Toggle: if a static block is selected (```go static ... ```), unwrap it
  const staticMatch = !cmdPrefix && selected.match(/^```go static\n([\s\S]*?)\n```\s*$/)
  if (staticMatch) {
    const inner = staticMatch[1]
    lessonForm.value.content = text.slice(0, start) + inner + text.slice(end)
    requestAnimationFrame(() => {
      el.focus()
      el.setSelectionRange(start, start + inner.length)
      syncTextareaScroll()
    })
    return
  }

  // Multi-line selection -> ONE static (non-runnable) code block.
  // Indentation is preserved, the preview shows a Copy button, and it is never runnable.
  const trimmedSel = selected.replace(/\n+$/, '')
  if (!cmdPrefix && trimmedSel.includes('\n')) {
    const rest = selected.slice(trimmedSel.length)
    const before = start > 0 && text[start - 1] !== '\n' ? '\n' : ''
    const after = rest === '' && end < text.length && text[end] !== '\n' ? '\n' : ''
    const block = `\`\`\`go static\n${trimmedSel}\n\`\`\``

    lessonForm.value.content =
      text.slice(0, start) + before + block + rest + after + text.slice(end)

    requestAnimationFrame(() => {
      el.focus()
      const blockStart = start + before.length
      el.setSelectionRange(blockStart, blockStart + block.length)
      syncTextareaScroll()
    })
    return
  }

  // Toggle: if already `code` is selected, remove the backticks
  if (
    !cmdPrefix &&
    selected.length > 2 &&
    selected.startsWith('`') &&
    selected.endsWith('`') &&
    !selected.startsWith('```')
  ) {
    const inner = selected.slice(1, -1)
    lessonForm.value.content = text.slice(0, start) + inner + text.slice(end)
    requestAnimationFrame(() => {
      el.focus()
      el.setSelectionRange(start, start + inner.length)
      syncTextareaScroll()
    })
    return
  }

  const body = selected.length > 0 ? selected : fallbackText

  // Each line becomes its own inline code span
  const wrapped = body
    .split('\n')
    .map((line) => {
      const m = line.match(/^(\s*)(.*?)(\s*)$/)
      if (!m || !m[2]) return line
      return `\`${m[1]}${cmdPrefix}${m[2]}\`${m[3]}`
    })
    .join('\n')

  lessonForm.value.content = text.slice(0, start) + wrapped + text.slice(end)

  requestAnimationFrame(() => {
    el.focus()
    el.setSelectionRange(start, start + wrapped.length)
    syncTextareaScroll()
  })
}

function handleTabKey(e) {
  const el = editorTextarea.value
  if (!el) return

  const start = el.selectionStart ?? 0
  const end = el.selectionEnd ?? 0
  const text = (lessonForm.value.content || '').replace(/\r\n/g, '\n')
  const tabUnit = '\t'

  lessonForm.value.content = text.slice(0, start) + tabUnit + text.slice(end)

  requestAnimationFrame(() => {
    el.focus()
    const nextPos = start + tabUnit.length
    el.setSelectionRange(nextPos, nextPos)
    syncTextareaScroll()
  })
}

function handlePaste(e) {
  const clipboardText = e.clipboardData?.getData('text/plain')
  if (clipboardText == null) return

  e.preventDefault()

  const el = editorTextarea.value
  const normalized = clipboardText.replace(/\r\n/g, '\n')
  if (!el) {
    lessonForm.value.content = (lessonForm.value.content || '') + normalized
    return
  }

  const start = el.selectionStart ?? 0
  const end = el.selectionEnd ?? 0
  const text = (lessonForm.value.content || '').replace(/\r\n/g, '\n')

  lessonForm.value.content = text.slice(0, start) + normalized + text.slice(end)

  requestAnimationFrame(() => {
    el.focus()
    const nextPos = start + normalized.length
    el.setSelectionRange(nextPos, nextPos)
    syncTextareaScroll()
  })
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
    <div class="grid grid-cols-1 items-start gap-5 lg:grid-cols-[290px_1fr]">
      <!-- Collapsible & Scrollable Sidebar -->
      <aside class="flex max-h-[680px] flex-col overflow-y-auto rounded-xl border border-slate-200 bg-white p-3.5">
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
      <div class="flex flex-col rounded-xl border border-slate-200 bg-white p-5">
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
        <div v-else class="flex flex-col gap-3">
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
              <button
                type="button"
                @click="insertOrWrap('\n## ', '\n', 'Heading')"
                class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50"
              >
                + Heading
              </button>
              <button
                type="button"
                @click="wrapInlineCode()"
                class="rounded border border-sky-300 bg-sky-50/60 px-2 py-1 text-xs font-medium text-sky-800 hover:bg-sky-100/70"
              >
                + Inline Code
              </button>
              <button
                type="button"
                @click="wrapInlineCode('$ ', 'go run main.go')"
                class="rounded border border-emerald-300 bg-emerald-50/60 px-2 py-1 text-xs font-medium text-emerald-800 hover:bg-emerald-100/70"
              >
                + Inline Cmd
              </button>
              <button
                type="button"
                @click="insertOrWrap('\n```go\n', '\n```\n', GO_SNIPPET_BODY)"
                class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50"
              >
                + Go Code
              </button>
              <button
                type="button"
                @click="insertOrWrap('\n```output\n', '\n```\n', OUTPUT_SNIPPET_BODY)"
                class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50"
              >
                + Cmd / Output
              </button>
              <button
                type="button"
                @click="insertOrWrap('\n![', '](https://example.com/img.png)\n', 'Caption')"
                class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50"
              >
                + Image
              </button>
              <button
                type="button"
                @click="insertOrWrap('\n@[youtube](', ')\n', 'https://www.youtube.com/watch?v=YS4e4q9oBaU')"
                class="rounded border border-slate-300 px-2 py-1 text-xs hover:bg-slate-50"
              >
                + YouTube
              </button>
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

          <!-- Markdown Input Box with Inline Code Highlight Layer -->
          <div class="relative min-h-[500px] w-full overflow-hidden rounded-lg border border-slate-300 bg-white focus-within:border-slate-900">
            <pre
              ref="highlightOverlay"
              aria-hidden="true"
              class="pointer-events-none absolute inset-0 m-0 overflow-hidden whitespace-pre-wrap break-words p-3 text-left font-mono text-[13px] leading-6 text-transparent [tab-size:4]"
              v-html="highlightedTextareaHtml"
            />

            <textarea
              ref="editorTextarea"
              v-model="lessonForm.content"
              spellcheck="false"
              placeholder="Write lesson explanation and ```go code blocks..."
              @keydown.tab.prevent="handleTabKey"
              @paste="handlePaste"
              @scroll="syncTextareaScroll"
              class="relative z-10 min-h-[500px] w-full resize-y overflow-y-auto bg-transparent p-3 text-left font-mono text-[13px] leading-6 text-slate-900 caret-slate-900 [tab-size:4] focus:outline-none"
            />
          </div>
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
