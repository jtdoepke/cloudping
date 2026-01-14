package provider

import "fmt"

// AlibabaProvider implements the Provider interface for Alibaba Cloud OSS.
type AlibabaProvider struct{}

// NewAlibabaProvider creates a new Alibaba Cloud provider.
func NewAlibabaProvider() *AlibabaProvider {
	return &AlibabaProvider{}
}

func (p *AlibabaProvider) Name() string          { return "Alibaba Cloud" }
func (p *AlibabaProvider) ID() string            { return "alibaba" }
func (p *AlibabaProvider) SupportsRegions() bool { return true }

func (p *AlibabaProvider) Regions() []Region {
	return []Region{
		// China
		{Code: "cn-hangzhou", Name: "China (Hangzhou)"},
		{Code: "cn-shanghai", Name: "China (Shanghai)"},
		{Code: "cn-beijing", Name: "China (Beijing)"},
		{Code: "cn-shenzhen", Name: "China (Shenzhen)"},
		{Code: "cn-zhangjiakou", Name: "China (Zhangjiakou)"},
		{Code: "cn-huhehaote", Name: "China (Hohhot)"},
		{Code: "cn-chengdu", Name: "China (Chengdu)"},
		{Code: "cn-hongkong", Name: "China (Hong Kong)"},

		// Asia Pacific
		{Code: "ap-southeast-1", Name: "Singapore"},
		{Code: "ap-southeast-2", Name: "Australia (Sydney)"},
		{Code: "ap-southeast-3", Name: "Malaysia (Kuala Lumpur)"},
		{Code: "ap-southeast-5", Name: "Indonesia (Jakarta)"},
		{Code: "ap-northeast-1", Name: "Japan (Tokyo)"},
		{Code: "ap-south-1", Name: "India (Mumbai)"},

		// Europe
		{Code: "eu-central-1", Name: "Germany (Frankfurt)"},
		{Code: "eu-west-1", Name: "UK (London)"},

		// Americas
		{Code: "us-east-1", Name: "US East (Virginia)"},
		{Code: "us-west-1", Name: "US West (Silicon Valley)"},

		// Middle East
		{Code: "me-east-1", Name: "UAE (Dubai)"},
	}
}

func (p *AlibabaProvider) BuildEndpoint(region Region) string {
	return fmt.Sprintf("https://oss-%s.aliyuncs.com/", region.Code)
}
