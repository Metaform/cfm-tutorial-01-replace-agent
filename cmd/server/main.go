package main

import (
	"tutorial-02-replace-agent/launcher"

	"github.com/eclipse-cfm/cfm/common/runtime"
)

func main() {
	launcher.LaunchAndWaitSignal(runtime.CreateSignalShutdownChan())
}
