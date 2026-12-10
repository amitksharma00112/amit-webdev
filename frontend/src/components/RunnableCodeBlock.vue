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

const copiedCode = ref('')
const copiedOutput = ref('')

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

// Clipboard API only works on https / localhost, so fall back to execCommand
async function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch {
      // fall through to the legacy method
    }
  }

  try {
    const ta = document.createElement('textarea')
    ta.value = text
    ta.setAttribute('readonly', '')
    ta.style.position = 'fixed'
    ta.style.top = '0'
    ta.style.left = '0'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.focus()
    ta.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(ta)
    return ok
  } catch {
    return false
  }
}

async function copyCode() {
  const ok = await copyText(editableCode.value || '')
  copiedCode.value = ok ? 'Copied!' : 'Failed'
  setTimeout(() => {
    copiedCode.value = ''
  }, 1500)
}

async function copyOutput() {
  const ok = await copyText(output.value || '')
  copiedOutput.value = ok ? 'Copied!' : 'Failed'
  setTimeout(() => {
    copiedOutput.value = ''
  }, 1500)
}

watch(
  () => props.code,
  (newCode) => {
    editableCode.value = newCode
    if (props.autoRun && ['go', 'golang'].includes((props.language || '').toLowerCase())) {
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

function handleKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    runCode()
  }
}

function resetCode() {
  editableCode.value = props.code
  runCode()
}

onMounted(() => {
  if (props.autoRun && ['go', 'golang'].includes((props.language || '').toLowerCase())) {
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
          @click="copyCode"
          class="rounded border border-slate-700 bg-slate-800/70 px-2 py-0.5 text-[11px] font-medium text-slate-300 transition hover:bg-slate-700 hover:text-white"
        >
          {{ copiedCode || 'Copy' }}
        </button>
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
        class="code-sync-layer pointer-events-none max-h-80 text-slate-100"
      ><code class="code-text-sync hljs !bg-transparent !p-0" v-html="highlightedHtml + '\n'" /></pre>

      <textarea
        ref="textareaRef"
        v-model="editableCode"
        spellcheck="false"
        autocapitalize="off"
        autocomplete="off"
        autocorrect="off"
        @scroll="syncScroll"
        @keydown="handleKeydown"
        class="code-sync-layer absolute inset-0 h-full w-full resize-none border-0 bg-transparent text-transparent caret-sky-400 focus:outline-none"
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
        <div class="flex items-center gap-3">
          <span class="text-[11px] text-slate-500">Ctrl/Cmd + Enter to run</span>
          <button
            type="button"
            :disabled="isRunning || !output"
            @click="copyOutput"
            class="rounded border border-slate-700 bg-slate-800/70 px-2 py-0.5 text-[11px] font-medium text-slate-300 transition hover:bg-slate-700 hover:text-white disabled:opacity-50"
          >
            {{ copiedOutput || 'Copy' }}
          </button>
        </div>
      </div>

      <pre
        class="m-0 max-h-52 overflow-auto whitespace-pre-wrap break-words px-4 py-3 font-mono text-[12.5px] leading-5"
        :class="isError ? 'text-rose-300' : 'text-slate-200'"
      >{{ output }}</pre>
    </div>
  </div>
</template>

<style scoped>
.code-sync-layer {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
  font-size: 13px;
  line-height: 22px;
  tab-size: 4;
  -moz-tab-size: 4;
  padding: 16px;
  margin: 0;
  letter-spacing: 0;
  white-space: pre;
  overflow: auto;
}

.code-text-sync,
.code-text-sync span {
  font-family: inherit !important;
  font-size: inherit !important;
  line-height: inherit !important;
  letter-spacing: inherit !important;
  tab-size: inherit !important;
  -moz-tab-size: inherit !important;
}
</style>
