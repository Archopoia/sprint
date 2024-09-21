package sprint;

public class Factorial {

    public int calculateFactorial(int n) {
        if (n < 0) {
            return 0; // if n is negative, return 0
        } else if (n == 0) {
            return 1; // base case, factorial of 0 is 1
        } else {
            return n * calculateFactorial(n - 1); // recursive call to calculate factorial
        }
    }

}
