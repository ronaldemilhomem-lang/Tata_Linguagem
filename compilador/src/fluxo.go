package main

import "fmt"

// A protection records exits that cross its lexical boundary. The generated
// label leaves C++ scopes before user cleanup, so RAII destruction runs first.
type Protection struct {
	Parent                  *Protection
	State, Label, Slot, Ret string
	Actions                 []string
	HasReturn               bool
}
type Target struct {
	Protection       *Protection
	FinalScope, Code string
}

func routeExit(e *Env, target Target, value string, t Tok) string {
	if e.FinalScope != target.FinalScope {
		err(t, "TATA-E0804", "fluxo", "Controle não pode sair de finalmente")
	}
	return route(e.Protection, target, value)
}
func route(p *Protection, target Target, value string) string {
	if p == target.Protection {
		if value != "" {
			return "return " + value + ";"
		}
		return target.Code
	}
	if p == nil {
		panic("destino de controle fora da cadeia lexical")
	}
	store, next := "", ""
	if value != "" {
		p.HasReturn = true
		store = p.Slot + ".emplace(" + value + ");"
		next = "std::move(*" + p.Slot + ")"
	}
	action := route(p.Parent, target, next)
	p.Actions = append(p.Actions, action)
	return store + fmt.Sprintf("%s=%d;goto %s;", p.State, len(p.Actions), p.Label)
}
