package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/ilius/ayandict/v3/pkg/appinfo"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr"
	"github.com/ilius/ayandict/v3/pkg/logging"
	"github.com/ilius/ayandict/v3/pkg/webserver"
)

func main() {
	// slog uses stdout

	portFlag := flag.String(
		"port",                                // name
		"",                                    // value
		"Web port (default read from config)", // usage
	)
	exposeFlag := flag.Bool(
		"expose", // name
		false,    // value
		"Expose web service & web app to outside (otherwise only available to 127.0.0.1)", // usage
	)
	versionFlag := flag.Bool(
		"version",               // name
		false,                   // value
		"Show version and exit", // usage
	)
	createConfigFlag := flag.Bool(
		"create-config", // name
		false,           // value
		"Create config file (with defaults) if it does not exist", // usage
	)
	flag.Parse()

	if *versionFlag {
		fmt.Printf("%v %v (web build)\n", appinfo.APP_DESC, appinfo.VERSION)
		os.Exit(0)
	}

	conf, err := config.Load()
	if err != nil {
		// Keep the panic so command-line users see the stack trace and line numbers.
		panic(err)
	}

	noColor := os.Getenv("NO_COLOR") != ""
	handler := logging.NewColoredHandler(noColor, logging.DefaultLevel)
	slog.SetDefault(slog.New(handler))

	if *createConfigFlag {
		err := config.EnsureExists(conf)
		if err != nil {
			slog.Error("Failed creating config file", "err", err)
		}
	}
	conf.WebEnable = true
	conf.WebExpose = *exposeFlag
	if *portFlag != "" {
		conf.LocalServerPorts = []string{*portFlag}
	}
	slog.Info("Web ports", "ports", conf.LocalServerPorts)

	dictmgr.SetConcurrentAccess(false)
	dictmgr.InitDicts(conf)
	webserver.StartServer(conf, conf.LocalServerPorts[0])
}
