# Cypher Tool

## What does the tool do?
The Cypher Tool provides three different methods for encrypting and decrypting messages: ROT13, Reverse, and Inverse. Users can choose to either encrypt or decrypt a given message using one of these cyphers.

## Tool usage with examples
### Usage
1. Run the tool.
2. Choose the operation (Encrypt [1] or Decrypt [2]).
3. Select the cypher type (ROT13 [3], Reverse [2], Inverse [3]).
4. Enter the message ("Hello World").
5. The tool outputs the encrypted or decrypted message.

### Examples

#### Encrypting a message using ROT13
Select operation (1/2):

Encrypt.
Decrypt.
Enter choice: 1
Select cypher (1/2/3):

ROT13.
Reverse.
Inverse.
Enter choice: 1
Enter the message: Hello World
Encrypted message using ROT13: Uryyb Jbeyq

#### Decrypting a message using Reverse
Select operation (1/2):

Encrypt.
Decrypt.
Enter choice: 2
Select cypher (1/2/3):

ROT13.
Reverse.
Inverse.
Enter choice: 2
Enter the message: Svool Dliow
Decrypted message using Reverse: Hello World

## Explanation of the cyphers used
### ROT13
ROT13 is a simple letter substitution cypher that replaces a letter with the 13th letter after it in the alphabet. For example, 'A' becomes 'N', and 'N' becomes 'A'.

### Reverse
The Reverse cypher replaces each letter with its opposite in the alphabet. For example, 'A' becomes 'Z', 'B' becomes 'Y', and so on.

### Inverse
The Inverse cypher reverses the entire string. For example, 'Hello World' becomes 'dlroW olleH'.

## Additional Information
### Edge Cases
The tool handles the following edge cases:
- Non-printable characters: It retains non-printable characters as they are.
- Empty string: Prompts the user to enter a non-empty message.
- Numbers: Numbers are retained as they are.
- Special characters or punctuation: These are retained as they are.
- Upper and lower case characters: The tool maintains the case of characters.

### Invalid Input Handling
- Invalid operation or cypher type: Prompts the user to enter a valid choice.
- Empty input message: Prompts the user to enter a non-empty message.