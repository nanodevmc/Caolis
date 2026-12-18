// Package caolis exposes release data shared by the clients.
package caolis

import (
	_ "embed"
	"strings"
)

//go:embed version.txt
var versionText string

//go:embed changelog.txt
var Changelog string

func Version() string { return strings.TrimSpace(versionText) }

const Repository = "nanodevmc/Caolis"
const ProjectURL = "https://github.com/" + Repository

func UserAgent() string { return "Caolis/" + Version() + " (+" + ProjectURL + ")" }

func BrowserUserAgent() string { return "Mozilla/5.0 (compatible; Caolis/" + Version() + ")" }
