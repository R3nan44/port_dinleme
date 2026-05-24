package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== PORT SCANNER ===")
	fmt.Print("Lütfen IP adresi girin: ")

	ip, _ := reader.ReadString('\n')
	ip = strings.TrimSpace(ip)

	fmt.Println("Girilen IP:", ip)
}
