package logger

import "fmt"

var Version string = "1.0"

const (
	Reset   = "\033[0m"  // Resetar a cor
	Red     = "\033[31m" // Vermelho
	Green   = "\033[32m" // Verde
	Yellow  = "\033[33m" // Amarelo
	Blue    = "\033[34m" // Azul
	Magenta = "\033[35m" // Magenta
	Cyan    = "\033[36m" // Ciano
	White   = "\033[37m" // Branco
)

func Log(mess string) {
	fmt.Println("[LOG] " + mess)
}

func LogRed(mess string) {
	fmt.Println(Red + "[LOG] " + mess + Reset)
}
