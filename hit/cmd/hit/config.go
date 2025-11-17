package main

import (
	"fmt"
	"strconv"
	"strings"
)

type config struct {
	url string
	n   int
	c   int
	rps int
}

type parseFunc func(string) error

func stringVar(p *string) parseFunc {
	return func(s string) error {
		*p = s
		return nil
	}
}

func intVar(p *int) parseFunc {
	return func(s string) error {
		var err error
		*p, err = strconv.Atoi(s) //ASCII to integer
		return err
	}
}

func parseArgs(c *config, args []string) error {
	flagSet := map[string]parseFunc{ //declares a map of flag names and parsed values
		"url": stringVar(&c.url),
		"n":   intVar(&c.n),
		"c":   intVar(&c.c),
		"rps": intVar(&c.rps),
	}

	for _, arg := range args {
		name, val, _ := strings.Cut(arg, "=") // parse an argument into a flag name and value
		name = strings.TrimPrefix(name, "-")  //removes the dash from variable name

		setVar, ok := flagSet[name] //fetches the value from parser
		if !ok {
			return fmt.Errorf(
				"flag provided but not defined: -%s",
				name,
			)
		}
		// setting the err in the if statement limits the scope, which prevents potentiall reuse elsewhere
		if err := setVar(val); err != nil { //setVar parses the flag's value and sets the converted value to a config field
			return fmt.Errorf(
				"invalid value %q for flag -%s: %w",
				val, name, err,
			)
		}
	}
	return nil
}
