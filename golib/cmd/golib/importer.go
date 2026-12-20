package main

import (
	"fmt"
	"strings"

	"github.com/thaipt-0042/golib/internal/catalog"
)

// parseLine tách dòng "ISBN;Title" (cố ý không kiểm tra độ dài: panic nếu thiếu ";").
func parseLine(line string) catalog.Book {
	f := strings.Split(line, ";")
	return catalog.Book{ISBN: f[0], Title: f[1]}
}

// safeParse là ranh giới biến panic thành error (defer + recover + named result).
func safeParse(line string) (b catalog.Book, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("parse %q: panic: %v", line, r)
		}
	}()
	return parseLine(line), nil
}
