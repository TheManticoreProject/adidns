package mode_record

import (
	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/adidns/cli"
	"github.com/TheManticoreProject/adidns/common"
	"github.com/TheManticoreProject/goopts/parser"
)

// addTargetGroup attaches the record-target flag used by every record action.
func addTargetGroup(grp *parser.ArgumentsParser, recordName *string) {
	if target, err := grp.NewArgumentGroup("Record target"); err != nil {
		logger.Warnf("Error creating ArgumentGroup: %s", err)
	} else {
		target.NewStringArgument(recordName, "-r", "--record", "", true, "Record to target (FQDN or name relative to the zone).")
	}
}

// addRecordDataGroup attaches the record-data flags used by the add / modify / remove actions.
func addRecordDataGroup(grp *parser.ArgumentsParser, recordType, recordData *string, ttl *int) {
	if data, err := grp.NewArgumentGroup("Record data"); err != nil {
		logger.Warnf("Error creating ArgumentGroup: %s", err)
	} else {
		data.NewStringArgument(recordType, "-t", "--type", "A", false, "Record type. Only A is supported for writes.")
		data.NewStringArgument(recordData, "-a", "--data", "", false, "Record data (an IPv4 address for an A record).")
		data.NewIntArgument(ttl, "", "--ttl", 180, false, "TTL, in seconds, for the record.")
	}
}

// SetupSubParser registers the record mode and its actions.
func SetupSubParser(ap *parser.ArgumentsParser, action *string, debug *bool, opts *common.Options,
	recordName, recordType, recordData *string, ttl *int, allowMultiple *bool) {
	recordParser := ap.AddSubParser("record", "Operate on DNS records in a zone.")
	recordParser.SetupSubParsing("action", action, true)

	recordQuery := recordParser.AddSubParser("query", "Show the records of a node.")
	cli.RegisterCommonGroups(recordQuery, debug, opts)
	addTargetGroup(recordQuery, recordName)

	recordList := recordParser.AddSubParser("list", "List every node in the zone and its records.")
	cli.RegisterCommonGroups(recordList, debug, opts)

	recordAdd := recordParser.AddSubParser("add", "Add an A record (creating the node if needed).")
	cli.RegisterCommonGroups(recordAdd, debug, opts)
	addTargetGroup(recordAdd, recordName)
	addRecordDataGroup(recordAdd, recordType, recordData, ttl)
	if addOpts, err := recordAdd.NewArgumentGroup("Add options"); err == nil {
		addOpts.NewBoolArgument(allowMultiple, "", "--allow-multiple", false, "Allow multiple A records on the same node.")
	}

	recordModify := recordParser.AddSubParser("modify", "Overwrite the A record of a node.")
	cli.RegisterCommonGroups(recordModify, debug, opts)
	addTargetGroup(recordModify, recordName)
	addRecordDataGroup(recordModify, recordType, recordData, ttl)

	recordRemove := recordParser.AddSubParser("remove", "Remove an A record, or tombstone the node.")
	cli.RegisterCommonGroups(recordRemove, debug, opts)
	addTargetGroup(recordRemove, recordName)
	addRecordDataGroup(recordRemove, recordType, recordData, ttl)

	recordResurrect := recordParser.AddSubParser("resurrect", "Resurrect a tombstoned node.")
	cli.RegisterCommonGroups(recordResurrect, debug, opts)
	addTargetGroup(recordResurrect, recordName)

	recordDelete := recordParser.AddSubParser("delete", "Delete a node from LDAP.")
	cli.RegisterCommonGroups(recordDelete, debug, opts)
	addTargetGroup(recordDelete, recordName)
}
