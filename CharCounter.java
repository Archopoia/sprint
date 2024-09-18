package sprint;

public class CharCounter {
    public int countOccurrences(String input, char target) {
        int count = 0;
        for (char c : input.toCharArray()) { // Iterate through each character
            if (c == target) { // Check if it matches the target
                count++; // Increment count
            }
        }
        return count;
    }
}
