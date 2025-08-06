package main

func fibonacci(position int) int {
	seq := []int{0,1}

	for len(seq) <= position {
		seq = append(seq, seq[len(seq) -1] + seq[len(seq) -2])
	}
	// for i := 0; i < len(seq); i++ {
	// 	print(strconv.Itoa(seq[i]) + " ")
	// }
	// println()

	return seq[len(seq)-1]
}