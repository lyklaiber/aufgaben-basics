package make_unique

import "fmt"

func ExampleMakeUnique() {
	s1 := []string{"a", "b", "a", "c", "b", "a"}
	result := MakeUnique(s1)
	fmt.Println(result)

	// Output: [a b a_2 c b_2 a_3]
}
