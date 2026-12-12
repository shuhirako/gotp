package qr_test

import (
	"bytes"
	"fmt"

	"github.com/shuhirako/gotp"
	"github.com/shuhirako/gotp/qr"
)

func ExampleEncode() {
	totp := gotp.TOTP{Secret: []byte("12345678901234567890")}
	uri, err := totp.URI("Example", "alice@example.com")
	if err != nil {
		panic(err)
	}

	code, err := qr.Encode(uri, qr.M)
	if err != nil {
		panic(err)
	}

	// Write to an http.ResponseWriter or a file instead.
	var png bytes.Buffer
	if err := code.WritePNG(&png, 8); err != nil {
		panic(err)
	}
	fmt.Println(code.Size(), code.Image(8).Bounds().Dx())
	// Output:
	// 49 456
}

func ExampleCode_Black() {
	code, err := qr.Encode("hi", qr.L)
	if err != nil {
		panic(err)
	}
	// The top-left finder pattern.
	for y := 0; y < 7; y++ {
		for x := 0; x < 7; x++ {
			if code.Black(x, y) {
				fmt.Print("##")
			} else {
				fmt.Print("  ")
			}
		}
		fmt.Println("|")
	}
	// Output:
	// ##############|
	// ##          ##|
	// ##  ######  ##|
	// ##  ######  ##|
	// ##  ######  ##|
	// ##          ##|
	// ##############|
}
