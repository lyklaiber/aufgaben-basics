package lists

// Erwartet eine Liste von Zahlen und gibt das Minimum zurück.
// Wenn die Liste leer ist, wird 0 zurückgegeben.
func MinList(nums []int) int {
	// TODO
	if len(nums) == 0 {
		return 0
	}
	i := 0
	currentNumber := nums[0]
	for range len(nums) {
		if currentNumber > nums[i] {
			currentNumber = nums[i]
		}
		i += 1
	}
	return currentNumber
}
