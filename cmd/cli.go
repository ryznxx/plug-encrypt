package cmd

import (
	"fmt"
	"os"
	"plug-encrypt/core"
	"plug-encrypt/utils"
	"strings"
)

func listedParameter() []string {
	availableParams := []string{"-l <location> [params location]", "-e [encryption]", "-o <location> [output file]", "-u [tested]"}
	fmt.Println("Wrong Fill Input Parameter :\n", strings.Join(availableParams, ", "))
	return availableParams
}

func Exec() {
	// argumen kesatu untuk mengambil data file location
	// ex. ./plug-encrypt -l myname.txt -o as
	// parameter -l : location
	// parameter -o : as < output file setelah di encrypt

	if len(utils.Argsparse(0)) <= 6 && utils.SelectedArgs(1) == "-l" {
		filename := utils.SelectedArgs(2)

		if filename == "" {
			fmt.Println("Nama file wajib")
			return
		}

		fileContents, err := os.ReadFile(filename)

		if err != nil {
			fmt.Println("Error", err)
			return
		}

		if utils.SelectedArgs(3) == "-e" || utils.SelectedArgs(3) == "-enc" {

			if utils.SelectedArgs(4) != "-o" {
				fmt.Println("butuh argument -o untuk output enkripsi")
				return
			}

			outputfile := utils.SelectedArgs(5)
			if outputfile != "" {
				core.FileToEncrypt(filename, outputfile)
				return
			}
			return
		} else if utils.SelectedArgs(3) == "-d" || utils.SelectedArgs(3) == "-dec" {
			if utils.SelectedArgs(4) != "-o" {
				fmt.Println("butuh argument -o untuk output enkripsi")
				return
			}

			outputfile := utils.SelectedArgs(5)
			if outputfile != "" {
				core.FileToDecrypt(filename, outputfile)
				return
			}
			return
		}

		fmt.Println(string(fileContents))

	} else {
		listedParameter()
		return
	}
}
