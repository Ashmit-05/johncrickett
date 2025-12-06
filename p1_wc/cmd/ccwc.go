package cmd

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/spf13/cobra"
)

var (
	byteFlag bool
	lenFlag  bool
	wordFlag bool
	charFlag bool
)

func readBytes(file *os.File) (int, error) {
	file.Seek(0, 0)
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return 0, err
	}
	return len(fileBytes), nil
}

func readLines(file *os.File) (int, error) {
	file.Seek(0, 0)
	scanner := bufio.NewScanner(file)
	lineCount := 0
	for scanner.Scan() {
		lineCount++
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return lineCount, nil
}

func readWords(file *os.File) (int, error) {
	file.Seek(0, 0)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	wordCount := 0
	for scanner.Scan() {
		wordCount++
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	return wordCount, nil
}

func readChars(file *os.File) (int, error) {
	file.Seek(0, 0)
	reader := bufio.NewReader(file)
	var runeCount int
	for {
		_, _, err := reader.ReadRune()
		if err != nil {
			if err.Error() == "EOF" {
				break
			} else {
				return 0, err
			}
		}
		runeCount++
	}
	return runeCount, nil
}

// ccwcCmd represents the ccwc command
var ccwcCmd = &cobra.Command{
	Use:   "ccwc",
	Short: "Perform operations related to a given .txt file",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var file *os.File
		if len(args) == 0 {
			reader := cmd.InOrStdin()
			tmp, err := os.CreateTemp("", "stdin-data-")
			if err != nil {
				log.Fatal("Error reading from standard input")
			}
			content, err1 := io.ReadAll(reader)
			if err1 != nil {
				log.Fatal("Error reading from standard input")
			}
			_, err2 := tmp.Write(content)
			if err2 != nil {
				log.Fatal("Unexpect error")
			}
			file = tmp
		} else {
			reader, err := os.Open(args[0])
			if err != nil {
				log.Fatal("Could not read file")
			}
			file = reader
		}

		if !wordFlag && !charFlag && !byteFlag && !lenFlag {
			byteCount, err1 := readBytes(file)
			lenCount, err2 := readLines(file)
			wordCount, err3 := readWords(file)
			if err1 != nil || err2 != nil || err3 != nil {
				log.Fatal("Error in reading file")
			}
			if len(args) == 0 {
				fmt.Println(lenCount, " ", wordCount, " ", byteCount)
			} else {
				fmt.Println(lenCount, " ", wordCount, " ", byteCount, " ", args[0])
			}
		}

		if byteFlag {
			byteCount, err := readBytes(file)
			if err != nil {
				log.Fatal("Error in reading the file")
			}
			if len(args) == 0 {
				fmt.Println(byteCount)
			} else {
				fmt.Println(byteCount, " ", args[0])
			}
		}

		if lenFlag {
			lineCount, err := readLines(file)
			if err != nil {
				log.Fatal("Error while counting lines in the file")
			}

			if len(args) == 0 {
				fmt.Println(lineCount)
			} else {
				fmt.Println(lineCount, " ", args[0])
			}
		}

		if wordFlag {
			wordCount, err := readWords(file)
			if err != nil {
				log.Fatal("Error while counting words in the file")
			}

			if len(args) == 0 {
				fmt.Println(wordCount)
			} else {
				fmt.Println(wordCount, " ", args[0])
			}
		}

		if charFlag {
			charCount, err := readChars(file)
			if err != nil {
				log.Fatal("Error while counting characters in the file")
			}

			if len(args) == 0 {
				fmt.Println(charCount)
			} else {
				fmt.Println(charCount, " ", args[0])
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(ccwcCmd)
	ccwcCmd.Flags().BoolVarP(&byteFlag, "byte", "c", false, "Gives byte content of the given file")
	ccwcCmd.Flags().BoolVarP(&lenFlag, "length", "l", false, "Gives length content of the given file")
	ccwcCmd.Flags().BoolVarP(&wordFlag, "words", "w", false, "Gives number of words in a given file")
	ccwcCmd.Flags().BoolVarP(&charFlag, "characters", "m", false, "Gives number of characters in a given file")
}
