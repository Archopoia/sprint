package sprint;

public class AreaCalculator {
    public static double calculateArea(double sideLength) {
        return Math.round(sideLength * sideLength * 100.0) / 100.0;
    }

    public static double calculateArea(double length, double width) {
        return Math.round(length * width * 100.0) / 100.0;
    }

    public static double calculateArea(double radius, boolean calculate) {
        if (calculate) {
            return Math.round(Math.PI * radius * radius * 100.0) / 100.0;
        } else {
            return Double.NaN;
        }
    }
}
