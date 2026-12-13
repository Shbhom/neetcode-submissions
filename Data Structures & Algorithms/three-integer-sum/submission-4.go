func threeSum(nums []int) [][]int{
    n:= len(nums)
    sort.Ints(nums)
    result:= make([][]int,0,n)
    k:=0
    i:=0
    j:=0
    for k=0;k<n-2;k++{
        if k>0 && nums[k]==nums[k-1]{
            continue
        }
        i=k+1
        j=n-1
        for j>i{
            sum := nums[j]+nums[i]
            target := -1 * nums[k]
            if sum == target{
                result= append(result,[]int{nums[i],nums[j],nums[k]})
				for i>j && nums[i]==nums[i+1]{
                	i++
            	}
            	for j>i && nums[j]==nums[j-1]{
                	j--
            	}
                i++
                j--
            }else if sum > target{
                j--
            }else{
                i++
            }
        }
    }
    return result
}