package utils

type MinStack struct {
	values []int
	min    []int
}

func Constructor() MinStack {
	return MinStack{values: []int{}}
}

func min(a, b int) int {
	if a > b {
		return b
	}
	return a
}
func (this *MinStack) Push(val int) {

	l := len(this.values)

	this.values = append(this.values, val)

	var currentMin int
	if l == 0 {
		currentMin = val
	} else {
		currentMin = min(this.min[l-1], val)
	}
	this.min = append(this.min, currentMin)

}

func (this *MinStack) Pop() {

	l := len(this.values)
	if l > 0 {
		this.values = this.values[:l-1]
		this.min = this.min[:l-1]
	}
}

func (this *MinStack) Top() int {

	l := len(this.values)
	return this.values[l-1]
}

func (this *MinStack) GetMin() int {
	l := len(this.values)
	return this.min[l-1]

}
