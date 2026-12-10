import { marked } from 'marked'
import hljs from 'highlight.js'
import 'highlight.js/styles/github-dark.css'

marked.setOptions({
  gfm: true,
  breaks: false,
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

function renderTerminalBlock(rawText, lang) {
  const lines = rawText.replace(/\r\n/g, '\n').split('\n')

  const renderedLines = lines
    .map((line) => {
      const trimmedStart = line.trimStart()

      // Command line starting with "$ " or "$"
      if (trimmedStart.startsWith('$ ') || trimmedStart === '$') {
        const afterDollar = trimmedStart.replace(/^\$\s?/, '')
        return `
          <div class="flex items-start gap-2 py-0.5 font-mono text-[13px] leading-6">
            <span class="select-none font-semibold text-emerald-400">$</span>
            <span class="whitespace-pre-wrap break-words font-medium text-white">${escapeHtml(afterDollar)}</span>
          </div>
        `
      }

      // Empty line inside multi-line command/output
      if (line.trim() === '') {
        return `<div class="h-2.5"></div>`
      }

      // Output line (multi-line output)
      return `
        <div class="py-0.5 pl-4 font-mono text-[13px] leading-6 text-slate-300 whitespace-pre-wrap break-words">
          ${escapeHtml(line)}
        </div>
      `
    })
    .join('')

  const label = lang === 'output' ? 'OUTPUT' : lang.toUpperCase()

  return `
    <div class="group relative overflow-hidden rounded-xl border border-slate-800 bg-[#0d1117] shadow-sm">
      <div class="flex items-center justify-between border-b border-slate-800/90 bg-[#161b22] px-4 py-2 text-xs text-slate-400">
        <span class="rounded bg-emerald-500/15 px-2 py-0.5 font-mono text-[11px] font-semibold tracking-wider text-emerald-300">
          ${label}
        </span>
        <button
          type="button"
          data-copy-code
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
  const language = (lang || 'plaintext').trim().toLowerCase()

  if (TERMINAL_LANGUAGES.has(language)) {
    return renderTerminalBlock(text, language)
  }

  const validLang = hljs.getLanguage(language) ? language : 'plaintext'
  const highlighted =
    validLang === 'plaintext'
      ? escapeHtml(text)
      : hljs.highlight(text, { language: validLang }).value

  return `
    <div class="group relative overflow-hidden rounded-xl border border-slate-800 bg-[#0d1117] shadow-sm">
      <div class="flex items-center justify-between border-b border-slate-800/90 bg-[#161b22] px-4 py-2 text-xs text-slate-400">
        <span class="font-mono text-[11px] font-semibold uppercase tracking-wider text-slate-300">
          ${validLang}
        </span>
        <button
          type="button"
          data-copy-code
          class="rounded border border-slate-700 bg-slate-800/80 px-2 py-0.5 font-sans text-[11px] font-medium text-slate-300 transition hover:border-slate-600 hover:bg-slate-700 hover:text-white"
        >
          Copy
        </button>
      </div>
      <div class="overflow-x-auto p-4">
        <pre class="m-0 bg-transparent p-0 font-mono text-[13px] leading-6 text-slate-100"><code class="hljs language-${validLang} !bg-transparent !p-0">${highlighted}</code></pre>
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

  // Direct regex fallback so autolinked/encoded strings don't fail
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

return `\n\n<div class="my-4 w-full max-w-md overflow-hidden rounded-xl border border-slate-200 bg-slate-950 shadow-sm"><div class="aspect-video w-full"><iframe class="h-full w-full" src="https://www.youtube.com/embed/${videoId}" title="YouTube video player" frameborder="0" allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen></iframe></div></div>\n\n`    }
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

    const lang = currentCodeToken
      ? (currentCodeToken.lang || 'plaintext').trim().toLowerCase()
      : null

    rows.push({
      proseHtml: renderTokenGroup(proseTokens),
      codeHtml: currentCodeToken ? renderTokenGroup([currentCodeToken]) : '',
      codeBlock: currentCodeToken
        ? {
            lang,
            text: currentCodeToken.text || '',
            isRunnable: RUNNABLE_LANGUAGES.has(lang),
          }
        : null,
    })

    proseTokens = []
    currentCodeToken = null
  }

  for (const token of tokens) {
    if (token.type === 'space') continue

    if (token.type === 'code') {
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