func twoSum(nums []int, target int) []int {
    hashMap := make(map[int]int)
   
   for i, num := range nums {
    hashMap[num] = i
   }

    for i, n := range nums {
        diff := target - n
        if j, found := hashMap[diff]; found && j != i {
            return []int{i, j}
        }
    }
    return []int{}

}
