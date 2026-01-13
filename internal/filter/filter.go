package filter

import (
	"net/url"
	"slices"
)

// CompositeFilter é uma implementação de Filter que combina múltiplos filtros.
// Um link só é permitido se passar por TODOS os filtros contidos neste CompositeFilter.
type CompositeFilter struct {
	filters []Filter
}

// Filter define a abstração para permitir ou negar um link.
// Tipos que implementam esta interface fornecem lógica para decidir
// se um determinado *url.URL deve ser processado pelo Crawler.
type Filter interface {
	// Allow retorna true se o link for permitido, ou false caso contrário.
	Allow(link *url.URL) bool
}

// HostFilter é uma implementação de Filter que permite apenas links
// cujo host corresponda a um host predefinido.
type HostFilter struct {
	allowedHost string
}

// PathFilter é uma implementação de Filter que nega links cujos paths
// correspondem exatamente a uma das rotas na lista de rotas proibidas.
type PathFilter struct {
	disallowedPaths []string
}

// NullFilter é uma implementação de Filter que permite todas as URLs.
// Ele serve como um filtro "no-op" (sem operação) quando nenhuma filtragem específica é desejada.
type NullFilter struct{}

// NewCompositeFilter cria um CompositeFilter a partir de uma lista de outros Filters.
// Um link deve passar por TODOS os Filters fornecidos para ser considerado permitido.
func NewCompositeFilter(filters ...Filter) *CompositeFilter {
	return &CompositeFilter{
		filters: filters,
	}
}

// Allow implementa a interface Filter para CompositeFilter.
// Retorna true se todos os filtros internos permitirem o link, caso contrário, retorna false.
// A verificação é em curto-circuito: se um filtro interno negar, o restante não é avaliado.
func (c *CompositeFilter) Allow(link *url.URL) bool {
	for _, f := range c.filters {
		if !f.Allow(link) {
			return false
		}
	}
	return true
}

// NewHostFilter cria um HostFilter que permite links apenas do allowedHost.
func NewHostFilter(allowedHost string) *HostFilter {
	return &HostFilter{allowedHost: allowedHost}
}

// Allow implementa a interface Filter para HostFilter.
// Retorna true se o host do link for igual ao allowedHost, caso contrário, retorna false.
func (f *HostFilter) Allow(link *url.URL) bool {
	return link.Host == f.allowedHost
}

// NewPathFilter cria um PathFilter que negará links cujas rotas
// estão contidas na lista de disallowedPaths.
func NewPathFilter(disallowedPaths []string) *PathFilter {
	return &PathFilter{disallowedPaths: disallowedPaths}
}

// Allow implementa a interface Filter para PathFilter.
// Retorna false se o path do link estiver na lista de rotas proibidas,
// caso contrário, retorna true.
func (f *PathFilter) Allow(link *url.URL) bool {
	return !slices.Contains(f.disallowedPaths, link.Path)
}

// Allow implementa a interface Filter para NullFilter.
// Sempre retorna true, permitindo qualquer link.
func (f *NullFilter) Allow(link *url.URL) bool {
	return true
}
