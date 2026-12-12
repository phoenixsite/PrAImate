export function installWorkspaceLinks(root, host, onError) {
  root.addEventListener('click', (event) => {
    if (event.defaultPrevented || event.button !== 0) return
    const anchor = event.target?.closest?.('a[data-workspace-target]')
    const scope = anchor?.closest('[data-workspace-kind]')
    if (!scope) return

    event.preventDefault()
    const { workspaceId: ID, workspaceKind: Kind, workspaceTask: Task, workspaceAttempt: Attempt } = scope.dataset
    const Target = anchor.dataset.workspaceTarget
    const native = host.praimateManagedHost?.native || (!host.praimateRemote && host.go?.main?.App)
    Promise.resolve().then(() => {
      if (typeof native?.OpenWorkspaceLink !== 'function') {
        throw new Error('Workspace links are available in the local desktop app')
      }
      return native.OpenWorkspaceLink({ ID, Kind, Task, Attempt, Target })
    }).catch(error => onError(error, Target))
  })
}
