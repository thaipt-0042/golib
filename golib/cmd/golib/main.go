// Command golib là CLI quản lý thư viện sách GoLib.
package main

import "fmt"

// version có thể ghi đè lúc build: go build -ldflags "-X main.version=0.2.0"
var version = "0.1"

func main() {
	fmt.Println(banner(version))
}
