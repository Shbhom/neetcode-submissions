import ("maps")

func groupAnagrams(strs []string) [][]string {
	out := make([][]string,0)
	seen := make(map[string]int)


	for idx, str:= range strs{
		 _,exists := seen[str]
		 if exists{
			continue
		}else{
			seen[str]=1
		}
		m := make(map[rune]int)
		for _, c:= range str{
			m[c]+=1
		}
		subArr:= []string{str}
		for j:= idx +1; j< len(strs);j++{
			if len(str) != len(strs[j]){
				continue
			}
			n := make(map[rune]int)
			for _, b:= range strs[j]{
				_,exists:= m[b]
				if !exists{
					break
				}else{
					n[b]+=1
				}
			}
			if maps.Equal(m,n){
				subArr = append(subArr, strs[j])
				seen[strs[j]]=1
			}
		}
		out = append(out, subArr)
	}
	return out
}
