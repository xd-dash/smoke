package main

import (
	"os"

	"github.com/xd-dash/smoke/identity"
	"github.com/xd-dash/smoke/smokeapp"
)

func main() {
	identity.SetComponents()
	smokeapp.Main(os.Args[1:])
}
