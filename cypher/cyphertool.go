package main

import (
	"bufio"       // Imports the bufio package to read input from the user
	"fmt"         // Imports the fmt package for formatted I/O
	"os"          // Imports the os package to access the operating system functionality
	"strings"     // Imports the strings package for string manipulation
)

func main() {
	for {
		// Continuously ask for user input and perform operations

		toEncrypt, encoding, message := getInput()
		// Call getInput function to get user input for encryption/decryption operation, cypher type, and the message

		var result string
		// Initialize a variable to store the result

		switch encoding {
		// Determine the type of encoding/decoding based on user input
		case "ROT13":
			// If ROT13 encoding is selected
			if toEncrypt {
				// If the operation is encryption
				result = encrypt_rot13(message)
				// Encrypt the message using ROT13
			} else {
				// If the operation is decryption
				result = decrypt_rot13(message)
				// Decrypt the message using ROT13
			}
		case "Reverse":
			// If Reverse encoding is selected
			if toEncrypt {
				// If the operation is encryption
				result = encrypt_reverse(message)
				// Encrypt the message by reversing it
			} else {
				// If the operation is decryption
				result = decrypt_reverse(message)
				// Decrypt the message by reversing it
			}
		case "Inverse":
			// If Inverse encoding is selected
			if toEncrypt {
				// If the operation is encryption
				result = encrypt_inverse(message)
				// Encrypt the message by inverting it
			} else {
				// If the operation is decryption
				result = decrypt_inverse(message)
				// Decrypt the message by inverting it
			}
		}

		if toEncrypt {
			// Print the encrypted message
			fmt.Printf("\nEncrypted message using %s: %s\n", encoding, result)
		} else {
			// Print the decrypted message
			fmt.Printf("\nDecrypted message using %s: %s\n", encoding, result)
		}

		fmt.Print("\nWould you like to perform another operation? (Y/N): ")
		// Ask the user if they want to perform another operation
		scanner := bufio.NewScanner(os.Stdin)
		// Create a new scanner to read the user input
		scanner.Scan()
		// Scan the input
		if strings.ToUpper(scanner.Text()) != "Y" {
			// If the user does not input 'Y', break the loop and end the program
			break
		}
	}
}

func getInput() (toEncrypt bool, encoding string, message string) {
	// Function to get the user input for the type of operation, encoding method, and the message

	reader := bufio.NewReader(os.Stdin)
	// Create a new reader to read from standard input

	fmt.Println("Welcome to the Cypher Tool!")
	// Print a welcome message

	for {
		// Loop until a valid operation (Encrypt/Decrypt) is selected

		fmt.Println("\nSelect operation (1/2):")
		// Print the operation options
		fmt.Println("1. Encrypt.")
		fmt.Println("2. Decrypt.")
		fmt.Print("Enter choice: ")
		// Prompt the user to enter their choice
		input, _ := reader.ReadString('\n')
		// Read the user input
		input = strings.TrimSpace(input)
		// Trim any whitespace from the input

		if input == "1" {
			// If the user selects encryption
			toEncrypt = true
			// Set toEncrypt to true
			break
		} else if input == "2" {
			// If the user selects decryption
			toEncrypt = false
			// Set toEncrypt to false
			break
		} else {
			// If the user input is invalid
			fmt.Println("Invalid choice. Please enter 1 or 2.")
			// Prompt the user to enter a valid choice
		}
	}

	for {
		// Loop until a valid cypher type is selected

		fmt.Println("\nSelect cypher (1/2/3):")
		// Print the cypher type options
		fmt.Println("1. ROT13.")
		fmt.Println("2. Reverse.")
		fmt.Println("3. Inverse.")
		fmt.Print("Enter choice: ")
		// Prompt the user to enter their choice
		cypherType, _ := reader.ReadString('\n')
		// Read the user input
		cypherType = strings.TrimSpace(cypherType)
		// Trim any whitespace from the input

		if cypherType == "1" {
			// If the user selects ROT13
			encoding = "ROT13"
			// Set encoding to "ROT13"
			break
		} else if cypherType == "2" {
			// If the user selects Reverse
			encoding = "Reverse"
			// Set encoding to "Reverse"
			break
		} else if cypherType == "3" {
			// If the user selects Inverse
			encoding = "Inverse"
			// Set encoding to "Inverse"
			break
		} else {
			// If the user input is invalid
			fmt.Println("Invalid choice. Please enter 1, 2, or 3.")
			// Prompt the user to enter a valid choice
		}
	}

	for {
		// Loop until a non-empty message is entered

		fmt.Print("\nEnter the message: ")
		// Prompt the user to enter the message
		message, _ = reader.ReadString('\n')
		// Read the user input
		message = strings.TrimSpace(message)
		// Trim any whitespace from the input

		if len(message) > 0 {
			// If the message is not empty
			break
		}
		fmt.Println("Invalid input. Please enter a non-empty message.")
		// If the message is empty, prompt the user to enter a valid message
	}

	return
	// Return the user inputs
}

// Encrypt the message with rot13
func encrypt_rot13(s string) string {
	return rot13(s)
	// Return the result of rot13 function
}

// Decrypt the message with rot13
func decrypt_rot13(s string) string {
	return rot13(s)
	// Return the result of rot13 function
}

// Encrypt the message with reverse
func encrypt_reverse(s string) string {
	return reverse(s)
	// Return the result of reverse function
}

// Decrypt the message with reverse
func decrypt_reverse(s string) string {
	return reverse(s)
	// Return the result of reverse function
}

// Encrypt the message with inverse
func encrypt_inverse(s string) string {
	return inverse(s)
	// Return the result of inverse function
}

// Decrypt the message with inverse
func decrypt_inverse(s string) string {
	return inverse(s)
	// Return the result of inverse function
}

func rot13(s string) string {
	// Function to perform ROT13 encryption/decryption
	result := ""
	// Initialize an empty string for the result
	for i := 0; i < len(s); i++ {
		// Iterate through each character in the input string
		char := s[i]
		// Get the current character
		if char >= 'a' && char <= 'z' {
			// If the character is a lowercase letter
			result += string((char-'a'+13)%26 + 'a')
			// Apply ROT13 transformation and append to result
		} else if char >= 'A' && char <= 'Z' {
			// If the character is an uppercase letter
			result += string((char-'A'+13)%26 + 'A')
			// Apply ROT13 transformation and append to result
		} else {
			// If the character is not a letter
			result += string(char)
			// Append the character as is to the result
		}
	}
	return result
	// Return the result string
}

func reverse(s string) string {
	// Function to reverse the input string
	result := ""
	// Initialize an empty string for the result
	for _, char := range s {
		// Iterate through each character in the input string
		if char >= 'a' && char <= 'z' {
			// If the character is a lowercase letter
			result += string('z' - (char - 'a'))
			// Reverse the letter and append to result
		} else if char >= 'A' && char <= 'Z' {
			// If the character is an uppercase letter
			result += string('Z' - (char - 'A'))
			// Reverse the letter and append to result
		} else {
			// If the character is not a letter
			result += string(char)
			// Append the character as is to the result
		}
	}
	return result
	// Return the result string
}

func inverse(s string) string {
	// Function to invert the input string
	runes := []rune(s)
	// Convert the string to a slice of runes
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		// Swap the runes at the beginning and end, moving towards the center
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
	// Convert the runes back to a string and return
}
