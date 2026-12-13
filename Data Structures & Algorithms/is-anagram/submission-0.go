func isAnagram(s string, t string) bool {
    if len (s) != len(t){
        return false
    }

    //considering both have same length
    char_map_1 := make(map[string]int)
    char_map_2 := make(map[string]int)

    for i := range len(s) {
        _,exists:= char_map_1[fmt.Sprintf("%d",s[i])]
        if exists{
            char_map_1[fmt.Sprintf("%d",s[i])]+=1
        }else{
            char_map_1[fmt.Sprintf("%d",s[i])]=1
        }
         _,exists= char_map_2[fmt.Sprintf("%d",t[i])]
        if exists{
            char_map_2[fmt.Sprintf("%d",t[i])]+=1
        }else{
            char_map_2[fmt.Sprintf("%d",t[i])]=1
        }
    }
    
      for k,v1 := range char_map_1{
        v2, exists := char_map_2[k]
        if exists{
            if v2!=v1{
                return false
            }
        } else{
            return false
        }
    }


    return true
}
