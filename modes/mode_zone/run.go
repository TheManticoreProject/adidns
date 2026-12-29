package mode_zone

import (
	"fmt"

	"github.com/TheManticoreProject/adidns/common"
	"github.com/TheManticoreProject/adidns/zone"
)

// Run dispatches the requested DNS zone action.
//
// Parameters:
//
//	action (string): The selected zone action.
//	opts (*common.Options): The connection, authentication, and zone settings.
//	printDN (bool): Whether a list prints each zone's distinguished name.
//
// Returns:
//
//	An error if the action or its dispatch fails.
func Run(action string, opts *common.Options, printDN bool) error {
	switch action {
	case "list":
		return zone.ListZones(opts, printDN)
	case "info":
		return zone.ZoneInfo(opts)
	default:
		return fmt.Errorf("invalid zone action '%s'", action)
	}
}
