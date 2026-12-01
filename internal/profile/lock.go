package profile

import "path/filepath"

// lockName is the file a profile directory locks while a process has it open.
const lockName = "profile.lock"

// LockPath returns the lock file used by a profile directory.
func LockPath(dir string) string {
	return filepath.Join(dir, lockName)
}

// Lock holds an exclusive lock on a profile directory for one process. The
// lock file is profile.lock; the lock is released by Close or process exit.
type Lock struct {
	close func() error
}

// Close releases the lock. It is safe to call more than once.
func (l *Lock) Close() error {
	if l == nil || l.close == nil {
		return nil
	}
	err := l.close()
	l.close = nil
	return err
}
