package sprint;

public class WordCounter {
    public int countWords(String sentence) {
        if (sentence == null || sentence.trim().isEmpty()) {
            return 0; // Handle empty or null input
        }

        String[] words = sentence.split("\\s+"); // Split by whitespace
        int count = 0;

        for (String word : words) {
            if (word.chars().allMatch(Character::isLetter)) { // Check if all characters are letters
                count++;
            }
        }

        return count;
    }
}
