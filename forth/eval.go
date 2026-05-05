//go:build !solution

package main

import (
	"strings"
	"strconv"
	"fmt"
)

type Evaluator struct {
	ev_stack []int
	definitions map[string][]string
	defining bool
	defName string
	defTokens []string

}

// NewEvaluator creates evaluator.
func NewEvaluator() *Evaluator {
	return &Evaluator{definitions: make(map[string][]string)}
}

// Process evaluates sequence of words or definition.
//
// Returns resulting stack state and an error.
func (e *Evaluator) Process(row string) ([]int, error) {

	words := strings.Fields(row)

	for _, word := range words {


		if word == ":"{
			e.defining = true
		} else if word ==";"{
			e.definitions[strings.ToLower(e.defName)] = append([]string{}, e.defTokens...)
			e.defTokens = nil 
			e.defName = ""
			e.defining = false
			continue
		} else {
			if e.defining == true {
				if e.defName == "" {
					if _, err := strconv.Atoi(word); err == nil {
						return e.ev_stack, fmt.Errorf("not valid argument for :")
					}
					e.defName = strings.ToLower(word)
				} else {
					if tokens, ok := e.definitions[strings.ToLower(word)]; ok{
						e.defTokens = append(e.defTokens, tokens...)
					} else {
						e.defTokens = append(e.defTokens, strings.ToLower(word))
					}
					
				}
			} else {
				if tokens, ok := e.definitions[strings.ToLower(word)]; ok {
					for _, token := range tokens {
						if err := e.executeBuiltin(token); err != nil {
							return e.ev_stack, err
						}
					}
				} else {
					if err := e.executeBuiltin(word); err != nil {
						return e.ev_stack, err
					}
				}
			}
		}
	}
	
	return e.ev_stack, nil
}

func (e *Evaluator) executeBuiltin(word string) error {
	switch strings.ToLower(word) {
	case "+":
		if len(e.ev_stack) < 2 {
			return fmt.Errorf("not enough arguments for +")
		}

		a := e.ev_stack[len(e.ev_stack) - 2]
		b := e.ev_stack[len(e.ev_stack) - 1]

		e.ev_stack = e.ev_stack[:len(e.ev_stack) - 2]

		e.ev_stack = append(e.ev_stack, a + b)

	case "-":
		if len(e.ev_stack) < 2 {
			return fmt.Errorf("not enough arguments for -")
		}

		a := e.ev_stack[len(e.ev_stack) - 2]
		b := e.ev_stack[len(e.ev_stack) - 1]

		e.ev_stack = e.ev_stack[:len(e.ev_stack) - 2]

		e.ev_stack = append(e.ev_stack, a - b)
	case "*":
		if len(e.ev_stack) < 2 {
			return fmt.Errorf("not enough arguments for *")
		}

		a := e.ev_stack[len(e.ev_stack) - 2]
		b := e.ev_stack[len(e.ev_stack) - 1]

		e.ev_stack = e.ev_stack[:len(e.ev_stack) - 2]

		e.ev_stack = append(e.ev_stack, a * b)
	case "/":
		if len(e.ev_stack) < 2 {
			return fmt.Errorf("not enough arguments for /")
		}

		a := e.ev_stack[len(e.ev_stack) - 2]
		b := e.ev_stack[len(e.ev_stack) - 1]

		if b == 0 {
			return fmt.Errorf("division by zero")
		}

		e.ev_stack = e.ev_stack[:len(e.ev_stack) - 2]

		e.ev_stack = append(e.ev_stack, a / b)
	case "dup":
		if len(e.ev_stack) < 1{
			return fmt.Errorf("not enough arguments for dup")
		}

		a := e.ev_stack[len(e.ev_stack) - 1]

		e.ev_stack = append(e.ev_stack, a)
	case "drop":
		if len(e.ev_stack) < 1{
			return fmt.Errorf("not enough arguments for drop")
		}
		
		e.ev_stack = e.ev_stack[:len(e.ev_stack) - 1]
		
	case "swap":
		if len(e.ev_stack) < 2 {
			return fmt.Errorf("not enough arguments for swap")
		}

		a := e.ev_stack[len(e.ev_stack) - 2]
		b := e.ev_stack[len(e.ev_stack) - 1]

		e.ev_stack = append(e.ev_stack[:len(e.ev_stack) - 2], b, a)

	case "over":
		if len(e.ev_stack) < 2{
			return fmt.Errorf("not enough arguments for over")
		}

		a := e.ev_stack[len(e.ev_stack) - 2]

		e.ev_stack = append(e.ev_stack, a)
	default:
		if number, err := strconv.Atoi(word); err != nil {
			return fmt.Errorf("non-existent word")
		} else {
			e.ev_stack = append(e.ev_stack, number)
		}
	}
	return nil
}
