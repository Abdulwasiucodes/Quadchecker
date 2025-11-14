package main

import (
	"fmt"

	"os"

	"os/exec"

	"strings"
)

func main() {

	data, _ := os.ReadFile("/dev/stdin")

	input := string(data)

	if strings.TrimSpace(input) == "" {

		fmt.Println("Not a quad function")

		return

	}

	lines := strings.Split(strings.TrimSuffix(input, "\n"), "\n")

	x, y := len(lines[0]), len(lines)

	for _, l := range lines {

		if len(l) != x {

			fmt.Println("Not a quad function")

			return

		}

	}

	names, res := []string{"quadA", "quadB", "quadC", "quadD", "quadE"}, []string{}

	for _, n := range names {

		out, _ := exec.Command("./"+n, fmt.Sprint(x), fmt.Sprint(y)).Output()

		if string(out) == input {

			res = append(res, fmt.Sprintf("[%s] [%d] [%d]", n, x, y))

		}

	}

	fmt.Println(map[bool]string{false: strings.Join(res, " || "), true: "Not a quad function"}[len(res) == 0])

}
