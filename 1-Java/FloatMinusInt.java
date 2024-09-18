package sprint;

public class FloatMinusInt {
    public double subtractIntFromDoubleAndReturnDouble(double floating, int integer) {
        return floating - integer; // Implicit casting
    }

    public int subtractIntFromDoubleAndReturnInt(double floating, int integer) {
        return (int)floating - integer; // Explicit casting
    }
}
//1. SubtractIntFromDoubleAndReturnDouble: This method subtracts the integer from the floating value. Java automatically performs implicit casting here, so we don't need to do anything special.
//2. SubtractIntFromDoubleAndReturnInt: This method first explicitly casts the floating value to an int using (int)floating, then subtracts the integer from it. The result is automatically an int.