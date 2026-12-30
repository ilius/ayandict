package main

import (
	"embed"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"runtime"

	"github.com/ilius/ayandict/v3/pkg/appinfo"
	"github.com/ilius/ayandict/v3/pkg/application"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr"
	"github.com/ilius/ayandict/v3/pkg/logging"
	"github.com/ilius/ayandict/v3/pkg/webserver"

	_ "net/http/pprof"
)

//go:embed README.md ARCHITECTURE.md doc/*.md doc/*.rst doc/releases/*.md
var embeddedDocsFS embed.FS

func runServerOnly(createConfig bool) {
	conf, err := config.Load()
	if err != nil {
		// Keep the panic so command-line users see the stack trace and line numbers.
		panic(err)
	}
	if createConfig {
		err := config.EnsureExists(conf)
		if err != nil {
			slog.Error("Failed creating config file", "err", err)
		}
	}
	if !conf.WebEnable {
		slog.Warn("Web is not enabled, set web_enable = true in " + config.Path())
	}
	dictmgr.SetConcurrentAccess(false)
	dictmgr.InitDicts(conf)
	webserver.StartServer(conf, conf.LocalServerPorts[0])
}

func main() {
	versionFlag := flag.Bool(
		"version",               // name
		false,                   // value
		"Show version and exit", // usage
	)
	noGuiFlag := flag.Bool(
		"no-gui",            // name
		false,               // value
		"Do not launch GUI", // usage
	)
	createConfigFlag := flag.Bool(
		"create-config", // name
		false,           // value
		"With --no-gui: create config file (with defaults) if it does not exist", // usage
	)
	privateFlag := flag.Bool(
		"private", // name
		false,     // value
		"Enable private mode: do not save activity (history, most frequent, favorites)", // usage
	)
	queryFlag := flag.String(
		"query", // name
		"",      // value
		"Open "+appinfo.APP_DESC+" with given query", // usage
	)
	flag.Parse()

	if *versionFlag {
		fmt.Printf("%v %v\n", appinfo.APP_DESC, appinfo.VERSION)
		os.Exit(0)
	}

	// slog uses stdout
	noColor := os.Getenv("NO_COLOR") != ""

	// to fix issues on MacOS and *BSD
	// ensure that all UI-related code is executed on the main thread
	runtime.LockOSThread()

	logging.SetupGUILogger(noColor, logging.DefaultLevel)

	if *noGuiFlag {
		runServerOnly(*createConfigFlag)
		return
	}
	if *privateFlag {
		config.PrivateMode = true
	}

	application.Run(*queryFlag, embeddedDocsFS)
}
