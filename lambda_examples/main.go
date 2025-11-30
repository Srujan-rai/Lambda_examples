package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-lambda-go/lambda"
)

type Event struct {
	Name string `json:"name"`
}

func handler(ctx context.Context, e Event) (string, error) {
	if e.Name == "" {
		e.Name = "world"
	}
	return fmt.Sprintf("Hello, %s!", e.Name), nil
}

func main() {
	lambda.Start(handler)
}
