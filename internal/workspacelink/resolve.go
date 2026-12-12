package workspacelink

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/sPROFFEs/PrAImate/internal/orchestrator"
)

type Request struct {
	Kind    string
	ID      string
	Task    string
	Attempt string
	Target  string
}

var workspacePosition = regexp.MustCompile(`:[1-9][0-9]*(?::[1-9][0-9]*)?$`)
var workspaceScheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)

type Destination struct {
	Path      string
	Directory bool
	Line      int
	Column    int
}

func Resolve(root, target string) (Destination, error) {
	if root == "" {
		return Destination{}, errors.New("this session has no working folder")
	}
	target, err := url.PathUnescape(target)
	if err != nil || target == "" || strings.ContainsAny(target, "\x00\r\n") {
		return Destination{}, errors.New("invalid workspace link")
	}
	var result Destination
	if suffix := workspacePosition.FindString(target); suffix != "" {
		position := strings.Split(suffix[1:], ":")
		line, positionErr := strconv.ParseInt(position[0], 10, 32)
		if positionErr != nil {
			return Destination{}, errors.New("invalid line in workspace link")
		}
		result.Line = int(line)
		if len(position) == 2 {
			column, positionErr := strconv.ParseInt(position[1], 10, 32)
			if positionErr != nil {
				return Destination{}, errors.New("invalid column in workspace link")
			}
			result.Column = int(column)
		}
		target = strings.TrimSuffix(target, suffix)
	}
	if target == "" {
		return Destination{}, errors.New("invalid workspace path")
	}
	volume := filepath.VolumeName(target)
	if strings.HasPrefix(strings.ReplaceAll(target, "\\", "/"), "//") ||
		(runtime.GOOS == "windows" && strings.Contains(target[len(volume):], ":")) ||
		(workspaceScheme.MatchString(target) && volume == "") ||
		(volume != "" && !filepath.IsAbs(target)) {
		return Destination{}, errors.New("invalid workspace path")
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return Destination{}, fmt.Errorf("working folder is unavailable: %w", err)
	}
	rootInfo, err := os.Stat(root)
	if err != nil || !rootInfo.IsDir() {
		return Destination{}, errors.New("working folder is unavailable")
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(root, target)
	}
	target, err = filepath.EvalSymlinks(target)
	if err != nil {
		return Destination{}, fmt.Errorf("linked path is unavailable: %w", err)
	}
	relative, err := filepath.Rel(root, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return Destination{}, errors.New("linked path is outside the working folder")
	}
	info, err := os.Stat(target)
	if err != nil {
		return Destination{}, err
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return Destination{}, errors.New("linked path is not a regular file or directory")
	}
	result.Path, result.Directory = target, info.IsDir()
	return result, nil
}

func WorkerRoot(run orchestrator.Run, link Request) string {
	root := run.Workspace
	if link.Attempt != "" {
		root = ""
		for _, attempt := range run.Attempts {
			if attempt.ID == link.Attempt {
				root = attempt.Workspace
				break
			}
		}
	} else if link.Task != "" {
		root = ""
		if run.DAG != nil {
			for _, task := range run.DAG.Tasks {
				if task.ID == link.Task && task.Worktree != nil {
					root = task.Worktree.Path
					break
				}
			}
		}
	}
	return root
}
