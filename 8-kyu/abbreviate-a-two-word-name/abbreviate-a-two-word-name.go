package kata
​
import "strings"
​
func AbbrevName(name string) string{
  arr := strings.Split(name, " ")
  
  return strings.ToUpper(string(arr[0][0])) + "." + strings.ToUpper(string(arr[1][0]))
}