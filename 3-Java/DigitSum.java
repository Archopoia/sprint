package sprint;

public class DigitSum {

    public static int sumOfDigits(int number) {
        int sum = 0;
        number = Math.abs(number); // Absolute value of the number
        while (number != 0) {
            sum += number % 10; // Add the last digit to sum
            number /= 10;       // Remove the last digit
        }
        return sum;
    }

}
