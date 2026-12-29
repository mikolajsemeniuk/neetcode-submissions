type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var b strings.Builder
	for _, v := range strs {
		b.WriteString(strconv.Itoa(len(v)))
		b.WriteByte('#')
		b.WriteString(v)
	}
	
	return b.String()
}

func (s *Solution) Decode(encoded string) []string {
	var out []string
	for i := 0; i < len(encoded); {
		j := i
		for encoded[j] != '#' {
			j++
		}

		n, _ := strconv.Atoi(encoded[i:j])
		i = j + 1

		out = append(out, encoded[i:i + n])
		i += n
	}

	return out
}
