package sprint;

public class Accumulator {

    public int accumulate(int n) {
        if (n < 0) return 0; // Return 0 for negative input
        int sum = 0;
        for (int i = 0; i <= n; i++) {
            sum += i; // Sum all digits from 0 to n
        }
        return sum; // Return the total sum
    }

}
