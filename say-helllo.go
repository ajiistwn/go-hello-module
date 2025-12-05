package gohellomodule

// import "fmt"
import "strconv"

// SayHello prints a hello message to the console.
func SayHello(name string, age int) string {
	return "Hello, " + name + "! You are " + strconv.Itoa(age) + " years old."
}