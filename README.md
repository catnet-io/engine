# CatNet engine

[![Go Reference](https://pkg.go.dev/badge/github.com/catnet-io/engine.svg)](https://pkg.go.dev/github.com/catnet-io/engine)
[![Release](https://img.shields.io/github/v/release/catnet-io/engine)](https://github.com/catnet-io/engine/releases)
[![CI](https://github.com/catnet-io/engine/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/catnet-io/engine/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

The Go library behind every CatNet program. It finds live hosts on a network, checks their TCP ports,
resolves names and MAC addresses, and exports the results. It uses only the Go standard library, without
CGO.

**[Guide](https://catnet-io.github.io/docs/engine/)** · **[API reference](https://pkg.go.dev/github.com/catnet-io/engine)** · **[Changelog](CHANGELOG.md)** · **[Roadmap](ROADMAP.md)**

Looking for a program to run? Use the [command line](https://github.com/catnet-io/catnet).

> [!IMPORTANT]
> Scan only the hosts and networks you are explicitly authorized to test.

## Install

With Go 1.26.4 or later:

```bash
go get github.com/catnet-io/engine
```

## Quickstart

`ScanStream` sends events to a channel while the scan runs and returns when it ends. Your code creates
the channel, keeps reading it, and closes it afterwards.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/catnet-io/engine/pkg/events"
	"github.com/catnet-io/engine/pkg/profile"
	"github.com/catnet-io/engine/pkg/scan"
	"github.com/catnet-io/engine/pkg/targets"
)

func main() {
	ips, err := targets.ParseRange("192.168.1.0/24")
	if err != nil {
		log.Fatal(err)
	}

	stream := make(chan events.Event)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for event := range stream {
			if found, ok := event.Data.(events.HostDiscoveredData); ok && found.Host.Alive {
				fmt.Println(found.Host.IP, found.Host.Hostname, found.Host.OpenPorts)
			}
		}
	}()

	err = scan.NewEngine().ScanStream(context.Background(), ips, profile.DefaultProfile(), stream)
	close(stream)
	<-done
	if err != nil {
		log.Fatal(err)
	}
}
```

Cancel the context to stop a scan. See more
[integration examples](docs/examples/integration_examples.md) and the
[event contract](docs/contracts/events.md).

## Packages

| Package | Use it to | Stability |
|---|---|---|
| `pkg/scan` | Run a scan and receive events on a channel | Stable |
| `pkg/events` | Read the events that a scan sends | Stable |
| `pkg/profile` | Choose ports, concurrency, and timeout | Stable |
| `pkg/targets` | Turn a network, a range, or `auto` into a list of addresses | Stable |
| `pkg/results` | Read hosts and reports | Stable |
| `pkg/exporter` | Write a `ScanReport` as JSON, CSV, or XML | Stable |
| `pkg/export` | Write a list of `HostResult` as JSON or CSV | Stable |
| `pkg/discovery` | Check one host: ping, reverse DNS, MAC address | Stable |
| `pkg/ports` | Check the TCP ports of one host | Stable |
| `pkg/oui` | Find the vendor of a MAC address, offline | Stable |
| `pkg/coreerr` | Recognize errors with `errors.Is` | Stable |
| `pkg/engine` | Run a scan with a callback. `StartScan` is deprecated: use `pkg/scan`. | Deprecated |
| `pkg/fingerprint` | Guess the system, vendor, and device type | Experimental |
| `pkg/topology` | Build a graph of the network from a report | Experimental |

Before 1.0, a minor version can change the API, so pin the version you use. See the
[stability](docs/contracts/api-stability.md) and [compatibility](docs/contracts/compatibility.md)
policies.

## Limits

- IPv4 only, with up to 65,536 addresses in each network.
- Up to 256 hosts scanned at the same time.
- In version 0.7.0, hosts that ignore pings are reported as not alive. The fix is in
  [0.8.0-rc.3](https://github.com/catnet-io/engine/releases/tag/v0.8.0-rc.3), the release candidate of
  the next version.

## Fingerprinting

`pkg/fingerprint` guesses from three sources, so do not rely on the result as fact:

| Source | Method |
|---|---|
| TTL of the ping response | Suggests a family of systems |
| MAC address prefix | Offline vendor lookup |
| Banners of open TCP ports | HTTP request on 80 and 8080, RDP request on 3389. Other ports are only read. |

An SMB request on port 445 is off by default because it can trigger intrusion detection. To turn it on,
pass `BannerGrabConfig{AggressiveSMB: true}` to `FingerprintWithConfig`.

## Development

```bash
go test -race ./...
go test -fuzz=FuzzParseRange -fuzztime=30s ./pkg/targets
```

See the [architecture](docs/ARCHITECTURE.md) and the [security checks](docs/devsecops.md) that every
change goes through.

## CatNet projects

| Repository | What it is |
|---|---|
| [catnet](https://github.com/catnet-io/catnet) | Command line, for people and scripts |
| [tui](https://github.com/catnet-io/tui) | Interactive terminal UI |
| [app](https://github.com/catnet-io/app) | Desktop app |
| [engine](https://github.com/catnet-io/engine) | Go library that does the scanning for all three |

## Contributing and security

- Read the [contributing guide](CONTRIBUTING.md). Pull requests go to `develop`.
- Report vulnerabilities privately, as described in the [security policy](SECURITY.md).

## License

[MIT](LICENSE)
