package main

// 3214

var nums = []int{3, 5, 2, 5, 2, 34, 34, 23, 32, 52, 12, 3, 3214, 352, 532, 53, 51, 1, 55125, 115}

func deletevalue(a int) ([]int, error) {

	var updatedSlice []int
	for i, v := range nums {

		if a == v {
			updatedSlice = append(nums[:i], nums[i+1:]...)
		}

	}

	return updatedSlice, nil
}

// func main() {
// 	fmt.Println(deletevalue(3214))
// }
