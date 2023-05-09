package piscine

//import "fmt"

func recursiveFactorial(index int) int {
    if index == 1 {
        return 1
    }
    if index > 1 {
        return index * recursiveFactorial(index-1)
    }
    return 0
}

//func main() {
  //  result := recursiveFactorial(4)
    //fmt.Println(result)
//}

