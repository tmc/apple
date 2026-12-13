module github.com/tmc/apple/x/axscript

go 1.25.0

require (
	github.com/tmc/apple v0.6.24
	golang.org/x/tools v0.43.0
	rsc.io/script v0.0.2
)

require github.com/ebitengine/purego v0.11.3 // indirect

replace github.com/tmc/apple => ../..
