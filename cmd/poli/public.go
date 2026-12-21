//go:build !personal

package main

func run(args []string) int { return dispatch(args, nil) }
