package scratch

import "testing"

func TestMultiply(t *testing.T) {
    for _, test := range []struct{ a, b, want int }{{2, 3, 6}, {-3, 4, -12}, {7, 0, 0}} {
        if got := Multiply(test.a, test.b); got != test.want {
            t.Fatalf("Multiply(%d, %d) = %d, want %d", test.a, test.b, got, test.want)
        }
    }
}