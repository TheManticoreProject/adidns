// Package cli registers arguments shared by the adidns modes.
package cli

import (
	"fmt"

	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/adidns/common"
	"github.com/TheManticoreProject/goopts/parser"
)

// RegisterCommonGroups attaches the Configuration, LDAP Connection Settings,
// Authentication, and Zone selection groups shared by every action.
func RegisterCommonGroups(grp *parser.ArgumentsParser, debug *bool, opts *common.Options) {
	if config, err := grp.NewArgumentGroup("Configuration"); err != nil {
		logger.Warn(fmt.Sprintf("Error creating ArgumentGroup: %s", err))
	} else {
		config.NewBoolArgument(debug, "", "--debug", false, "Debug mode.")
	}

	if ldapSettings, err := grp.NewArgumentGroup("LDAP Connection Settings"); err != nil {
		logger.Warn(fmt.Sprintf("Error creating ArgumentGroup: %s", err))
	} else {
		ldapSettings.NewStringArgument(&opts.DomainController, "-dc", "--dc-ip", "", true, "Hostname or IP address of the domain controller.")
		ldapSettings.NewTcpPortArgument(&opts.LDAPPort, "-lp", "--ldap-port", 389, false, "LDAP server port. Specify 636 for standard LDAPS.")
		ldapSettings.NewBoolArgument(&opts.UseLDAPS, "-L", "--use-ldaps", false, "Use certificate-verified LDAPS.")
		ldapSettings.NewBoolArgument(&opts.UseKerberos, "-k", "--use-kerberos", false, "Use Kerberos instead of NTLM.")
	}

	if auth, err := grp.NewArgumentGroup("Authentication"); err != nil {
		logger.Warn(fmt.Sprintf("Error creating ArgumentGroup: %s", err))
	} else {
		auth.NewStringArgument(&opts.Domain, "-d", "--domain", "", true, "Active Directory domain to authenticate to.")
		auth.NewStringArgument(&opts.Username, "-u", "--username", "", true, "User to authenticate as.")
		auth.NewStringArgument(&opts.Password, "-p", "--password", "", false, "Password to authenticate with.")
		auth.NewStringArgument(&opts.Hashes, "-H", "--hashes", "", false, "NT/LM hashes, format is LMhash:NThash.")
	}

	if zoneSel, err := grp.NewArgumentGroup("Zone selection"); err != nil {
		logger.Warn(fmt.Sprintf("Error creating ArgumentGroup: %s", err))
	} else {
		zoneSel.NewStringArgument(&opts.Zone, "-z", "--zone", "", false, "Zone to operate in (defaults to the authentication domain).")
		zoneSel.NewBoolArgument(&opts.Forest, "", "--forest", false, "Use the ForestDnsZones partition instead of DomainDnsZones.")
		zoneSel.NewBoolArgument(&opts.Legacy, "", "--legacy", false, "Use the legacy System partition instead of DomainDnsZones.")
	}
}
