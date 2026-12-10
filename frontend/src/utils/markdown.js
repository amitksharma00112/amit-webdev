import { marked } from 'marked'
import hljs from 'highlight.js'
import 'highlight.js/styles/github-dark.css'

marked.setOptions({
  gfm: true,
  breaks: true,
})

const RUNNABLE_LANGUAGES = new Set(['go', 'golang'])
const TERMINAL_LANGUAGES = new Set(['output', 'shell', 'sh', 'bash', 'console', 'terminal'])

function escapeHtml(str) {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

// Fence info string, e.g. "go", or "go static" (highlighted + copy button, but NOT runnable)
function parseFenceInfo(rawLang) {
  const parts = String(rawLang || 'plaintext').trim().toLowerCase().split(/\s+/)
  return {
    language: parts[0] || 'plaintext',
    isStatic: parts.slice(1).includes('static'),
  }
}

function encodeCopyPayload(rawText) {
  const bytes = new TextEncoder().encode(String(rawText ?? ''))
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary)
}

function renderTerminalBlock(rawText, lang) {
  const normalized = String(rawText ?? '').replace(/\r\n/g, '\n')
  const lines = normalized.split('\n')

  const renderedLines = lines
    .map((line) => {
      const trimmedStart = line.trimStart()

      if (trimmedStart.startsWith('$ ') || trimmedStart === '$') {
        const afterDollar = trimmedStart.replace(/^\$\s?/, '')
        return `
          <div class="flex items-start gap-2 py-0.5 font-mono text-[13px] leading-6 [tab-size:4]">
            <span class="select-none font-semibold text-emerald-400">$</span>
            <span class="whitespace-pre font-medium text-white">${escapeHtml(afterDollar)}</span>
          </div>
        `
      }

      if (line.trim() === '') {
        return `<div class="h-2.5"></div>`
      }

      return `
        <div class="py-0.5 pl-4 font-mono text-[13px] leading-6 text-slate-300 whitespace-pre [tab-size:4]">
          ${escapeHtml(line)}
        </div>
      `
    })
    .join('')

  const label = lang === 'output' ? 'OUTPUT' : lang.toUpperCase()
  const copyPayload = encodeCopyPayload(normalized)

  return `
    <div class="group relative overflow-hidden rounded-xl border border-slate-800 bg-[#0d1117] shadow-sm">
      <div class="flex items-center justify-between border-b border-slate-800/90 bg-[#161b22] px-4 py-2 text-xs text-slate-400">
        <span class="rounded bg-emerald-500/15 px-2 py-0.5 font-mono text-[11px] font-semibold tracking-wider text-emerald-300">
          ${label}
        </span>
        <button
          type="button"
          data-copy-code
          data-copy-b64="${copyPayload}"
          class="rounded border border-slate-700 bg-slate-800/80 px-2 py-0.5 font-sans text-[11px] font-medium text-slate-300 transition hover:border-slate-600 hover:bg-slate-700 hover:text-white"
        >
          Copy
        </button>
      </div>
      <div class="overflow-x-auto px-4 py-3">
        ${renderedLines}
      </div>
    </div>
  `
}

const customRenderer = new marked.Renderer()

customRenderer.code = function ({ text, lang }) {
  const { language, isStatic } = parseFenceInfo(lang)
  const normalized = String(text ?? '').replace(/\r\n/g, '\n')

  if (TERMINAL_LANGUAGES.has(language)) {
    return renderTerminalBlock(normalized, language)
  }

  const validLang = hljs.getLanguage(language) ? language : 'plaintext'
  const highlighted =
    validLang === 'plaintext'
      ? escapeHtml(normalized)
      : hljs.highlight(normalized, { language: validLang }).value

  const copyPayload = encodeCopyPayload(normalized)
  // static (in-place) blocks use a light theme: header #f2e6e885, body #f2e6e852
  const shell = isStatic ? 'border-rose-200/70 bg-[#f2e6e852]' : 'border-slate-800 bg-[#0d1117]'
  const header = isStatic ? 'border-rose-200/70 bg-[#f2e6e885]' : 'border-slate-800/90 bg-[#161b22]'
  const labelColor = isStatic ? 'text-slate-600' : 'text-slate-300'
  const copyBtn = isStatic
    ? 'border-rose-200 bg-white/70 text-slate-700 hover:bg-white hover:text-slate-900'
    : 'border-slate-700 bg-slate-800/80 text-slate-300 hover:border-slate-600 hover:bg-slate-700 hover:text-white'
  // dark text + readable syntax colors for the light background
  const codeColor = isStatic
    ? '!text-slate-800 [&_.hljs-keyword]:!text-rose-700 [&_.hljs-string]:!text-sky-700 [&_.hljs-title]:!text-purple-700 [&_.hljs-built_in]:!text-teal-700 [&_.hljs-type]:!text-teal-700 [&_.hljs-number]:!text-amber-700 [&_.hljs-literal]:!text-amber-700 [&_.hljs-comment]:!text-slate-500'
    : '!text-slate-100'

  return `
    <div class="group relative overflow-hidden rounded-xl border ${shell} shadow-sm">
      <div class="flex items-center justify-between border-b ${header} px-4 py-2 text-xs text-slate-400">
        <span class="font-mono text-[11px] font-semibold uppercase tracking-wider ${labelColor}">
          ${validLang}
        </span>
        <button
          type="button"
          data-copy-code
          data-copy-b64="${copyPayload}"
          class="rounded border ${copyBtn} px-2 py-0.5 font-sans text-[11px] font-medium transition"
        >
          Copy
        </button>
      </div>
      <div class="overflow-x-auto p-4">
        <pre class="m-0 whitespace-pre bg-transparent p-0 font-mono text-[13px] leading-6 text-slate-100 [tab-size:4]"><code class="hljs language-${validLang} whitespace-pre !rounded-none !border-0 !bg-transparent !p-0 !text-[13px] ${codeColor} [tab-size:inherit]">${highlighted}</code></pre>
      </div>
    </div>
  `
}

customRenderer.image = function ({ href, title, text }) {
  return `
    <figure class="my-4">
      <div class="overflow-hidden rounded-xl border border-slate-200 bg-slate-50 p-3">
        <img
          src="${href}"
          alt="${text || ''}"
          title="${title || ''}"
          loading="lazy"
          class="mx-auto h-auto max-h-96 w-auto max-w-full rounded-lg object-contain"
        />
      </div>
      ${text ? `<figcaption class="mt-1.5 text-xs text-slate-500">${text}</figcaption>` : ''}
    </figure>
  `
}

customRenderer.blockquote = function ({ tokens }) {
  const inner = this.parser.parse(tokens)
  return `
    <blockquote class="my-4 rounded-r-lg border-l-4 border-sky-500 bg-sky-50/70 px-4 py-2.5 text-sm leading-relaxed text-slate-700">
      ${inner}
    </blockquote>
  `
}

function extractYouTubeId(rawUrl = '') {
  const str = String(rawUrl).trim()
  if (/^[a-zA-Z0-9_-]{11}$/.test(str)) return str

  const regexMatch = str.match(
    /(?:youtu\.be\/|youtube\.com\/(?:watch\?.*v=|embed\/|v\/|shorts\/|live\/))([a-zA-Z0-9_-]{11})/
  )
  if (regexMatch?.[1]) return regexMatch[1]

  try {
    const url = new URL(str)
    const vParam = url.searchParams.get('v')
    if (vParam && /^[a-zA-Z0-9_-]{11}$/.test(vParam)) return vParam
  } catch {
    return ''
  }

  return ''
}

function parseYouTubeEmbeds(md = '') {
  return String(md).replace(
    /@\[youtube\]\(([^)\r\n]+)\)/gi,
    (fullMatch, rawUrl) => {
      const videoId = extractYouTubeId(rawUrl)
      if (!videoId) return fullMatch

      return `\n\n<div class="my-4 w-full max-w-md overflow-hidden rounded-xl border border-slate-200 bg-slate-950 shadow-sm"><div class="aspect-video w-full"><iframe class="h-full w-full" src="https://www.youtube.com/embed/${videoId}" title="YouTube video player" frameborder="0" allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen></iframe></div></div>\n\n`
    }
  )
}

function renderTokenGroup(tokens) {
  if (!tokens.length) return ''
  return marked.parser(tokens, { renderer: customRenderer })
}

export function renderSplitMarkdown(markdownInput) {
  if (!markdownInput) return []

  const prepared = parseYouTubeEmbeds(markdownInput)
  const tokens = marked.lexer(prepared)

  const rows = []
  let proseTokens = []
  let currentCodeToken = null

  function flushRow() {
    if (!proseTokens.length && !currentCodeToken) return

    const info = currentCodeToken ? parseFenceInfo(currentCodeToken.lang) : null

    rows.push({
      proseHtml: renderTokenGroup(proseTokens),
      codeHtml: currentCodeToken ? renderTokenGroup([currentCodeToken]) : '',
      codeBlock: currentCodeToken
        ? {
            lang: info.language,
            text: currentCodeToken.text || '',
            // "```go static" = highlighted + copy button only, never runnable
            isRunnable: RUNNABLE_LANGUAGES.has(info.language) && !info.isStatic,
          }
        : null,
    })

    proseTokens = []
    currentCodeToken = null
  }

  for (const token of tokens) {
    if (token.type === 'space') continue

    // "static" blocks stay in place inside the prose flow (no right-side column)
    const isStaticCode = token.type === 'code' && parseFenceInfo(token.lang).isStatic

    if (token.type === 'code' && !isStaticCode) {
      if (currentCodeToken) {
        flushRow()
      }
      currentCodeToken = token
    } else {
      if (currentCodeToken) {
        flushRow()
      }
      proseTokens.push(token)
    }
  }

  flushRow()
  return rows
}
