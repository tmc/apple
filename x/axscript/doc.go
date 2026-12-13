//go:build darwin

// Package axscript adds macOS accessibility commands to rsc.io/script.
//
// Run scripts serially on the main OS thread. In a command, call
// runtime.LockOSThread from init. In tests use the axscripttest subpackage.
// Permission checks never prompt. Scripts can use [trusted], [screencapture]
// and [app-running] to guard commands.
//
//	app-activate
//	window-wait 'Project' 5s
//	menu-click File Open
//	exists role=AXButton title=Open
//	click id=filename
//	type 'notes.txt'
//	value-wait role=AXTextField notes 2s
//	select Format Text
//	[screencapture] screenshot window.png
//
// Selectors combine role=, title= and id= terms. Use -- before a value
// containing an equals sign. The type command requires a frontmost target.
// Scripts also have the standard script commands, including exec.
// Run only scripts you trust.
package axscript
