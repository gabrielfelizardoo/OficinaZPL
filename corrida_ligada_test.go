//go:build race

package main

import "time"

// Com o detector de corrida o código roda uns dez vezes mais devagar: o limite de tempo cresce junto.
const limiteTempoPlanilha = 30 * time.Second
