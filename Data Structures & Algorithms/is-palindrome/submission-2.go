func isPalindrome(s string) bool {
	s= strings.ReplaceAll(s," ","")
	runes:= []rune(s)
	i:=0
	j:=len(s)-1
	for j>i{
		if !(unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i])) {
			i++
			continue
        }
		if !(unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j])) {
			j--
			continue
		}
		if unicode.ToLower(runes[i]) != unicode.ToLower(runes[j]){
		    return false
		}
		i++
		j--
	}
	return true
}