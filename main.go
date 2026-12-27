package puppy

import (
	"fmt"

	dog "github.com/sauravdemo/dog"
)

func Brak() {
	fmt.Println("my puppy brark", dog.SingleBrak())
}

func Braks() {
	fmt.Println("When someelse come my puppy will ", dog.MultipleBrak())
}
