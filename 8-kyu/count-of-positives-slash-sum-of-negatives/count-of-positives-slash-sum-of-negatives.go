package kata
​
func CountPositivesSumNegatives(numbers []int) []int {
  res := make([]int, 2)
  
  for _, num := range numbers {
    
    if num > 0 {
      res[0]++
    } else {
      res[1] += num
    }
    
  }
  
  return res
}
​