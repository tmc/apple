//go:build !cgo && (((amd64 || arm64) && (darwin || freebsd || linux || netbsd)) || (windows && arm64))

package appleffi

// Stock purego provides the fakecgo bootstrap for runtime.cgocall under
// CGO_ENABLED=0, allowing inline-ejected appleffi to execute foreign calls
// without vendoring a duplicate fakecgo runtime.
import _ "github.com/ebitengine/purego"
