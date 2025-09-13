package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"peeringmon_controller/internal/bgp"
	"peeringmon_controller/internal/config"
	"peeringmon_controller/internal/cycle"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var port int
var jsonLog bool
var debug bool
var configPath string
var cycleInterval int

func init() {
	// define expected command line arguments
	flag.IntVar(&port, "port", 2113, "port")
	flag.BoolVar(&jsonLog, "jsonlog", false, "print logs in json format")
	flag.BoolVar(&debug, "debug", false, "set the global log level to debug")
	flag.StringVar(&configPath, "config", "config.toml", "config file")
	flag.IntVar(&cycleInterval, "interval", 10, "routes announcement interval")

	// zerolog default setup
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
}

func main() {
	setup()

	bgp.InitBgpServer()
	log.Info().Msg("Stating bgp instance")

	bgp.ApplyPolicy()
	log.Info().Msg("policy applied to the server")

	prefixes := bgp.PrefixesInit()

	// cancel program with ctrl+c
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	// routes announcement cycling
	cycleCtx, cancelCycleCtx := context.WithCancel(context.Background())
	defer cancelCycleCtx()

	go cycle.Execute(cycleCtx, cycleInterval, prefixes)

	go bgp.PrintStats(cycleCtx)

	// signal to finish the program
	<-done

	shutdownCtx, shutdownCtxEnd := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCtxEnd()

	if err := bgp.StopBgpServer(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("Failed to gracefully stop bgp instance")
	}

	log.Info().Msg("Graceful Shutdown Successful, bye")

}

// setup before program operations
func setup() {
	// parse command line arguments
	flag.Parse()

	// load config file
	if err := config.LoadConfig(configPath); err != nil {
		panic(err)
	}

	// set the zerolog logger apearence to json
	if !jsonLog {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
	}

	//set the global log level to debug
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
		log.Debug().Msg("debug logs enabled")
	} else {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
}
