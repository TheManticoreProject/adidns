package main

// adidns - query and modify Active Directory-integrated DNS (ADIDNS) over LDAP.
//
// The command grammar is two-level: "manticore-adidns <object> <action> [options]", where <object> is
// one of "record" or "zone". Running the tool with no object prints the object list; running
// an object with no action prints that object's action list.
//
// This file is responsible only for (1) declaring the flags, (2) parsing them via the two-level
// sub-parser, and (3) dispatching to the matching <object> function. The action logic
// is dispatched through the mode packages, with shared CLI groups in cli.

import (
	"fmt"
	"os"

	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/adidns/common"
	"github.com/TheManticoreProject/adidns/modes/mode_record"
	"github.com/TheManticoreProject/adidns/modes/mode_zone"
	"github.com/TheManticoreProject/goopts/parser"
)

// version is reported in the banner.
const version = "1.0.0"

var (
	// object is the first positional argument ("record" or "zone").
	object string
	// recordAction / zoneAction are the second positional argument for each object.
	recordAction string
	zoneAction   string

	// Configuration
	debug bool

	// Connection, authentication, and zone selection shared by both modes.
	options common.Options

	// Record target
	recordName string

	// Record data (add / modify / remove)
	recordType    string
	recordData    string
	ttl           int
	allowMultiple bool

	// zone list
	printDN bool
)

func parseArgs() {
	ap := parser.ArgumentsParser{Banner: fmt.Sprintf("manticore-adidns - by TheManticoreProject - v%s", version)}
	ap.SetOptShowBannerOnHelp(true)
	ap.SetOptShowBannerOnRun(true)

	// First positional argument selects the object.
	ap.SetupSubParsing("object", &object, true)

	mode_record.SetupSubParser(&ap, &recordAction, &debug, &options, &recordName, &recordType, &recordData, &ttl, &allowMultiple)
	mode_zone.SetupSubParser(&ap, &zoneAction, &debug, &options, &printDN)

	ap.Parse()
}

func main() {
	parseArgs()

	if debug {
		logger.SetLevel(logger.LevelDebug)
		logger.Debug("Debug mode is enabled")
	} else {
		logger.SetLevel(logger.LevelInfo)
	}

	var err error
	switch object {
	case "record":
		err = mode_record.Run(recordAction, &options, recordName, recordData, ttl, allowMultiple, recordType)
	case "zone":
		err = mode_zone.Run(zoneAction, &options, printDN)
	default:
		err = fmt.Errorf("invalid object '%s'", object)
	}

	if err != nil {
		logger.Warn(fmt.Sprintf("Error: %s", err))
		os.Exit(1)
	}
}
