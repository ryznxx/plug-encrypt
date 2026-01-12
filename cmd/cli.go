package cmd

import (
	"fmt"
	"os"
	"plug-encrypt/utils"
	"strings"
)

func listedParameter() []string {
	availableParams := []string{"-l [params location]", "-u [tested]"}
	fmt.Println("Wrong Input Parameter :\n", strings.Join(availableParams, ", "))
	return availableParams
}

func Exec() {
	// argumen kesatu untuk mengambil data file location
	// ex. ./plug-encrypt -l myname.txt -o as
	// parameter -l : location
	// parameter -o : as < output file setelah di encrypt

	if len(utils.Argsparse(0)) <= 4 && utils.SelectedArgs(1) == "-l" {
		filename := utils.SelectedArgs(2)

		if filename == "" {
			fmt.Println("Nama file wajib")
			return
		}

		if utils.SelectedArgs(3) == "-e" || utils.SelectedArgs(3) == "-enc" {
			fmt.Print("butuh argument -o untuk output enkripsi")

			return
		}

		fileContents, err := os.ReadFile(filename)

		if err != nil {
			fmt.Println("Error", err)
			return
		}

		fmt.Println(string(fileContents))

	} else {
		listedParameter()
		return
	}
}
