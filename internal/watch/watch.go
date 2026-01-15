package watch

import (
	"os"
	"path/filepath"
	"time"
)

type fileState struct {
	modTime int64
	size    int64
}

func Start(paths []string, interval time.Duration) (<-chan struct{}, func()) {
	changes := make(chan struct{}, 1)
	done := make(chan struct{})

	snapshot := scan(paths)

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				next := scan(paths)
				if diff(snapshot, next) {
					snapshot = next
					select {
					case changes <- struct{}{}:
					default:
					}
				}
			}
		}
	}()

	stop := func() {
		close(done)
	}
	return changes, stop
}

func scan(paths []string) map[string]fileState {
	state := make(map[string]fileState)
	for _, root := range paths {
		if root == "" {
			continue
		}
		info, err := os.Stat(root)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			state[root] = fileState{modTime: info.ModTime().UnixNano(), size: info.Size()}
			continue
		}
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return nil
			}
			state[path] = fileState{modTime: info.ModTime().UnixNano(), size: info.Size()}
			return nil
		})
	}
	return state
}

func diff(prev, next map[string]fileState) bool {
	if len(prev) != len(next) {
		return true
	}
	for path, prevState := range prev {
		nextState, ok := next[path]
		if !ok {
			return true
		}
		if prevState != nextState {
			return true
		}
	}
	return false
}
