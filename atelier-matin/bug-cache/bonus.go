package bugcache

// AjouterBonus renvoie les notes augmentées du bonus.
func AjouterBonus(notes []int, bonus int) []int {
	resultat := notes
	for i := range resultat {
		resultat[i] += bonus
	}
	return resultat
}
