package sprint;

public class PalindromeChecker {

    public static boolean isPalindrome(String input) {
        // An empty string is considered a palindrome
        if (input == null) {
            return false;
        }

        input = input.replaceAll("[^a-zA-Z0-9]", "").toLowerCase();

        // Check if the cleaned input is empty
        if (input.isEmpty()) {
            return true; // Return true for empty string
        }

        int left = 0;
        int right = input.length() - 1;

        while (left < right) {
            if (input.charAt(left) != input.charAt(right)) {
                return false;
            }
            left++;
            right--;
        }

        return true;
    }
}
