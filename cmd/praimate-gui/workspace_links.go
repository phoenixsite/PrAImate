package main

import (
	"errors"
	"github.com/sPROFFEs/PrAImate/internal/workspacelink"
)

func (a *App) OpenWorkspaceLink(link workspacelink.Request) error {
	if a.detachedClient != nil {
		return a.detachedClient.rpc("workspace.open-link", link, nil)
	}
	var root string
	switch link.Kind {
	case "chat":
		c, err := a.requireCore()
		if err != nil {
			return err
		}
		chat, err := c.GetChat(a.ctx, link.ID)
		if err != nil {
			return err
		}
		root = chat.WorkspacePath
	case "workers":
		run, err := a.WorkerRunSnapshot(link.ID)
		if err != nil {
			return err
		}
		root = workspacelink.WorkerRoot(run, link)
	default:
		return errors.New("unknown workspace link context")
	}

	destination, err := workspacelink.Resolve(root, link.Target)
	if err != nil {
		return err
	}
	if destination.Directory {
		return openPathInFileManager(destination.Path)
	}
	return openWorkspaceFile(destination.Path)
}
