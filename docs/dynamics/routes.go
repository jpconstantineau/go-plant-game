//go:build ignore

// Run go run docs/dynamics/routes.go at the repository root.
package main

import (
	"fmt"
	"github.com/jpconstantineau/go-plant-game/plant"
	"os"
	"strings"
)

func main() {
	var out strings.Builder
	write := func(format string, args ...any) { fmt.Fprintf(&out, format, args...) }
	write("# Production routes by family\n\n[Evidence and design decisions](../research/factory-routes.md) · [Campus dynamics](industrial.md)\n\n")
	write("Generated from the factory recipes by running `go run docs/dynamics/routes.go`. The first two variants are available on commissioning. The third needs engineering. Each column of times follows the same route. Durations are game minutes at full proficiency before delays, setups, automation or rework. Rounded inputs are purchased. Matching variant codes are required throughout. Every output goes through release inspection and staffed shipping.\n\n")
	products := plant.FactoryRoutes()
	tools := map[string]bool{}
	for i, p := range products {
		r := p.Recipe
		if i > 0 && products[i-1].Recipe.Family == r.Family {
			continue
		}
		write("## %s\n\n", r.Family)
		names := []string{}
		for _, q := range products[i:] {
			if q.Recipe.Family != r.Family {
				break
			}
			names = append(names, q.Recipe.Name)
		}
		write("| Station | %s |\n|---|%s\n", strings.Join(names, " | "), strings.Repeat("---:|", len(names)))
		for k, s := range r.Steps {
			tools[s.Tool] = true
			write("| %s |", s.Tool)
			for j := range names {
				step := products[i+j].Recipe.Steps[k]
				if s.Tool != step.Tool {
					panic("split variant diagrams")
				}
				write(" %d |", step.Minutes)
			}
			write("\n")
		}
		write("\n```mermaid\nflowchart TD\n")
		ids := map[string]string{}
		for k, input := range r.Parts {
			ids[input] = fmt.Sprintf("p%d", k)
			write("  p%d([\"%s\"])\n", k, strings.TrimPrefix(input, r.Code+" "))
		}
		for k, s := range r.Steps {
			write("  s%d[\"%s\"]\n", k, s.Tool)
			ids[s.Output] = fmt.Sprintf("s%d", k)
			for _, n := range s.Needs {
				if ids[n] == "" {
					panic(n)
				}
				write("  %s --> s%d\n", ids[n], k)
			}
		}
		write("  %s --> QA[Release inspector] --> Dispatch[Pack and load]\n```\n\n", ids["Passed"])
	}
	fmt.Println(len(products), "products including starter,", len(tools), "production capabilities")
	if err := os.WriteFile("docs/dynamics/routes.md", []byte(strings.TrimSpace(out.String())+"\n"), 0644); err != nil {
		panic(err)
	}
}
