package main

import (
	"filetoimage/internal/file"
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	pointbr := image.Point{200, 200}
	pointul := image.Point{0, 0}
	img := image.NewNRGBA(image.Rectangle{pointul, pointbr})

	data, _ := file.Read("test.txt")
	for x := 0; x < 200; x++ {
		for y := 0; y < 200; y++ {
			data_i := 200*x + y
			var col color.RGBA
			if data_i < len(data) {
				col = color.RGBA{uint8(data[data_i]), 0, 0, 0xff}
				img.Set(x, y, col)
			}
		}
	}
	f, _ := os.Create("image.png")
	png.Encode(f, img)
	decode("image.png")
}

func decode(img string) {
	decoded := []byte{}
	file, _ := os.Open(img)
	decImg, _ := png.Decode(file)
outer:
	for x := range 200 {
		for y := range 200 {
			red, _, _, a := decImg.At(x, y).RGBA()
			if a == 0 {
				break outer
			}
			b := byte(red)
			decoded = append(decoded, b)
		}
	}
	os.WriteFile("decode.txt", decoded, 0777)
}
