package utils

import "testing"

func TestMinStack(t *testing.T) {
	type operation struct {
		name string
		arg  int
		want int
	}

	tests := []struct {
		name string
		ops  []operation
	}{
		{
			name: "push pop and top",
			ops: []operation{
				{name: "push", arg: 1}, {name: "top", want: 1},
				{name: "push", arg: 2}, {name: "top", want: 2},
				{name: "pop"}, {name: "top", want: 1},
			},
		},
		{
			name: "example",
			ops: []operation{
				{name: "push", arg: 1}, {name: "push", arg: 2}, {name: "push", arg: 0},
				{name: "min", want: 0}, {name: "pop"}, {name: "top", want: 2}, {name: "min", want: 1},
			},
		},
		{
			name: "duplicate minima",
			ops: []operation{
				{name: "push", arg: 2}, {name: "push", arg: -1}, {name: "push", arg: -1},
				{name: "min", want: -1}, {name: "pop"}, {name: "min", want: -1},
				{name: "pop"}, {name: "top", want: 2}, {name: "min", want: 2},
			},
		},
		{
			name: "minimum below top",
			ops: []operation{
				{name: "push", arg: -3}, {name: "push", arg: 4}, {name: "push", arg: 1},
				{name: "top", want: 1}, {name: "min", want: -3}, {name: "pop"},
				{name: "top", want: 4}, {name: "min", want: -3},
			},
		},
		{
			name: "reuse after emptying",
			ops: []operation{
				{name: "push", arg: -5}, {name: "pop"}, {name: "push", arg: 7},
				{name: "top", want: 7}, {name: "min", want: 7},
			},
		},
		{
			name: "integer constraint endpoints",
			ops: []operation{
				{name: "push", arg: 2147483647}, {name: "push", arg: -2147483648},
				{name: "min", want: -2147483648}, {name: "pop"},
				{name: "top", want: 2147483647}, {name: "min", want: 2147483647},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stack := Constructor()
			for i, op := range tt.ops {
				switch op.name {
				case "push":
					stack.Push(op.arg)
				case "pop":
					stack.Pop()
				case "top":
					if got := stack.Top(); got != op.want {
						t.Errorf("operation %d: Top() = %d, want %d", i, got, op.want)
					}
				case "min":
					if got := stack.GetMin(); got != op.want {
						t.Errorf("operation %d: GetMin() = %d, want %d", i, got, op.want)
					}
				default:
					t.Fatalf("operation %d: unknown operation %q", i, op.name)
				}
			}
		})
	}
}
