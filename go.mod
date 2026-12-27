module github.com/Gabrielsilvamagalhaes/Pegasus

go 1.27.0

// npm packages may ship Go sources that are not part of this module.
ignore ./frontend/node_modules

require (
	github.com/wailsapp/wails/v3 v3.2.0
	golang.org/x/crypto v0.62.0
)

require (
	github.com/coder/websocket v1.8.14 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
)
