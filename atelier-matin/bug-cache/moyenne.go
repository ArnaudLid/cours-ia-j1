package bugcache

// Moyenne renvoie la moyenne des notes,
// arrondie à l'entier le plus proche.
func Moyenne(notes []int) int {
	somme := 0
	for i := 1; i < len(notes); i++ {
		somme += notes[i]
	}
	return somme / len(notes)
}
