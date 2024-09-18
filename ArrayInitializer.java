package sprint;

public class ArrayInitializer {
    public int[] fillArray(int max) {
        if (max < 1) {
            return new int[0]; // Return an empty array if max is less than 1
        }

        int[] array = new int[max]; // Create an array of size max
        for (int i = 0; i < max; i++) {
            array[i] = i + 1; // Fill the array with values from 1 to max
        }
        return array;
    }
}
