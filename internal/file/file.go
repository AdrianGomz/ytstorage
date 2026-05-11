package file

import (
	"log"
	"os"
)

type File struct {
	data []byte
	name string
}

func Read(dir string) ([]byte, error) {
	data, err := os.ReadFile(dir)
	if err != nil {
		log.Fatal("there was an error reading the file: {}", err)
		return nil, err
	}
	return data, nil
}
