func longestCommonPrefix(strs []string) string {
    var sol string
    for i:= range len(strs[0]){
        for _,st:= range strs{
			if (i == len(st)) || (string(st[i])!=string(strs[0][i])){
				return sol
			}
        }
        sol += string(strs[0][i])
        fmt.Println("after j's iteration", sol)
    }
    return sol
}
