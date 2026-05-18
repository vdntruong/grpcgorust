package server

import (
	"context"
	"fmt"
)

func greet(ctx context.Context, count int, name string) (string, error) {
	if count <= 0 {
		return fmt.Sprintf("Hello %s", name), nil
	}
	return fmt.Sprintf("Hello %s, %d", name, count), nil
}

func sum(ctx context.Context, numbers ...int64) (int64, error) {
	sum := int64(0)
	for _, number := range numbers {
		sum += number
	}
	return sum, nil
}

func average(ctx context.Context, numbers []int64) (int64, error) {
	total, err := sum(ctx, numbers...)
	if err != nil {
		return 0, fmt.Errorf("failed to sum numbers: %w", err)
	}
	return total / int64(len(numbers)), nil
}

func decrease(ctx context.Context, number int64, decreaseBy int64) (int64, error) {
	result := number - decreaseBy
	if result < 0 {
		return 0, fmt.Errorf("result is negative")
	}
	return result, nil
}
