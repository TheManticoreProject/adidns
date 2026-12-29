package mode_record

import (
	"fmt"

	"github.com/TheManticoreProject/adidns/common"
	"github.com/TheManticoreProject/adidns/record"
)

// Run dispatches the requested DNS record action.
//
// Parameters:
//
//	action (string): The selected record action.
//	opts (*common.Options): The connection, authentication, and zone settings.
//	recordName, recordData (string): The target node and record data.
//	ttl (int): The record TTL in seconds.
//	allowMultiple (bool): Whether to allow multiple A records on the node.
//	recordType (string): The record type for write operations.
//
// Returns:
//
//	An error if the action or its dispatch fails.
func Run(action string, opts *common.Options, recordName, recordData string, ttl int, allowMultiple bool, recordType string) error {
	switch action {
	case "query":
		return record.QueryRecord(opts, recordName)
	case "list":
		return record.ListRecords(opts)
	case "add":
		return record.AddRecord(opts, recordName, recordData, ttl, allowMultiple, recordType)
	case "modify":
		return record.ModifyRecord(opts, recordName, recordData, recordType)
	case "remove":
		return record.RemoveRecord(opts, recordName, recordData, recordType)
	case "resurrect":
		return record.ResurrectRecord(opts, recordName)
	case "delete":
		return record.DeleteRecord(opts, recordName)
	default:
		return fmt.Errorf("invalid record action '%s'", action)
	}
}
