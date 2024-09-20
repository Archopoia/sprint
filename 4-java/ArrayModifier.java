package sprint;

import java.util.ArrayList;

public class ArrayModifier {

    public static ArrayList<Double> removeElementsBetween(ArrayList<Double> list, int index1, int index2) {
        // If index1 is greater than index2, swap them
        if (index1 > index2) {
            int temp = index1;
            index1 = index2;
            index2 = temp;
        }

        // Adjust index1 to fit within valid bounds
        if (index1 < 0) {
            index1 = 0;
        }

        // Adjust index2 to fit within valid bounds
        if (index2 > list.size()) {
            index2 = list.size();
        }

        // Remove elements from index1 (inclusive) to index2 (exclusive)
        for (int i = index2 - 1; i >= index1; i--) {
            list.remove(i);
        }

        return list;
    }
}
