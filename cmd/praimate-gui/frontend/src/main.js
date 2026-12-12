import App from './App.svelte'
import './styles.css'
import { api } from './lib/api.js'
import { installExternalLinks, systemLinkOpener } from './lib/externalLinks.js'
import { installWorkspaceLinks } from './lib/workspaceLinks.js'
import { showToast } from './lib/stores.js'

function reportLinkError(error, href) {
  const link = href.length > 80 ? `${href.slice(0, 77)}…` : href
  showToast({ title: 'Could not open link', message: `${link} — ${String(error?.message || error)}`, tone: 'err', duration: 6000 })
}

installWorkspaceLinks(document, window, reportLinkError)
installExternalLinks(document, (url) => api.openExternalURL(url), () => !!systemLinkOpener(window), reportLinkError)

const app = new App({
  target: document.getElementById('app'),
})

export default app
