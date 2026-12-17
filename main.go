// CLI of ARA 1120 Anxiety Companion (Companheiro de Ansiedade).
//
//	bin/ara1120 demo [--json] | analyze exemplo/checkins.json [--json]
//	bin/ara1120 grafico [file.svg] | serve | --version
//
// Not therapy, diagnosis or treatment. In crisis, seek professional
// help or your local emergency services.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const ajuda = `ARA 1120 · Anxiety Companion 1.0.0
A calm wave for anxious days — local and private. Not therapy, diagnosis or treatment.

Usage:
  ./bin/ara1120 demo                           offline demo (fictional check-ins)
  ./bin/ara1120 demo --json                    the same demo as JSON
  ./bin/ara1120 analyze exemplo/checkins.json  analyze check-ins from a JSON file
  ./bin/ara1120 analyze file.json --json       full analysis as JSON
  ./bin/ara1120 grafico                        print assets/grafico.svg
  ./bin/ara1120 grafico out.svg                write the chart to out.svg
  ./bin/ara1120 serve                          companion page at http://127.0.0.1:11200/
  ./bin/ara1120 --version                      version

Input JSON: an array of check-ins, or {"checkins":[...]}. Each check-in:
  date (YYYY-MM-DD), anxiety (0-10), sleepHours (0-24), optional
  triggers (work, health, money, social, news, poor_sleep, none) and
  coping (breathing, walk, talk, journal, rest, none).
In crisis, seek professional help or your local emergency services.
`

// ParseCheckins accepts a JSON array or {"checkins":[...]}.
func ParseCheckins(body []byte) ([]Checkin, error) {
	var arr []Checkin
	if err := json.Unmarshal(body, &arr); err == nil {
		return arr, nil
	}
	var wrapped struct {
		Checkins []Checkin `json:"checkins"`
	}
	if err := json.Unmarshal(body, &wrapped); err != nil {
		return nil, fmt.Errorf("request body must be valid JSON: %v", err)
	}
	if wrapped.Checkins == nil {
		return nil, fmt.Errorf("expected an array of check-ins or {\"checkins\":[...]}")
	}
	return wrapped.Checkins, nil
}

func main() {
	args := os.Args[1:]
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	jsonOut := false
	file := ""
	for _, a := range args[1:] {
		if a == "--json" {
			jsonOut = true
		} else if !strings.HasPrefix(a, "--") && file == "" {
			file = a
		}
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	switch cmd {
	case "--version", "-v", "version":
		fmt.Println("ara1120", Versao)
	case "help", "--help", "-h":
		fmt.Print(ajuda)
	case "demo":
		a := Demo()
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(a)
		} else {
			fmt.Print(Report(a, "demo (fictional check-ins)"))
		}
	case "analyze":
		if file == "" {
			fmt.Fprintln(os.Stderr, "usage: ara1120 analyze <checkins.json> [--json]")
			os.Exit(2)
		}
		body, err := os.ReadFile(file)
		if err != nil {
			fail(err)
		}
		checkins, err := ParseCheckins(body)
		if err != nil {
			fail(err)
		}
		a, err := Analyze(checkins)
		if err != nil {
			fail(err)
		}
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(a)
		} else {
			fmt.Print(Report(a, "analysis of "+file))
		}
	case "grafico":
		svg := Grafico()
		if file != "" {
			if err := os.WriteFile(file, []byte(svg), 0o644); err != nil {
				fail(err)
			}
			fmt.Println("wrote", file)
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := Serve(Porta); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s", cmd, ajuda)
		os.Exit(2)
	}
}
