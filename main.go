package main

import "fmt"

func main() {
	var n int
	var s1, s2 string
	var diffCount int = 0

	fmt.Scan(&n, &s1, &s2)

	fmt.Println(n, s1, s2)

	for i := 0; i < n; i++ {

		if s1[i] != s2[i] {
			diffCount++

		}

	}

	if diffCount/2 == 0 {
		fmt.Print(0)

	} else {
		fmt.Print("NO")
	}

}
