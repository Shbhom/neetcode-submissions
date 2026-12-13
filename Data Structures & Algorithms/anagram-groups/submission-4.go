
func groupAnagrams(strs []string) [][]string {
	out := make([][]string,0)
	seen := make(map[[26]int][]string)


	for i:= 0;i<len(strs);i++{
		arr:= [26]int{}
		for _, s := range strs[i]{
			arr[int(s) - 'a']+=1
		}
		v,exists:= seen[arr]
		if exists{
			v = append(v,strs[i])
			seen[arr]=v
		}else{
			seen[arr]=[]string{strs[i]}
		}
	}

	for _,v := range seen{
		out = append(out, v)
	}

	return out
}
