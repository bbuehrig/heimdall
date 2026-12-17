package skald

import (
	"strings"
	"time"
)

// nextArticleSKU returns the next SKU from the product or service number series.
func (s *Service) nextArticleSKU(kind string) (string, error) {
	year := time.Now().Year()
	return s.store.allocateArticleSKU(kind, year)
}

// ensureArticleSKUs assigns series SKUs to any article missing a SKU.
func (s *Service) ensureArticleSKUs(list []Article) ([]Article, error) {
	for i := range list {
		if strings.TrimSpace(list[i].SKU) != "" {
			continue
		}
		sku, err := s.nextArticleSKU(list[i].Kind)
		if err != nil {
			return list, err
		}
		list[i].SKU = sku
		list[i].UpdatedAt = time.Now().UTC()
		if err := s.store.SaveArticle(list[i]); err != nil {
			return list, err
		}
	}
	return list, nil
}
