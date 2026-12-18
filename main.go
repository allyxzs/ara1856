package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := []string{}
	skip := false
	for _, arg := range os.Args[1:] {
		if skip {
			skip = false
			continue
		}
		if arg == "--lang" {
			skip = true
			continue
		}
		args = append(args, arg)
	}
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "ARA 1856 Pet Travel Planner\nusage: ara1856 demo | plan <file.json> | grafico [path] | serve | --version\n")
		os.Exit(2)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1856 1.0.0")
	case "demo":
		out, _ := json.Marshal(plan(demoInput()))
		fmt.Println(string(out))
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: plan <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out, _ := json.Marshal(plan(in))
		fmt.Println(string(out))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		os.Exit(2)
	}
}
