package kata
​
import "strings"
​
func ReverseWords(str string) string {
  arr := strings.Split(str, " ")
  var result []string
  
  for _, str := range arr {
    result = append(result, reverse(str))
  }
  return strings.Join(result, " ")
}
​
func reverse(str string) string {
  
  word := []rune(str)
  for i, j := 0, len(word) - 1; i < j; i, j = i+1, j-1 {
    word[i], word[j] = word[j], word[i]
  }
  return string(word)
}