package sample

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
)

type Word struct {
	Word   string
	Sample bool
}

func sample(n, k int) []int {
	if k < 0 || k > n {
		panic("invalid sample size")
	}

	if k == 0 {
		return []int{}
	}

	if k >= n/10 {
		return rand.Perm(n)[:k]
	}

	seen := make(map[int]bool, k)
	result := make([]int, 0, k)

	for len(result) < k {
		x := rand.IntN(n)
		if seen[x] {
			continue
		}

		seen[x] = true
		result = append(result, x)
	}

	return result
}

func New(n, k int, filename string) ([]Word, error) {
	if n < 0 || k < 0 || k > n {
		return nil, fmt.Errorf("require 0 <= k <= n")
	}
	toSample := make(map[int]bool)
	for _, oneSample := range sample(n, k) {
		toSample[oneSample] = true
	}
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	words := make([]Word, n)
	for i := 0; i < n; i++ {
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("%s: requested %d words, found only %d", filename, n, i)
		}
		line := scanner.Text()
		words[i] = Word{
			Word:   line,
			Sample: toSample[i],
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return words, nil

}

func NewExample() []Word {

	return []Word{
		{
			Word:   "frindle",
			Sample: true,
		},
		{
			Word:   "foobar",
			Sample: true,
		},
		{
			Word:   "father",
			Sample: false,
		},
	}
}
