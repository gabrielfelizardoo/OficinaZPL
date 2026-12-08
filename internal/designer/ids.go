package designer

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
)

// Os IDs dos elementos viram atributos na janela do app. Só aceitamos letras, números,
// "_" e "-": um ID vindo de um arquivo importado ou de uma cópia não pode trazer outra coisa.
var validID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// ValidID diz se o ID pode ser usado como está.
func ValidID(id string) bool { return validID.MatchString(id) }

// CleanIDs troca por IDs novos os IDs de elementos que não são válidos ou que se repetem.
// Devolve true se trocou algum.
func (d *Design) CleanIDs() bool {
	seen := make(map[string]bool, len(d.Elements))
	changed := false
	for i := range d.Elements {
		id := d.Elements[i].ID
		if !ValidID(id) || seen[id] {
			for id = freshID(); seen[id]; id = freshID() {
			}
			d.Elements[i].ID = id
			changed = true
		}
		seen[id] = true
	}
	return changed
}

func freshID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "e" + hex.EncodeToString(b)
}
