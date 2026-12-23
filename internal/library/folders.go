package library

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
)

// Pastas: cada etiqueta pode ficar numa pasta, com subpastas separadas por "/"
// (ex.: "Produtos/Motos"). As pastas criadas ficam guardadas mesmo vazias.

// CleanFolder arruma o caminho de uma pasta: tira espaços e partes vazias.
func CleanFolder(p string) string {
	var parts []string
	for _, s := range strings.Split(p, "/") {
		if s = strings.TrimSpace(s); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "/")
}

func parseFolders(data []byte) []string {
	var f fileFormat
	if json.Unmarshal(data, &f) != nil {
		return nil
	}
	return f.Folders
}

// inside diz se path é a pasta folder ou está dentro dela.
func inside(path, folder string) bool {
	return path == folder || strings.HasPrefix(path, folder+"/")
}

// addFolderLocked registra a pasta e as de cima dela.
func (l *Library) addFolderLocked(p string) {
	parts := strings.Split(p, "/")
	for i := range parts {
		sub := strings.Join(parts[:i+1], "/")
		found := false
		for _, f := range l.folders {
			if f == sub {
				found = true
				break
			}
		}
		if !found {
			l.folders = append(l.folders, sub)
		}
	}
}

// Folders devolve todas as pastas (criadas ou usadas por etiquetas), em ordem.
func (l *Library) Folders() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, it := range l.items {
		if it.Folder != "" {
			l.addFolderLocked(it.Folder)
		}
	}
	out := append([]string{}, l.folders...)
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

func validName(name string) error {
	switch {
	case name == "":
		return errors.New("dê um nome para a pasta")
	case strings.Contains(name, "/"):
		return errors.New("o nome da pasta não pode ter “/”")
	case len([]rune(name)) > 60:
		return errors.New("o nome da pasta é comprido demais")
	}
	return nil
}

// CreateFolder cria a pasta name dentro de parent ("" = no começo) e devolve o caminho.
func (l *Library) CreateFolder(parent, name string) (string, error) {
	name = strings.TrimSpace(name)
	if err := validName(name); err != nil {
		return "", err
	}
	p := CleanFolder(parent + "/" + name)
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, f := range l.folders {
		if strings.EqualFold(f, p) {
			return "", errors.New("já existe uma pasta com esse nome aqui")
		}
	}
	items, folders := l.copiaLocked()
	l.addFolderLocked(p)
	return p, l.gravaOuDesfazLocked(items, folders)
}

// RenameFolder troca o nome da pasta (a última parte do caminho); subpastas e etiquetas vão junto.
func (l *Library) RenameFolder(path, name string) (string, error) {
	path = CleanFolder(path)
	name = strings.TrimSpace(name)
	if path == "" {
		return "", errors.New("pasta não encontrada")
	}
	if err := validName(name); err != nil {
		return "", err
	}
	parent := ""
	if i := strings.LastIndex(path, "/"); i >= 0 {
		parent = path[:i]
	}
	np := CleanFolder(parent + "/" + name)
	if np == path {
		return np, nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, f := range l.folders {
		if strings.EqualFold(f, np) && !strings.EqualFold(f, path) {
			return "", errors.New("já existe uma pasta com esse nome aqui")
		}
	}
	move := func(p string) string { return np + strings.TrimPrefix(p, path) }
	items, folders := l.copiaLocked()
	for i, f := range l.folders {
		if inside(f, path) {
			l.folders[i] = move(f)
		}
	}
	for i := range l.items {
		if inside(l.items[i].Folder, path) {
			l.items[i].Folder = move(l.items[i].Folder)
		}
	}
	l.addFolderLocked(np)
	return np, l.gravaOuDesfazLocked(items, folders)
}

// DeleteFolder apaga a pasta e as subpastas. As etiquetas não são apagadas:
// vão para a pasta de cima (ou ficam sem pasta).
func (l *Library) DeleteFolder(path string) (int, error) {
	path = CleanFolder(path)
	if path == "" {
		return 0, errors.New("pasta não encontrada")
	}
	parent := ""
	if i := strings.LastIndex(path, "/"); i >= 0 {
		parent = path[:i]
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	items, folders := l.copiaLocked()
	keep := l.folders[:0:0]
	for _, f := range l.folders {
		if !inside(f, path) {
			keep = append(keep, f)
		}
	}
	l.folders = keep
	moved := 0
	for i := range l.items {
		if inside(l.items[i].Folder, path) {
			l.items[i].Folder = parent
			moved++
		}
	}
	return moved, l.gravaOuDesfazLocked(items, folders)
}

// MoveItems põe as etiquetas na pasta ("" = sem pasta).
func (l *Library) MoveItems(ids []string, folder string) error {
	folder = CleanFolder(folder)
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for i := range l.items {
		if want[l.items[i].ID] {
			n++
		}
	}
	if n == 0 {
		return errors.New("etiqueta não encontrada")
	}
	items, folders := l.copiaLocked()
	for i := range l.items {
		if want[l.items[i].ID] {
			l.items[i].Folder = folder
		}
	}
	if folder != "" {
		l.addFolderLocked(folder)
	}
	return l.gravaOuDesfazLocked(items, folders)
}
