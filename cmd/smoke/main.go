package main

import (
	"os"

	_ "github.com/xd-dash/smoke/logmash/cmd/logmash"
	"github.com/xd-dash/smoke/core/identity"
	"github.com/xd-dash/smoke/smokeapp"
)

func main() {
	identity.SetComponents("github.com/xd-dash/smoke/logmash/cmd/logmash")
	smokeapp.Main(os.Args[1:])
}
