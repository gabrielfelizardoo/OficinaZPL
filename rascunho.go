package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/fsx"
)

// limiteRascunho: rascunho maior que isso não é gravado nem lido (ex.: etiqueta com imagens enormes).
const limiteRascunho = 20 << 20

// nomeRascunho fica na pasta de dados, junto das preferências. Não entra na cópia de segurança.
const nomeRascunho = "rascunho.json"

// DesignDraft é a etiqueta em edição no Criador, guardada para não perder o trabalho se o app fechar.
type DesignDraft struct {
	Design  designer.Design `json:"design"`
	ItemID  string          `json:"itemId"`
	Name    string          `json:"name"`
	Tags    string          `json:"tags"`
	LastSeq int             `json:"lastSeq"`
	SavedAt time.Time       `json:"savedAt"`
	Has     bool            `json:"has"`
}

// rascunhoMu põe em fila as gravações e leituras do rascunho (a tela pode chamar várias vezes seguidas).
var rascunhoMu sync.Mutex

func (a *App) caminhoRascunho() string { return filepath.Join(a.store.Dir(), nomeRascunho) }

// SaveDraft grava o rascunho. Etiqueta sem elementos apaga o que havia. Devolve "" se deu certo,
// senão a frase de erro para o usuário.
func (a *App) SaveDraft(d DesignDraft) string {
	rascunhoMu.Lock()
	defer rascunhoMu.Unlock()
	path := a.caminhoRascunho()
	if len(d.Design.Elements) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "não consegui apagar o rascunho: " + fsx.Reason(err)
		}
		return ""
	}
	d.SavedAt = time.Now()
	data, err := json.Marshal(d)
	if err != nil {
		return "não consegui guardar o rascunho"
	}
	if len(data) > limiteRascunho {
		return "o rascunho ficou grande demais (mais de 20 MB): tire das imagens da etiqueta o que não precisa"
	}
	if err := fsx.WriteAtomic(path, data, 0o600); err != nil {
		return "não consegui guardar o rascunho: " + fsx.Reason(err)
	}
	return ""
}

// LoadDraft devolve o rascunho guardado. Se não há, se o arquivo está estragado, grande demais ou
// sem elementos, devolve has = false (e nada quebra).
func (a *App) LoadDraft() DesignDraft {
	rascunhoMu.Lock()
	defer rascunhoMu.Unlock()
	vazio := DesignDraft{Design: designer.Design{Elements: []designer.Element{}}}
	path := a.caminhoRascunho()
	info, err := os.Stat(path)
	if err != nil || info.Size() > limiteRascunho {
		return vazio
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return vazio
	}
	var d DesignDraft
	if err := json.Unmarshal(data, &d); err != nil {
		return vazio
	}
	// mesma regra da biblioteca ao abrir uma etiqueta: IDs de elemento válidos e sem repetição
	d.Design.CleanIDs()
	if len(d.Design.Elements) == 0 {
		return vazio
	}
	d.Has = true
	return d
}

// ClearDraft apaga o rascunho (depois de salvar a etiqueta na biblioteca, por exemplo).
func (a *App) ClearDraft() {
	rascunhoMu.Lock()
	defer rascunhoMu.Unlock()
	_ = os.Remove(a.caminhoRascunho())
}
