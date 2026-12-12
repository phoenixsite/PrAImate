import { Marked } from 'marked'

const escapeHTML = (value) =>
  String(value).replace(/[&<>"']/g, (char) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
  })[char])

function safeLink(href) {
  const value = String(href || '').trim()
  return /^(https?:|mailto:|#|\/)/i.test(value) ? value : ''
}

function createMarkdown(workspaceLinks) {
  return new Marked({ gfm: true, breaks: true }).use({
    renderer: {
      // Model output is untrusted. Preserve raw HTML visibly instead of
      // letting it become executable markup inside the desktop WebView.
      html({ text }) {
        return escapeHTML(text)
      },
      link({ href, title, tokens }) {
        const label = this.parser.parseInline(tokens)
        const path = String(href || '').trim()
        const safeTitle = title ? ` title="${escapeHTML(title)}"` : ''
        if (workspaceLinks && isWorkspacePath(path)) {
          return `<a href="#" data-workspace-target="${escapeHTML(path)}"${safeTitle}>${label}</a>`
        }
        const safeHref = safeLink(href)
        if (!safeHref) return label
        return `<a href="${escapeHTML(safeHref)}"${safeTitle} target="_blank" rel="noopener noreferrer">${label}</a>`
      },
      // Remote Markdown images would make network requests without an
      // explicit user action. Show their alt text instead.
      image({ text }) {
        return escapeHTML(text || '')
      },
    },
  })
}

const markdown = createMarkdown(false)
const workspaceMarkdown = createMarkdown(true)

function isWorkspacePath(path) {
  if (!path || /^(https?:|mailto:|#|[\\/]{2})/i.test(path)) return false
  const withoutPosition = path.replace(/:[1-9]\d*(?::[1-9]\d*)?$/, '')
  return /^[a-z]:[\\/]/i.test(path) || !/^[a-z][a-z0-9+.-]*:/i.test(withoutPosition)
}

export function renderMarkdown(source, workspaceLinks = false) {
  let html = (workspaceLinks ? workspaceMarkdown : markdown).parse(String(source || ''))
  // Normalize task-list syntax that some model outputs leave literal.
  html = html.replace(/<li>\s*\[(\s|x|X)\]\s?/g, (_match, checked) =>
    `<li class="task-item"><input type="checkbox" disabled${checked.trim() ? ' checked' : ''}> `)
  return html
}
