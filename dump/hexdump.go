package main

// viewString returns a printable version of a byte slice
func viewString(b []byte) string {
	r := []rune(string(b))

	for i := range r {
		if r[i] < 32 || r[i] > 126 {
			r[i] = '.'
		}
	}
	return string(r)
}
