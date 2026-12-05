module github.com/Pi-in-Go/piggy/cmd/piggy-desktop

go 1.27.3

require (
	github.com/Pi-in-Go/piggy v0.0.0
	github.com/egoist/mygo v0.10.0
)

require (
	github.com/ebitengine/purego v0.11.1 // indirect
	golang.org/x/net v0.62.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

replace (
	github.com/Pi-in-Go/piggy => ../..
	github.com/egoist/mygo => /Users/kinsy/mygo-fork
)
