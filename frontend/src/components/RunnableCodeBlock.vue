<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import hljs from 'highlight.js'

const props = defineProps({
  code: {
    type: String,
    required: true,
  },
  language: {
    type: String,
    default: 'go',
  },
  autoRun: {
    type: Boolean,
    default: true,
  },
})

const editableCode = ref(props.code)
const output = ref('')
const isError = ref(false)
const isRunning = ref(false)
const durationMs = ref(null)

const textareaRef = ref(null)
const preRef = ref(null)

const highlightedHtml = computed(() => {
  const src = editableCode.value || ''
  const lang = (props.language || 'go').toLowerCase()
  if (hljs.getLanguage(lang)) {
    return hljs.highlight(src, { language: lang }).value
  }
  return hljs.highlightAuto(src).value
})

function syncScroll() {
  if (!textareaRef.value || !preRef.value) return
  preRef.value.scrollTop = textareaRef.value.scrollTop
  preRef.value.scrollLeft = textareaRef.value.scrollLeft
}

watch(
  () => props.code,
  (newCode) => {
    editableCode.value = newCode
    if (props.autoRun && ['go', 'golang'].includes(props.language)) {
      runCode()
    }
  }
)

async function runCode() {
  if (isRunning.value) return
  isRunning.value = true
  isError.value = false
  output.value = 'Running...'

  try {
    const res = await fetch('/api/run', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        language: props.language,
        code: editableCode.value,
      }),
    })

    const data = await res.json()
    if (!res.ok) {
      isError.value = true
      output.value = data.error || 'Execution failed'
    } else {
      isError.value = Boolean(data.isError)
      output.value = data.output || '(no output)'
      durationMs.value = data.durationMs ?? null
    }
  } catch (err) {
    isError.value = true
    output.value = `Network error: ${err.message}`
  } finally {
    isRunning.value = false
  }
}

function resetCode() {
  editableCode.value = props.code
  runCode()
}

onMounted(() => {
  if (props.autoRun && ['go', 'golang'].includes(props.language)) {
    runCode()
  }
})
</script>

<template>
  <div class="flex flex-col overflow-hidden rounded-xl border border-slate-800 bg-[#0d1117] shadow-sm">
    <!-- Top Header Bar -->
    <div class="flex items-center justify-between border-b border-slate-800/90 bg-[#161b22] px-4 py-2 text-xs">
      <div class="flex items-center gap-2">
        <span class="font-mono text-[11px] font-semibold uppercase tracking-wider text-slate-300">
          {{ language }}
        </span>
        <span v-if="durationMs !== null && !isRunning" class="font-mono text-[11px] text-slate-500">
          {{ durationMs }}ms
        </span>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          @click="resetCode"
          class="rounded border border-slate-700 bg-slate-800/70 px-2 py-0.5 text-[11px] font-medium text-slate-300 transition hover:bg-slate-700 hover:text-white"
        >
          Reset
        </button>
        <button
          type="button"
          :disabled="isRunning"
          @click="runCode"
          class="rounded bg-emerald-600 px-2.5 py-0.5 text-[11px] font-semibold text-white transition hover:bg-emerald-500 disabled:opacity-50"
        >
          {{ isRunning ? 'Running...' : '▶ Run' }}
        </button>
      </div>
    </div>

    <!-- Syntax Highlighted + Editable Code Box -->
    <div class="relative min-h-[210px] overflow-hidden bg-[#0d1117]">
      <pre
        ref="preRef"
        aria-hidden="true"
        class="pointer-events-none m-0 max-h-80 overflow-auto whitespace-pre p-4 font-mono text-[13px] leading-6"
      ><code class="hljs !bg-transparent !p-0" v-html="highlightedHtml + '\n'" /></pre>

      <textarea
        ref="textareaRef"
        v-model="editableCode"
        spellcheck="false"
        @scroll="syncScroll"
        @keydown.ctrl.enter.prevent="runCode"
        @keydown.meta.enter.prevent="runCode"
        class="absolute inset-0 h-full max-h-80 w-full resize-none overflow-auto whitespace-pre border-0 bg-transparent p-4 font-mono text-[13px] leading-6 text-transparent caret-sky-400 selection:bg-sky-500/25 focus:outline-none"
      />
    </div>

    <!-- Scrollable Output / Error Box (Below Code) -->
    <div class="border-t border-slate-800 bg-[#090c10]">
      <div class="flex items-center justify-between border-b border-slate-800/60 px-4 py-1.5">
        <span
          class="font-mono text-[11px] font-semibold uppercase tracking-wider"
          :class="isError ? 'text-rose-400' : 'text-emerald-400'"
        >
          {{ isError ? 'Error / Stderr' : 'Output' }}
        </span>
        <span class="text-[11px] text-slate-500">Ctrl/Cmd + Enter to run</span>
      </div>

      <pre
        class="m-0 max-h-52 overflow-auto whitespace-pre-wrap break-words px-4 py-3 font-mono text-[12.5px] leading-5"
        :class="isError ? 'text-rose-300' : 'text-slate-200'"
      >{{ output }}</pre>
    </div>
  </div>
</template>