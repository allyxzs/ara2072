
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printResult(r Resultado) {
	fmt.Printf("score %.1f\n%s\n", r.Score, r.Headline)
	for _, l := range r.Lines {
		fmt.Println("-", l)
	}
	for _, l := range r.Limits {
		fmt.Println("!", l)
	}
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--lang" {
			lang = args[i+1]
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara2072 1.0.0")
	case "demo":
		fmt.Println("ARA 2072 — Neural Prosthetics Notebook (demo, 2026-12-18)")
		printResult(Demo(lang))
	case "notebook":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara2072 notebook exemplo/sessoes.json")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req notebookReq
		if err := json.Unmarshal(data, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if req.Lang != "" {
			lang = req.Lang
		}
		printResult(Notebook(req.Sessions, lang))
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("grafico em", path)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comandos: demo | notebook <json> | grafico [path] | serve | --version")
		os.Exit(1)
	}
}
