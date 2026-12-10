<script setup>
import { ref, computed } from 'vue'
import SplitLessonContent from '../components/SplitLessonContent.vue'

const title = ref('Variables and Constants in Go')
const slug = ref('variables-and-constants')
const order = ref(2)

const content = ref(`Go has strong static typing, but type inference makes variable declarations clean.

## Basic Declaration
Use \`var\` for explicit types or \`:=\` for short declaration inside functions:

\`\`\`go
package main

import "fmt"

func main() {
    var name string = "Amit"
    age := 28
    fmt.Println(name, age)
}
\`\`\`

## Architecture Diagram
![Go Compilation Flow](https://go.dev/images/gophers/ladder.svg)

## Video Walkthrough
@[youtube](https://www.youtube.com/watch?v=YS4e4q9oBaU)

> **Tip:** Unused local variables in Go cause a compile-time error.`)

const copied = ref(false)

const fullMarkdownFile = computed(() => {
  return `---
title: ${title.value}
slug: ${slug.value}
order: ${order.value}
---

${content.value}`
})

function insertSnippet(snippet) {
  content.value += `\n${snippet}\n`
}

async function copyMarkdown() {
  await navigator.clipboard.writeText(fullMarkdownFile.value)
  copied.value = true
  setTimeout(() => (copied.value = false), 2000)
}
</script>

<template>
  <section class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 pb-4">
      <div>
        <h1 class="text-2xl font-bold text-slate-900">Lesson Markdown Editor</h1>
        <p class="text-sm text-slate-500">Write with code, images & YouTube embeds and preview live.</p>
      </div>
      <button
        @click="copyMarkdown"
        class="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
      >
        {{ copied ? 'Copied .md!' : 'Copy Full .md File' }}
      </button>
    </div>

    <!-- Frontmatter Metadata -->
    <div class="grid gap-3 rounded-lg border border-slate-200 bg-slate-50 p-3 sm:grid-cols-4">
      <div class="sm:col-span-2">
        <label class="block text-xs font-medium text-slate-600">Lesson Title</label>
        <input v-model="title" class="mt-1 w-full rounded border border-slate-300 bg-white px-2.5 py-1.5 text-sm" />
      </div>
      <div>
        <label class="block text-xs font-medium text-slate-600">Slug</label>
        <input v-model="slug" class="mt-1 w-full rounded border border-slate-300 bg-white px-2.5 py-1.5 text-sm font-mono" />
      </div>
      <div>
        <label class="block text-xs font-medium text-slate-600">Order</label>
        <input v-model.number="order" type="number" class="mt-1 w-full rounded border border-slate-300 bg-white px-2.5 py-1.5 text-sm" />
      </div>
    </div>

    <!-- Toolbar -->
    <div class="flex flex-wrap gap-2">
      <button @click="insertSnippet('## Section Heading')" class="rounded border border-slate-300 px-2.5 py-1 text-xs font-medium hover:bg-slate-100">+ Heading</button>
      <button @click="insertSnippet('**Bold text**')" class="rounded border border-slate-300 px-2.5 py-1 text-xs font-medium hover:bg-slate-100">+ Bold</button>
      <button @click="insertSnippet('```go\npackage main\n\nfunc main() {\n\t\n}\n```')" class="rounded border border-slate-300 px-2.5 py-1 text-xs font-medium hover:bg-slate-100">+ Go Code</button>
      <button @click="insertSnippet('![Image caption](https://example.com/image.png)')" class="rounded border border-slate-300 px-2.5 py-1 text-xs font-medium hover:bg-slate-100">+ Image</button>
      <button @click="insertSnippet('@[youtube](https://www.youtube.com/watch?v=YS4e4q9oBaU)')" class="rounded border border-slate-300 px-2.5 py-1 text-xs font-medium hover:bg-slate-100">+ YouTube</button>
      <button
        @click="insertSnippet(multiCmdOutputSnippet)"
        class="rounded border border-slate-300 px-2.5 py-1 text-xs font-medium hover:bg-slate-100"
      >
        + Cmd / Output
      </button>
    </div>

    <!-- Split Screen: Editor + Live Preview -->
    <div class="grid gap-6 xl:grid-cols-12">
      <div class="xl:col-span-5">
        <div class="mb-1.5 text-xs font-semibold uppercase tracking-wide text-slate-500">Markdown Input</div>
        <textarea
          v-model="content"
          rows="24"
          class="w-full rounded-lg border border-slate-300 bg-slate-950 p-4 font-mono text-sm leading-relaxed text-slate-100 focus:border-blue-500 focus:outline-none"
        />
      </div>

      <div class="xl:col-span-7">
        <div class="mb-1.5 text-xs font-semibold uppercase tracking-wide text-slate-500">Live Page Preview</div>
        <div class="min-h-[520px] rounded-lg border border-slate-200 bg-white p-6">
          <h1 class="mb-6 border-b border-slate-200 pb-3 text-2xl font-bold text-slate-900">{{ title }}</h1>
          <SplitLessonContent :markdown="content" />
        </div>
      </div>
    </div>
  </section>
</template>