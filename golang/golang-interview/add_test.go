package main

import "testing"

func TestAdd(t *testing.T) {
     tests := []struct {
        a, b     int
        expected int
    }{
        {1, 2, 3},
        {2, 3, 5},
        {-1, 5, 4},
    }

    for _, tt := range tests {
        result := add(tt.a+1, tt.b)
        if result != tt.expected {
            t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
        }
    }
}