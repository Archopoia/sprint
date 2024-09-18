package sprint;

public class NumberComparator {

    public String whichIsGreater(int n, double f) {
        if (n > f) {
            return "Integer"; // Integer is larger
        } else if (n < f) {
            return "Float"; // Float is larger
        } else {
            return "Same";
        }
    }

}
