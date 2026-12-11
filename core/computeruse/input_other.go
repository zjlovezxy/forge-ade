//go:build !darwin

package computeruse

import (
	"context"
	"errors"
)

// AXTrusted is always false on non-macOS builds.
func (m *Manager) AXTrusted() bool { return false }

// ScreenCaptureTrusted is always false on non-macOS builds.
func (m *Manager) ScreenCaptureTrusted() bool { return false }

// RequestScreenCapture is unsupported on non-macOS builds.
func (m *Manager) RequestScreenCapture() bool { return false }

// ScreenSize is unsupported on non-macOS builds.
func (m *Manager) ScreenSize() (w, h int) { return 0, 0 }

// Click is unsupported on non-macOS builds.
func (m *Manager) Click(spec ClickSpec) error {
	if !m.IsEnabled() {
		return ErrDisabled
	}
	return ErrUnsupportedOS
}

// MoveCursor is unsupported on non-macOS builds.
func (m *Manager) MoveCursor(x, y float64) error {
	if !m.IsEnabled() {
		return ErrDisabled
	}
	return ErrUnsupportedOS
}

// Drag is unsupported on non-macOS builds.
func (m *Manager) Drag(x1, y1, x2, y2 float64) error {
	if !m.IsEnabled() {
		return ErrDisabled
	}
	return ErrUnsupportedOS
}

// CursorPosition is unsupported on non-macOS builds.
func (m *Manager) CursorPosition() (float64, float64, error) { return 0, 0, ErrUnsupportedOS }

// TypeText is unsupported on non-macOS builds.
func (m *Manager) TypeText(text string) error {
	if !m.IsEnabled() {
		return ErrDisabled
	}
	return ErrUnsupportedOS
}

// Key is unsupported on non-macOS builds.
func (m *Manager) Key(chord string) error {
	if !m.IsEnabled() {
		return ErrDisabled
	}
	return ErrUnsupportedOS
}

// Scroll is unsupported on non-macOS builds.
func (m *Manager) Scroll(spec ScrollSpec) error {
	if !m.IsEnabled() {
		return ErrDisabled
	}
	return ErrUnsupportedOS
}

// WindowList is unsupported on non-macOS builds.
func (m *Manager) WindowList() ([]WindowInfo, error) { return nil, ErrUnsupportedOS }

// Screenshot is unsupported on non-macOS builds.
func (m *Manager) Screenshot(projectPath string, region Region) (string, int, int, error) {
	if !m.IsEnabled() {
		return "", 0, 0, ErrDisabled
	}
	return "", 0, 0, ErrUnsupportedOS
}

// ScreenshotBase64 is unsupported on non-macOS builds.
func (m *Manager) ScreenshotBase64(ctx context.Context) (string, string, error) {
	if !m.IsEnabled() {
		return "", "", ErrDisabled
	}
	return "", "", ErrUnsupportedOS
}

var errStub = errors.New("unreachable")
var _ = errStub
