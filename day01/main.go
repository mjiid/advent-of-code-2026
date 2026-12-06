package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Pair[A, B int] struct {
	First  A
	Second B
}

type MinHeap []Pair[int, int]

func (h MinHeap) Len() int {
	return len(h)
}

func (h MinHeap) Less(i, j int) bool {
	return h[i].Second < h[j].Second
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(Pair[int, int]))
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

type MaxHeap struct {
	MinHeap
}

func (h MaxHeap) Less(i, j int) bool {
	return h.MinHeap[i].Second > h.MinHeap[j].Second
}

func readFreq() map[int]int {
	scanner := bufio.NewScanner(os.Stdin)
	freq := make(map[int]int)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		freq[num]++
	}
	return freq
}

func toPairs(freq map[int]int) MinHeap {
	h := MinHeap{}
	for k, v := range freq {
		h.Push(Pair[int, int]{First: k, Second: v})
	}
	return h
}

func top3(h heap.Interface) int {
	heap.Init(h)

	a := heap.Pop(h).(Pair[int, int])
	b := heap.Pop(h).(Pair[int, int])
	c := heap.Pop(h).(Pair[int, int])
	return a.First * b.First * c.First
}

func part1(freq map[int]int) int {
	return top3(&MaxHeap{toPairs(freq)})
}

func part2(freq map[int]int) int {
	h := toPairs(freq)
	return top3(&h)
}

func main() {
	freq := readFreq()

	fmt.Println("Part 1:", part1(freq))
	fmt.Println("Part 2:", part2(freq))
}
