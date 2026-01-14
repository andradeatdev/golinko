package filter

import (
	"net/url"
	"slices"
)

type CompositeFilter struct {
	filters []Filter
}

type Filter interface {
	Allow(link *url.URL) bool
}

type HostFilter struct {
	allowedHost string
}

type PathFilter struct {
	disallowedPaths []string
}

type NullFilter struct{}

func NewCompositeFilter(filters ...Filter) *CompositeFilter {
	return &CompositeFilter{
		filters: filters,
	}
}

func (c *CompositeFilter) Allow(link *url.URL) bool {
	for _, f := range c.filters {
		if !f.Allow(link) {
			return false
		}
	}
	return true
}

func NewHostFilter(allowedHost string) *HostFilter {
	return &HostFilter{allowedHost: allowedHost}
}

func NewPathFilter(disallowedPaths []string) *PathFilter {
	return &PathFilter{disallowedPaths: disallowedPaths}
}

func NewNullFilter() *NullFilter {
	return &NullFilter{}
}

func (f *HostFilter) Allow(link *url.URL) bool {
	return link.Host == f.allowedHost
}

func (f *PathFilter) Allow(link *url.URL) bool {
	return !slices.Contains(f.disallowedPaths, link.Path)
}

func (f *NullFilter) Allow(link *url.URL) bool {
	return true
}
