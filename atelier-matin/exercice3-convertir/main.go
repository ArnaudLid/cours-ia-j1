package main

import (
	"fmt"
	"sort"
)

func moyenne(notes []float64) (float64, bool) {
	if len(notes) == 0 {
		return 0, false
	}
	somme := 0.0
	for _, n := range notes {
		somme += n
	}
	return somme / float64(len(notes)), true
}

func main() {
	notes := map[string][]float64{"Alice": {12, 15, 9}, "Bob": {8, 11}, "Chloé": {}, "David": {0}}
	noms := make([]string, 0, len(notes))
	for nom := range notes {
		noms = append(noms, nom)
	}
	sort.Strings(noms)
	for _, nom := range noms {
		if m, ok := moyenne(notes[nom]); ok {
			fmt.Printf("%s : %.2f\n", nom, m)
		} else {
			fmt.Printf("%s : pas de note\n", nom)
		}
	}
}
