module github.com/tmc/apple/examples/appstoreconnect

go 1.25.0

require (
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/olekukonko/tablewriter v0.0.5
	github.com/spf13/cobra v1.8.1
	github.com/tmc/apple v0.0.0
	golang.org/x/time v0.5.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/mattn/go-runewidth v0.0.9 // indirect
	github.com/spf13/pflag v1.0.5 // indirect
)

replace github.com/tmc/apple => ../..
