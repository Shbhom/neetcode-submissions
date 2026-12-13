func hasDuplicate(nums []int) bool {
    n := len(nums)
    if n < 2{
        return false
    }
    dup_map := make(map[int]int)
    for _,val := range nums{
        _,exists:= dup_map[val]
        if !exists{
            dup_map[val]=1
        }else{
            return true
        }
    }
    return false
}
