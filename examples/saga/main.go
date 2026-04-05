package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/htunn/simple-service-bus/pkg/saga"
)

func main() {
	fmt.Println("Simple Service Bus - Saga Example")
	fmt.Println("==================================")
	fmt.Println()

	demonstrateSuccess()
	demonstrateCompensation()

	fmt.Println("Saga example completed!")
}

func demonstrateSuccess() {
	fmt.Println("1. Successful Saga (all steps complete)")
	fmt.Println("----------------------------------------")

	s := saga.New("create-order")

	s.AddStep(saga.Step{
		Name: "reserve-inventory",
		Execute: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  -> Reserving inventory...")
			data["inventory_reserved"] = true
			time.Sleep(10 * time.Millisecond)
			return nil
		},
		Compensate: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  <- Releasing inventory reservation")
			return nil
		},
	})

	s.AddStep(saga.Step{
		Name: "charge-payment",
		Execute: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  -> Charging payment...")
			data["payment_charged"] = true
			time.Sleep(10 * time.Millisecond)
			return nil
		},
		Compensate: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  <- Refunding payment")
			return nil
		},
	})

	s.AddStep(saga.Step{
		Name: "send-confirmation",
		Execute: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  -> Sending confirmation email...")
			time.Sleep(10 * time.Millisecond)
			return nil
		},
		Compensate: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  <- Sending cancellation email")
			return nil
		},
	})

	result := s.Execute(context.Background(), nil)
	elapsed := result.EndTime.Sub(result.StartTime)
	fmt.Printf("  Result: success=%v, steps=%d, duration=%v\n\n",
		result.Success, len(result.CompletedSteps), elapsed)
}

func demonstrateCompensation() {
	fmt.Println("2. Failed Saga (automatic compensation)")
	fmt.Println("----------------------------------------")

	s := saga.New("create-order-fail")

	s.AddStep(saga.Step{
		Name: "reserve-inventory",
		Execute: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  -> Reserving inventory...")
			return nil
		},
		Compensate: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  <- Releasing inventory reservation")
			return nil
		},
	})

	s.AddStep(saga.Step{
		Name: "charge-payment",
		Execute: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  -> Charging payment... FAILED!")
			return fmt.Errorf("payment gateway timeout")
		},
		Compensate: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  <- Refunding payment")
			return nil
		},
	})

	s.AddStep(saga.Step{
		Name: "send-confirmation",
		Execute: func(ctx context.Context, data map[string]interface{}) error {
			fmt.Println("  -> This step should not execute")
			return nil
		},
		Compensate: func(ctx context.Context, data map[string]interface{}) error {
			return nil
		},
	})

	result := s.Execute(context.Background(), nil)
	if result.Error != nil {
		log.Printf("  Expected error: %v", result.Error)
	}
	fmt.Printf("  Result: success=%v, failed_step=%q, compensated=%v\n\n",
		result.Success, result.FailedStep, result.Compensated)
}
