package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/nuvotlyuba/pet_auth/internal/app"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := app.InitAndRun(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
