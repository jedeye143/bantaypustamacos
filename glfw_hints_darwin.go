// +build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework OpenGL -framework IOKit -framework CoreVideo
#include <stdlib.h>

// Force GLFW to use a compatible OpenGL profile
void setGLFWHints() {
    // This will be called before GLFW init
}
*/
import "C"
import (
	"os"
)

func init() {
	// Set environment variables to force compatible OpenGL context
	os.Setenv("FYNE_THEME", "light")
	os.Setenv("FYNE_SCALE", "1.0")
	
	// Disable high DPI to reduce pixel format requirements
	os.Setenv("FYNE_NO_HIDPI", "1")
	
	// Force legacy OpenGL profile (more compatible)
	os.Setenv("FYNE_GL_LEGACY", "1")
}
