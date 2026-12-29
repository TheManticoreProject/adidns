package mode_zone

import (
	"github.com/TheManticoreProject/adidns/cli"
	"github.com/TheManticoreProject/adidns/common"
	"github.com/TheManticoreProject/goopts/parser"
)

// SetupSubParser registers the zone mode and its actions.
func SetupSubParser(ap *parser.ArgumentsParser, action *string, debug *bool, opts *common.Options, printDN *bool) {
	zoneParser := ap.AddSubParser("zone", "Operate on DNS zones.")
	zoneParser.SetupSubParsing("action", action, true)

	zoneList := zoneParser.AddSubParser("list", "List the DNS zones on the server.")
	cli.RegisterCommonGroups(zoneList, debug, opts)
	if listOpts, err := zoneList.NewArgumentGroup("List options"); err == nil {
		listOpts.NewBoolArgument(printDN, "", "--dn", false, "Print the distinguished name of each zone instead of its name.")
	}

	zoneInfo := zoneParser.AddSubParser("info", "Show the properties of a zone.")
	cli.RegisterCommonGroups(zoneInfo, debug, opts)
}
