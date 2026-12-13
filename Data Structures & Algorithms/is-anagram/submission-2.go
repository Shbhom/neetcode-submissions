func isAnagram(s string, t string) bool {
	if len(s)!=len(t){
		return false
	}
	m := make(map[rune]int)
	q := make(map[rune]int)

	// //fill the map with the number of times a 
	for _, c := range s{
		m[c]+=1
	}

	for _, c := range t{
		q[c]+=1
	}

	if len(q)!=len(m){
		return false
	}

	for k,v1:= range m{
		if v2,ok := q[k];!ok||v1!= v2{
			return false
		}
	}
	return true
}
