func twoSum(nums []int, target int) []int {
    var sol []int
    for i:=range nums{
        for j:= i+1; j< len(nums);j++{
            // fmt.Println(i,j)
            if (nums[i]+nums[j]==target && i != j){
                sol = append(sol, i)
                sol = append(sol,j)
                return sol
            }   
        }
    }
    return nil
}

