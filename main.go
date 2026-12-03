package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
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
