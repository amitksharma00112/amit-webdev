<script setup>
import { computed } from 'vue'
import { renderSplitMarkdown } from '../utils/markdown'
import RunnableCodeBlock from './RunnableCodeBlock.vue'


function extractYouTubeId(rawUrl = '') {
  const str = String(rawUrl).trim()
  if (!str) return ''

  // Direct 11-char ID fallback
  if (/^[a-zA-Z0-9_-]{11}$/.test(str)) {
    return str
  }

  try {
    const url = new URL(str)
    const host = url.hostname.replace(/^www\./, '')

    if (host === 'youtu.be') {
      const id = url.pathname.split('/').filter(Boolean)[0] || ''
      return /^[a-zA-Z0-9_-]{11}$/.test(id) ? id : ''
    }

    if (host.endsWith('youtube.com')) {
      const vParam = url.searchParams.get('v')
      if (vParam && /^[a-zA-Z0-9_-]{11}$/.test(vParam)) return vParam

      const parts = url.pathname.split('/').filter(Boolean)
      const idx = parts.findIndex((p) => ['embed', 'v', 'shorts', 'live'].includes(p))
      if (idx !== -1 && parts[idx + 1] && /^[a-zA-Z0-9_-]{11}$/.test(parts[idx + 1])) {
        return parts[idx + 1]
      }
    }
  } catch {
    return ''
  }

  return ''
}


const props = defineProps({
  markdown: {
    type: String,
    default: '',
  },
})

const rows = computed(() => renderSplitMarkdown(props.markdown))

async function onContentClick(e) {
  const btn = e.target.closest('[data-copy-code]')
  if (!btn) return

  const card = btn.closest('.group')
  const body = card?.lastElementChild
  if (!body) return

  await navigator.clipboard.writeText(body.innerText.trim())
  const original = btn.textContent
  btn.textContent = 'Copied!'
  setTimeout(() => {
    btn.textContent = original
  }, 1500)
}
</script>

<template>
  <div @click="onContentClick" class="space-y-8 text-left">
    <div
      v-for="(row, index) in rows"
      :key="index"
      class="grid grid-cols-1 items-start gap-6"
      :class="row.proseHtml && row.codeBlock ? 'lg:grid-cols-[45fr_55fr]' : ''"
    >
      <!-- Left (~45%): Text, Images, YouTube Video -->
      <div
        v-if="row.proseHtml"
        :class="row.codeBlock ? '' : 'max-w-3xl'"
        class="min-w-0 space-y-3.5 text-[15px] leading-7 text-slate-700 [&_h1]:text-2xl [&_h1]:font-bold [&_h1]:tracking-tight [&_h1]:text-slate-900 [&_h2]:pt-1 [&_h2]:text-lg [&_h2]:font-semibold [&_h2]:tracking-tight [&_h2]:text-slate-900 [&_h3]:text-base [&_h3]:font-semibold [&_h3]:text-slate-900 [&_ol]:list-decimal [&_ol]:space-y-1.5 [&_ol]:pl-5 [&_ul]:list-disc [&_ul]:space-y-1.5 [&_ul]:pl-5 [&_a]:font-medium [&_a]:text-sky-600 [&_a]:underline-offset-2 hover:[&_a]:underline [&_code]:rounded-md [&_code]:border [&_code]:border-slate-200 [&_code]:bg-slate-100 [&_code]:px-1.5 [&_code]:py-0.5 [&_code]:font-mono [&_code]:text-[13px] [&_code]:text-rose-600"
        v-html="row.proseHtml"
      />

      <!-- Right (~55%): Runnable Go Block / Multi-Command + Multi-Line Output Block -->
      <div
        v-if="row.codeBlock"
        class="min-w-0"
        :class="row.proseHtml ? 'lg:sticky lg:top-20' : ''"
      >
        <RunnableCodeBlock
          v-if="row.codeBlock.isRunnable"
          :code="row.codeBlock.text"
          :language="row.codeBlock.lang"
          :auto-run="true"
        />
        <div v-else v-html="row.codeHtml" />
      </div>
    </div>
  </div>
</template>