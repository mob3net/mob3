package engine

import "errors"

// Resize changes the headless viewport and reflows the current page. The
// minimum matches a normal session construction; larger sizes are allowed.
func (a *Automation) Resize(width, height int) error {
	if a == nil || a.b == nil {
		return errors.New("automation is closed")
	}
	if width < 20 {
		return errors.New("width must be at least 20")
	}
	if height < 5 {
		return errors.New("height must be at least 5")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.b.resizeWithContent(width, height, -1, 0)
	return nil
}
