package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"github.com/gabrielfelizardoo/oficinazpl/internal/update"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Modos sem janela usados pelo teste de atualização (tools/teste-atualizacao.sh). Só
	// existem nas compilações de teste; nas publicadas, esses argumentos não fazem nada.
	if testBuild() && len(os.Args) >= 4 && os.Args[1] == "--autoteste-atualizacao" {
		os.Exit(selfTestUpdate(os.Args[2], os.Args[3]))
	}
	if testBuild() && len(os.Args) >= 3 && os.Args[1] == "--autoteste-confirmar" {
		update.WaitForPrevious()
		_ = os.WriteFile(os.Args[2], []byte(Version), 0o644)
		os.Exit(0)
	}
	// Aberto por uma atualização: espera a versão anterior fechar e limpa o que sobrou.
	update.WaitForPrevious()
	update.Cleanup(updateCacheDir())

	app := NewApp()

	// Arquivos passados ao abrir o app ("Abrir com" no Windows e no Linux).
	if len(os.Args) > 1 {
		app.OpenFromOS(os.Args[1:])
	}

	err := wails.Run(&options.App{
		Title:     "OficinaZPL",
		Width:     1200,
		Height:    780,
		MinWidth:  940,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 246, G: 247, B: 249, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		// Abrir um arquivo com o app já aberto manda o arquivo para a mesma janela.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "io.github.oficinazpl",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				app.OpenFromOS(data.Args)
			},
		},
		Mac: &mac.Options{
			OnFileOpen: func(path string) { app.OpenFromOS([]string{path}) },
			About: &mac.AboutInfo{
				Title:   "OficinaZPL",
				Message: "Ferramenta aberta para visualizar, organizar e imprimir etiquetas ZPL.",
			},
		},
		Linux: &linux.Options{
			ProgramName: "OficinaZPL",
		},
	})
	if err != nil {
		println("Erro:", err.Error())
	}
}
