package cache

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

// staleLockAge is when a lock left behind by a crashed run is ignored.
const staleLockAge = 10 * time.Minute

var errLocked = errors.New("cache is locked by another codeweight run")

// acquireLock creates path exclusively, retrying until wait elapses.
func acquireLock(path string, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			_, _ = fmt.Fprintf(f, "%d %s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))
			return f.Close()
		}
		if !errors.Is(err, fs.ErrExist) {
			return err // permission denied, read-only FS, …
		}
		if st, serr := os.Stat(path); serr == nil && time.Since(st.ModTime()) > staleLockAge {
			_ = os.Remove(path)
			continue
		}
		if time.Now().After(deadline) {
			return errLocked
		}
		time.Sleep(100 * time.Millisecond)
	}
}
