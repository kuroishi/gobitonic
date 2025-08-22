package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func kernel(nums []int, p int, q int) {
	d := 1 << (p - q)
	for i := 0; i < len(nums); i++ {
		up := ((i >> p) & 2) == 0
		if (i & d) == 0 && (nums[i] > nums[i | d]) == up {
			t := nums[i]
			nums[i] = nums[i | d];
			nums[i | d] = t;
		}
	}
}

func ReadIns() ([]int, error) {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	strNums := strings.Fields(input)
	var nums []int
	for _, str := range strNums {
		num, err := strconv.Atoi(str)
		if err != nil {
			return nil, fmt.Errorf("input is invalid")
		}
		nums = append(nums, num)
	}
	return nums, nil
}

func main() {
	nums, err := ReadIns()
	if err != nil {
		return
	}
	fmt.Println(nums);
	for i := 0; i < int(math.Log2(float64(len(nums)))); i++ {
		for j := 0; j <= i; j ++ {
			kernel(nums, i, j)
		}
	}
	//fmt.Println(nums)
	for _, n := range nums {
		fmt.Printf("%d\n", n)
	}
}
