func hasDuplicate(nums []int) bool {
    m := make(map[int]int)

	for _, n:= range nums{

		_, exists:= m[n]
		if exists{
			return true
		}else{
			m[n]=1
		}
	}
	return false
}
