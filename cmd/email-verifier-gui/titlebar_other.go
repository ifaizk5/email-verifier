//go:build !windows

package main

// Other systems redraw the title bar themselves.
func repaintTitleBar() {}
