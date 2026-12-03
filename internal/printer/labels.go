package printer

import "github.com/gabrielfelizardoo/oficinazpl/internal/graphic"

// LabelJob imprime etiquetas já desenhadas pelo driver normal da impressora (sem ZPL/TSPL),
// uma página por etiqueta, no tamanho da etiqueta.
//
// Etiquetas iguais têm a mesma chave: se Has(chave) for verdadeiro, chame Add(chave, nil)
// e a etiqueta já desenhada é reaproveitada (sem desenhar de novo).
type LabelJob interface {
	Has(key string) bool
	Add(key string, m *graphic.Mono) error
	Close() error // envia para a impressora
	Abort()       // desiste sem imprimir
}

// Quantas etiquetas diferentes ficam guardadas para reaproveitar (cerca de 15 KB cada uma 10x15).
const maxCachedLabels = 300

type labelCache struct{ m map[string]graphic.Mono }

func (c *labelCache) get(key string) (graphic.Mono, bool) {
	if key == "" || c.m == nil {
		return graphic.Mono{}, false
	}
	v, ok := c.m[key]
	return v, ok
}

func (c *labelCache) put(key string, v graphic.Mono) {
	if key == "" {
		return
	}
	if c.m == nil {
		c.m = map[string]graphic.Mono{}
	}
	if len(c.m) < maxCachedLabels {
		c.m[key] = v
	}
}
