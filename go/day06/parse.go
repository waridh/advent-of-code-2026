package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Connection struct {
	root   int
	others []int
}

func parseOthers(others string) ([]int, error) {
	parts := strings.Split(others, ",")
	var ret []int = make([]int, len(parts))
	for i, v := range parts {
		parsed, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return nil, err
		}
		ret[i] = parsed
	}
	return ret, nil
}

func readInput(path string) ([]Connection, error) {
	var ret []Connection
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewReader(file)
	for {
		line, err := scanner.ReadString('\n')
		if len(line) > 0 {
			cleaned := strings.TrimSpace(line)
			if len(cleaned) == 0 {
				continue
			}
			parts := strings.Split(cleaned, "-")
			if len(parts) != 2 {
				return nil, ErrParseFailure{Msg: fmt.Sprintf("could not parse line, found %v", cleaned)}
			}
			others, err := parseOthers(parts[1])
			if err != nil {
				return nil, err
			}
			root, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, err
			}
			ret = append(ret, Connection{root: root, others: others})
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
	}

	return ret, nil
}
