//go:build !unix

package profile

// LockDir is unsupported outside Unix targets. MOB3 does not build or run on
// Windows.
func LockDir(dir string) (*Lock, error) {
	return nil, ErrLockUnsupported
}
