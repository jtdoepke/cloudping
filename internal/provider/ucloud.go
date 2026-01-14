package provider

import "fmt"

// UCloudProvider implements the Provider interface for UCloud US3.
type UCloudProvider struct{}

// NewUCloudProvider creates a new UCloud provider.
func NewUCloudProvider() *UCloudProvider {
	return &UCloudProvider{}
}

func (p *UCloudProvider) Name() string          { return "UCloud" }
func (p *UCloudProvider) ID() string            { return "ucloud" }
func (p *UCloudProvider) SupportsRegions() bool { return true }

func (p *UCloudProvider) Regions() []Region {
	return []Region{
		// China
		{Code: "cn-bj2", Name: "North China (Beijing)"},
		{Code: "cn-sh2", Name: "East China (Shanghai)"},
		{Code: "cn-gd", Name: "South China (Guangzhou)"},

		// Asia Pacific
		{Code: "hk", Name: "Hong Kong"},
		{Code: "tw-tp", Name: "Taiwan (Taipei)"},
		{Code: "sg", Name: "Singapore"},
		{Code: "idn-jakarta", Name: "Indonesia (Jakarta)"},
		{Code: "th-bkk", Name: "Thailand (Bangkok)"},
		{Code: "vn-sng", Name: "Vietnam (Ho Chi Minh)"},
		{Code: "kr-seoul", Name: "Korea (Seoul)"},
		{Code: "jpn-tky", Name: "Japan (Tokyo)"},

		// Americas
		{Code: "us-ca", Name: "US West (Los Angeles)"},
		{Code: "us-ws", Name: "US East (Washington)"},
		{Code: "bra-saopaulo", Name: "Brazil (Sao Paulo)"},

		// Europe
		{Code: "ge-fra", Name: "Germany (Frankfurt)"},
		{Code: "uk-london", Name: "UK (London)"},

		// Middle East & Africa
		{Code: "afr-nigeria", Name: "Africa (Lagos)"},
		{Code: "uae-dubai", Name: "UAE (Dubai)"},
	}
}

func (p *UCloudProvider) BuildEndpoint(region Region) string {
	return fmt.Sprintf("https://%s.ufileos.com/", region.Code)
}
