package sprint;

public class NumberPrinter {

    public void printNums(int num) {
        if (num < 0) {
            System.out.println("Negative numbers are not allowed");
        } else {
            for (int i = 0; i <= num; i++) {
                System.out.println(i);
            }
        }
    }
}
