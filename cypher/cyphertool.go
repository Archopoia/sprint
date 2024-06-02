package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	for {
		toEncrypt, encoding, message := getInput()

		var result string

		switch encoding {
		case "ROT13":
			if toEncrypt {
				result = encrypt_rot13(message)
			} else {
				result = decrypt_rot13(message)
			}
		case "Reverse":
			if toEncrypt {
				result = encrypt_reverse(message)
			} else {
				result = decrypt_reverse(message)
			}
		case "Inverse":
			if toEncrypt {
				result = encrypt_inverse(message)
			} else {
				result = decrypt_inverse(message)
			}
		}

		if toEncrypt {
			fmt.Printf("\nEncrypted message using %s: %s\n", encoding, result)
		} else {
			fmt.Printf("\nDecrypted message using %s: %s\n", encoding, result)
		}

		fmt.Print("\nWould you like to perform another operation? (Y/N): ")
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		if strings.ToUpper(scanner.Text()) != "Y" {
			break
		}
	}
}

func getInput() (toEncrypt bool, encoding string, message string) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Welcome to the Cypher Tool!")
	for {
		fmt.Println("\nSelect operation (1/2):")
		fmt.Println("1. Encrypt.")
		fmt.Println("2. Decrypt.")
		fmt.Print("Enter choice: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "1" {
			toEncrypt = true
			break
		} else if input == "2" {
			toEncrypt = false
			break
		} else {
			fmt.Println("Invalid choice. Please enter 1 or 2.")
		}
	}

	for {
		fmt.Println("\nSelect cypher (1/2/3):")
		fmt.Println("1. ROT13.")
		fmt.Println("2. Reverse.")
		fmt.Println("3. Inverse.")
		fmt.Print("Enter choice: ")
		cypherType, _ := reader.ReadString('\n')
		cypherType = strings.TrimSpace(cypherType)

		if cypherType == "1" {
			encoding = "ROT13"
			break
		} else if cypherType == "2" {
			encoding = "Reverse"
			break
		} else if cypherType == "3" {
			encoding = "Inverse"
			break
		} else {
			fmt.Println("Invalid choice. Please enter 1, 2, or 3.")
		}
	}

	for {
		fmt.Print("\nEnter the message: ")
		message, _ = reader.ReadString('\n')
		message = strings.TrimSpace(message)

		if len(message) > 0 {
			break
		}
		fmt.Println("Invalid input. Please enter a non-empty message.")
	}

	return
}

// Encrypt the message with rot13
func encrypt_rot13(s string) string {
	return rot13(s)
}

// Decrypt the message with rot13
func decrypt_rot13(s string) string {
	return rot13(s)
}

// Apply ROT13 algorithm

// Encrypt the message with reverse
func encrypt_reverse(s string) string {
	return reverse(s)
}

// Decrypt the message with reverse
func decrypt_reverse(s string) string {
	return reverse(s)
}

// Encrypt the message with inverse
func encrypt_inverse(s string) string {
	return inverse(s)
}

// Decrypt the message with inverse
func decrypt_inverse(s string) string {
	return inverse(s)
}

func rot13(s string) string {
	result := ""
	for i := 0; i < len(s); i++ {
		char := s[i]
		if char >= 'a' && char <= 'z' {
			result += string((char-'a'+13)%26 + 'a')
		} else if char >= 'A' && char <= 'Z' {
			result += string((char-'A'+13)%26 + 'A')
		} else {
			result += string(char)
		}
	}
	return result
}

func reverse(s string) string {
	result := ""
	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			result += string('z' - (char - 'a'))
		} else if char >= 'A' && char <= 'Z' {
			result += string('Z' - (char - 'A'))
		} else {
			result += string(char)
		}
	}
	return result
}

func inverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
