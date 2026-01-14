# cloudping

A fast CLI tool for measuring network latency to cloud provider regions worldwide.

cloudping performs concurrent HTTP HEAD requests to endpoints across multiple cloud providers and reports latency results, helping you identify the closest and fastest regions for your deployments.

## Features

- **Multi-provider support** - Test latency to AWS, GCP, Alibaba Cloud, Tencent Cloud, and more
- **Concurrent testing** - All regions tested simultaneously for fast results
- **Flexible output** - Human-readable table or JSON for scripting
- **Network binding** - Bind to specific interfaces or source IPs for multi-homed hosts
- **Zero dependencies** - Single static binary with no external requirements

## Installation

### From source

```bash
go install github.com/jtdoepke/cloudping/cmd/cloudping@latest
```

### Build from source

```bash
git clone https://github.com/jtdoepke/cloudping.git
cd cloudping
go build -o cloudping ./cmd/cloudping
```

## Usage

```bash
# Test all providers, show best region per provider
cloudping

# Show all regions for each provider
cloudping --all

# Output as JSON
cloudping --json

# Test specific providers only
cloudping --providers aws,gcp

# Bind to specific network interface
cloudping --interface eth1

# Bind to specific source IP
cloudping --source-ip 10.0.0.50

# List available providers
cloudping --list-providers
```

### Options

| Flag | Description |
|------|-------------|
| `--all` | Show all regions for each provider (default: best only) |
| `--json` | Output results as JSON |
| `--providers` | Comma-separated list of providers to test |
| `--interface` | Bind to specific network interface |
| `--source-ip` | Bind to specific source IP address |
| `--timeout` | Timeout for each request (default: 5s) |
| `--verbose` | Show verbose output |
| `--list-providers` | List available providers |
| `--version` | Show version |

## Supported Providers

| ID | Provider | Coverage |
|----|----------|----------|
| `aws` | Amazon Web Services | Regional |
| `gcp` | Google Cloud Platform | Global (anycast) |
| `alibaba` | Alibaba Cloud | Regional |
| `tencent` | Tencent Cloud | Regional |
| `huawei` | Huawei Cloud | Regional |
| `baidu` | Baidu Cloud | Regional |
| `qiniu` | Qiniu Cloud | Regional |
| `ucloud` | UCloud | Regional |
| `kingsoft` | Kingsoft Cloud | Regional |
| `fastly` | Fastly CDN | Global (anycast) |

## Example Output

```
$ cloudping
PROVIDER            REGION              LATENCY
AWS                 us-east-1           12ms
GCP                 global              8ms
Alibaba Cloud       cn-hangzhou         45ms
Tencent Cloud       ap-guangzhou        52ms
...
```

With `--json`:

```json
{
  "results": [
    {
      "provider": "AWS",
      "provider_id": "aws",
      "best_region": "us-east-1",
      "best_latency_ms": 12
    }
  ]
}
```

## Use Cases

- **Region selection** - Find the lowest-latency region before deploying
- **Network diagnostics** - Compare connectivity from different network interfaces
- **Multi-cloud planning** - Compare latency across cloud providers
- **Monitoring** - Integrate JSON output into monitoring pipelines

## License

MIT License - see [LICENSE](LICENSE) for details.
