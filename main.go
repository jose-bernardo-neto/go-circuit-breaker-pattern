package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/sony/gobreaker"
)

func mockService() (string, error) {
	if rand.Intn(100) > 50 {
		return "success", nil
	}
	return "", errors.New("Error trying to process request")
}

func stateToString(state gobreaker.State) string {
	switch state {
	case gobreaker.StateClosed:
		return "Closed"
	case gobreaker.StateOpen:
		return "Open"
	case gobreaker.StateHalfOpen:
		return "Half-Open"
	default:
		return "Unknown"
	}
}

func logState(name string,from gobreaker.State,to gobreaker.State){
	fmt.Printf("CircuitBreaker state changed from: %s, to: %s", stateToString(from), stateToString(to))
}

func main(){
	settings := gobreaker.Settings{
		Name:	"MyCircuitBreakerService",
		MaxRequests: 3,
		Interval: 5*time.Second,
		Timeout: 5*time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures > 2
		},
		OnStateChange: logState,
	}

	cb := gobreaker.NewCircuitBreaker(settings)

	for range 10 {
		_, err := cb.Execute(func() (any, error) {
			return mockService()
		})

		if err != nil {
			println("Request failed:", err.Error())
		} else {
			println("CircuitBreaker request succeeded")
		}

		time.Sleep(1 * time.Second)
	}
}