package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printReport(r Report) {
	for _, m := range r.Metrics {
		fmt.Println(m.K, m.V)
	}
	for _, row := range r.Rows {
		fmt.Println(row.K, row.V)
	}
}

func main() {
	args := []string{}
	skip := false
	for _, x := range os.Args[1:] {
		if skip {
			skip = false
			continue
		}
		if x == "--lang" {
			skip = true
			continue
		}
		args = append(args, x)
	}
	if len(args) == 0 {
		fmt.Println("usage: ara1768 <demo|lab <file.json>|grafico [out.svg]|serve|--version>")
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1768 1.0.0")
	case "demo":
		printReport(analyze(demoInput()))
	case "lab":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1768 lab <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		in := demoInput()
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReport(analyze(in))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", args[0])
		os.Exit(1)
	}
}
