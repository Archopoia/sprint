package sprint;

public class ReverseLetter {
    public char reverseLetter(char input) {
        // Check if input is a lowercase letter
        if (input < 'a' || input > 'z') {
            throw new IllegalArgumentException("Input must be a lowercase letter from 'a' to 'z'");
        }

        // Calculate the reverse letter
        return (char) ('a' + 'z' - input);
    }
}
