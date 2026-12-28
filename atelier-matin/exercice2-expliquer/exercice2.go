package exercice2

func f(m map[string]string) map[string][]string {
	r := make(map[string][]string)
	for k, v := range m {
		r[v] = append(r[v], k)
	}
	return r
}
