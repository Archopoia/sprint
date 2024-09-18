package sprint;

public class WordCounter {
    public int countWords(String sentence) {
        if (sentence == null || sentence.trim().isEmpty()) {
            return 0; // Handle empty or null input
        }

        // Use regex to match words consisting only of letters
        String[] words = sentence.trim().split("[^a-zA-Z]+"); // Split by non-letter characters
        int count = 0;

        for (String word : words) {
            if (!word.isEmpty()) { // Check for non-empty words
                count++;
            }
        }

        return count;
    }
}
