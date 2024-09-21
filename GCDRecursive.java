package sprint;

public class GCDRecursive {
    
    public int gcd(int a, int b) {
        if (a == 0 && b == 0) {
            return 0;
        } else if (a == 0) {
            return Math.abs(b);
        } else if (b == 0) {
            return Math.abs(a);
        } else {
            // Euclidean algorithm: gcd(a, b) = gcd(b, a % b)
            if (a < 0) {
                a = -a;
            }
            if (b < 0) {
                b = -b;
            }
            return gcd(b, a % b);
        }
    }
}
