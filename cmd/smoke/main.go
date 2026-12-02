package main

import (
	"os"

	_ "github.com/xd-dash/smoke/logmash/cmd"
	"github.com/xd-dash/smoke/core/identity"
	"github.com/xd-dash/smoke/smokeapp"
)

func main() {
	identity.SetComponents("github.com/xd-dash/smoke/logmash/cmd")
	smokeapp.Main(os.Args[1:])
}
