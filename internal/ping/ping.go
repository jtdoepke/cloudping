package ping

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/jtdoepke/cloudping/internal/provider"
)

const (
	DefaultTimeout   = 5 * time.Second
	DefaultUserAgent = "cloudping/1.0"
)

// Config holds the configuration for the pinger.
type Config struct {
	SourceIP  string        // Bind to specific source IP (e.g., "192.168.1.100")
	Interface string        // Bind to specific network interface (e.g., "eth0")
	Timeout   time.Duration // Request timeout
}

// Pinger performs latency measurements.
type Pinger struct {
	client    *http.Client
	userAgent string
	timeout   time.Duration
}

// NewPinger creates a new Pinger with the given configuration.
func NewPinger(cfg Config) (*Pinger, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = DefaultTimeout
	}

	client, err := createClient(cfg)
	if err != nil {
		return nil, err
	}

	return &Pinger{
		client:    client,
		userAgent: DefaultUserAgent,
		timeout:   cfg.Timeout,
	}, nil
}

// createClient creates an HTTP client with optional network binding.
func createClient(cfg Config) (*http.Client, error) {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}

	// Determine the source IP to bind to
	var sourceIP string
	if cfg.Interface != "" {
		ip, err := resolveInterfaceIP(cfg.Interface)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve interface %s: %w", cfg.Interface, err)
		}
		sourceIP = ip
	} else if cfg.SourceIP != "" {
		sourceIP = cfg.SourceIP
	}

	// If we have a source IP, configure the dialer
	if sourceIP != "" {
		localAddr, err := net.ResolveTCPAddr("tcp", sourceIP+":0")
		if err != nil {
			return nil, fmt.Errorf("invalid source IP %s: %w", sourceIP, err)
		}

		dialer := &net.Dialer{
			LocalAddr: localAddr,
			Timeout:   cfg.Timeout,
		}
		transport.DialContext = dialer.DialContext
	}

	return &http.Client{
		Transport: transport,
		Timeout:   cfg.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // Don't follow redirects
		},
	}, nil
}

// resolveInterfaceIP gets the first IPv4 address of a network interface.
func resolveInterfaceIP(ifaceName string) (string, error) {
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return "", fmt.Errorf("interface not found: %w", err)
	}

	addrs, err := iface.Addrs()
	if err != nil {
		return "", fmt.Errorf("failed to get addresses: %w", err)
	}

	if len(addrs) == 0 {
		return "", fmt.Errorf("no addresses on interface %s", ifaceName)
	}

	// Return first IPv4 address
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
			return ipnet.IP.String(), nil
		}
	}

	return "", fmt.Errorf("no IPv4 address on interface %s", ifaceName)
}

// PingEndpoint measures latency to a single endpoint.
func (p *Pinger) PingEndpoint(ctx context.Context, endpoint string) (time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, endpoint, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", p.userAgent)

	start := time.Now()
	resp, err := p.client.Do(req)
	latency := time.Since(start)

	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	return latency, nil
}

// PingRegion pings a single region and returns the result.
func (p *Pinger) PingRegion(ctx context.Context, prov provider.Provider, region provider.Region) PingResult {
	endpoint := prov.BuildEndpoint(region)

	latency, err := p.PingEndpoint(ctx, endpoint)

	result := PingResult{
		Provider:   prov.Name(),
		ProviderID: prov.ID(),
		Region:     region.Code,
		RegionName: region.Name,
		Endpoint:   endpoint,
		Timestamp:  time.Now(),
	}

	if err != nil {
		result.Error = err.Error()
	} else {
		result.Latency = latency
		result.LatencyMs = float64(latency.Nanoseconds()) / 1e6
	}

	return result
}

// PingProvider pings all regions for a provider concurrently.
func (p *Pinger) PingProvider(ctx context.Context, prov provider.Provider) []PingResult {
	regions := prov.Regions()
	results := make([]PingResult, len(regions))

	var wg sync.WaitGroup
	wg.Add(len(regions))

	for i, region := range regions {
		go func(idx int, r provider.Region) {
			defer wg.Done()
			results[idx] = p.PingRegion(ctx, prov, r)
		}(i, region)
	}

	wg.Wait()
	return results
}

// PingAllProviders pings all providers concurrently.
func (p *Pinger) PingAllProviders(ctx context.Context, registry *provider.Registry, includeAllResults bool) Results {
	providers := registry.All()

	var wg sync.WaitGroup
	resultChan := make(chan []PingResult, len(providers))

	for _, prov := range providers {
		wg.Add(1)
		go func(pr provider.Provider) {
			defer wg.Done()
			results := p.PingProvider(ctx, pr)
			resultChan <- results
		}(prov)
	}

	wg.Wait()
	close(resultChan)

	// Collect all results
	var allResults []PingResult
	for results := range resultChan {
		allResults = append(allResults, results...)
	}

	// Build summaries
	return buildResults(allResults, includeAllResults)
}

// buildResults creates the final Results structure.
func buildResults(allResults []PingResult, includeAll bool) Results {
	// Group by provider
	byProvider := make(map[string][]PingResult)
	for _, r := range allResults {
		byProvider[r.ProviderID] = append(byProvider[r.ProviderID], r)
	}

	// Find best per provider
	var summaries []ProviderSummary
	for provID, results := range byProvider {
		// Sort by latency (errors last)
		sort.Slice(results, func(i, j int) bool {
			// Errors go last
			if results[i].HasError() && !results[j].HasError() {
				return false
			}
			if !results[i].HasError() && results[j].HasError() {
				return true
			}
			// Both have errors or both don't - sort by latency
			return results[i].LatencyMs < results[j].LatencyMs
		})

		best := results[0]
		summary := ProviderSummary{
			Provider:   best.Provider,
			ProviderID: provID,
			BestRegion: best.Region,
			RegionName: best.RegionName,
			LatencyMs:  best.LatencyMs,
		}

		if best.HasError() {
			summary.Error = best.Error
		}

		if includeAll {
			summary.AllResults = results
		}

		summaries = append(summaries, summary)
	}

	// Sort summaries by latency (errors last)
	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].Error != "" && summaries[j].Error == "" {
			return false
		}
		if summaries[i].Error == "" && summaries[j].Error != "" {
			return true
		}
		return summaries[i].LatencyMs < summaries[j].LatencyMs
	})

	res := Results{
		Summaries: summaries,
		TestedAt:  time.Now(),
	}

	if includeAll {
		res.AllResults = allResults
	}

	return res
}
