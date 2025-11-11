package models

var (
	Version     = "0.0.0"
	BuildNumber = "dev"
	BuildDate   = "n/a"
	BuildHash   = ""
	versions    = []string{
		"1.0.0",
	}
)

func init() {
	Version = versions[0]
}
