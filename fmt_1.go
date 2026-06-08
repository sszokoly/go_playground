package main

import (
	"fmt"
	"io"
	"os"
)

func main() {

	// Ignoring error for simplicity

	// Print functions write to standard output
	name, age := "Joe", 44
	fmt.Print(name, " is ", age, " years old.\n")
	fmt.Printf("%s is %d years old.\n", name, age)
	fmt.Println(name, "is", age, "years old.")

	// Fprint functions write to w (io.Writer)
	fmt.Fprint(os.Stdout, name, " is ", age, " years old.\n")
	fmt.Fprintf(os.Stdout, "%s is %d years old.\n", name, age)
	fmt.Fprintln(os.Stdout, name, "is", age, "years old.")

	// Sprint returns the resulting string
	s1 := fmt.Sprint(name, " is ", age, " years old.\n")
	s2 := fmt.Sprintf("%s is %d years old.\n", name, age)
	s3 := fmt.Sprintln(name, "is", age, "years old.")

	io.WriteString(os.Stdout, s1)
	io.WriteString(os.Stdout, s2)
	io.WriteString(os.Stdout, s3)

	// Append appends to a byte slice and returns the updated slice
	buf1 := []byte("Append:")
	buf1 = fmt.Append(buf1, name, " is ", age, " years old.")
	buf2 := []byte("Append:")
	buf2 = fmt.Appendf(buf2, "%s is %d years old.", name, age)
	buf3 := []byte("Append:")
	buf3 = fmt.Appendln(buf3, name, "is", age, "years old.")

	fmt.Println(string(buf1))
	fmt.Println(string(buf2))
	fmt.Println(string(buf3))

	// Scan

}
