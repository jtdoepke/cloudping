package provider

// Registry holds all available providers.
type Registry struct {
	providers map[string]Provider
	order     []string // Maintains insertion order for consistent output
}

// NewRegistry creates a new empty provider registry.
func NewRegistry() *Registry {
	return &Registry{
		providers: make(map[string]Provider),
		order:     make([]string, 0),
	}
}

// Register adds a provider to the registry.
func (r *Registry) Register(p Provider) {
	id := p.ID()
	if _, exists := r.providers[id]; !exists {
		r.order = append(r.order, id)
	}
	r.providers[id] = p
}

// Get retrieves a provider by ID.
func (r *Registry) Get(id string) (Provider, bool) {
	p, ok := r.providers[id]
	return p, ok
}

// All returns all registered providers in insertion order.
func (r *Registry) All() []Provider {
	result := make([]Provider, 0, len(r.order))
	for _, id := range r.order {
		result = append(result, r.providers[id])
	}
	return result
}

// IDs returns all provider IDs in insertion order.
func (r *Registry) IDs() []string {
	return r.order
}

// Len returns the number of registered providers.
func (r *Registry) Len() int {
	return len(r.providers)
}

// DefaultRegistry creates a registry with all built-in providers.
func DefaultRegistry() *Registry {
	r := NewRegistry()

	// Cloud providers (in order of global popularity)
	r.Register(NewAWSProvider())
	r.Register(NewAlibabaProvider())
	r.Register(NewTencentProvider())
	r.Register(NewHuaweiProvider())
	r.Register(NewBaiduProvider())
	r.Register(NewQiniuProvider())
	r.Register(NewUCloudProvider())
	r.Register(NewKingsoftProvider())

	// CDN providers
	r.Register(NewFastlyProvider())
	r.Register(NewGCPProvider())

	return r
}

// FilteredRegistry creates a new registry with only the specified provider IDs.
func FilteredRegistry(source *Registry, ids []string) *Registry {
	filtered := NewRegistry()
	for _, id := range ids {
		if p, ok := source.Get(id); ok {
			filtered.Register(p)
		}
	}
	return filtered
}
