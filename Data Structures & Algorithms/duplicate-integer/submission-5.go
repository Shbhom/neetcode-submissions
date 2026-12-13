func hasDuplicate(nums []int) bool {
    n:= len(nums)
    if n < 2{
        return false
    }
    dup_map := make(map[int]int)
    for _,val := range nums{
        if _,exists:= dup_map[val]; exists{
        return true
        }
        dup_map[val] = 1 
    }
    return false
}
