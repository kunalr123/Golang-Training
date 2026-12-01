package main

func swap(a1, b1 string) (string, string) {
	println("Before swapping :", a1, b1)
	println("After Swapping :", b1, a1)
	return b1, a1
}

func main() {
	swap("siemens", "Teams")

}
