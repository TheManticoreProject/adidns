![adidns, part of The Manticore Project](./.github/banner.png)

<p align="center">
      A tool to query and manage Active Directory-integrated DNS records and inspect DNS zones over LDAP.
      <br>
      <a href="https://github.com/TheManticoreProject/adidns/actions/workflows/release.yaml" title="Build"><img alt="Build and Release" src="https://github.com/TheManticoreProject/adidns/actions/workflows/release.yaml/badge.svg"></a>
      <img alt="GitHub release (latest by date)" src="https://img.shields.io/github/v/release/TheManticoreProject/adidns">
      <img alt="Go Report Card" src="https://goreportcard.com/badge/github.com/TheManticoreProject/adidns">
      <br>
</p>

## Features

- [x] List every node in a zone or query the DNS records of one node (`A`, `AAAA`, `NS`, `CNAME`, `SOA`, `SRV`, tombstone).
- [x] Add an `A` record, creating the `dnsNode` if it does not exist (`--allow-multiple` for several).
- [x] Modify, remove (tombstone), resurrect, and LDAP-delete records.
- [x] Enumerate DNS zones across the Domain, Forest, and legacy System partitions.
- [x] Inspect a zone's properties (`dnsProperty`: zone type, dynamic-update policy, aging/scavenging, intervals, server lists).
- [x] NTLM, Pass-the-Hash (`--hashes`), and Kerberos (`--use-kerberos`) authentication, over LDAP or LDAPS.

## Installation

Build from the repository root with Go 1.25 or newer.

```bash
go build -o manticore-adidns .
```

The release workflow builds for Linux, Windows, and macOS. Published binaries appear under **Assets** on [GitHub Releases](https://github.com/TheManticoreProject/adidns/releases).

## Usage

The command takes an object and an action. Run `./manticore-adidns --help` to see the objects. Password authentication over plain LDAP uses NTLM sealing. For standard LDAPS, pass `--use-ldaps --ldap-port 636` and use the domain controller name on its certificate.

```text
$ ./manticore-adidns --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns <record|zone>

   record  Operate on DNS records in a zone.
   zone    Operate on DNS zones.
```

### Record actions

```text
$ ./manticore-adidns record --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns record <add|delete|list|modify|query|remove|resurrect>

   add        Add an A record (creating the node if needed).
   delete     Delete a node from LDAP.
   list       List every node in the zone and its records.
   modify     Overwrite the A record of a node.
   query      Show the records of a node.
   remove     Remove an A record, or tombstone the node.
   resurrect  Resurrect a tombstoned node.
```

<details>
<summary>Record action options</summary>

```text
$ ./manticore-adidns record add --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns record add [--allow-multiple] --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] [--type <string>] [--data <string>] [--ttl <int>] --record <string> [--zone <string>] [--forest] [--legacy]


  Add options:
    --allow-multiple Allow multiple A records on the same node. (default: false)

  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos instead of NTLM. (default: false)

  Record data:
    -t, --type <string> Record type. Only A is supported for writes. (default: "A")
    -a, --data <string> Record data (an IPv4 address for an A record). (default: "")
    --ttl <int>         TTL, in seconds, for the record. (default: 180)

  Record target:
    -r, --record <string> Record to target (FQDN or name relative to the zone).

  Zone selection:
    -z, --zone <string> Zone to operate in (defaults to the authentication domain). (default: "")
    --forest            Use the ForestDnsZones partition instead of DomainDnsZones. (default: false)
    --legacy            Use the legacy System partition instead of DomainDnsZones. (default: false)
```

```text
$ ./manticore-adidns record delete --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns record delete --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] --record <string> [--zone <string>] [--forest] [--legacy]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos instead of NTLM. (default: false)

  Record target:
    -r, --record <string> Record to target (FQDN or name relative to the zone).

  Zone selection:
    -z, --zone <string> Zone to operate in (defaults to the authentication domain). (default: "")
    --forest            Use the ForestDnsZones partition instead of DomainDnsZones. (default: false)
    --legacy            Use the legacy System partition instead of DomainDnsZones. (default: false)
```

```text
$ ./manticore-adidns record list --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns record list --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] [--zone <string>] [--forest] [--legacy]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos instead of NTLM. (default: false)

  Zone selection:
    -z, --zone <string> Zone to operate in (defaults to the authentication domain). (default: "")
    --forest            Use the ForestDnsZones partition instead of DomainDnsZones. (default: false)
    --legacy            Use the legacy System partition instead of DomainDnsZones. (default: false)
```

```text
$ ./manticore-adidns record modify --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns record modify --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] [--type <string>] [--data <string>] [--ttl <int>] --record <string> [--zone <string>] [--forest] [--legacy]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos instead of NTLM. (default: false)

  Record data:
    -t, --type <string> Record type. Only A is supported for writes. (default: "A")
    -a, --data <string> Record data (an IPv4 address for an A record). (default: "")
    --ttl <int>         TTL, in seconds, for the record. (default: 180)

  Record target:
    -r, --record <string> Record to target (FQDN or name relative to the zone).

  Zone selection:
    -z, --zone <string> Zone to operate in (defaults to the authentication domain). (default: "")
    --forest            Use the ForestDnsZones partition instead of DomainDnsZones. (default: false)
    --legacy            Use the legacy System partition instead of DomainDnsZones. (default: false)
```

```text
$ ./manticore-adidns record query --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns record query --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] --record <string> [--zone <string>] [--forest] [--legacy]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos instead of NTLM. (default: false)

  Record target:
    -r, --record <string> Record to target (FQDN or name relative to the zone).

  Zone selection:
    -z, --zone <string> Zone to operate in (defaults to the authentication domain). (default: "")
    --forest            Use the ForestDnsZones partition instead of DomainDnsZones. (default: false)
    --legacy            Use the legacy System partition instead of DomainDnsZones. (default: false)
```

```text
$ ./manticore-adidns record remove --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns record remove --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] [--type <string>] [--data <string>] [--ttl <int>] --record <string> [--zone <string>] [--forest] [--legacy]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos instead of NTLM. (default: false)

  Record data:
    -t, --type <string> Record type. Only A is supported for writes. (default: "A")
    -a, --data <string> Record data (an IPv4 address for an A record). (default: "")
    --ttl <int>         TTL, in seconds, for the record. (default: 180)

  Record target:
    -r, --record <string> Record to target (FQDN or name relative to the zone).

  Zone selection:
    -z, --zone <string> Zone to operate in (defaults to the authentication domain). (default: "")
    --forest            Use the ForestDnsZones partition instead of DomainDnsZones. (default: false)
    --legacy            Use the legacy System partition instead of DomainDnsZones. (default: false)
```

```text
$ ./manticore-adidns record resurrect --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns record resurrect --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] --record <string> [--zone <string>] [--forest] [--legacy]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos instead of NTLM. (default: false)

  Record target:
    -r, --record <string> Record to target (FQDN or name relative to the zone).

  Zone selection:
    -z, --zone <string> Zone to operate in (defaults to the authentication domain). (default: "")
    --forest            Use the ForestDnsZones partition instead of DomainDnsZones. (default: false)
    --legacy            Use the legacy System partition instead of DomainDnsZones. (default: false)
```

</details>

### Zone actions

```text
$ ./manticore-adidns zone --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns zone <info|list>

   info  Show the properties of a zone.
   list  List the DNS zones on the server.
```

<details>
<summary>Zone action options</summary>

```text
$ ./manticore-adidns zone info --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns zone info --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] [--zone <string>] [--forest] [--legacy]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos instead of NTLM. (default: false)

  Zone selection:
    -z, --zone <string> Zone to operate in (defaults to the authentication domain). (default: "")
    --forest            Use the ForestDnsZones partition instead of DomainDnsZones. (default: false)
    --legacy            Use the legacy System partition instead of DomainDnsZones. (default: false)
```

```text
$ ./manticore-adidns zone list --help
manticore-adidns - by TheManticoreProject - v1.0.0

Usage: manticore-adidns zone list --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos] [--dn] [--zone <string>] [--forest] [--legacy]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug         Debug mode. (default: false)

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos instead of NTLM. (default: false)

  List options:
    --dn            Print the distinguished name of each zone instead of its name. (default: false)

  Zone selection:
    -z, --zone <string> Zone to operate in (defaults to the authentication domain). (default: "")
    --forest            Use the ForestDnsZones partition instead of DomainDnsZones. (default: false)
    --legacy            Use the legacy System partition instead of DomainDnsZones. (default: false)
```

</details>

### Examples

List the DNS zones on a domain controller:

```
$ ./manticore-adidns zone list -dc 10.0.0.1 -d domain.local -u jdoe -p "$AD_PASSWORD"
[>] Domain DNS zones (2):
  ├── domain.local
  └── RootDNSServers
[>] Forest DNS zones (1):
  └── _msdcs.domain.local
```

Query a record, add one, and remove it (Pass-the-Hash shown for the add):

```
$ ./manticore-adidns record query -dc 10.0.0.1 -d domain.local -u jdoe -p "$AD_PASSWORD" -r dc01.domain.local
[>] Record 'dc01' (1):
  └── DC=dc01,DC=domain.local,CN=MicrosoftDNS,DC=DomainDnsZones,DC=domain,DC=local
      ├── Type: DNS_TYPE_A (Serial: 42)
      └── Address: 10.0.0.1

$ ./manticore-adidns record add   -dc 10.0.0.1 -d domain.local -u jdoe -H :d0e9a... -r evil.domain.local -a 10.0.0.66
$ ./manticore-adidns record remove -dc 10.0.0.1 -d domain.local -u jdoe -p "$AD_PASSWORD" -r evil.domain.local -a 10.0.0.66
```

Inspect a zone's properties (the dynamic-update policy is highlighted when it is insecure):

```
$ ./manticore-adidns zone info -dc 10.0.0.1 -d domain.local -u jdoe -p "$AD_PASSWORD"
[>] Zone 'domain.local':
  ├── DN: DC=domain.local,CN=MicrosoftDNS,DC=DomainDnsZones,DC=domain,DC=local
  └── Properties (9):
      ├── DSPROPERTY_ZONE_TYPE = DNS_ZONE_TYPE_PRIMARY
      ├── DSPROPERTY_ZONE_ALLOW_UPDATE = ZONE_UPDATE_SECURE
      └── ...
```

## Demonstration

This zone listing ran against a synthetic LDAP directory on loopback. ANSI color codes were removed from the captured output.

```text
$ ./manticore-adidns zone list --dc-ip 127.0.0.1 --ldap-port 46753 --domain example.test --username fixture
manticore-adidns - by TheManticoreProject - v1.0.0

[2026-12-29 15h11m35s.952014] [>] Domain DNS zones (1):
[2026-12-29 15h11m35s.952062]   └── example.test
[2026-12-29 15h11m35s.992999] [>] Forest DNS zones (1):
[2026-12-29 15h11m35s.993019]   └── _msdcs.example.test
```

## Contributing

Pull requests are welcome. Feel free to open an issue if you want to add other features.

## Credits

- [TheManticoreProject](https://github.com/TheManticoreProject) and the
  [Manticore](https://github.com/TheManticoreProject/Manticore) library it is built on.
- Inspired by [`dnstool.py`](https://github.com/dirkjanm/krbrelayx/blob/master/dnstool.py) from
  the [krbrelayx](https://github.com/dirkjanm/krbrelayx) toolkit by Dirk-jan Mollema
  ([@dirkjanm](https://github.com/dirkjanm)), which pioneered manipulating ADIDNS records over
  LDAP.
