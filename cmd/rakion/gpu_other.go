//go:build !linux

package main

// These platforms assign the OpenGL adapter through the OS.
func detectGraphicsAdapters() []graphicsAdapter    { return nil }
func applyGraphicsAdapter(g graphicsAdapter) error { return nil }
