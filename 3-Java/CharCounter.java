package sprint;

public class CharCounter {
    public int countOccurrences(String input, char target) {
        int count = 0;
        char lowerTarget = Character.toLowerCase(target); // Convert target to lower case
        for (char c : input.toCharArray()) { // Iterate through each character
            if (Character.toLowerCase(c) == lowerTarget) { // Check if it matches the target (case-insensitive)
                count++; // Increment count
            }
        }
        return count;
    }
}
