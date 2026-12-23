//go:build !race

package main

import "time"

// Limite do teste de planilha grande: 2 s a mais, como pede a especificação.
const limiteTempoPlanilha = 2 * time.Second
