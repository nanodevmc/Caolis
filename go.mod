module github.com/nanodevmc/caolis

go 1.26.0

require github.com/dhowden/tag v0.0.0-20240417053706-3d75831295e8

require golang.org/x/text v0.22.0

require (
	github.com/google/go-cmp v0.7.0 // indirect
	golang.org/x/mobile v0.0.0-20261210021432-8278c22f72ca // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

tool (
	golang.org/x/mobile/cmd/gobind
	golang.org/x/mobile/cmd/gomobile
)
