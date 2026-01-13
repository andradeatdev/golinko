package storage

import (
	"net/url"
)

// Storer define a abstração para armazenar informações sobre o crawl.
type Storer interface {
	// StorePage armazena informações sobre uma página visitada.
	StorePage(pageURL *url.URL, status string) error

	// StoreLink armazena que uma página de origem linka para uma página de destino.
	StoreLink(sourceURL *url.URL, targetURL *url.URL) error
}
