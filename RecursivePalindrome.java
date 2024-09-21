package sprint;
//
public class RecursivePalindrome {
    public boolean isPalindrome(String str) {
        if (str == null) {
            return false;
        }
        str = str.replaceAll("[^a-zA-Z0-9]", "").toLowerCase();
        return isPalindromeHelper(str, 0, str.length() - 1);
    }

    private boolean isPalindromeHelper(String str, int start, int end) {
        if (start >= end) {
            return true;
        }
        if (str.charAt(start) != str.charAt(end)) {
            return false;
        }
        return isPalindromeHelper(str, start + 1, end - 1);
    }
}
```
In the code above, the `isPalindrome` method takes a string as input, removes non-alphanumeric characters and converts the string to lowercase. Then it calls the `isPalindromeHelper` method which is a recursive function that checks if the string is a palindrome by comparing characters from the start and end of the string. The main class in the Usage section is used to test the `isPalindrome` method with different inputs.
