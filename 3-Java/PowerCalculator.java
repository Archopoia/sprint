package sprint;

public class PowerCalculator {
    public int calculatePower(int base, int exponent) {
        if (exponent == 0) {
            return 1; // Any number raised to the power of 0 is 1
        } else if (exponent < 0) {
            return 0; // Return 0 or throw an exception)
        }

        int result = 1;
        for (int i = 0; i < exponent; i++) {
            result *= base; // Multiply base, exponent times
        }
        return result;
    }
}
