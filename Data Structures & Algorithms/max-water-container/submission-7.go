func maxArea(heights []int) int {
    n:=len(heights)
    i:=0
    j:=n-1
    area:=-100000000000
    for j>i{
        area = max(area, (min(heights[j],heights[i])* (j-i)))
        if heights[j] > heights[i]{
            i++
        }else if heights[j]<heights[i]{
            j--
        }else{
            i++
            j--
        }
    }
	return area
}
