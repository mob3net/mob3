package profile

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
