package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

/*
   昇順、降順は、以下のように、配列の index 番号を、その回のループ番号
   で、右シフト >> して確認してみると良い。
e.g.   
% sh -xc "numtrans `perl -E 'say 1 << 3'`"
+ numtrans 8
input: 8

                               8
                             010
                             0x8
                            1000
                         0.0.0.8
 */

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
	var nums []int
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("input is invalid")
		}
		nums = append(nums, num)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading standard input:", err)
	}
	return nums, nil
}

func main() {
	nums, err := ReadIns()
	if err != nil {
		return
	}
	//fmt.Println(nums);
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
